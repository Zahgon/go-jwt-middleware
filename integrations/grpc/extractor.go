package grpc

import (
	"context"
	"errors"
)

// TokenExtractor extracts JWT tokens from gRPC metadata.
type TokenExtractor func(ctx context.Context) (string, error)

// Extractor errors
var (
	// ErrMultipleAuthHeaders indicates multiple authorization metadata entries were provided.
	ErrMultipleAuthHeaders = errors.New("multiple authorization metadata entries are not allowed")

	// ErrInvalidAuthFormat indicates the authorization metadata format is invalid.
	ErrInvalidAuthFormat = errors.New("invalid authorization metadata format, expected: Bearer <token>")

	// ErrUnsupportedScheme indicates an unsupported authorization scheme was used.
	ErrUnsupportedScheme = errors.New("unsupported authorization scheme, expected: Bearer")
)

// MetadataTokenExtractor extracts JWT from the "authorization" metadata key.
// It supports the "Bearer <token>" format (standard for gRPC).
//
// gRPC normalizes incoming metadata keys to lowercase, so this extractor only
// checks the lowercase "authorization" key.
//
// Return behavior:
//   - ("", nil) when no metadata or no authorization header is present.
//     This is not an error; the core.CheckToken handles missing tokens
//     based on the credentialsOptional configuration.
//   - (token, nil) when a valid Bearer token is extracted.
//   - ("", error) when the authorization header is malformed.
func MetadataTokenExtractor(ctx context.Context) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// No metadata - let core handle based on credentialsOptional

// No auth header - let core handle based on credentialsOptional

// Parse "Bearer <token>"
