package main

import (
	"fmt"
	"log"

	"mindmeister-downloader/internal/auth"
	"mindmeister-downloader/internal/config"
	"mindmeister-downloader/internal/downloader"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	authenticator := auth.NewMindMeisterAuth(cfg)
	downloader := downloader.NewMindMeisterDownloader(cfg, authenticator)

	fmt.Println("Starting MindMeister downloader...")

	if err := downloader.DownloadAllMindMaps(); err != nil {
		log.Fatal("Download failed:", err)
	}

	fmt.Println("Download completed successfully!")
}
