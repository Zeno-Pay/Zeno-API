package config

import (
	"log"
	"os"
	"github.com/joho/godotenv"
)

type Config struct {
	Port       	string
	DatabaseURL string
	BaseRPC     string
	WebhookKey  string
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func mustEnv(key string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	log.Fatalf("missing env var: %s", key)
	return ""
}

func Load() *Config {
	_ = godotenv.Load()
	return &Config{
		Port:		getEnv("PORT", "8080"),
		DatabaseURL: mustEnv("DATABASE_URL"),
		BaseRPC:    mustEnv("BASE_RPC_URL"),
		WebhookKey: mustEnv("WEBHOOK_SECRET"),
	}
}