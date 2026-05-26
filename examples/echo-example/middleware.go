package main

import (
	"context"

	"github.com/labstack/echo/v4"
)

var (
	// The signing key for the token.
	signingKey = []byte("secret")

	// The issuer of our token.
	issuer = "go-jwt-middleware-example"

	// The audience of our token.
	audience = []string{"audience-example"}

	// Our token must be signed using this data.
	keyFunc = func(ctx context.Context) (any, error) {
		return signingKey, nil
	}
)

// checkJWT is an echo.HandlerFunc middleware
// that will check the validity of our JWT.
func checkJWT(next echo.HandlerFunc) echo.HandlerFunc {
	_ = "STUB: not implemented"
	// Set up the validator.
	return *new(echo.HandlerFunc)
}

// WithCustomClaims now uses generics - no need to return interface type

// Set up the middleware using pure options pattern
