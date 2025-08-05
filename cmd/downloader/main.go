package main

import (
	"fmt"
	"log"

	"mindmeister-downloader/internal/auth"
	"mindmeister-downloader/internal/config"
	"mindmeister-downloader/internal/downloader"
)

func main() {
	fmt.Println("🚀 MindMeister Downloader Starting...")
	fmt.Println("=====================================")
	
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	// Provide user guidance
	if cfg.UseAPI {
		fmt.Println("🔗 Using MindMeister API (Recommended)")
		if cfg.APIToken == "" || cfg.APIToken == "your-personal-access-token-here" {
			fmt.Println("❌ API token not configured!")
			fmt.Println("📝 Steps to set up API access:")
			fmt.Println("   1. Go to https://www.mindmeister.com/api")
			fmt.Println("   2. Create a Personal Access Token")
			fmt.Println("   3. Select 'mindmeister.readonly' scope")
			fmt.Println("   4. Copy the token to MINDMEISTER_API_TOKEN in .env")
			fmt.Println("   5. Ensure you have a Personal subscription (required for .xmind export)")
			log.Fatal("Please configure your API token first")
		}
		fmt.Println("🔑 API token configured")
	} else {
		fmt.Println("🌐 Using web scraping mode")
		if cfg.GoogleSignIn {
			fmt.Println("📧 Using Google Sign-in mode")
			fmt.Println("📧 Email:", cfg.MindMeisterEmail)
		} else {
			fmt.Println("🔐 Using password-based login")
		}
		
		if !cfg.Headless {
			fmt.Println("🌐 Browser window will be visible")
			fmt.Println("⚠️  You may need to manually complete CAPTCHAs or 2FA")
		} else {
			fmt.Println("👻 Running in headless mode")
			fmt.Println("⚠️  If you encounter CAPTCHAs, set HEADLESS=false in .env")
		}
		
		fmt.Println("� Tip: For more reliable downloads, consider using the API:")
		fmt.Println("   Set USE_API=true and configure MINDMEISTER_API_TOKEN")
	}
	
	fmt.Println("�📂 Downloads will be saved to:", cfg.OutputDir)
	fmt.Println("=====================================")

	authenticator := auth.NewMindMeisterAuth(cfg)
	downloader := downloader.NewMindMeisterDownloader(cfg, authenticator)

	fmt.Println("🔑 Starting download process...")
	
	if err := downloader.DownloadAllMindMaps(); err != nil {
		fmt.Printf("❌ Download failed: %v\n", err)
		fmt.Println("\n💡 Troubleshooting tips:")
		if !cfg.UseAPI {
			fmt.Println("   - Consider using API mode (set USE_API=true)")
			fmt.Println("   - Check CAPTCHA_TROUBLESHOOTING.md for web scraping help")
			fmt.Println("   - Try setting HEADLESS=false in .env")
			fmt.Println("   - Ensure you have a stable internet connection")
		} else {
			fmt.Println("   - Verify your API token is correct")
			fmt.Println("   - Ensure you have a Personal subscription")
			fmt.Println("   - Check your internet connection")
		}
		log.Fatal("Exiting due to error")
	}

	fmt.Println("✅ Download completed successfully!")
}