package grpc

import (
	"context"

	"github.com/auth0/go-jwt-middleware/v3/core"
	"github.com/auth0/go-jwt-middleware/v3/validator"
	"google.golang.org/grpc"
)

// ExclusionHandler is a function that determines whether a gRPC method should
// be excluded from JWT validation. It receives the full method name
// (e.g., "/package.Service/Method") and returns true if the method should be skipped.
type ExclusionHandler func(fullMethod string) bool

// JWTInterceptor provides JWT validation for gRPC servers.
type JWTInterceptor struct {
	core             *core.Core
	tokenExtractor   TokenExtractor
	errorHandler     ErrorHandler
	excludedMethods  map[string]struct{}
	exclusionHandler ExclusionHandler
	logger           Logger

	// Temporary fields used during construction
	validator           *validator.Validator
	credentialsOptional bool
}

// New creates a new gRPC JWT interceptor with the provided options.
// WithValidator option is required.
//
// Example:
//
//	interceptor, err := grpc.New(
//	    grpc.WithValidator(validator),
//	    grpc.WithCredentialsOptional(false),
//	)
//	if err != nil {
//	    log.Fatalf("failed to create interceptor: %v", err)
//	}
func New(opts ...Option) (*JWTInterceptor, error) { _ = "STUB: not implemented"; return nil, nil }

// Credentials required by default

// Apply all options

// Validate required configuration

// Apply defaults for optional fields not set by options

// Create the core with the configured validator and options

// applyDefaults sets secure default values for optional fields.
func (i *JWTInterceptor) applyDefaults() { _ = "STUB: not implemented"; return }

// createCore creates the core.Core instance with the configured options.
func (i *JWTInterceptor) createCore() error {
	_ = "STUB: not implemented"
	// Wrap validator in adapter that implements core.Validator interface
	return nil
}

// Build core options

// Add logger if configured

// UnaryServerInterceptor returns a grpc.UnaryServerInterceptor that validates JWTs.
// It extracts the JWT from gRPC metadata, validates it, and makes the claims
// available in the request context.
func (i *JWTInterceptor) UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	_ = "STUB: not implemented"
	return *new(grpc.UnaryServerInterceptor)
}

// Check if method is excluded

// Validate and enrich context

// Call handler with validated context

// StreamServerInterceptor returns a grpc.StreamServerInterceptor that validates JWTs.
// It extracts the JWT from gRPC metadata, validates it, and makes the claims
// available in the stream context.
func (i *JWTInterceptor) StreamServerInterceptor() grpc.StreamServerInterceptor {
	_ = "STUB: not implemented"
	return *new(grpc.StreamServerInterceptor)
}

// Check if method is excluded

// Validate and enrich context

// Wrap stream with validated context

// isExcluded checks if a gRPC method should skip JWT validation.
// It checks the static excluded methods set first, then the dynamic exclusion handler.
func (i *JWTInterceptor) isExcluded(fullMethod string) bool {
	_ = "STUB: not implemented"
	return false
}

// validateRequest extracts and validates the JWT from the context.
func (i *JWTInterceptor) validateRequest(ctx context.Context, method string) (context.Context, error) {
	_ = "STUB: not implemented"
	return *new(context.Context), nil
}

// Extract token

// Validate token

// Set claims in context (if any)

// wrappedServerStream wraps grpc.ServerStream with a custom context.
type wrappedServerStream struct {
	grpc.ServerStream
	ctx context.Context
}

// Context returns the wrapped context with JWT claims.
func (w *wrappedServerStream) Context() context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}
