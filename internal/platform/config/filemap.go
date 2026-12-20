package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// readFileMap parses the config file at path into a nested map. A missing
// file yields an empty map; a malformed one an error naming the path.
func readFileMap(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]any{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}
	m := map[string]any{}
	if err := yaml.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}
	if m == nil {
		m = map[string]any{}
	}
	return m, nil
}

// writeFileMap atomically replaces the config file: a 0600 temp file in a
// 0700 directory is fsynced and renamed over the target.
func writeFileMap(path string, m map[string]any) error {
	data, err := yaml.Marshal(m)
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	return writeAtomic(path, data)
}

// writeAtomic writes data to path via temp file + rename (0600 / dir 0700).
func writeAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create config directory %s: %w", dir, err)
	}
	tmp, err := os.CreateTemp(dir, ".config-*.tmp")
	if err != nil {
		return fmt.Errorf("write config %s: %w", path, err)
	}
	defer func() { _ = os.Remove(tmp.Name()) }() // no-op after a successful rename
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write config %s: %w", path, err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("replace config %s: %w", path, err)
	}
	return nil
}

// lookupNested returns the value at the dotted key, matching case-insensitively.
func lookupNested(m map[string]any, key string) (any, bool) {
	parts := strings.Split(key, ".")
	cur := m
	for i, p := range parts {
		k, ok := findKey(cur, p)
		if !ok {
			return nil, false
		}
		if i == len(parts)-1 {
			return cur[k], true
		}
		next, ok := cur[k].(map[string]any)
		if !ok {
			return nil, false
		}
		cur = next
	}
	return nil, false
}

// setNested stores v at the dotted key, replacing any case-variant entry.
func setNested(m map[string]any, key string, v any) {
	parts := strings.Split(key, ".")
	cur := m
	for _, p := range parts[:len(parts)-1] {
		k, ok := findKey(cur, p)
		next, isMap := cur[k].(map[string]any)
		if !ok || !isMap {
			if ok {
				delete(cur, k)
			}
			next = map[string]any{}
			cur[p] = next
		}
		cur = next
	}
	last := parts[len(parts)-1]
	if k, ok := findKey(cur, last); ok {
		delete(cur, k)
	}
	cur[last] = v
}

// removeNested deletes the dotted key, pruning emptied parents.
func removeNested(m map[string]any, parts []string) {
	k, ok := findKey(m, parts[0])
	if !ok {
		return
	}
	if len(parts) == 1 {
		delete(m, k)
		return
	}
	child, ok := m[k].(map[string]any)
	if !ok {
		return
	}
	removeNested(child, parts[1:])
	if len(child) == 0 {
		delete(m, k)
	}
}

func findKey(m map[string]any, name string) (string, bool) {
	for k := range m {
		if strings.EqualFold(k, name) {
			return k, true
		}
	}
	return "", false
}

// flatten lists every leaf of m as a dotted key.
func flatten(m map[string]any, prefix string, out *[]string) {
	for k, v := range m {
		full := k
		if prefix != "" {
			full = prefix + "." + k
		}
		if child, ok := v.(map[string]any); ok {
			flatten(child, full, out)
			continue
		}
		*out = append(*out, full)
	}
}
