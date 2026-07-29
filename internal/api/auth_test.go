package api

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBiliProfileFromCookies(t *testing.T) {
	profile := biliProfileFromCookies(map[string]string{"DedeUserID": "123456"})
	if profile.UID != 123456 {
		t.Fatalf("unexpected UID: %d", profile.UID)
	}

	invalid := biliProfileFromCookies(map[string]string{"DedeUserID": "not-a-number"})
	if invalid.UID != 0 {
		t.Fatalf("expected invalid UID to be ignored, got %d", invalid.UID)
	}
}

func TestReadBiliUID(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bili_token.json")
	if err := os.WriteFile(path, []byte(`{"DedeUserID":"654321"}`), 0o600); err != nil {
		t.Fatalf("write token file: %v", err)
	}
	if got := readBiliUID(path); got != 654321 {
		t.Fatalf("unexpected UID: %d", got)
	}
	if got := readBiliUID(filepath.Join(t.TempDir(), "missing.json")); got != 0 {
		t.Fatalf("expected missing token to produce zero, got %d", got)
	}
}
