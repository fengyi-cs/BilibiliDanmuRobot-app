package alert

import (
	"context"
	"fmt"
	"sync"
	"time"

	"bili_danmaku/internal/runner"
)

// InstanceLister is the minimal surface the alert engine needs.
// runner.InstanceManager satisfies it.
type InstanceLister interface {
	ListAll() []runner.InstanceStatus
}

// Engine polls instance status and evaluates alert rules.
//
// Notification failures are treated as non-fatal: alert is still persisted.
// Any errors produced during polling can be observed via OnError.
type Engine struct {
	store    *Store
	notifier Notifier
	manager  InstanceLister

	interval time.Duration

	mu      sync.Mutex
	running bool
	stopCh  chan struct{}
	doneCh  chan struct{}

	// failCounts is confined to the polling goroutine.
	// Keyed by (ruleId -> roomId -> consecutiveFailurePolls).
	failCounts map[int64]map[int]int

	// OnError, when set, receives non-fatal errors encountered by the engine.
	OnError func(error)
}

const defaultPollInterval = 5 * time.Second

func NewEngine(store *Store, manager InstanceLister, notifier Notifier) (*Engine, error) {
	if store == nil {
		return nil, fmt.Errorf("store is nil")
	}
	if manager == nil {
		return nil, fmt.Errorf("instance manager is nil")
	}
	return &Engine{
		store:      store,
		notifier:   notifier,
		manager:    manager,
		interval:   defaultPollInterval,
		failCounts: make(map[int64]map[int]int),
	}, nil
}

// Start launches the polling goroutine.
// It is safe to call Start multiple times; only the first call while stopped takes effect.
func (e *Engine) Start(ctx context.Context) {
	if e == nil {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}

	e.mu.Lock()
	if e.running {
		e.mu.Unlock()
		return
	}
	e.running = true
	e.stopCh = make(chan struct{})
	e.doneCh = make(chan struct{})
	e.failCounts = make(map[int64]map[int]int)
	stopCh := e.stopCh
	doneCh := e.doneCh
	interval := e.interval
	e.mu.Unlock()

	go func() {
		defer close(doneCh)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		// Run once on start to avoid waiting a full interval.
		e.pollOnce(time.Now())
		for {
			select {
			case <-ctx.Done():
				return
			case <-stopCh:
				return
			case <-ticker.C:
				e.pollOnce(time.Now())
			}
		}
	}()
}

// Stop stops the polling goroutine and waits until it exits.
func (e *Engine) Stop() {
	if e == nil {
		return
	}

	e.mu.Lock()
	if !e.running {
		e.mu.Unlock()
		return
	}
	stopCh := e.stopCh
	doneCh := e.doneCh
	e.running = false
	e.stopCh = nil
	e.doneCh = nil
	e.mu.Unlock()

	close(stopCh)
	<-doneCh
}

func (e *Engine) report(err error) {
	if err == nil {
		return
	}
	if e.OnError != nil {
		e.OnError(err)
	}
}

func (e *Engine) pollOnce(now time.Time) {
	if e == nil || e.store == nil || e.manager == nil {
		return
	}

	rules, err := e.store.ListRules()
	if err != nil {
		e.report(fmt.Errorf("alert engine: list rules: %w", err))
		return
	}
	statuses := e.manager.ListAll()

	// Index statuses by roomId for cleanup and faster checks.
	rooms := make(map[int]runner.InstanceStatus, len(statuses))
	for _, st := range statuses {
		if st.RoomId <= 0 {
			continue
		}
		rooms[st.RoomId] = st
	}

	seenRuleIDs := make(map[int64]struct{}, len(rules))
	for _, rr := range rules {
		seenRuleIDs[rr.ID] = struct{}{}
		// If the rule is disabled or no longer the instance_fail kind, its failure counters are irrelevant.
		if !rr.Enabled || rr.Kind != RuleKindInstanceFail {
			delete(e.failCounts, rr.ID)
		}
	}

	for _, rule := range rules {
		if !rule.Enabled {
			continue
		}
		r := rule
		r.Normalize()
		if err := r.Validate(); err != nil {
			e.report(fmt.Errorf("alert engine: invalid rule id=%d kind=%q: %w", r.ID, r.Kind, err))
			continue
		}

		switch r.Kind {
		case RuleKindInstanceFail:
			e.evalInstanceFail(now, r, rooms)
		case RuleKindUnresponsive:
			e.evalUnresponsive(now, r, rooms)
		default:
			// Unknown kinds are already rejected by Validate(), but keep this defensive.
			continue
		}
	}

	// Cleanup counters for deleted rules.
	for ruleID := range e.failCounts {
		if _, ok := seenRuleIDs[ruleID]; !ok {
			delete(e.failCounts, ruleID)
		}
	}
}

func (e *Engine) evalInstanceFail(now time.Time, rule Rule, rooms map[int]runner.InstanceStatus) {
	_ = now

	threshold := rule.Threshold
	if threshold < 1 {
		threshold = 1
	}

	counters := e.failCounts[rule.ID]
	if counters == nil {
		counters = make(map[int]int)
		e.failCounts[rule.ID] = counters
	}

	for roomID, st := range rooms {
		if roomID <= 0 {
			continue
		}
		if !st.Enabled {
			delete(counters, roomID)
			continue
		}

		isFail := st.State == runner.InstanceFailed || st.State == runner.InstanceBackoff
		if !isFail {
			delete(counters, roomID)
			continue
		}

		counters[roomID]++
		if counters[roomID] < threshold {
			continue
		}
		if counters[roomID] > threshold {
			counters[roomID] = threshold
		}

		open, err := e.store.HasOpenAlert(rule.ID, roomID)
		if err != nil {
			e.report(fmt.Errorf("alert engine: has open alert ruleId=%d roomId=%d: %w", rule.ID, roomID, err))
			continue
		}
		if open {
			continue
		}

		msg := fmt.Sprintf(
			"instance_fail: roomId=%d alias=%q enabled=%v state=%s restartCount=%d lastError=%q",
			st.RoomId,
			st.Alias,
			st.Enabled,
			st.State,
			st.RestartCount,
			st.LastError,
		)
		a := &Alert{RuleID: rule.ID, RoomID: roomID, Message: msg}
		if _, err := e.store.CreateAlert(a); err != nil {
			e.report(fmt.Errorf("alert engine: create alert ruleId=%d roomId=%d: %w", rule.ID, roomID, err))
			continue
		}

		if e.notifier != nil {
			if err := e.notifier.Notify(rule, *a); err != nil {
				// Notification errors should not affect persistence.
				e.report(fmt.Errorf("alert engine: notify ruleId=%d roomId=%d: %w", rule.ID, roomID, err))
			}
		}
	}

	// Cleanup counters for rooms that are no longer listed.
	for roomID := range counters {
		if _, ok := rooms[roomID]; !ok {
			delete(counters, roomID)
		}
	}
	if len(counters) == 0 {
		delete(e.failCounts, rule.ID)
	}
}

func (e *Engine) evalUnresponsive(now time.Time, rule Rule, rooms map[int]runner.InstanceStatus) {
	if rule.UnresponsiveSeconds < 1 {
		return
	}
	deadline := time.Duration(rule.UnresponsiveSeconds) * time.Second

	for roomID, st := range rooms {
		if roomID <= 0 {
			continue
		}
		if !st.Enabled {
			continue
		}
		if st.State != runner.InstanceRunning {
			continue
		}

		// Prefer LastHeartbeat when present, but still take the max(LastHeartbeat, UpdatedAt)
		// so a recent status update can count as activity.
		last := time.Time{}
		if !st.LastHeartbeat.IsZero() {
			last = st.LastHeartbeat
		}
		if !st.UpdatedAt.IsZero() && (last.IsZero() || st.UpdatedAt.After(last)) {
			last = st.UpdatedAt
		}
		if last.IsZero() {
			// Extreme case: no timestamps to judge liveness; skip.
			continue
		}

		if now.Sub(last) <= deadline {
			continue
		}

		open, err := e.store.HasOpenAlert(rule.ID, roomID)
		if err != nil {
			e.report(fmt.Errorf("alert engine: has open alert ruleId=%d roomId=%d: %w", rule.ID, roomID, err))
			continue
		}
		if open {
			continue
		}

		msg := fmt.Sprintf(
			"unresponsive: roomId=%d alias=%q enabled=%v state=%s lastActivity=%s (%s ago)",
			st.RoomId,
			st.Alias,
			st.Enabled,
			st.State,
			last.Format(time.RFC3339),
			now.Sub(last).Round(time.Second),
		)
		a := &Alert{RuleID: rule.ID, RoomID: roomID, Message: msg}
		if _, err := e.store.CreateAlert(a); err != nil {
			e.report(fmt.Errorf("alert engine: create alert ruleId=%d roomId=%d: %w", rule.ID, roomID, err))
			continue
		}

		if e.notifier != nil {
			if err := e.notifier.Notify(rule, *a); err != nil {
				// Notification errors should not affect persistence.
				e.report(fmt.Errorf("alert engine: notify ruleId=%d roomId=%d: %w", rule.ID, roomID, err))
			}
		}
	}
}
