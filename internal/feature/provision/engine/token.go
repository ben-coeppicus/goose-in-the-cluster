package engine

import (
	"context"
	"errors"
)

// ErrTokenRejected means the provider's API refused the token.
var ErrTokenRejected = errors.New("token rejected by provider")

// TokenValidator is an optional Provider capability: a cheap authenticated
// call that proves a token works before it is stored.
type TokenValidator interface {
	// ValidateToken returns nil for a working token, an error wrapping
	// ErrTokenRejected when the provider refuses it, or another error when
	// the check itself failed (network, outage).
	ValidateToken(ctx context.Context, token string) error
}

// TokenGuide is an optional Provider capability: human setup guidance for
// obtaining a token (where to create it, required permissions).
type TokenGuide interface {
	TokenGuidance() string
}

// ValidateToken checks token with p when it supports validation. checked is
// false (and err nil) when the provider offers no validation hook.
func ValidateToken(ctx context.Context, p Provider, token string) (checked bool, err error) {
	v, ok := p.(TokenValidator)
	if !ok {
		return false, nil
	}
	return true, v.ValidateToken(ctx, token)
}

// Guidance returns the provider's token setup guidance, or "".
func Guidance(p Provider) string {
	if g, ok := p.(TokenGuide); ok {
		return g.TokenGuidance()
	}
	return ""
}
