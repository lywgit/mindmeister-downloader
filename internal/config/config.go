package config

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type MapEntry struct {
	ID    string
	Title string
}

// SafeFilename returns a filesystem-safe filename for the map
func (m MapEntry) SafeFilename(format string) string {
	extension := "." + format

	if m.Title == "" {
		return "Map_" + m.ID + extension
	}

	// Clean the title to make it filesystem-safe
	safeTitle := strings.ReplaceAll(m.Title, "/", "_")
	safeTitle = strings.ReplaceAll(safeTitle, "\\", "_")
	safeTitle = strings.ReplaceAll(safeTitle, ":", "_")
	safeTitle = strings.ReplaceAll(safeTitle, "*", "_")
	safeTitle = strings.ReplaceAll(safeTitle, "?", "_")
	safeTitle = strings.ReplaceAll(safeTitle, "\"", "_")
	safeTitle = strings.ReplaceAll(safeTitle, "<", "_")
	safeTitle = strings.ReplaceAll(safeTitle, ">", "_")
	safeTitle = strings.ReplaceAll(safeTitle, "|", "_")

	return "Map_" + m.ID + "_" + safeTitle + extension
}

type Config struct {
	// API Configuration
	APIToken string
	UseAPI   bool

	// Map entries to download (ID and optional title)
	Maps []MapEntry

	// Download settings
	OutputDir    string
	OutputFormat string // Export format: mind, mm, xmind, mmind
}

func Load() (*Config, error) {
	// Load .env file if it exists
	godotenv.Load()

	config := &Config{
		APIToken:     os.Getenv("MINDMEISTER_API_TOKEN"),
		UseAPI:       getEnvOrDefault("USE_API", "true") == "true",
		OutputDir:    getEnvOrDefault("OUTPUT_DIR", "./downloads"),
		OutputFormat: getEnvOrDefault("OUTPUT_FORMAT", "xmind"),
	}

	// Validate output format
	validFormats := map[string]bool{
		"mind":  true, // MindMeister
		"mm":    true, // Freemind
		"xmind": true, // XMind
		"mmind": true, // MindManager
	}

	if !validFormats[config.OutputFormat] {
		config.OutputFormat = "xmind" // Default to xmind if invalid format
	}

	// Parse MAP_IDS - simple comma-separated list of map IDs
	// Titles will be fetched automatically from the API
	mapIDsStr := os.Getenv("MAP_IDS")
	if mapIDsStr != "" {
		entries := strings.Split(mapIDsStr, ",")
		for _, entry := range entries {
			entry = strings.TrimSpace(entry)
			if entry != "" {
				config.Maps = append(config.Maps, MapEntry{
					ID:    entry,
					Title: "", // Title will be fetched via API
				})
			}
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
