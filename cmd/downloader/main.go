package main

import (
	"fmt"
	"log"
	"os"

	"mindmeister-downloader/internal/api"
	"mindmeister-downloader/internal/config"
)

func main() {
	fmt.Println("🗺️  MindMeister Downloader")
	fmt.Println("=============================")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Validate API token
	if cfg.APIToken == "" {
		log.Fatal("❌ MINDMEISTER_API_TOKEN is required. Get yours from: https://www.mindmeister.com/api")
	}

	// Validate map IDs
	if len(cfg.MapIDs) == 0 {
		log.Fatal("❌ MAP_IDS is required. Add comma-separated map IDs to your .env file.")
	}

	// Create output directory
	if err := os.MkdirAll(cfg.OutputDir, 0755); err != nil {
		log.Fatalf("Failed to create output directory: %v", err)
	}

	fmt.Printf("📁 Output directory: %s\n", cfg.OutputDir)
	fmt.Printf("🔑 Using API token: %s...\n", cfg.APIToken[:min(len(cfg.APIToken), 10)])
	fmt.Printf("🗺️  Maps to download: %d\n", len(cfg.MapIDs))
	fmt.Println()

	// List all maps to be downloaded
	fmt.Println("📋 Maps to download:")
	for _, mapID := range cfg.MapIDs {
		fmt.Printf("   - Map_%s (ID: %s)\n", mapID, mapID)
	}
	fmt.Println()

	// Create API client
	client := api.NewClient(cfg.APIToken)

	// Download each map
	successCount := 0
	failCount := 0

	for i, mapID := range cfg.MapIDs {
		fmt.Printf("[%d/%d] ⬇️  Downloading: Map_%s\n", i+1, len(cfg.MapIDs), mapID)

		filename := fmt.Sprintf("Map_%s.xmind", mapID)
		filepath := fmt.Sprintf("%s/%s", cfg.OutputDir, filename)

		err := client.DownloadMap(mapID, filepath)
		if err != nil {
			fmt.Printf("❌ Failed to download 'Map_%s': %v\n", mapID, err)
			failCount++
		} else {
			fmt.Printf("✅ Saved: %s\n", filepath)
			successCount++
		}
		fmt.Println()
	}

	// Summary
	fmt.Println("📊 Download Summary:")
	fmt.Printf("   ✅ Successful: %d\n", successCount)
	fmt.Printf("   ❌ Failed: %d\n", failCount)
	fmt.Printf("   📁 Total files: %d\n", successCount)
	fmt.Println()

	if successCount > 0 {
		fmt.Printf("🎉 Download complete! Your maps are saved in: %s\n", cfg.OutputDir)
	} else {
		fmt.Println("⚠️  No maps were downloaded successfully.")
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
