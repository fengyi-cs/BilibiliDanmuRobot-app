package botaccount

import "testing"

func TestMarkBoundPersistsBiliIdentity(t *testing.T) {
	dataDir := t.TempDir()
	store, err := Open(dataDir)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	created, err := store.Create("sender")
	if err != nil {
		t.Fatalf("create account: %v", err)
	}

	updated, ok, err := store.MarkBound(created.ID, 123456, " test-user ", " https://example.com/avatar.png ")
	if err != nil {
		t.Fatalf("mark bound: %v", err)
	}
	if !ok {
		t.Fatal("expected account to be found")
	}
	if updated.CookieStatus != CookieStatusBound {
		t.Fatalf("unexpected cookie status: %q", updated.CookieStatus)
	}
	if updated.BiliUID != 123456 || updated.BiliUsername != "test-user" || updated.AvatarURL != "https://example.com/avatar.png" {
		t.Fatalf("identity not persisted: %+v", updated)
	}

	reopened, err := Open(dataDir)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	persisted, found := reopened.Get(created.ID)
	if !found {
		t.Fatal("persisted account not found")
	}
	if persisted.BiliUID != 123456 || persisted.BiliUsername != "test-user" || persisted.AvatarURL != "https://example.com/avatar.png" {
		t.Fatalf("identity not durable: %+v", persisted)
	}
}
