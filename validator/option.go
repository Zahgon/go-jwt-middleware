package validator

import (
	"context"
	"time"
)

// Option is how options for the Validator are set up.
// Options return errors to enable validation during construction.
type Option func(*Validator) error

// WithKeyFunc sets the function that provides the key for token verification.
// This is a required option.
//
// The keyFunc is called during token validation to retrieve the key(s) used
// to verify the token signature. For JWKS-based validation, use jwks.Provider.KeyFunc.
func WithKeyFunc(keyFunc func(context.Context) (any, error)) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

// WithAlgorithm sets the signature algorithm that tokens must use.
// This is a required option.
//
// Supported algorithms: RS256, RS384, RS512, ES256, ES384, ES512,
// PS256, PS384, PS512, HS256, HS384, HS512, EdDSA.
func WithAlgorithm(algorithm SignatureAlgorithm) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

// WithAlgorithms sets multiple signature algorithms that tokens may use.
// This is useful for mixed-algorithm MCD (Multiple Custom Domains) scenarios
// where different issuers use different algorithms (e.g., RS256 + HS256).
//
// Tokens will be validated against the allowed list before signature verification.
// Cannot be used with WithAlgorithm — they are mutually exclusive.
//
// Supported algorithms: RS256, RS384, RS512, ES256, ES384, ES512,
// PS256, PS384, PS512, HS256, HS384, HS512, EdDSA.
func WithAlgorithms(algorithms []SignatureAlgorithm) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

// WithIssuer sets a single expected issuer claim (iss) for token validation.
// This is a required option (use either WithIssuer, WithIssuers, or WithIssuersResolver, not multiple).
//
// The issuer URL should match the iss claim in the JWT. Tokens with a
// different issuer will be rejected.
//
// Cannot be used with WithIssuersResolver.
func WithIssuer(issuerURL string) Option { _ = "STUB: not implemented"; return *new(Option) }

// Optional: Validate URL format

// WithIssuers sets multiple expected issuer claims (iss) for token validation.
// This is a required option (use either WithIssuer, WithIssuers, or WithIssuersResolver, not multiple).
//
// The token must contain one of the specified issuers. Tokens without
// any matching issuer will be rejected.
//
// Cannot be used with WithIssuersResolver.
func WithIssuers(issuers []string) Option { _ = "STUB: not implemented"; return *new(Option) }

// Validate URL format

// WithIssuersResolver sets a dynamic issuer resolution function for token validation.
// This option allows issuers to be determined at request time based on the request context.
//
// The resolver function receives the request context and should return a list of allowed issuers.
// This enables use cases like:
//   - Multi-tenant SaaS applications (resolve issuer based on tenant from context)
//   - Database-backed issuer lists
//   - Dynamic issuer allowlists
//
// IMPORTANT: The resolver function must be:
//   - Thread-safe (called concurrently by multiple requests)
//   - Fast (< 5ms recommended - implement caching if needed)
//   - Secure (validate and sanitize any data from context)
//
// Security note: The issuer value available via IssuerFromContext at the time
// the resolver is called comes from the unverified token claims. Resolvers
// should only use it for comparison against an allowlist. Do not use it for
// logging, metrics, database queries, or any operation with side effects,
// as this could enable log injection or oracle attacks.
//
// Cannot be used with WithIssuer or WithIssuers - they are mutually exclusive.
//
// Example with caching:
//
//	validator.New(
//	    validator.WithIssuersResolver(func(ctx context.Context) ([]string, error) {
//	        tenant := TenantFromContext(ctx)
//
//	        // Check cache first (user-managed caching)
//	        if cached, err := redis.Get("issuers:"+tenant).Result(); err == nil {
//	            return parseIssuers(cached), nil
//	        }
//
//	        // Fallback to database query
//	        issuers, err := db.GetIssuers(ctx, tenant)
//	        if err != nil {
//	            return nil, err
//	        }
//
//	        // Cache for next request
//	        redis.Set("issuers:"+tenant, format(issuers), 5*time.Minute)
//	        return issuers, nil
//	    }),
//	    // ... other options
//	)
func WithIssuersResolver(resolver func(ctx context.Context) ([]string, error)) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

// WithAudience sets a single expected audience claim (aud) for token validation.
// This is a required option (use either WithAudience or WithAudiences, not both).
//
// The audience should match one of the aud claims in the JWT. Tokens without
// a matching audience will be rejected.
func WithAudience(audience string) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithAudiences sets multiple expected audience claims (aud) for token validation.
// This is a required option (use either WithAudience or WithAudiences, not both).
//
// The token must contain at least one of the specified audiences. Tokens without
// any matching audience will be rejected.
func WithAudiences(audiences []string) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithAllowedClockSkew sets the allowed clock skew for time-based claims.
//
// This allows for some tolerance when validating exp, nbf, and iat claims
// to account for clock differences between systems. If not set, the default
// is 0 (no clock skew allowed).
func WithAllowedClockSkew(skew time.Duration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

// WithRegisteredClaimsValidator sets a validation function that runs against the
// registered claims (iss, sub, aud, exp, nbf, iat, jti) after standard validation
// (issuer and audience checks) has passed.
//
// Use this for enforcing constraints on registered claims beyond the built-in
// issuer and audience checks. For example: requiring subject presence, validating
// subject format, requiring expiry, or checking JTI against a revocation list.
//
// Only one registered claims validator can be set. If called multiple times,
// the last one wins.
//
// Example:
//
//	validator.New(
//	    // ... other options
//	    validator.WithRegisteredClaimsValidator(func(claims validator.RegisteredClaims) error {
//	        if claims.Subject == "" {
//	            return errors.New("subject is required")
//	        }
//	        if claims.Expiry == 0 {
//	            return errors.New("expiry is required")
//	        }
//	        return nil
//	    }),
//	)
func WithRegisteredClaimsValidator(fn func(claims RegisteredClaims) error) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

// WithCustomClaims sets a function that returns a CustomClaims object
// for unmarshalling and validation.
//
// The function is called during construction to validate it returns a non-nil
// value, and then called for each token validation to create a new instance.
//
// Using generics allows you to return your concrete claims type directly
// without needing to explicitly cast to the CustomClaims interface.
//
// IMPORTANT: The function must be:
//   - Thread-safe (called concurrently by multiple requests)
//   - Idempotent (returns a new instance each time, no shared state)
//   - Fast (called on every token validation)
//   - Panic-free (panics will crash the request handler)
//
// Example:
//
//	validator.New(
//	    // ... other options
//	    validator.WithCustomClaims(func() *MyClaims {
//	        return &MyClaims{}  // No interface cast needed
//	    }),
//	)
func WithCustomClaims[T CustomClaims](f func() T) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

// Wrap to return interface type for internal storage
// Note: The function can return nil at runtime for conditional custom claims,
// which is handled by customClaimsExist() during validation
