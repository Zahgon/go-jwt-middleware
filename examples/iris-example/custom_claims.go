package main

import (
	"context"
)

// CustomClaims contains custom data we want from the token.
type CustomClaims struct {
	Name         string `json:"name"`
	Username     string `json:"username"`
	ShouldReject bool   `json:"shouldReject,omitempty"`
}

// Validate errors out if any custom claims are invalid
func (c *CustomClaims) Validate(ctx context.Context) error { _ = "STUB: not implemented"; return nil }
