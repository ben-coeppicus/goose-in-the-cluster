// Package keychain stores goose secrets in the OS keychain (FR-89): provider
// tokens (e.g. Hetzner) and per-session tokens. Only secret material lives
// here — never in the config file or the local store.
//
// The OS keychain is used when available (macOS Keychain, Windows Credential
// Manager, Linux Secret Service). On headless machines without a secret
// service it falls back to a permission-restricted file under the goose data
// dir so development and CI keep working. Tests use an in-memory backend.
package keychain

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/zalando/go-keyring"
)

// Service is the keychain service name goose stores its secrets under.
const Service = "goose"

// ErrNotFound is returned when a secret is absent.
var ErrNotFound = errors.New("keychain: secret not found")

// backend is a secret storage mechanism.
type backend interface {
	get(service, key string) (string, error)
	set(service, key, value string) error
	delete(service, key string) error
}

// Keychain reads and writes secrets, preferring the OS keychain.
type Keychain struct {
	b backend
}

// New builds a keychain backed by the OS keychain when available, otherwise a
// file under dataDir. Set GOOSE_KEYCHAIN=file to force the file backend
// (headless machines and tests). The availability probe runs once.
func New(dataDir string) *Keychain {
	if os.Getenv("GOOSE_KEYCHAIN") != "file" && osAvailable() {
		return &Keychain{b: osBackend{}}
	}
	return &Keychain{b: newFileBackend(filepath.Join(dataDir, "keychain.json"))}
}

// NewFile builds a file-backed keychain (headless/dev/CI).
func NewFile(dataDir string) *Keychain {
	return &Keychain{b: newFileBackend(filepath.Join(dataDir, "keychain.json"))}
}

// NewMemory builds an in-memory keychain (tests).
func NewMemory() *Keychain { return &Keychain{b: newMemBackend()} }

// Get returns the secret for key, or ErrNotFound.
func (k *Keychain) Get(key string) (string, error) { return k.b.get(Service, key) }

// Set stores the secret for key.
func (k *Keychain) Set(key, value string) error { return k.b.set(Service, key, value) }

// Delete removes the secret for key; absent keys are not an error.
func (k *Keychain) Delete(key string) error { return k.b.delete(Service, key) }

// osAvailable probes the OS keychain once with a write/read/delete cycle.
var osAvailable = sync.OnceValue(func() bool {
	const probeKey = "__goose_probe__"
	if err := keyring.Set(Service, probeKey, "probe"); err != nil {
		return false
	}
	_ = keyring.Delete(Service, probeKey)
	return true
})

// osBackend delegates to the OS keychain via go-keyring.
type osBackend struct{}

func (osBackend) get(service, key string) (string, error) {
	v, err := keyring.Get(service, key)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", ErrNotFound
	}
	return v, err
}

func (osBackend) set(service, key, value string) error {
	return keyring.Set(service, key, value)
}

func (osBackend) delete(service, key string) error {
	err := keyring.Delete(service, key)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return err
}

// fileBackend persists secrets to a 0600 JSON file. It is a development and
// headless fallback, not a replacement for a real secret service.
type fileBackend struct {
	mu   sync.Mutex
	path string
}

func newFileBackend(path string) *fileBackend { return &fileBackend{path: path} }

func (f *fileBackend) load() (map[string]map[string]string, error) {
	data, err := os.ReadFile(f.path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	var m map[string]map[string]string
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("keychain file corrupt: %w", err)
	}
	return m, nil
}

func (f *fileBackend) save(m map[string]map[string]string) error {
	if err := os.MkdirAll(filepath.Dir(f.path), 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return os.WriteFile(f.path, data, 0o600)
}

func (f *fileBackend) get(service, key string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	m, err := f.load()
	if err != nil {
		return "", err
	}
	v, ok := m[service][key]
	if !ok {
		return "", ErrNotFound
	}
	return v, nil
}

func (f *fileBackend) set(service, key, value string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	m, err := f.load()
	if err != nil {
		return err
	}
	if m[service] == nil {
		m[service] = map[string]string{}
	}
	m[service][key] = value
	return f.save(m)
}

func (f *fileBackend) delete(service, key string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	m, err := f.load()
	if err != nil {
		return err
	}
	delete(m[service], key)
	return f.save(m)
}

// memBackend is an in-memory backend for tests.
type memBackend struct {
	mu sync.Mutex
	m  map[string]map[string]string
}

func newMemBackend() *memBackend { return &memBackend{m: map[string]map[string]string{}} }

func (b *memBackend) get(service, key string) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	v, ok := b.m[service][key]
	if !ok {
		return "", ErrNotFound
	}
	return v, nil
}

func (b *memBackend) set(service, key, value string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.m[service] == nil {
		b.m[service] = map[string]string{}
	}
	b.m[service][key] = value
	return nil
}

func (b *memBackend) delete(service, key string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.m[service], key)
	return nil
}
