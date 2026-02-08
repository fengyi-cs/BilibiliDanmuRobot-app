package alert

import (
	"errors"
	"fmt"
	"strings"
)

const (
	RuleKindInstanceFail = "instance_fail"
	RuleKindUnresponsive = "unresponsive"
)

func IsValidRuleKind(kind string) bool {
	kind = strings.TrimSpace(strings.ToLower(kind))
	switch kind {
	case RuleKindInstanceFail, RuleKindUnresponsive:
		return true
	default:
		return false
	}
}

// Normalize applies safe, in-memory normalization on Rule fields.
// It does not do any IO/DB operations.
func (r *Rule) Normalize() {
	if r == nil {
		return
	}
	r.Name = strings.TrimSpace(r.Name)
	r.Kind = strings.TrimSpace(strings.ToLower(r.Kind))
	if r.Threshold < 1 {
		r.Threshold = 1
	}
	if r.UnresponsiveSeconds < 0 {
		r.UnresponsiveSeconds = 0
	}
	if len(r.Emails) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(r.Emails))
	out := make([]string, 0, len(r.Emails))
	for _, e := range r.Emails {
		e = strings.TrimSpace(e)
		if e == "" {
			continue
		}
		if _, ok := seen[e]; ok {
			continue
		}
		seen[e] = struct{}{}
		out = append(out, e)
	}
	r.Emails = out
}

// Validate validates Rule fields only.
// It does not do any IO/DB operations.
func (r *Rule) Validate() error {
	if r == nil {
		return errors.New("rule is nil")
	}
	kind := strings.TrimSpace(strings.ToLower(r.Kind))
	if !IsValidRuleKind(kind) {
		return fmt.Errorf("invalid rule kind: %q", r.Kind)
	}
	switch kind {
	case RuleKindInstanceFail:
		if r.Threshold < 1 {
			return errors.New("threshold must be >= 1")
		}
	case RuleKindUnresponsive:
		if r.UnresponsiveSeconds < 1 {
			return errors.New("unresponsiveSeconds must be >= 1")
		}
	}
	for _, e := range r.Emails {
		if strings.TrimSpace(e) == "" {
			return errors.New("emails contains empty entry")
		}
	}
	return nil
}
