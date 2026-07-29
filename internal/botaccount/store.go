package botaccount

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"bili_danmaku/internal/startup"
)

const (
	CookieStatusUnbound = "unbound"
	CookieStatusBound   = "bound"
)

type BotAccount struct {
	ID           string `json:"id"`
	Alias        string `json:"alias"`
	BiliUID      int64  `json:"biliUid,omitempty"`
	BiliUsername string `json:"biliUsername,omitempty"`
	AvatarURL    string `json:"avatarUrl,omitempty"`
	CookieStatus string `json:"cookieStatus"`
	CreatedAt    int64  `json:"createdAt"`
	UpdatedAt    int64  `json:"updatedAt"`
}

type storeFile struct {
	Accounts []BotAccount `json:"accounts"`
}

type Store struct {
	mu   sync.Mutex
	path string
	data storeFile
}

// Open loads bot account store from <dataDir>/etc/bot_accounts.json.
// Missing file is treated as an empty store.
func Open(dataDir string) (*Store, error) {
	dataDir = strings.TrimSpace(dataDir)
	if dataDir == "" {
		dataDir = "."
	}
	s := &Store{path: filepath.Join(dataDir, "etc", "bot_accounts.json")}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) List() []BotAccount {
	s.mu.Lock()
	defer s.mu.Unlock()
	items := make([]BotAccount, len(s.data.Accounts))
	copy(items, s.data.Accounts)
	return items
}

func (s *Store) Get(id string) (BotAccount, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, acc := range s.data.Accounts {
		if acc.ID == id {
			return acc, true
		}
	}
	return BotAccount{}, false
}

func (s *Store) Create(alias string) (BotAccount, error) {
	alias = strings.TrimSpace(alias)
	if alias == "" {
		return BotAccount{}, errors.New("alias required")
	}
	id, err := newID(16)
	if err != nil {
		return BotAccount{}, err
	}
	now := time.Now().Unix()
	acc := BotAccount{
		ID:           id,
		Alias:        alias,
		CookieStatus: CookieStatusUnbound,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Accounts = append(s.data.Accounts, acc)
	if err := s.saveLocked(); err != nil {
		return BotAccount{}, err
	}
	return acc, nil
}

func (s *Store) Delete(id string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, acc := range s.data.Accounts {
		if acc.ID == id {
			// Keep ordering stable.
			s.data.Accounts = append(s.data.Accounts[:i], s.data.Accounts[i+1:]...)
			if err := s.saveLocked(); err != nil {
				return false, err
			}
			return true, nil
		}
	}
	return false, nil
}

// MarkBound persists the Bilibili identity, sets cookieStatus=bound, and
// refreshes updatedAt.
// Returns (updated, true, nil) if updated; (_, false, nil) if not found.
func (s *Store) MarkBound(id string, biliUID int64, biliUsername, avatarURL string) (BotAccount, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.data.Accounts {
		if s.data.Accounts[i].ID != id {
			continue
		}
		now := time.Now().Unix()
		s.data.Accounts[i].BiliUID = biliUID
		s.data.Accounts[i].BiliUsername = strings.TrimSpace(biliUsername)
		s.data.Accounts[i].AvatarURL = strings.TrimSpace(avatarURL)
		s.data.Accounts[i].CookieStatus = CookieStatusBound
		s.data.Accounts[i].UpdatedAt = now
		acc := s.data.Accounts[i]
		if err := s.saveLocked(); err != nil {
			return BotAccount{}, false, err
		}
		return acc, true, nil
	}
	return BotAccount{}, false, nil
}

func (s *Store) load() error {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var f storeFile
	if err := json.Unmarshal(data, &f); err != nil {
		return err
	}
	s.mu.Lock()
	s.data = f
	s.mu.Unlock()
	return nil
}

func (s *Store) saveLocked() error {
	data, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	if err := startup.EnsureDir(filepath.Dir(s.path)); err != nil {
		return err
	}
	return writeFileAtomic(s.path, data)
}

func newID(nbytes int) (string, error) {
	b := make([]byte, nbytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// writeFileAtomic mirrors the existing instance index behavior: write temp file
// in the same dir and rename into place.
func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := startup.EnsureDir(dir); err != nil {
		return err
	}
	temp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tempName := temp.Name()
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		_ = os.Remove(tempName)
		return err
	}
	if err := temp.Sync(); err != nil {
		temp.Close()
		_ = os.Remove(tempName)
		return err
	}
	if err := temp.Close(); err != nil {
		_ = os.Remove(tempName)
		return err
	}
	if err := os.Rename(tempName, path); err != nil {
		if removeErr := os.Remove(path); removeErr != nil && !os.IsNotExist(removeErr) {
			_ = os.Remove(tempName)
			return err
		}
		if renameErr := os.Rename(tempName, path); renameErr != nil {
			_ = os.Remove(tempName)
			return renameErr
		}
	}
	_ = os.Chtimes(path, time.Now(), time.Now())
	return nil
}
