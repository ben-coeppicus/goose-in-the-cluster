package cluster

import (
	"crypto/sha256"
	"encoding/hex"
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
