package aitemplate

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/glebarez/go-sqlite"
)

// AITemplate is an AI provider template definition.
// Time fields are unix seconds.
// APIToken/FallbackToken are stored in plain text but are masked when read
// through the HTTP-facing methods (List/GetByID).
type AITemplate struct {
	ID               int64   `json:"id"`
	Name             string  `json:"name"`
	Provider         string  `json:"provider"` // runtime provider registry name
	APIProtocol      string  `json:"apiProtocol"`
	APIUrl           string  `json:"apiUrl"`
	APIToken         string  `json:"apiToken"` // stored plain; masked on read
	Model            string  `json:"model,omitempty"`
	Temperature      float64 `json:"temperature"`
	MaxTokens        int     `json:"maxTokens,omitempty"`
	Prompt           string  `json:"prompt,omitempty"`
	MemoryEnabled    bool    `json:"memoryEnabled"`
	QPSLimit         float64 `json:"qpsLimit"`
	UserCooldownSec  int     `json:"userCooldownSec"`
	RetryCount       int     `json:"retryCount"`
	FallbackProvider string  `json:"fallbackProvider,omitempty"`
	FallbackAPIUrl   string  `json:"fallbackApiUrl,omitempty"`
	FallbackToken    string  `json:"fallbackToken,omitempty"`
	FallbackText     string  `json:"fallbackText,omitempty"`
	CreatedAt        int64   `json:"createdAt"`
	UpdatedAt        int64   `json:"updatedAt"`
}

type Store struct {
	db *sql.DB
}

// Open opens (and migrates) the ai_templates SQLite store at dbPath.
func Open(dbPath string) (*Store, error) {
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
		`CREATE TABLE IF NOT EXISTS ai_templates (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			provider TEXT NOT NULL DEFAULT 'openai',
			api_protocol TEXT NOT NULL DEFAULT 'auto',
			api_url TEXT NOT NULL DEFAULT '',
			api_token TEXT NOT NULL DEFAULT '',
			model TEXT NOT NULL DEFAULT '',
			temperature REAL NOT NULL DEFAULT 0.7,
			max_tokens INTEGER NOT NULL DEFAULT 0,
			prompt TEXT NOT NULL DEFAULT '',
			memory_enabled INTEGER NOT NULL DEFAULT 0,
			qps_limit REAL NOT NULL DEFAULT 1.0,
			user_cooldown_sec INTEGER NOT NULL DEFAULT 5,
			retry_count INTEGER NOT NULL DEFAULT 1,
			fallback_provider TEXT NOT NULL DEFAULT '',
			fallback_api_url TEXT NOT NULL DEFAULT '',
			fallback_token TEXT NOT NULL DEFAULT '',
			fallback_text TEXT NOT NULL DEFAULT '',
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL
		);`,
		"CREATE INDEX IF NOT EXISTS idx_ai_templates_name ON ai_templates(name);",
	}
	for _, stmt := range stmts {
		if _, err := tx.Exec(stmt); err != nil {
			return fmt.Errorf("migrate exec: %w", err)
		}
	}
	columns, err := tx.Query(`PRAGMA table_info(ai_templates)`)
	if err != nil {
		return fmt.Errorf("inspect ai_templates schema: %w", err)
	}
	hasAPIProtocol := false
	for columns.Next() {
		var cid int
		var name, columnType string
		var notNull, primaryKey int
		var defaultValue any
		if err := columns.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &primaryKey); err != nil {
			_ = columns.Close()
			return fmt.Errorf("scan ai_templates schema: %w", err)
		}
		if name == "api_protocol" {
			hasAPIProtocol = true
		}
	}
	if err := columns.Close(); err != nil {
		return fmt.Errorf("close ai_templates schema rows: %w", err)
	}
	if !hasAPIProtocol {
		if _, err := tx.Exec(`ALTER TABLE ai_templates ADD COLUMN api_protocol TEXT NOT NULL DEFAULT 'auto'`); err != nil {
			return fmt.Errorf("add ai_templates.api_protocol: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migrate: %w", err)
	}
	return nil
}

const selectColumns = `id, name, provider, api_protocol, api_url, api_token, model, temperature, max_tokens, prompt,
	memory_enabled, qps_limit, user_cooldown_sec, retry_count,
	fallback_provider, fallback_api_url, fallback_token, fallback_text, created_at, updated_at`

func scanTemplate(scan func(dest ...any) error) (AITemplate, error) {
	var t AITemplate
	var memoryEnabled int
	err := scan(
		&t.ID,
		&t.Name,
		&t.Provider,
		&t.APIProtocol,
		&t.APIUrl,
		&t.APIToken,
		&t.Model,
		&t.Temperature,
		&t.MaxTokens,
		&t.Prompt,
		&memoryEnabled,
		&t.QPSLimit,
		&t.UserCooldownSec,
		&t.RetryCount,
		&t.FallbackProvider,
		&t.FallbackAPIUrl,
		&t.FallbackToken,
		&t.FallbackText,
		&t.CreatedAt,
		&t.UpdatedAt,
	)
	if err != nil {
		return AITemplate{}, err
	}
	t.MemoryEnabled = memoryEnabled != 0
	return t, nil
}

// List returns all templates ordered by id DESC. Tokens are masked.
func (s *Store) List() ([]AITemplate, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("store not initialized")
	}
	rows, err := s.db.Query(`SELECT ` + selectColumns + ` FROM ai_templates ORDER BY id DESC`)
	if err != nil {
		return nil, fmt.Errorf("list templates: %w", err)
	}
	defer rows.Close()

	out := make([]AITemplate, 0)
	for rows.Next() {
		t, err := scanTemplate(rows.Scan)
		if err != nil {
			return nil, fmt.Errorf("scan template: %w", err)
		}
		maskInPlace(&t)
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate templates: %w", err)
	}
	return out, nil
}

// GetByID returns the template with the given id, with tokens masked.
// Returns (nil, nil) if not found.
func (s *Store) GetByID(id int64) (*AITemplate, error) {
	t, err := s.getByID(id)
	if err != nil || t == nil {
		return t, err
	}
	maskInPlace(t)
	return t, nil
}

// GetByIDUnmasked returns the template with full plain tokens.
// Intended for internal use only; never call directly from HTTP handlers.
// Returns (nil, nil) if not found.
func (s *Store) GetByIDUnmasked(id int64) (*AITemplate, error) {
	return s.getByID(id)
}

func (s *Store) getByID(id int64) (*AITemplate, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("store not initialized")
	}
	if id <= 0 {
		return nil, errors.New("template id is invalid")
	}
	row := s.db.QueryRow(`SELECT `+selectColumns+` FROM ai_templates WHERE id=?`, id)
	t, err := scanTemplate(row.Scan)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("get template: %w", err)
	}
	return &t, nil
}

// Create inserts a new template. Validates name+provider non-empty.
func (s *Store) Create(t *AITemplate) (int64, error) {
	if s == nil || s.db == nil {
		return 0, errors.New("store not initialized")
	}
	if t == nil {
		return 0, errors.New("template is nil")
	}
	if strings.TrimSpace(t.Name) == "" {
		return 0, errors.New("template name is empty")
	}
	if strings.TrimSpace(t.Provider) == "" {
		return 0, errors.New("template provider is empty")
	}
	protocol, err := normalizeAPIProtocol(t.APIProtocol)
	if err != nil {
		return 0, err
	}
	t.APIProtocol = protocol
	if t.CreatedAt == 0 {
		t.CreatedAt = time.Now().Unix()
	}
	t.UpdatedAt = t.CreatedAt

	res, err := s.db.Exec(
		`INSERT INTO ai_templates(name, provider, api_protocol, api_url, api_token, model, temperature, max_tokens, prompt,
			memory_enabled, qps_limit, user_cooldown_sec, retry_count,
			fallback_provider, fallback_api_url, fallback_token, fallback_text, created_at, updated_at)
			 VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		t.Name,
		t.Provider,
		t.APIProtocol,
		t.APIUrl,
		t.APIToken,
		t.Model,
		t.Temperature,
		t.MaxTokens,
		t.Prompt,
		boolToInt(t.MemoryEnabled),
		t.QPSLimit,
		t.UserCooldownSec,
		t.RetryCount,
		t.FallbackProvider,
		t.FallbackAPIUrl,
		t.FallbackToken,
		t.FallbackText,
		t.CreatedAt,
		t.UpdatedAt,
	)
	if err != nil {
		return 0, fmt.Errorf("insert template: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("template last insert id: %w", err)
	}
	t.ID = id
	return id, nil
}

// Update updates an existing template. If the incoming APIToken (or
// FallbackToken) is already masked (contains "****"), the stored plain value is
// preserved instead of overwriting it with the mask.
func (s *Store) Update(t *AITemplate) error {
	if s == nil || s.db == nil {
		return errors.New("store not initialized")
	}
	if t == nil {
		return errors.New("template is nil")
	}
	if t.ID <= 0 {
		return errors.New("template id is invalid")
	}
	if strings.TrimSpace(t.Name) == "" {
		return errors.New("template name is empty")
	}
	if strings.TrimSpace(t.Provider) == "" {
		return errors.New("template provider is empty")
	}
	protocol, err := normalizeAPIProtocol(t.APIProtocol)
	if err != nil {
		return err
	}
	t.APIProtocol = protocol

	// If a masked token comes back in, keep the stored plain token.
	if isMasked(t.APIToken) || isMasked(t.FallbackToken) {
		current, err := s.getByID(t.ID)
		if err != nil {
			return err
		}
		if current == nil {
			return sql.ErrNoRows
		}
		if isMasked(t.APIToken) {
			t.APIToken = current.APIToken
		}
		if isMasked(t.FallbackToken) {
			t.FallbackToken = current.FallbackToken
		}
	}

	t.UpdatedAt = time.Now().Unix()

	res, err := s.db.Exec(
		`UPDATE ai_templates SET name=?, provider=?, api_protocol=?, api_url=?, api_token=?, model=?, temperature=?, max_tokens=?, prompt=?,
			memory_enabled=?, qps_limit=?, user_cooldown_sec=?, retry_count=?,
			fallback_provider=?, fallback_api_url=?, fallback_token=?, fallback_text=?, updated_at=?
		 WHERE id=?`,
		t.Name,
		t.Provider,
		t.APIProtocol,
		t.APIUrl,
		t.APIToken,
		t.Model,
		t.Temperature,
		t.MaxTokens,
		t.Prompt,
		boolToInt(t.MemoryEnabled),
		t.QPSLimit,
		t.UserCooldownSec,
		t.RetryCount,
		t.FallbackProvider,
		t.FallbackAPIUrl,
		t.FallbackToken,
		t.FallbackText,
		t.UpdatedAt,
		t.ID,
	)
	if err != nil {
		return fmt.Errorf("update template: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update template rows affected: %w", err)
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// Delete removes a template. Returns sql.ErrNoRows if not found.
func (s *Store) Delete(id int64) error {
	if s == nil || s.db == nil {
		return errors.New("store not initialized")
	}
	if id <= 0 {
		return errors.New("template id is invalid")
	}
	res, err := s.db.Exec(`DELETE FROM ai_templates WHERE id=?`, id)
	if err != nil {
		return fmt.Errorf("delete template: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete template rows affected: %w", err)
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// maskToken masks a secret token for display.
//   - empty            -> ""
//   - len < 8          -> "****"
//   - otherwise        -> first 3 chars + "****" + last 4 chars
func maskToken(s string) string {
	if s == "" {
		return ""
	}
	if len(s) < 8 {
		return "****"
	}
	return s[:3] + "****" + s[len(s)-4:]
}

// isMasked reports whether a token value is already a masked placeholder.
func isMasked(s string) bool {
	return strings.Contains(s, "****")
}

func maskInPlace(t *AITemplate) {
	if t == nil {
		return
	}
	t.APIToken = maskToken(t.APIToken)
	t.FallbackToken = maskToken(t.FallbackToken)
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func normalizeAPIProtocol(value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		value = "auto"
	}
	switch value {
	case "auto", "openai", "codex", "claude", "gemini":
		return value, nil
	default:
		return "", fmt.Errorf("unsupported API protocol %q", value)
	}
}
