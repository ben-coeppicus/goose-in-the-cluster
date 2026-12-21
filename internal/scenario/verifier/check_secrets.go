package verifier

import (
	"context"
	"sort"
	"strings"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/cluster"
)

// secretRotated passes once a staged (leaked) Secret no longer holds any of its
// original credentials.
func (e *Engine) secretRotated(ctx context.Context, nn types.NamespacedName) Outcome {
	var s corev1.Secret
	if err := e.client.Get(ctx, nn, &s); err != nil {
		return gap(0, "secret %s not found", nn.Name)
	}
	data := secretData(s)
	leaked := s.Annotations["goose.dev/leaked"] == "true"
	// A real rotation changes every credential the secret was staged with.
	// Judge it key by key against the digests taken when it was staged.
	if staged := cluster.ParseKeyHashes(s.Annotations[cluster.OriginalKeyHashesAnnotation]); len(staged) > 0 {
		var still []string
		for k, h := range credentialKeys(staged) {
			if v, ok := data[k]; ok && cluster.KeyHash(v) == h {
				still = append(still, k)
			}
		}
		if len(still) == 0 {
			return pass("secret %s rotated (no key holds its leaked value any more)", nn.Name)
		}
		sort.Strings(still)
		if leaked {
			return gap(0, "secret %s is still the leaked credential in %s", nn.Name, strings.Join(still, ", "))
		}
		return gap(0, "secret %s has not been rotated: %s unchanged", nn.Name, strings.Join(still, ", "))
	}
	// Staged before per-key digests existed: compare the whole fingerprint.
	if staged := s.Annotations[cluster.OriginalHashAnnotation]; staged != "" {
		if cluster.Fingerprint(data) != staged {
			return pass("secret %s rotated (its data changed)", nn.Name)
		}
		if leaked {
			return gap(0, "secret %s is still the leaked credential", nn.Name)
		}
		return gap(0, "secret %s has not been rotated", nn.Name)
	}
	if leaked {
		return gap(0, "secret %s is still the leaked credential", nn.Name)
	}
	if s.Annotations["goose.dev/rotated"] == "true" {
		return pass("secret %s rotated", nn.Name)
	}
	// Deleted and created afresh: the staging annotations went with the old
	// object. A fresh Secret that carries credentials is a rotation.
	if len(data) > 0 {
		return pass("secret %s was recreated with new data", nn.Name)
	}
	return gap(0, "secret %s has not been rotated", nn.Name)
}

// secretData is the Secret's data as the API server stores it: data plus any
// stringData not yet folded in (a fake cluster keeps them apart).
func secretData(s corev1.Secret) map[string][]byte {
	out := make(map[string][]byte, len(s.Data)+len(s.StringData))
	for k, v := range s.Data {
		out[k] = v
	}
	for k, v := range s.StringData {
		out[k] = []byte(v)
	}
	return out
}

// credentialKeys narrows the staged digests to the keys that hold a credential
// (password, token, secret, key, ...): a username beside them is not leaked and
// need not change. A secret with no credential-looking key is judged on all of
// its keys.
func credentialKeys(staged map[string]string) map[string]string {
	out := map[string]string{}
	for k, h := range staged {
		u := strings.ToUpper(k)
		for _, w := range []string{"PASS", "SECRET", "TOKEN", "KEY", "CRED"} {
			if strings.Contains(u, w) {
				out[k] = h
				break
			}
		}
	}
	if len(out) == 0 {
		return staged
	}
	return out
}
