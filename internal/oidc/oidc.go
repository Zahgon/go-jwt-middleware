package oidc

import (
	"context"
	"net/http"
	"net/url"
)

// WellKnownEndpoints holds the well known OIDC endpoints.
type WellKnownEndpoints struct {
	Issuer  string `json:"issuer"`   // The issuer identifier from the metadata
	JWKSURI string `json:"jwks_uri"` // URL to fetch JSON Web Keys
}

// DiscoveryOptions controls optional security validations on OIDC discovery metadata.
type DiscoveryOptions struct {
	// StrictJWKSURIOrigin requires the jwks_uri to share the same scheme+host as the
	// issuer URL. Enable this for providers known to serve JWKS from the same origin
	// (Auth0, Okta, Azure AD). Providers like Google/Firebase use a different host for
	// jwks_uri and would fail this check.
	StrictJWKSURIOrigin bool
}

// GetWellKnownEndpointsFromIssuerURL gets the well known endpoints for the passed in issuer url
// and validates that the metadata's issuer field exactly matches the expected issuer.
//
// This implements MCD (Multiple Custom Domains) requirement #4:
// Double-validation of issuer to prevent token substitution attacks.
//
// Validation flow:
//  1. Fetch OIDC discovery metadata from https://<domain>/.well-known/openid-configuration
//  2. Validate metadata's issuer field matches expectedIssuer (exact match)
//  3. Enforce HTTPS on jwks_uri (unless issuer itself uses HTTP for local dev)
//  4. Optionally validate jwks_uri origin matches issuer origin (StrictJWKSURIOrigin)
//  5. Return validated metadata with jwks_uri
//
// Parameters:
//   - expectedIssuer: The issuer claim from the JWT token (validated by the caller before discovery is invoked)
//   - httpClient: HTTP client for fetching metadata
//   - opts: Optional discovery validation options
//
// Returns error if:
//   - OIDC discovery fails
//   - Metadata's issuer doesn't match expectedIssuer
//   - Required fields (issuer, jwks_uri) are missing
//   - jwks_uri uses HTTP when issuer uses HTTPS
//   - jwks_uri origin doesn't match issuer (when StrictJWKSURIOrigin is enabled)
func GetWellKnownEndpointsFromIssuerURL(
	ctx context.Context,
	httpClient *http.Client,
	issuerURL url.URL,
	expectedIssuer string,
	opts ...DiscoveryOptions,
) (*WellKnownEndpoints, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Limit response body to 1 MB to prevent memory exhaustion from oversized responses.

// Validate that the issuer field in metadata is present

// Validate that JWKS URI is present

// Double-validation: Ensure metadata's issuer matches the token's issuer
// This prevents attacks where an attacker substitutes a token from a different issuer

// Parse jwks_uri for security validations.

// Enforce HTTPS on jwks_uri when the issuer uses HTTPS.
// If a compromised discovery endpoint injects an http:// jwks_uri, the JWKS fetch
// would happen without TLS, allowing MITM to inject attacker-controlled keys.
// HTTP is allowed only when the issuer itself uses HTTP (local dev/testing).

// Merge discovery options (variadic to keep the API backward-compatible).

// Optional strict origin validation: jwks_uri must share scheme+host with issuer.
// Enable for providers known to serve JWKS from the same origin (Auth0, Okta, Azure AD).

// sameOrigin compares two URLs for same-origin equality following RFC 3986:
//   - Schemes are compared case-insensitively (Section 3.1)
//   - Hosts are compared case-insensitively (Section 3.2.2)
//   - Default ports are normalized (e.g., :443 for HTTPS, :80 for HTTP)
func sameOrigin(a, b *url.URL) bool { _ = "STUB: not implemented"; return false }

// normalizeHost returns the hostname:port with default ports stripped,
// so that "example.com" and "example.com:443" compare equal for HTTPS.
func normalizeHost(u *url.URL) string { _ = "STUB: not implemented"; return "" }

// Strip default ports per scheme.
