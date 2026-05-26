package core

import "context"

// contextKey is an unexported type for context keys to prevent collisions.
// Using an unexported type ensures that only this package can create context keys,
// eliminating the risk of collisions with other packages.
type contextKey int

const (
	claimsKey contextKey = iota
	dpopContextKey
	authSchemeKey
	dpopModeKey
)

// GetClaims retrieves claims from the context with type safety using generics.
//
// This is a type-safe alternative to manually type-asserting the claims from the context.
// It returns an error if the claims are not found or if the type assertion fails.
//
// Example usage:
//
//	claims, err := core.GetClaims[*validator.ValidatedClaims](ctx)
//	if err != nil {
//	    return err
//	}
//	// Use claims...
func GetClaims[T any](ctx context.Context) (T, error) {
	_ = "STUB: not implemented"
	return *new(T), nil
}

// SetClaims stores claims in the context.
// This is a helper function for adapters to set claims after validation.
func SetClaims(ctx context.Context, claims any) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

// HasClaims checks if claims exist in the context without retrieving them.
func HasClaims(ctx context.Context) bool { _ = "STUB: not implemented"; return false }

// SetDPoPContext stores DPoP context in the context.
// This is a helper function for adapters to set DPoP context after validation.
//
// DPoP context contains information about the validated DPoP proof, including
// the public key thumbprint, issued-at timestamp, and the raw proof JWT.
func SetDPoPContext(ctx context.Context, dpopCtx *DPoPContext) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

// GetDPoPContext retrieves DPoP context from the context.
// Returns nil if no DPoP context exists (e.g., for Bearer tokens).
//
// Example usage:
//
//	dpopCtx := core.GetDPoPContext(ctx)
//	if dpopCtx != nil {
//	    log.Printf("DPoP token from key: %s", dpopCtx.PublicKeyThumbprint)
//	}
func GetDPoPContext(ctx context.Context) *DPoPContext { _ = "STUB: not implemented"; return nil }

// HasDPoPContext checks if a DPoP context exists in the context.
// Returns true for DPoP-bound tokens, false for Bearer tokens.
//
// Example usage:
//
//	if core.HasDPoPContext(ctx) {
//	    dpopCtx := core.GetDPoPContext(ctx)
//	    // Handle DPoP-specific logic...
//	}
func HasDPoPContext(ctx context.Context) bool { _ = "STUB: not implemented"; return false }

// SetAuthScheme stores the authorization scheme in the context.
// This is used by adapters to track which auth scheme was used in the request.
func SetAuthScheme(ctx context.Context, scheme AuthScheme) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

// GetAuthScheme retrieves the authorization scheme from the context.
// Returns AuthSchemeUnknown if no scheme was set.
//
// Example usage:
//
//	scheme := core.GetAuthScheme(ctx)
//	if scheme == core.AuthSchemeDPoP {
//	    // Handle DPoP-specific logic...
//	}
func GetAuthScheme(ctx context.Context) AuthScheme {
	_ = "STUB: not implemented"
	return *new(AuthScheme)
}

// SetDPoPMode stores the DPoP mode in the context.
// This is used by adapters to track the DPoP mode configuration for error handling.
func SetDPoPMode(ctx context.Context, mode DPoPMode) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

// GetDPoPMode retrieves the DPoP mode from the context.
// Returns DPoPAllowed if no mode was set (default).
//
// Example usage:
//
//	mode := core.GetDPoPMode(ctx)
//	if mode == core.DPoPRequired {
//	    // Only accept DPoP tokens
//	}
func GetDPoPMode(ctx context.Context) DPoPMode { _ = "STUB: not implemented"; return *new(DPoPMode) }

// Default mode
