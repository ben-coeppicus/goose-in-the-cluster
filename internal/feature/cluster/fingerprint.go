package cluster

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
)

// OriginalHashAnnotation records the fingerprint of a staged Secret's data, so
// monitoring can tell the credential was really rotated (its data changed)
// rather than relying on an annotation no real player would add.
const OriginalHashAnnotation = "goose.dev/original-hash"

// Fingerprint is a stable digest of a Secret's key/value data.
func Fingerprint(data map[string][]byte) string {
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	h := sha256.New()
	for _, k := range keys {
		h.Write([]byte(k))
		h.Write([]byte{0})
		h.Write(data[k])
		h.Write([]byte{1})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// FingerprintStrings is Fingerprint for string-valued data (a manifest's stringData).
func FingerprintStrings(m map[string]string) string {
	b := make(map[string][]byte, len(m))
	for k, v := range m {
		b[k] = []byte(v)
	}
	return Fingerprint(b)
}

// OriginalKeyHashesAnnotation records, per key, the digest of a staged Secret's
// original value (JSON object key -> hex sha256), so a rotation can be judged
// key by key.
const OriginalKeyHashesAnnotation = "goose.dev/original-key-hashes"

// KeyHash is the hex sha256 of one value.
func KeyHash(v []byte) string {
	sum := sha256.Sum256(v)
	return hex.EncodeToString(sum[:])
}

// KeyHashesStrings encodes the per-key digests of a manifest's stringData.
func KeyHashesStrings(m map[string]string) string {
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = KeyHash([]byte(v))
	}
	b, _ := json.Marshal(out)
	return string(b)
}

// ParseKeyHashes decodes KeyHashesStrings; a missing or malformed value is nil.
func ParseKeyHashes(s string) map[string]string {
	if s == "" {
		return nil
	}
	var out map[string]string
	if json.Unmarshal([]byte(s), &out) != nil {
		return nil
	}
	return out
}
