package jwtmiddleware

import (
	"net/http"

	"github.com/auth0/go-jwt-middleware/v3/core"
)

var (
	// ErrJWTMissing is returned when the JWT is missing.
	// This is the same as core.ErrJWTMissing for consistency.
	ErrJWTMissing = core.ErrJWTMissing

	// ErrJWTInvalid is returned when the JWT is invalid.
	// This is the same as core.ErrJWTInvalid for consistency.
	ErrJWTInvalid = core.ErrJWTInvalid
)

// ValidationError is a structured JWT validation error with a machine-readable code.
// Use errors.As to extract it from errors returned to custom ErrorHandler functions:
//
//	var validationErr *jwtmiddleware.ValidationError
//	if errors.As(err, &validationErr) {
//	    switch validationErr.Code {
//	    case jwtmiddleware.ErrorCodeTokenExpired:
//	        // handle expired token
//	    }
//	}
type ValidationError = core.ValidationError

// Error codes for ValidationError.Code.
// These identify the specific reason a JWT was rejected.
const (
	// Token validation error codes.
	ErrorCodeTokenMalformed   = core.ErrorCodeTokenMalformed   // Token could not be parsed
	ErrorCodeTokenExpired     = core.ErrorCodeTokenExpired     // Token exp claim is in the past
	ErrorCodeTokenNotYetValid = core.ErrorCodeTokenNotYetValid // Token nbf/iat claim is in the future
	ErrorCodeInvalidSignature = core.ErrorCodeInvalidSignature // Token signature verification failed
	ErrorCodeInvalidAlgorithm = core.ErrorCodeInvalidAlgorithm // Token uses a disallowed algorithm
	ErrorCodeInvalidIssuer    = core.ErrorCodeInvalidIssuer    // Token issuer is not trusted
	ErrorCodeInvalidAudience  = core.ErrorCodeInvalidAudience  // Token audience does not match
	ErrorCodeInvalidClaims    = core.ErrorCodeInvalidClaims    // Custom claims validation failed
	ErrorCodeJWKSFetchFailed  = core.ErrorCodeJWKSFetchFailed  // Failed to fetch signing keys
	ErrorCodeJWKSKeyNotFound  = core.ErrorCodeJWKSKeyNotFound  // No matching key found in JWKS
	ErrorCodeInvalidToken     = core.ErrorCodeInvalidToken     // Access token is invalid (e.g., DPoP scheme without cnf claim)
	ErrorCodeInvalidRequest   = core.ErrorCodeInvalidRequest   // Request format is invalid (e.g., Bearer + DPoP proof)

	// DPoP proof validation error codes (RFC 9449).
	ErrorCodeDPoPProofMissing    = core.ErrorCodeDPoPProofMissing    // DPoP proof header is missing
	ErrorCodeDPoPProofInvalid    = core.ErrorCodeDPoPProofInvalid    // DPoP proof is malformed or has invalid signature
	ErrorCodeDPoPBindingMismatch = core.ErrorCodeDPoPBindingMismatch // DPoP proof thumbprint does not match token cnf/jkt
	ErrorCodeDPoPHTMMismatch     = core.ErrorCodeDPoPHTMMismatch     // DPoP proof htm claim does not match HTTP method
	ErrorCodeDPoPHTUMismatch     = core.ErrorCodeDPoPHTUMismatch     // DPoP proof htu claim does not match request URI
	ErrorCodeDPoPATHMismatch     = core.ErrorCodeDPoPATHMismatch     // DPoP proof ath claim does not match access token hash
	ErrorCodeDPoPProofExpired    = core.ErrorCodeDPoPProofExpired    // DPoP proof iat is too far in the past
	ErrorCodeDPoPProofTooNew     = core.ErrorCodeDPoPProofTooNew     // DPoP proof iat is too far in the future
	ErrorCodeDPoPNotAllowed      = core.ErrorCodeDPoPNotAllowed      // DPoP scheme used when DPoP is disabled
)

// ErrorHandler is a handler which is called when an error occurs in the
// JWTMiddleware. The handler determines the HTTP response when a token is
// not found, is invalid, or other errors occur.
//
// The default handler (DefaultErrorHandler) provides:
//   - Structured JSON error responses with error codes
//   - RFC 6750 compliant WWW-Authenticate headers (Bearer tokens)
//   - Appropriate HTTP status codes based on error type
//   - Security-conscious error messages (no sensitive details by default)
//   - Extensible architecture for future authentication schemes (e.g., DPoP per RFC 9449)
//
// Custom error handlers should check for ErrJWTMissing and ErrJWTInvalid
// sentinel errors, as well as core.ValidationError for detailed error codes.
//
// Future extensions (e.g., DPoP support) can use the same pattern:
//   - Add DPoP-specific error codes to core.ValidationError
//   - Update mapValidationError to handle DPoP errors
//   - Return appropriate WWW-Authenticate headers with DPoP scheme
type ErrorHandler func(w http.ResponseWriter, r *http.Request, err error)

// ErrorResponse represents a structured error response.
type ErrorResponse struct {
	// Error is the main error message
	Error string `json:"error"`

	// ErrorDescription provides additional context (optional)
	ErrorDescription string `json:"error_description,omitempty"`

	// ErrorCode is a machine-readable error code (optional)
	ErrorCode string `json:"error_code,omitempty"`
}

// DefaultErrorHandler is the default error handler implementation.
// It provides structured error responses with appropriate HTTP status codes
// and RFC 6750/RFC 9449 compliant WWW-Authenticate headers.
//
// In DPoP allowed mode, both Bearer and DPoP challenges are returned per RFC 9449 Section 6.1.
func DefaultErrorHandler(w http.ResponseWriter, r *http.Request, err error) {
	_ = "STUB: not implemented"
	// Get auth context from request using core functions
	return
}

// Extract error details

// Set headers

// Write response

// mapErrorToResponse maps errors to appropriate HTTP responses with WWW-Authenticate headers.
// In DPoP allowed mode, returns both Bearer and DPoP challenges per RFC 9449 Section 6.1.
func mapErrorToResponse(err error, authScheme AuthScheme, dpopMode core.DPoPMode) (statusCode int, resp ErrorResponse, wwwAuthHeaders []string) {
	_ = "STUB: not implemented"
	// Check for JWT missing error
	// Per RFC 6750 Section 3.1, if the request lacks authentication information,
	// the server SHOULD NOT include error codes in the WWW-Authenticate header.
	return 0, *new(ErrorResponse), nil
}

// Check for validation error with specific code

// Check for general JWT invalid error

// ambiguous case - error in both

// Default to internal server error for unexpected errors

// mapValidationError maps core.ValidationError codes to HTTP responses with appropriate WWW-Authenticate headers.
func mapValidationError(err *core.ValidationError, authScheme AuthScheme, dpopMode core.DPoPMode) (statusCode int, resp ErrorResponse, wwwAuthHeaders []string) {
	_ = "STUB: not implemented"
	// Map error codes to HTTP status codes and error types
	return 0, *new(ErrorResponse), nil
}

// Token validation errors (Bearer-related, but apply to all tokens)

// Bearer error

// Bearer error

// Bearer error

// ambiguous - malformed token affects all schemes

// Bearer error

// Bearer error

// Bearer error

// Bearer error

// Bearer error

// DPoP proof missing is treated as invalid_request

// Missing DPoP proof returns invalid_request with bare WWW-Authenticate headers
// Per RFC 6750 Section 3.1, no error_description when request is malformed

// ErrorDescription is omitted for malformed requests

// DPoP proof validation errors (invalid proof, HTM/HTU mismatch, expired, etc.)

// DPoP binding mismatch is treated as invalid_token

// Per RFC 6750 Section 3.1: Unsupported authentication methods should return
// bare WWW-Authenticate challenge with NO error information (err.Message will be empty)

// Bare challenge per RFC 6750 Section 3.1

// Include error information if provided (backward compatibility)

// RFC 6750 Section 3.1: invalid_request is 400 Bad Request
// This includes:
// - RFC 9449 Section 7.2: Bearer + DPoP proof (multiple authentication mechanisms)
// - Malformed Authorization header
// - Missing required parameters
// - Otherwise malformed requests

// Special handling for RFC 9449 Section 7.2 violations which SHOULD include error_description

// RFC 9449 Section 7.2 violation: Include error details

// error in both challenges

// General malformed requests: Per RFC 6750 Section 3.1, omit error details

// ErrorDescription is omitted for malformed requests

// RFC 9449 Section 7.1: DPoP scheme without cnf claim = invalid_token

// Generic invalid token error

// ambiguous

// buildWWWAuthenticateHeaders builds appropriate WWW-Authenticate headers based on auth scheme and DPoP mode.
// Returns both Bearer and DPoP challenges in allowed mode per RFC 9449 Section 6.1.
func buildWWWAuthenticateHeaders(errorCode, errorDesc string, authScheme AuthScheme, dpopMode core.DPoPMode, errorInBoth bool) []string {
	_ = "STUB: not implemented"
	return nil
}

// Only DPoP challenge in required mode

// Only Bearer challenge in disabled mode

// Both Bearer and DPoP challenges in allowed mode
// Error details go in the challenge matching the scheme used, or both if ambiguous

// Fallback to Bearer only

// buildDPoPWWWAuthenticateHeaders builds WWW-Authenticate headers for DPoP-specific errors.
func buildDPoPWWWAuthenticateHeaders(errorCode, errorDesc string, dpopMode core.DPoPMode) []string {
	_ = "STUB: not implemented"
	return nil
}

// Only DPoP challenge with error

// This shouldn't happen (DPoP error when DPoP is disabled), but return Bearer fallback

// Both challenges, error in DPoP only (since this is a DPoP-specific error)

// Fallback

// buildBareWWWAuthenticateHeaders builds bare WWW-Authenticate headers without error codes.
// Per RFC 6750 Section 3.1, when a request lacks authentication information, the server
// SHOULD NOT include error codes or error descriptions in the WWW-Authenticate header.
func buildBareWWWAuthenticateHeaders(dpopMode core.DPoPMode) []string {
	_ = "STUB: not implemented"
	return nil
}

// Only DPoP challenge in required mode

// Only Bearer challenge in disabled mode

// Both challenges in allowed mode

// Fallback to Bearer

// invalidError handles wrapping a JWT validation error with
// the concrete error ErrJWTInvalid. We do not expose this
// publicly because the interface methods of Is and Unwrap
// should give the user all they need.
type invalidError struct {
	details error
}

// Is allows the error to support equality to ErrJWTInvalid.
func (e invalidError) Is(target error) bool { _ = "STUB: not implemented"; return false }

// Error returns a string representation of the error.
func (e invalidError) Error() string { _ = "STUB: not implemented"; return "" }

// Unwrap allows the error to support equality to the
// underlying error and not just ErrJWTInvalid.
func (e invalidError) Unwrap() error { _ = "STUB: not implemented"; return nil }
