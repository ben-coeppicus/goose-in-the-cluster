package doctor

import (
	"fmt"
	"strconv"
	"strings"
)

// MinClusterVersion is the oldest Kubernetes minor version goose supports.
const MinClusterVersion = "1.28"

// majorMinor parses "v1.29.3+k3s1" / "1.29" into (1, 29).
func majorMinor(v string) (major, minor int, err error) {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	parts := strings.SplitN(v, ".", 3)
	if len(parts) < 2 {
		return 0, 0, fmt.Errorf("unparseable version %q", v)
	}
	if major, err = strconv.Atoi(parts[0]); err != nil {
		return 0, 0, fmt.Errorf("unparseable version %q", v)
	}
	digits := strings.TrimRight(parts[1], "+-abcdefghijklmnopqrstuvwxyz")
	if minor, err = strconv.Atoi(digits); err != nil {
		return 0, 0, fmt.Errorf("unparseable version %q", v)
	}
	return major, minor, nil
}

// atLeast reports whether version v is >= min on (major, minor).
func atLeast(v, min string) (bool, error) {
	vm, vn, err := majorMinor(v)
	if err != nil {
		return false, err
	}
	mm, mn, _ := majorMinor(min)
	return vm > mm || (vm == mm && vn >= mn), nil
}

// Compatible reports whether CLI and operator versions share major.minor.
// Development builds ("dev", "") are always compatible.
func Compatible(cli, operator string) (bool, string) {
	if cli == "" || cli == "dev" || operator == "" || operator == "dev" {
		return true, "development build: compatibility not enforced"
	}
	cm, cn, err := majorMinor(cli)
	if err != nil {
		return false, err.Error()
	}
	om, on, err := majorMinor(operator)
	if err != nil {
		return false, err.Error()
	}
	if cm == om && cn == on {
		return true, fmt.Sprintf("cli %s and operator %s match", cli, operator)
	}
	return false, fmt.Sprintf("cli %s and operator %s differ in major.minor; upgrade one to match", cli, operator)
}
