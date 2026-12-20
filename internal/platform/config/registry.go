package config

import "strings"

// Type classifies a setting's value for validation and display.
type Type string

// Setting value types.
const (
	TypeString Type = "string"
	TypeBool   Type = "bool"
	TypeEnum   Type = "enum"
	TypeAddr   Type = "host:port"
	TypeURL    Type = "url"
	TypePath   Type = "path"
	TypeLang   Type = "language"
)

// Spec describes one configuration key: the single source of truth for its
// description, type, allowed values, default and the flag that overrides it.
type Spec struct {
	Key         string
	Description string
	Type        Type
	Enum        []string // allowed values when Type == TypeEnum
	Default     string
	Flag        string // overriding CLI flag name, if any
	Secret      bool   // never printed in clear without --reveal

	// get reads the key from a loaded Config (enum keys only), so
	// Config.Validate and file validation share one rule set.
	get func(*Config) string
}

var (
	validLevels       = []string{"debug", "info", "warn", "error"}
	validFormats      = []string{"json", "text", "logfmt"}
	validClusterPaths = []string{"byo", "provisioned"}
	validHardening    = []string{"relaxed", "standard", "hardened"}
	validRulesModes   = []string{"coop", "race"}
	validCollectors   = []string{"noop", "http"}
)

// specs is the registry, in display order.
var specs = []Spec{
	{Key: KeyLogLevel, Description: "Minimum log severity", Type: TypeEnum, Enum: validLevels, Default: "info", Flag: "log-level",
		get: func(c *Config) string { return c.Log.Level }},
	{Key: KeyLogFormat, Description: "Log output format", Type: TypeEnum, Enum: validFormats, Default: "json", Flag: "log-format",
		get: func(c *Config) string { return c.Log.Format }},
	{Key: KeyServerAddr, Description: "Operator HTTP listen address (API and web UI)", Type: TypeAddr, Default: ":8080", Flag: "server-addr"},
	{Key: KeyDBPath, Description: "Operator SQLite database file", Type: TypePath, Default: "/var/lib/goose/goose.db", Flag: "db-path"},
	{Key: KeySessionName, Description: "Name of the session the operator boots", Type: TypeString, Default: "GOOSE table"},
	{Key: KeySessionClusterPath, Description: "Cluster path: bring your own or provision one", Type: TypeEnum, Enum: validClusterPaths, Default: "byo",
		get: func(c *Config) string { return c.Session.ClusterPath }},
	{Key: KeySessionHardening, Description: "Hardening level of the play cluster", Type: TypeEnum, Enum: validHardening, Default: "standard",
		get: func(c *Config) string { return c.Session.Hardening }},
	{Key: KeySessionLanguage, Description: "Default story language (ISO code, e.g. en, de)", Type: TypeLang, Default: "en"},
	{Key: KeySessionAllowSpectators, Description: "Allow spectators to watch the session", Type: TypeBool, Default: "true"},
	{Key: KeySessionRulesMode, Description: "Rules mode: cooperative or race", Type: TypeEnum, Enum: validRulesModes, Default: "coop",
		get: func(c *Config) string { return c.Session.RulesMode }},
	{Key: KeyOIDCIssuer, Description: "OIDC issuer URL; empty keeps local identity mode", Type: TypeURL},
	{Key: KeyOIDCClientID, Description: "OIDC client id", Type: TypeString},
	{Key: KeyOIDCRedirectURL, Description: "OIDC redirect URL", Type: TypeURL},
	{Key: KeyMetricsCollector, Description: "Anonymous metrics collector", Type: TypeEnum, Enum: validCollectors, Default: "noop",
		get: func(c *Config) string { return c.Metrics.Collector }},
	{Key: KeyMetricsEndpoint, Description: "Metrics collector endpoint (http collector)", Type: TypeURL},
	{Key: KeyDaemonAddr, Description: "Where the player-side daemon binds and the CLI reaches it", Type: TypeAddr, Default: "127.0.0.1:7777"},
	{Key: KeyClusterKubeconfig, Description: "Default kubeconfig the CLI targets", Type: TypePath},
	{Key: KeyClusterContext, Description: "Default kubeconfig context", Type: TypeString},
}

// Specs returns the registry in display order.
func Specs() []Spec { return append([]Spec(nil), specs...) }

// Lookup returns the spec for key.
func Lookup(key string) (Spec, bool) {
	for _, s := range specs {
		if s.Key == key {
			return s, true
		}
	}
	return Spec{}, false
}

// Keys returns the known configuration keys in stable order.
func Keys() []string {
	keys := make([]string, len(specs))
	for i, s := range specs {
		keys[i] = s.Key
	}
	return keys
}

// IsSecret reports whether a key's value must be redacted: registered secret
// keys plus any key that looks like a credential (e.g. a typo'd or future
// "oidc.clientSecret" in the file).
func IsSecret(key string) bool {
	if s, ok := Lookup(key); ok && s.Secret {
		return true
	}
	k := strings.ToLower(key)
	for _, w := range []string{"secret", "token", "password", "apikey", "privatekey"} {
		if strings.Contains(k, w) {
			return true
		}
	}
	return false
}

// Redacted is shown instead of a secret value.
const Redacted = "********"

// Redact masks value when key is secret and value is non-empty.
func Redact(key, value string) string {
	if value != "" && IsSecret(key) {
		return Redacted
	}
	return value
}
