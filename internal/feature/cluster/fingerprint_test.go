package cluster

import "testing"

func TestFingerprintIsStableAcrossStringAndByteFormsAndOrder(t *testing.T) {
	a := FingerprintStrings(map[string]string{"DB_USER": "records", "DB_PASSWORD": "pw1"})
	b := Fingerprint(map[string][]byte{"DB_PASSWORD": []byte("pw1"), "DB_USER": []byte("records")})
	if a != b || a == "" {
		t.Fatalf("string and byte forms must agree: %q vs %q", a, b)
	}
}

func TestFingerprintChangesWhenAnyValueOrKeyChanges(t *testing.T) {
	base := FingerprintStrings(map[string]string{"k": "v"})
	for name, m := range map[string]map[string]string{
		"value": {"k": "v2"}, "key": {"k2": "v"}, "extra": {"k": "v", "x": "y"},
	} {
		if FingerprintStrings(m) == base {
			t.Errorf("changing the %s must change the fingerprint", name)
		}
	}
	// "ab"+"c" vs "a"+"bc" must not collide.
	if FingerprintStrings(map[string]string{"ab": "c"}) == FingerprintStrings(map[string]string{"a": "bc"}) {
		t.Error("key/value boundary collision")
	}
}
