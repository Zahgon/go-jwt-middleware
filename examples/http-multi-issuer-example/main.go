package main

import (
	"encoding/json"
	"log"
	"net/http"

	jwtmiddleware "github.com/auth0/go-jwt-middleware/v3"
	"github.com/auth0/go-jwt-middleware/v3/validator"
)

var handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	// Modern type-safe claims retrieval using generics
	claims, err := jwtmiddleware.GetClaims[*validator.ValidatedClaims](r.Context())
	if err != nil {
		http.Error(w, "failed to get validated claims", http.StatusInternalServerError)
		return
	}

	if len(claims.RegisteredClaims.Subject) == 0 {
		http.Error(w, "subject in JWT claims was empty", http.StatusBadRequest)
		return
	}

	// Show which issuer validated the token
	response := map[string]any{
		"issuer":  claims.RegisteredClaims.Issuer,
		"subject": claims.RegisteredClaims.Subject,
		"claims":  claims,
	}

	payload, err := json.Marshal(response)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(payload)
})

func setupHandler(issuers []string, audience []string) http.Handler {
	_ = "STUB: not implemented"
	// Use MultiIssuerProvider to handle multiple issuers
	// Default maxProviders is 100, which is optimal for most MCD scenarios
	// For 1000+ issuers, consider using Redis cache (see http-multi-issuer-redis-example)
	return *new(http.Handler)
}

// Optional: Customize max providers limit
// jwks.WithMaxProviders(500), // For large-scale apps with 500+ issuers

// Set up the validator with multiple issuers

// Multiple issuers

// Set up the middleware using pure options pattern

func main() {
	// Configure multiple issuers - tokens from any of these issuers will be accepted
	issuers := []string{
		"https://tenant1.auth0.com/",
		"https://tenant2.auth0.com/",
		"https://tenant3.auth0.com/",
		// Add more issuers as needed
	}

	mainHandler := setupHandler(issuers, []string{"<your api identifier>"})

	log.Println("Server listening on http://localhost:3000")
	log.Println("Accepting tokens from multiple issuers:")
	for _, issuer := range issuers {
		log.Printf("  - %s", issuer)
	}

	if err := http.ListenAndServe("0.0.0.0:3000", mainHandler); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
