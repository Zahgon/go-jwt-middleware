package validator

import (
	"context"

	"github.com/lestrrat-go/jwx/v3/jwk"
)

// DPoP header type constant per RFC 9449
const dpopTyp = "dpop+jwt"

// ValidateDPoPProof validates a DPoP proof JWT and returns the extracted claims.
// It verifies the JWT signature using the embedded JWK and calculates the JKT.
//
// This method performs the following validations per RFC 9449:
//   - Parses the DPoP proof JWT
//   - Verifies the typ header is "dpop+jwt"
//   - Extracts the JWK from the JWT header
//   - Verifies the JWT signature using the embedded JWK
//   - Extracts required claims (jti, htm, htu, iat)
//   - Calculates the JKT (JWK thumbprint) using SHA-256
//
// The method does NOT validate:
//   - htm matches HTTP method (done in core)
//   - htu matches request URL (done in core)
//   - iat freshness (done in core)
//   - JKT matches cnf.jkt from access token (done in core)
//
// This separation ensures the validator remains a pure JWT validation library
// with no knowledge of HTTP requests or transport concerns.
func (v *Validator) ValidateDPoPProof(ctx context.Context, proofString string) (*DPoPProofClaims, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Step 1: Parse the JWT structure without validation to extract header

// Step 2: Decode and validate the header

// Step 3: Validate typ header is "dpop+jwt" per RFC 9449

// Step 4: Validate JWK is present

// Step 5: Parse the JWK from the header

// Step 6: Validate the algorithm is allowed (asymmetric only per RFC 9449 Section 4.3.2)

// Step 7: Convert algorithm to jwx type

// Step 8: Parse and verify the JWT signature using the embedded JWK

// We'll validate claims manually

// Step 9: Extract required claims from the token

// Step 10: Extract DPoP-specific claims from the payload

// Step 11: Validate required DPoP claims

// Step 12: Calculate the JKT (JWK thumbprint) using SHA-256 per RFC 7638

// Step 13: Build the complete DPoPProofClaims with calculated fields

// extractDPoPClaims extracts DPoP-specific claims from the JWT payload.
func (v *Validator) extractDPoPClaims(proofString string) (*DPoPProofClaims, error) {
	_ = "STUB: not implemented"
	// JWT format: header.payload.signature
	return nil, nil
}

// Decode the payload using base64url encoding

// Unmarshal JSON payload into DPoPProofClaims struct

// calculateJKT computes the JWK thumbprint using SHA-256 per RFC 7638.
// The thumbprint is base64url-encoded without padding.
func calculateJKT(key jwk.Key) (string, error) {
	_ = "STUB: not implemented"
	// Use the jwx library's built-in thumbprint calculation
	// This implements RFC 7638 correctly for all key types
	return "", nil
}

// Encode as base64url without padding per RFC 7638
