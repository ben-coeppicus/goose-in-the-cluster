// Package access issues per-player, role-scoped cluster credentials (FR-22,
// FR-67, FR-88). A player generates a key pair locally, submits a PKCS#10 CSR,
// and the operator has the Kubernetes CertificateSigningRequest API sign it as
// a short-lived client certificate whose identity (CN) and group (O) are
// decided by the operator. RBAC bound to that group makes the cluster itself
// enforce the role, not the UI.
package access

import (
	"crypto/x509/pkix"
	"regexp"
)

const (
	// UserPrefix prefixes the Kubernetes user (certificate CN) of a player.
	UserPrefix = "goose-"
	// GroupPrefix prefixes the Kubernetes group (certificate O) of a role.
	GroupPrefix = "goose:role:"
)

var idPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)

// ValidID reports whether an id is safe to embed in a certificate subject.
func ValidID(id string) bool { return idPattern.MatchString(id) }

// UserName is the Kubernetes user (certificate CN) for a player.
func UserName(playerID string) string { return UserPrefix + playerID }

// RoleGroup is the Kubernetes group (certificate O) a role's RBAC binds to.
func RoleGroup(roleID string) string { return GroupPrefix + roleID }

// ExpectedSubject is the exact certificate subject a client must put in its
// CSR; the operator rejects any other subject. Clients build their CSR with it.
func ExpectedSubject(playerID, roleID string) pkix.Name {
	return pkix.Name{CommonName: UserName(playerID), Organization: []string{RoleGroup(roleID)}}
}
