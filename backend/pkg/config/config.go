package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port      string
	Host      string
	LogLevel  string
	ModelsDir string
}

func Load() *Config {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	return &Config{
		Port:      getEnv("PORT", "8080"),
		Host:      getEnv("HOST", "localhost"),
		LogLevel:  getEnv("LOG_LEVEL", "info"),
		ModelsDir: getEnv("MODELS_DIR", "./models"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
