package keychain

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestMemoryRoundTrip(t *testing.T) {
	k := NewMemory()
	if _, err := k.Get("hetzner-token"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	if err := k.Set("hetzner-token", "secret"); err != nil {
		t.Fatalf("set: %v", err)
	}
	v, err := k.Get("hetzner-token")
	if err != nil || v != "secret" {
		t.Fatalf("get = %q, %v", v, err)
	}
	if err := k.Delete("hetzner-token"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := k.Get("hetzner-token"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
	// Deleting an absent key is not an error.
	if err := k.Delete("absent"); err != nil {
		t.Fatalf("delete absent: %v", err)
	}
}

func TestFileRoundTripAndPermissions(t *testing.T) {
	dir := t.TempDir()
	k := NewFile(dir)
	if err := k.Set("session:abc", "tok"); err != nil {
		t.Fatalf("set: %v", err)
	}
	// A second keychain over the same dir reads the persisted secret.
	k2 := NewFile(dir)
	v, err := k2.Get("session:abc")
	if err != nil || v != "tok" {
		t.Fatalf("get = %q, %v", v, err)
	}
	info, err := os.Stat(filepath.Join(dir, "keychain.json"))
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("keychain file perm = %o, want 600", perm)
	}
}
