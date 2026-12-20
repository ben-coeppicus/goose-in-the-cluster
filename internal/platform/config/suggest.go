package config

import "strings"

// Suggest returns the known key nearest to key (prefix/suffix match first,
// then Levenshtein distance within a tolerance), or "" when nothing is close.
func Suggest(key string) string {
	k := strings.ToLower(key)
	best, bestDist := "", 1<<30
	for _, cand := range Keys() {
		c := strings.ToLower(cand)
		if k != "" && (strings.HasPrefix(c, k) || strings.HasSuffix(c, "."+k)) {
			return cand
		}
		if d := levenshtein(k, c); d < bestDist {
			best, bestDist = cand, d
		}
	}
	if bestDist <= max(2, len(k)/3) {
		return best
	}
	return ""
}

// levenshtein is the edit distance between a and b.
func levenshtein(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}
