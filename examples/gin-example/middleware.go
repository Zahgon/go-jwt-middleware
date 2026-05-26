package main

import (
	"context"

	"github.com/gin-gonic/gin"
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

// checkJWT is a gin.HandlerFunc middleware
// that will check the validity of our JWT.
func checkJWT() gin.HandlerFunc {
	_ = "STUB: not implemented"
	// Set up the validator.
	return *new(gin.HandlerFunc)
}

// WithCustomClaims now uses generics - no need to return interface type

// Set up the middleware using pure options pattern
