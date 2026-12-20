package config

import (
	"fmt"
	"net"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var langRe = regexp.MustCompile(`^[a-z]{2,3}(-[A-Za-z0-9]{2,8})?$`)

// ValidateKey reports whether key is known; the error suggests the nearest key.
func ValidateKey(key string) error {
	if _, ok := Lookup(key); ok {
		return nil
	}
	msg := fmt.Sprintf("unknown config key %q", key)
	if s := Suggest(key); s != "" {
		msg += fmt.Sprintf(" (did you mean %q?)", s)
	}
	return fmt.Errorf("%s; run `goose config list` to see all keys", msg)
}

// ValidateValue checks value against the key's registered type.
func ValidateValue(key, value string) error {
	if err := ValidateKey(key); err != nil {
		return err
	}
	s, _ := Lookup(key)
	bad := func(want string) error {
		return fmt.Errorf("invalid %s %q (want %s)", key, value, want)
	}
	switch s.Type {
	case TypeEnum:
		if !slices.Contains(s.Enum, value) {
			return bad("one of " + strings.Join(s.Enum, ", "))
		}
	case TypeBool:
		if _, err := strconv.ParseBool(value); err != nil {
			return bad("true or false")
		}
	case TypeAddr:
		if _, _, err := net.SplitHostPort(value); err != nil {
			return bad("host:port, e.g. 127.0.0.1:7777 or :8080")
		}
	case TypeURL:
		if value == "" {
			return nil
		}
		if u, err := url.Parse(value); err != nil || u.Scheme == "" || u.Host == "" {
			return bad("an absolute URL such as https://example.org/path")
		}
	case TypeLang:
		if !langRe.MatchString(value) {
			return bad("a language code such as en, de or pt-BR")
		}
	case TypePath, TypeString:
		// free-form; emptiness is meaningful for several keys
	}
	return nil
}

// Validate checks the loaded configuration against the registry.
func (c Config) Validate() error {
	for _, s := range specs {
		if s.get == nil {
			continue
		}
		if err := ValidateValue(s.Key, s.get(&c)); err != nil {
			return err
		}
	}
	return nil
}
