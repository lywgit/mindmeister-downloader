package config

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	// API Configuration
	APIToken string
	UseAPI   bool
	
	// Map IDs to download
	MapIDs []string
	
	// Download settings
	OutputDir string
}

func Load() (*Config, error) {
	// Load .env file if it exists
	godotenv.Load()

	config := &Config{
		APIToken:  os.Getenv("MINDMEISTER_API_TOKEN"),
		UseAPI:    getEnvOrDefault("USE_API", "true") == "true",
		OutputDir: getEnvOrDefault("OUTPUT_DIR", "./downloads"),
	}

	// Parse MAP_IDS
	mapIDsStr := os.Getenv("MAP_IDS")
	if mapIDsStr != "" {
		config.MapIDs = strings.Split(mapIDsStr, ",")
		// Trim whitespace from each ID
		for i, id := range config.MapIDs {
			config.MapIDs[i] = strings.TrimSpace(id)
		}
	}

	return config, nil
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
