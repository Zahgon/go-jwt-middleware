package core

import (
	"context"
	"errors"
	"time"
)

// AuthScheme represents the authorization scheme used in the request.
// This is used to enforce RFC 9449 Section 6.1 which specifies that
// Bearer tokens without cnf claims should ignore DPoP headers.
type AuthScheme string

const (
	// AuthSchemeBearer represents Bearer token authorization.
	AuthSchemeBearer AuthScheme = "bearer"
	// AuthSchemeDPoP represents DPoP token authorization.
	AuthSchemeDPoP AuthScheme = "dpop"
	// AuthSchemeUnknown represents an unknown or missing authorization scheme.
	AuthSchemeUnknown AuthScheme = ""
)

// DPoPMode represents the operational mode for DPoP token validation.
type DPoPMode int

const (
	// DPoPAllowed accepts both Bearer and DPoP tokens (default, non-breaking).
	// This mode allows gradual migration from Bearer to DPoP tokens.
	DPoPAllowed DPoPMode = iota

	// DPoPRequired only accepts DPoP tokens and rejects Bearer tokens.
	// Use this mode when all clients have been upgraded to support DPoP.
	DPoPRequired

	// DPoPDisabled only accepts Bearer tokens and ignores DPoP headers.
	// Use this mode to explicitly opt-out of DPoP support.
	DPoPDisabled
)

// String returns a string representation of the DPoP mode.
func (m DPoPMode) String() string { _ = "STUB: not implemented"; return "" }

// DPoP-specific error codes
// Note: Error codes provide granular details for logging and debugging.
// The sentinel errors group these into two categories for error handling.
const (
	ErrorCodeDPoPProofMissing    = "dpop_proof_missing"
	ErrorCodeDPoPProofInvalid    = "dpop_proof_invalid"
	ErrorCodeDPoPBindingMismatch = "dpop_binding_mismatch"
	ErrorCodeDPoPHTMMismatch     = "dpop_htm_mismatch"
	ErrorCodeDPoPHTUMismatch     = "dpop_htu_mismatch"
	ErrorCodeDPoPATHMismatch     = "dpop_ath_mismatch"
	ErrorCodeDPoPProofExpired    = "dpop_proof_expired"
	ErrorCodeDPoPProofTooNew     = "dpop_proof_too_new"
	ErrorCodeDPoPNotAllowed      = "dpop_not_allowed"
)

// DPoP-specific sentinel errors
// Per DPOP_ERRORS.md: All DPoP proof validation errors (except binding mismatch)
// are combined under ErrInvalidDPoPProof for simplified error handling.
var (
	// ErrInvalidDPoPProof is returned when DPoP proof validation fails.
	// This covers: missing proof, invalid JWT, HTM/HTU mismatch, expired/future iat.
	// The specific error code in ValidationError.Code provides granular details.
	ErrInvalidDPoPProof = errors.New("DPoP proof is invalid")

	// ErrDPoPBindingMismatch is returned when the JKT doesn't match the cnf claim.
	// This is kept separate as it indicates a token binding issue, not a proof validation issue.
	ErrDPoPBindingMismatch = errors.New("DPoP proof public key does not match token cnf claim")

	// ErrBearerNotAllowed is returned in DPoP required mode.
	ErrBearerNotAllowed = errors.New("bearer tokens are not allowed (DPoP required)")

	// ErrDPoPNotAllowed is returned in DPoP disabled mode.
	ErrDPoPNotAllowed = errors.New("DPoP tokens are not allowed (Bearer only)")
)

// DPoPProofClaims represents the essential claims extracted from a DPoP proof.
// This interface allows the core to work with different DPoP proof claim implementations.
type DPoPProofClaims interface {
	// GetJTI returns the unique identifier (jti) of the DPoP proof.
	GetJTI() string

	// GetHTM returns the HTTP method (htm) from the DPoP proof.
	GetHTM() string

	// GetHTU returns the HTTP URI (htu) from the DPoP proof.
	GetHTU() string

	// GetIAT returns the issued-at timestamp (iat) from the DPoP proof.
	GetIAT() int64

	// GetATH returns the access token hash (ath) from the DPoP proof, if present.
	// Returns empty string if the ath claim is not included in the proof.
	GetATH() string

	// GetPublicKeyThumbprint returns the calculated JKT from the DPoP proof's JWK.
	GetPublicKeyThumbprint() string

	// GetPublicKey returns the public key from the DPoP proof's JWK.
	GetPublicKey() any
}

// TokenClaims represents the essential claims from an access token.
// This interface allows the core to work with different token claim implementations.
type TokenClaims interface {
	// GetConfirmationJKT returns the jkt from the cnf claim, or empty string if not present.
	GetConfirmationJKT() string

	// HasConfirmation returns true if the token has a cnf claim.
	HasConfirmation() bool
}

// DPoPContext contains validated DPoP information for the application.
// This is created by Core after successful DPoP validation and can be stored
// in the request context alongside the validated claims.
type DPoPContext struct {
	// PublicKeyThumbprint (jkt) from the validated DPoP proof.
	// Can be used for session binding, audit logging, rate limiting, etc.
	PublicKeyThumbprint string

	// IssuedAt timestamp from the DPoP proof.
	// Useful for audit trails and debugging.
	IssuedAt time.Time

	// TokenType is always "DPoP" when this context exists.
	// Helps distinguish DPoP tokens from Bearer tokens.
	TokenType string

	// PublicKey is the validated public key from the DPoP proof JWK.
	// Can be used for additional cryptographic operations if needed.
	PublicKey any

	// DPoPProof is the raw DPoP proof JWT string.
	// Useful for logging and audit purposes.
	DPoPProof string
}

// CheckTokenWithDPoP validates an access token with optional DPoP proof.
// This is the primary validation method that handles both Bearer and DPoP tokens.
//
// Parameters:
//   - ctx: Request context
//   - accessToken: JWT access token string
//   - authScheme: The authorization scheme from the request (Bearer, DPoP, or Unknown)
//   - dpopProof: DPoP proof JWT string (empty for Bearer tokens)
//   - httpMethod: HTTP method for HTM validation (empty for Bearer tokens)
//   - requestURL: Full request URL for HTU validation (empty for Bearer tokens)
//
// Returns:
//   - claims: Validated token claims (TokenClaims interface)
//   - dpopCtx: DPoP context (nil for Bearer tokens)
//   - error: Validation error or nil
//
// The authScheme parameter is used to enforce RFC 9449 Section 6.1 which specifies
// that Bearer tokens without cnf claims should ignore DPoP headers.
//
// When dpopProof is empty, this method behaves identically to CheckToken for Bearer tokens.
func (c *Core) CheckTokenWithDPoP(
	ctx context.Context,
	accessToken string,
	authScheme AuthScheme,
	dpopProof string,
	httpMethod string,
	requestURL string,
) (claims any, dpopCtx *DPoPContext, err error) {
	_ = "STUB: not implemented"
	// Step 1: Handle empty token case
	return *new(any), nil, nil
}

// If DPoP proof is present but Authorization header is missing, it's a malformed request (400)
// Per RFC 6750 Section 3.1: Malformed requests should return bare WWW-Authenticate challenge

// Empty per RFC 6750 Section 3.1 for malformed requests

// In Required mode, missing auth should return invalid_request (400)

// Step 1.5: Early scheme validation (check scheme BEFORE token validation)
// This prevents revealing token validity information when the scheme is not allowed.
//
// DPoP Required mode: Only DPoP scheme is allowed
// Per RFC 6750 Section 3.1: unsupported authentication methods should return
// invalid_request with NO error_description (bare WWW-Authenticate challenge)

// Per RFC 6750 Section 3.1: unsupported authentication methods should return
// invalid_request with NO error_description (bare WWW-Authenticate challenge)

// Empty per RFC 6750 Section 3.1 for unsupported authentication methods

// DPoP Disabled mode: Only Bearer scheme is allowed
// Per RFC 6750 Section 3.1: unsupported authentication methods should return
// invalid_request with NO error_description (bare WWW-Authenticate challenge)

// Per RFC 6750 Section 3.1: unsupported authentication methods should return
// invalid_request with NO error_description (bare WWW-Authenticate challenge)

// Empty per RFC 6750 Section 3.1 for unsupported authentication methods

// Step 2: Validate the access token (always required)

// Step 3: Determine token type based on scheme and proof presence

// Try to cast to TokenClaims to check for cnf claim

// Step 4: Handle DPoP Disabled mode
// When DPoP is disabled, the server behaves as if it's unaware of DPoP.
// Per RFC 9449 Section 7.2, servers unaware of DPoP accept DPoP-bound tokens as bearer tokens.
// Note: DPoP scheme was already rejected at Step 1.5

// Ignore DPoP header in disabled mode - treat as Bearer-only mode

// Step 5: Check if DPoP scheme is used with non-TokenClaims type
// If the claims type doesn't implement TokenClaims, it cannot support DPoP confirmation

// Step 6: RFC 9449 Section 7.2 - Bearer scheme with DPoP proof handling
// "When a resource server receives a request with both a DPoP proof and an access token
// in the Authorization header using the Bearer scheme, the resource server MUST reject the request."
//
// However, we must distinguish between two cases:
// 1. DPoP-bound token (has cnf) + Bearer scheme → 401 invalid_token (wrong scheme for bound token)
// 2. Regular token (no cnf) + Bearer scheme + DPoP proof → 400 invalid_request (RFC 9449 Section 7.2)
//
// The first case is a token validation error (the token requires DPoP scheme).
// The second case is a request format error (client sent conflicting auth mechanisms).

// DPoP-bound token used with wrong scheme

// Regular token with both Bearer and DPoP mechanisms

// Step 7: RFC 9449 Section 7.1 - DPoP scheme requires DPoP-bound token
// If Authorization scheme is DPoP but token has no cnf claim, reject the request.
// DPoP scheme MUST only be used with DPoP-bound tokens (containing cnf claim).

// Step 8: Handle Bearer token flow (no DPoP proof)

// Step 9: Validate DPoP proof
// At this point: DPoP is enabled (Allowed or Required), and we have a DPoP proof to validate

// handleBearerToken processes Bearer token validation logic.
// The authScheme parameter is used for logging purposes to distinguish
// between true Bearer tokens and Bearer tokens with ignored DPoP headers.
// Note: Scheme validation (Required/Disabled modes) happens at Step 1.5 before this function.
func (c *Core) handleBearerToken(claims any, hasConfirmationClaim bool, authScheme AuthScheme) (any, *DPoPContext, error) {
	_ = "STUB: not implemented"
	// When DPoP is enabled (Allowed or Required), check if token has cnf claim but no DPoP proof
	// RFC 9449 Section 6.1: DPoP-bound tokens (with cnf) require DPoP proof when DPoP is enabled
	// Note: When DPoP is disabled, we don't enforce this check (server is "unaware" of DPoP)
	return *new(any), nil, nil
}

// DPoP-bound token used with Bearer scheme (no proof)
// This is a token validation error (401) - the token type is wrong for Bearer scheme

// DPoP scheme but proof is missing - this is a DPoP proof error (400)

// validateDPoPToken validates a DPoP token with proof.
func (c *Core) validateDPoPToken(
	ctx context.Context,
	claims any,
	tokenClaims TokenClaims,
	supportsConfirmation bool,
	hasConfirmationClaim bool,
	accessToken string,
	dpopProof string,
	httpMethod string,
	requestURL string,
) (any, *DPoPContext, error) {
	_ = "STUB: not implemented"
	// Step 1: Check if claims type implements TokenClaims interface
	return *new(any), nil, nil
}

// Step 2: Check if token has cnf claim

// Step 3: Validate DPoP proof JWT

// Step 4: Verify JKT binding

// Step 5: Validate ATH (Access Token Hash) if present per RFC 9449 Section 4.2

// Step 6: Validate HTM and HTU

// Step 7: Validate IAT freshness

// Step 8: Create DPoP context

// validateDPoPProofJWT validates the DPoP proof JWT and returns the claims.
func (c *Core) validateDPoPProofJWT(ctx context.Context, dpopProof string) (DPoPProofClaims, error) {
	_ = "STUB: not implemented"
	return *new(DPoPProofClaims), nil
}

// validateJKTBinding verifies that the DPoP proof JKT matches the token's cnf.jkt claim.
func (c *Core) validateJKTBinding(expectedJKT, actualJKT string) error {
	_ = "STUB: not implemented"
	return nil
}

// validateATH validates the ATH (Access Token Hash) claim.
// Per RFC 9449 Section 4.2, the ath claim is REQUIRED for sender-constraining security.
// Without ath validation, a stolen access token could be used with a new DPoP proof.
func (c *Core) validateATH(proofATH, accessToken string) error {
	_ = "STUB: not implemented"
	return nil
}

// validateHTMAndHTU validates the HTM (HTTP method) and HTU (HTTP URI) claims.
func (c *Core) validateHTMAndHTU(proofClaims DPoPProofClaims, httpMethod, requestURL string) error {
	_ = "STUB: not implemented"
	return nil
}

// validateIATFreshness validates that the DPoP proof IAT is within acceptable bounds.
func (c *Core) validateIATFreshness(proofIAT int64) error { _ = "STUB: not implemented"; return nil }

// Check if proof is too far in the future (beyond clock skew leeway)

// Check if proof is too old (expired)

// logError logs an error message if the logger is configured.
func (c *Core) logError(msg string, args ...any) { _ = "STUB: not implemented"; return }

// logWarn logs a warning message if the logger is configured.
func (c *Core) logWarn(msg string, args ...any) { _ = "STUB: not implemented"; return }

// logDebug logs a debug message if the logger is configured.
func (c *Core) logDebug(msg string, args ...any) { _ = "STUB: not implemented"; return }

// logInfo logs an info message if the logger is configured.
func (c *Core) logInfo(msg string, args ...any) { _ = "STUB: not implemented"; return }

// computeAccessTokenHash computes the SHA-256 hash of the access token
// and returns it as a base64url-encoded string (without padding) per RFC 9449.
// This is used for validating the ath claim in DPoP proofs.
func computeAccessTokenHash(accessToken string) string { _ = "STUB: not implemented"; return "" }
