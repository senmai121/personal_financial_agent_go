package config

import (
	"os"
	"strings"
)

type Config struct {
	Port             string
	JWTSecret        string
	JWTIssuer        string
	JWTAudience      string
	OpenRouterAPIKey string
	OpenRouterModel  string
	CORSOrigins      []string
}

func Load() *Config {
	return &Config{
		Port:             getEnv("PORT", "8080"),
		JWTSecret:        os.Getenv("JWT_SECRET"),
		JWTIssuer:        getEnv("JWT_ISSUER", "PersonalFinancialAgent"),
		JWTAudience:      getEnv("JWT_AUDIENCE", "PersonalFinancialAgentUsers"),
		OpenRouterAPIKey: os.Getenv("OPENROUTER_API_KEY"),
		OpenRouterModel:  getEnv("OPENROUTER_MODEL", "google/gemini-2.0-flash-001"),
		CORSOrigins:      strings.Split(getEnv("CORS_ORIGIN", "https://personal-financial-agent-ui.vercel.app,http://localhost:3000"), ","),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
