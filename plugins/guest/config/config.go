package config

import "os"

// GuestJWTSecret is the JWT secret key for guest authentication
var GuestJWTSecret string

func init() {
	GuestJWTSecret = os.Getenv("GUEST_JWT_SECRET")
	if GuestJWTSecret == "" {
		GuestJWTSecret = os.Getenv("JWT_SECRET")
	}
	if GuestJWTSecret == "" {
		panic("GUEST_JWT_SECRET or JWT_SECRET environment variable must be set")
	}
}
