package config

import (
	"os"
	"github.com/joho/godotenv"
)

type Config struct {
	MindMeisterEmail    string
	MindMeisterPassword string
	GoogleSignIn        bool
	OutputDir          string
	Headless           bool
	// API Configuration
	APIToken           string
	UseAPI             bool
	MapIDs             string
}

func Load() (*Config, error) {
	// Load .env file if it exists
	godotenv.Load()

	return &Config{
		MindMeisterEmail:    os.Getenv("MINDMEISTER_EMAIL"),
		MindMeisterPassword: os.Getenv("MINDMEISTER_PASSWORD"),
		GoogleSignIn:        getEnvOrDefault("GOOGLE_SIGNIN", "false") == "true",
		OutputDir:          getEnvOrDefault("OUTPUT_DIR", "./downloads"),
		Headless:           getEnvOrDefault("HEADLESS", "true") == "true",
		APIToken:           os.Getenv("MINDMEISTER_API_TOKEN"),
		UseAPI:             getEnvOrDefault("USE_API", "false") == "true",
		MapIDs:             os.Getenv("MAP_IDS"),
	}, nil
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
