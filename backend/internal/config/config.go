package config

import (
	"os"
	"strings"
)

type Config struct {
	MongoURI    string
	JWTSecret   string
	BlobToken   string
	CORSOrigins string
	CookieSecure bool
	Port        string
}

func Load() *Config {
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = os.Getenv("NEXTAUTH_SECRET")
	}

	corsOrigins := os.Getenv("CORS_ORIGINS")
	if corsOrigins == "" {
		corsOrigins = "http://localhost:3000"
	}

	cookieSecure := strings.EqualFold(os.Getenv("COOKIE_SECURE"), "true") ||
		os.Getenv("VERCEL") == "1" ||
		os.Getenv("VERCEL_ENV") == "production"

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	return &Config{
		MongoURI:     os.Getenv("MONGODB_URI"),
		JWTSecret:    jwtSecret,
		BlobToken:    os.Getenv("BLOB_READ_WRITE_TOKEN"),
		CORSOrigins:  corsOrigins,
		CookieSecure: cookieSecure,
		Port:         port,
	}
}
