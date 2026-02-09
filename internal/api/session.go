package api

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

const sessionTTL = 24 * time.Hour

type sessionInfo struct {
	Username  string
	ExpiresAt time.Time
}

type sessionManager struct {
	mu       sync.RWMutex
	sessions map[string]sessionInfo
}

func newSessionManager() *sessionManager {
	return &sessionManager{sessions: make(map[string]sessionInfo)}
}

func (m *sessionManager) Create(username string) (string, error) {
	token, err := newSessionToken()
	if err != nil {
		return "", err
	}
	info := sessionInfo{
		Username:  username,
		ExpiresAt: time.Now().Add(sessionTTL),
	}
	m.mu.Lock()
	m.sessions[token] = info
	m.mu.Unlock()
	return token, nil
}

func (m *sessionManager) Validate(token string) (sessionInfo, bool) {
	if token == "" {
		return sessionInfo{}, false
	}
	// Fast-path check under RLock.
	m.mu.RLock()
	info, ok := m.sessions[token]
	m.mu.RUnlock()
	if !ok {
		return sessionInfo{}, false
	}
	if time.Now().Before(info.ExpiresAt) {
		return info, true
	}
	// Expired: best-effort cleanup.
	m.mu.Lock()
	if info2, ok2 := m.sessions[token]; ok2 {
		if time.Now().After(info2.ExpiresAt) {
			delete(m.sessions, token)
			m.mu.Unlock()
			return sessionInfo{}, false
		}
		info = info2
	}
	m.mu.Unlock()
	return info, true
}

func (m *sessionManager) Invalidate(token string) bool {
	if token == "" {
		return false
	}
	m.mu.Lock()
	_, ok := m.sessions[token]
	delete(m.sessions, token)
	m.mu.Unlock()
	return ok
}

func newSessionToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

var sessions = newSessionManager()
