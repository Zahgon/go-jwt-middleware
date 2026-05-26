package grpc

import (
	"github.com/auth0/go-jwt-middleware/v3/core"
)

// ErrorHandler converts validation errors to gRPC status errors.
type ErrorHandler func(error) error

// DefaultErrorHandler maps JWT validation errors to appropriate gRPC status codes.
// It returns gRPC status errors that follow standard gRPC error handling conventions.
//
// Error mapping:
//   - Token expired/invalid signature/issuer/audience → Unauthenticated
//   - Extractor errors (malformed header) → InvalidArgument
//   - JWKS/infrastructure errors → Internal
//   - Unknown errors → Unauthenticated (secure default)
func DefaultErrorHandler(err error) error { _ = "STUB: not implemented"; return nil }

// Handle core validation errors (preferred path - uses error codes)

// Handle specific sentinel errors

// Handle extractor errors

// Default: treat unknown validation errors as Unauthenticated for security.
// This ensures token validation failures don't leak as internal errors.
// Note: JWKS errors should come through as ValidationError with appropriate codes.

// mapValidationError maps core.ValidationError to gRPC status codes.
// This function relies on error codes from core package for reliable error classification.
func mapValidationError(err *core.ValidationError) error { _ = "STUB: not implemented"; return nil }

// JWKS failures are server-side infrastructure errors

// Configuration errors are server-side issues

// Unknown error codes default to Unauthenticated for security.
// If new error codes are added to core, they should be handled explicitly above.
