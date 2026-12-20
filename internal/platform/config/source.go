package config

import (
	"os"
	"strings"

	"github.com/spf13/pflag"
)

// Source says where an effective value came from.
type Source string

// Value sources in precedence order.
const (
	SourceFlag    Source = "flag"
	SourceEnv     Source = "env"
	SourceFile    Source = "file"
	SourceDefault Source = "default"
)

// Entry is one setting with its effective value and provenance.
type Entry struct {
	Spec   Spec
	Value  string
	Source Source
	Origin string // flag name, env var, or file path ("" for defaults)
}

// EnvVar is the environment variable that overrides key.
func EnvVar(key string) string {
	return EnvPrefix + "_" + strings.ToUpper(strings.ReplaceAll(key, ".", "_"))
}

// Entries returns every known setting with value and source.
func Entries(flags *pflag.FlagSet) ([]Entry, error) {
	v, err := newViper(flags)
	if err != nil {
		return nil, err
	}
	if err := readFile(v); err != nil {
		return nil, err
	}
	path, err := Path(flags)
	if err != nil {
		return nil, err
	}
	fm, err := readFileMap(path)
	if err != nil {
		return nil, err
	}
	out := make([]Entry, 0, len(specs))
	for _, s := range specs {
		e := Entry{Spec: s, Value: v.GetString(s.Key), Source: SourceDefault}
		switch {
		case s.Flag != "" && flags != nil && flags.Changed(s.Flag):
			e.Source, e.Origin = SourceFlag, "--"+s.Flag
		case os.Getenv(EnvVar(s.Key)) != "":
			e.Source, e.Origin = SourceEnv, EnvVar(s.Key)
		default:
			if _, ok := lookupNested(fm, s.Key); ok {
				e.Source, e.Origin = SourceFile, path
			}
		}
		out = append(out, e)
	}
	return out, nil
}

// EntryFor returns the entry for a known key.
func EntryFor(flags *pflag.FlagSet, key string) (Entry, error) {
	if err := ValidateKey(key); err != nil {
		return Entry{}, err
	}
	all, err := Entries(flags)
	if err != nil {
		return Entry{}, err
	}
	for _, e := range all {
		if e.Spec.Key == key {
			return e, nil
		}
	}
	return Entry{}, ValidateKey(key)
}

// DisplayValue is the entry's value, redacted unless reveal is set.
func (e Entry) DisplayValue(reveal bool) string {
	if reveal {
		return e.Value
	}
	return Redact(e.Spec.Key, e.Value)
}

// UnknownKey is a key in the config file the registry does not know.
type UnknownKey struct {
	Key        string
	Suggestion string // nearest known key, "" if none is close
}

// Unknown lists keys in the config file that are not registered, each with a
// did-you-mean suggestion. A missing file has none.
func Unknown(flags *pflag.FlagSet) ([]UnknownKey, error) {
	path, err := Path(flags)
	if err != nil {
		return nil, err
	}
	fm, err := readFileMap(path)
	if err != nil {
		return nil, err
	}
	var keys []string
	flatten(fm, "", &keys)
	var out []UnknownKey
	for _, k := range keys {
		known := false
		for _, s := range specs {
			if strings.EqualFold(s.Key, k) {
				known = true
				break
			}
		}
		if !known {
			out = append(out, UnknownKey{Key: k, Suggestion: Suggest(k)})
		}
	}
	sortUnknown(out)
	return out, nil
}

func sortUnknown(u []UnknownKey) {
	for i := 1; i < len(u); i++ {
		for j := i; j > 0 && u[j].Key < u[j-1].Key; j-- {
			u[j], u[j-1] = u[j-1], u[j]
		}
	}
}
