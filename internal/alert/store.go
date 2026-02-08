package alert

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/glebarez/go-sqlite"
)

// Rule is an alerting rule definition.
// Time fields are unix seconds.
type Rule struct {
	ID                  int64    `json:"id"`
	Name                string   `json:"name"`
	Kind                string   `json:"kind"`
	Enabled             bool     `json:"enabled"`
	Threshold           int      `json:"threshold"`
	UnresponsiveSeconds int      `json:"unresponsiveSeconds"`
	Emails              []string `json:"emails"`
	CreatedAt           int64    `json:"createdAt"`
	UpdatedAt           int64    `json:"updatedAt"`
}

// Alert is a persisted alert event.
// AckedAt==0 means not acknowledged.
// Time fields are unix seconds.
type Alert struct {
	ID        int64  `json:"id"`
	RuleID    int64  `json:"ruleId"`
	RoomID    int    `json:"roomId"`
	Message   string `json:"message"`
	AckedAt   int64  `json:"ackedAt"`
	CreatedAt int64  `json:"createdAt"`
	UpdatedAt int64  `json:"updatedAt"`
}

type Store struct {
	db *sql.DB
}

func OpenStore(dbPath string) (*Store, error) {
	if strings.TrimSpace(dbPath) == "" {
		return nil, errors.New("dbPath is empty")
	}
	if dir := filepath.Dir(dbPath); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("mkdir db dir: %w", err)
		}
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// SQLite behaves best with a small connection pool.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)

	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) migrate() error {
	if s == nil || s.db == nil {
		return errors.New("store not initialized")
	}

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	stmts := []string{
		"PRAGMA foreign_keys = ON;",
		"PRAGMA busy_timeout = 5000;",
		`CREATE TABLE IF NOT EXISTS rules (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			kind TEXT NOT NULL,
			enabled INTEGER NOT NULL DEFAULT 1,
			threshold INTEGER NOT NULL DEFAULT 1,
			unresponsive_seconds INTEGER NOT NULL DEFAULT 0,
			emails TEXT NOT NULL DEFAULT '[]',
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS alerts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			rule_id INTEGER NOT NULL,
			room_id INTEGER NOT NULL,
			message TEXT NOT NULL,
			acked_at INTEGER NOT NULL DEFAULT 0,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL,
			FOREIGN KEY(rule_id) REFERENCES rules(id) ON DELETE CASCADE
		);`,
		"CREATE INDEX IF NOT EXISTS idx_rules_kind_enabled ON rules(kind, enabled);",
		"CREATE INDEX IF NOT EXISTS idx_alerts_rule_room_acked ON alerts(rule_id, room_id, acked_at);",
		"CREATE INDEX IF NOT EXISTS idx_alerts_created_at ON alerts(created_at);",
	}
	for _, stmt := range stmts {
		if _, err := tx.Exec(stmt); err != nil {
			return fmt.Errorf("migrate exec: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migrate: %w", err)
	}
	return nil
}

func (s *Store) ListRules() ([]Rule, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("store not initialized")
	}
	rows, err := s.db.Query(`SELECT id, name, kind, enabled, threshold, unresponsive_seconds, emails, created_at, updated_at
		FROM rules ORDER BY id DESC`)
	if err != nil {
		return nil, fmt.Errorf("list rules: %w", err)
	}
	defer rows.Close()

	out := make([]Rule, 0)
	for rows.Next() {
		var r Rule
		var enabled int
		var emailsJSON string
		if err := rows.Scan(&r.ID, &r.Name, &r.Kind, &enabled, &r.Threshold, &r.UnresponsiveSeconds, &emailsJSON, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan rule: %w", err)
		}
		r.Enabled = enabled != 0
		if err := decodeEmails(emailsJSON, &r.Emails); err != nil {
			return nil, fmt.Errorf("decode rule emails: %w", err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate rules: %w", err)
	}
	return out, nil
}

func (s *Store) CreateRule(r *Rule) (int64, error) {
	if s == nil || s.db == nil {
		return 0, errors.New("store not initialized")
	}
	if r == nil {
		return 0, errors.New("rule is nil")
	}
	if strings.TrimSpace(r.Kind) == "" {
		return 0, errors.New("rule kind is empty")
	}
	if r.Threshold <= 0 {
		r.Threshold = 1
	}
	if r.UnresponsiveSeconds < 0 {
		r.UnresponsiveSeconds = 0
	}
	if r.CreatedAt == 0 {
		r.CreatedAt = time.Now().Unix()
	}
	r.UpdatedAt = r.CreatedAt

	emailsJSON, err := encodeEmails(r.Emails)
	if err != nil {
		return 0, fmt.Errorf("encode rule emails: %w", err)
	}

	res, err := s.db.Exec(
		`INSERT INTO rules(name, kind, enabled, threshold, unresponsive_seconds, emails, created_at, updated_at)
		 VALUES(?, ?, ?, ?, ?, ?, ?, ?)`,
		r.Name,
		r.Kind,
		boolToInt(r.Enabled),
		r.Threshold,
		r.UnresponsiveSeconds,
		emailsJSON,
		r.CreatedAt,
		r.UpdatedAt,
	)
	if err != nil {
		return 0, fmt.Errorf("insert rule: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("rule last insert id: %w", err)
	}
	r.ID = id
	return id, nil
}

func (s *Store) UpdateRule(r *Rule) error {
	if s == nil || s.db == nil {
		return errors.New("store not initialized")
	}
	if r == nil {
		return errors.New("rule is nil")
	}
	if r.ID <= 0 {
		return errors.New("rule id is invalid")
	}
	if strings.TrimSpace(r.Kind) == "" {
		return errors.New("rule kind is empty")
	}
	if r.Threshold <= 0 {
		r.Threshold = 1
	}
	if r.UnresponsiveSeconds < 0 {
		r.UnresponsiveSeconds = 0
	}

	r.UpdatedAt = time.Now().Unix()
	emailsJSON, err := encodeEmails(r.Emails)
	if err != nil {
		return fmt.Errorf("encode rule emails: %w", err)
	}

	res, err := s.db.Exec(
		`UPDATE rules SET name=?, kind=?, enabled=?, threshold=?, unresponsive_seconds=?, emails=?, updated_at=?
		 WHERE id=?`,
		r.Name,
		r.Kind,
		boolToInt(r.Enabled),
		r.Threshold,
		r.UnresponsiveSeconds,
		emailsJSON,
		r.UpdatedAt,
		r.ID,
	)
	if err != nil {
		return fmt.Errorf("update rule: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update rule rows affected: %w", err)
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s *Store) DeleteRule(id int64) error {
	if s == nil || s.db == nil {
		return errors.New("store not initialized")
	}
	if id <= 0 {
		return errors.New("rule id is invalid")
	}
	res, err := s.db.Exec(`DELETE FROM rules WHERE id=?`, id)
	if err != nil {
		return fmt.Errorf("delete rule: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete rule rows affected: %w", err)
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s *Store) ListAlerts(limit int) ([]Alert, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("store not initialized")
	}
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}
	rows, err := s.db.Query(`SELECT id, rule_id, room_id, message, acked_at, created_at, updated_at
		FROM alerts ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("list alerts: %w", err)
	}
	defer rows.Close()

	out := make([]Alert, 0)
	for rows.Next() {
		var a Alert
		if err := rows.Scan(&a.ID, &a.RuleID, &a.RoomID, &a.Message, &a.AckedAt, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan alert: %w", err)
		}
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate alerts: %w", err)
	}
	return out, nil
}

func (s *Store) CreateAlert(a *Alert) (int64, error) {
	if s == nil || s.db == nil {
		return 0, errors.New("store not initialized")
	}
	if a == nil {
		return 0, errors.New("alert is nil")
	}
	if a.RuleID <= 0 {
		return 0, errors.New("alert ruleId is invalid")
	}
	if a.RoomID <= 0 {
		return 0, errors.New("alert roomId is invalid")
	}
	if strings.TrimSpace(a.Message) == "" {
		return 0, errors.New("alert message is empty")
	}
	if a.CreatedAt == 0 {
		a.CreatedAt = time.Now().Unix()
	}
	a.UpdatedAt = a.CreatedAt
	// Always create as un-acked.
	a.AckedAt = 0

	res, err := s.db.Exec(
		`INSERT INTO alerts(rule_id, room_id, message, acked_at, created_at, updated_at)
		 VALUES(?, ?, ?, ?, ?, ?)`,
		a.RuleID,
		a.RoomID,
		a.Message,
		a.AckedAt,
		a.CreatedAt,
		a.UpdatedAt,
	)
	if err != nil {
		return 0, fmt.Errorf("insert alert: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("alert last insert id: %w", err)
	}
	a.ID = id
	return id, nil
}

func (s *Store) AckAlert(id int64) (bool, error) {
	if s == nil || s.db == nil {
		return false, errors.New("store not initialized")
	}
	if id <= 0 {
		return false, errors.New("alert id is invalid")
	}
	now := time.Now().Unix()
	res, err := s.db.Exec(`UPDATE alerts SET acked_at=?, updated_at=? WHERE id=? AND acked_at=0`, now, now, id)
	if err != nil {
		return false, fmt.Errorf("ack alert: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("ack alert rows affected: %w", err)
	}
	return affected > 0, nil
}

func (s *Store) HasOpenAlert(ruleID int64, roomID int) (bool, error) {
	if s == nil || s.db == nil {
		return false, errors.New("store not initialized")
	}
	if ruleID <= 0 {
		return false, errors.New("ruleId is invalid")
	}
	if roomID <= 0 {
		return false, errors.New("roomId is invalid")
	}

	var one int
	err := s.db.QueryRow(`SELECT 1 FROM alerts WHERE rule_id=? AND room_id=? AND acked_at=0 LIMIT 1`, ruleID, roomID).Scan(&one)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return false, fmt.Errorf("query open alert: %w", err)
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func encodeEmails(in []string) (string, error) {
	filtered := make([]string, 0, len(in))
	seen := make(map[string]struct{}, len(in))
	for _, e := range in {
		e = strings.TrimSpace(e)
		if e == "" {
			continue
		}
		if _, ok := seen[e]; ok {
			continue
		}
		seen[e] = struct{}{}
		filtered = append(filtered, e)
	}
	b, err := json.Marshal(filtered)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func decodeEmails(raw string, out *[]string) error {
	if out == nil {
		return errors.New("emails target is nil")
	}
	if strings.TrimSpace(raw) == "" {
		*out = make([]string, 0)
		return nil
	}
	var emails []string
	if err := json.Unmarshal([]byte(raw), &emails); err != nil {
		return err
	}
	*out = emails
	return nil
}
