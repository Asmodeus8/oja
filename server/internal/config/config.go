package config

import (
	"os"
	"strconv"
)

type Config struct {
	Addr         string
	DatabaseURL  string
	CookieSecure bool
	AllowSignup  bool
	DemoMode     bool
	ResetToken   string
}

func Load() Config {
	addr := env("ADDR", ":8080")
	if port := os.Getenv("PORT"); port != "" && os.Getenv("ADDR") == "" {
		addr = ":" + port
	}
	return Config{
		Addr:         addr,
		DatabaseURL:  env("DATABASE_URL", "postgres://oja:oja@localhost:5432/oja?sslmode=disable"),
		CookieSecure: boolEnv("COOKIE_SECURE", false),
		AllowSignup:  boolEnv("ALLOW_SIGNUP", true),
		DemoMode:     boolEnv("DEMO_MODE", false),
		ResetToken:   os.Getenv("DEMO_RESET_TOKEN"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func boolEnv(key string, fallback bool) bool {
	v, err := strconv.ParseBool(os.Getenv(key))
	if err != nil {
		return fallback
	}
	return v
}
