package downloader

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"mindmeister-downloader/internal/auth"
	"mindmeister-downloader/internal/config"
	"mindmeister-downloader/internal/api"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/cdproto/runtime"
)

type MindMeisterDownloader struct {
	config *config.Config
	auth   *auth.MindMeisterAuth
}

func NewMindMeisterDownloader(cfg *config.Config, auth *auth.MindMeisterAuth) *MindMeisterDownloader {
	return &MindMeisterDownloader{
		config: cfg,
		auth:   auth,
	}
}

func (m *MindMeisterDownloader) DownloadAllMindMaps() error {
	// Check if we should use API instead of web scraping
	if m.config.UseAPI {
		return m.downloadViaAPI()
	}
	return m.downloadViaWebScraping()
}

func (m *MindMeisterDownloader) downloadViaAPI() error {
	fmt.Println("🔗 Using MindMeister API for download...")
	
	if m.config.APIToken == "" || m.config.APIToken == "your-personal-access-token-here" {
		return fmt.Errorf("API token not configured. Please set MINDMEISTER_API_TOKEN in your .env file.\nGet your token from: https://www.mindmeister.com/api")
	}

	// Check if we have manual map IDs configured
	if m.config.MapIDs != "" {
		return m.downloadSpecificMaps()
	}

	// Otherwise use hybrid approach (web scraping + API)
	fmt.Println("🔗 Using Hybrid API approach...")
	fmt.Println("   Step 1: Web scraping to get map list")
	fmt.Println("   Step 2: API downloads for each map")

	// Step 1: Use web scraping to get the list of maps
	fmt.Println("🌐 Step 1: Getting map list via web scraping...")
	mindMaps, err := m.getMindMapsListViaScraping()
	if err != nil {
		return fmt.Errorf("failed to get maps list via scraping: %w", err)
	}

	if len(mindMaps) == 0 {
		fmt.Println("📭 No mind maps found in your account")
		return nil
	}

	fmt.Printf("📋 Found %d mind maps\n", len(mindMaps))

	// Step 2: Use API to download each map
	fmt.Println("🔗 Step 2: Downloading maps via API...")
	client := api.NewClient(m.config)
	
	successCount := 0
	for i, mindMap := range mindMaps {
		fmt.Printf("\n[%d/%d] ", i+1, len(mindMaps))
		
		if err := client.DownloadMapAsXMind(mindMap.ID, mindMap.Title); err != nil {
			fmt.Printf("❌ Failed to download '%s': %v\n", mindMap.Title, err)
			continue
		}
		successCount++
		
		// Add a small delay to be respectful
		time.Sleep(500 * time.Millisecond)
	}

	fmt.Printf("\n🎉 Download complete! %d/%d maps downloaded successfully\n", successCount, len(mindMaps))
	return nil
}

func (m *MindMeisterDownloader) downloadSpecificMaps() error {
	fmt.Println("📋 Using manually specified map IDs...")
	
	// Parse map IDs from config
	mapIDStrings := strings.Split(strings.ReplaceAll(m.config.MapIDs, " ", ""), ",")
	var mindMaps []MindMap
	
	for _, idStr := range mapIDStrings {
		if idStr != "" {
			mindMaps = append(mindMaps, MindMap{
				ID:    idStr,
				Title: fmt.Sprintf("Map_%s", idStr),
				URL:   fmt.Sprintf("https://www.mindmeister.com/maps/%s", idStr),
			})
		}
	}
	
	if len(mindMaps) == 0 {
		return fmt.Errorf("no valid map IDs found in MAP_IDS. Please check your configuration")
	}
	
	fmt.Printf("📋 Found %d map IDs to download\n", len(mindMaps))
	for _, m := range mindMaps {
		fmt.Printf("   - %s (ID: %s)\n", m.Title, m.ID)
	}

	// Download each map via API
	client := api.NewClient(m.config)
	
	successCount := 0
	for i, mindMap := range mindMaps {
		fmt.Printf("\n[%d/%d] ", i+1, len(mindMaps))
		
		if err := client.DownloadMapAsXMind(mindMap.ID, mindMap.Title); err != nil {
			fmt.Printf("❌ Failed to download '%s': %v\n", mindMap.Title, err)
			continue
		}
		successCount++
		
		// Add a small delay to be respectful
		time.Sleep(500 * time.Millisecond)
	}

	fmt.Printf("\n🎉 Download complete! %d/%d maps downloaded successfully\n", successCount, len(mindMaps))
	return nil
}

func (m *MindMeisterDownloader) getMindMapsListViaScraping() ([]MindMap, error) {
	// Create output directory
	if err := os.MkdirAll(m.config.OutputDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create output directory: %w", err)
	}

	// Setup Chrome context with complete stealth - build from scratch to avoid defaults
	opts := []chromedp.ExecAllocatorOption{
		chromedp.NoFirstRun,
		chromedp.NoDefaultBrowserCheck,
		chromedp.Flag("headless", m.config.Headless),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("disable-extensions", true),
		chromedp.Flag("disable-background-timer-throttling", true),
		chromedp.Flag("disable-backgrounding-occluded-windows", true),
		chromedp.Flag("disable-renderer-backgrounding", true),
		chromedp.Flag("disable-blink-features", "AutomationControlled"),
		chromedp.Flag("disable-web-security", true),
		chromedp.Flag("disable-features", "VizDisplayCompositor"),
		chromedp.Flag("disable-ipc-flooding-protection", true),
		chromedp.Flag("disable-domain-reliability", true),
		chromedp.Flag("disable-component-extensions-with-background-pages", true),
		chromedp.Flag("disable-default-apps", true),
		chromedp.Flag("disable-sync", true),
		chromedp.Flag("metrics-recording-only", true),
		chromedp.Flag("password-store", "basic"),
		chromedp.Flag("use-mock-keychain", true),
		chromedp.Flag("disable-infobars", true),
		chromedp.Flag("disable-automation", true),
		chromedp.UserAgent("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"),
	}

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	// Add comprehensive stealth script to mask automation
	err := chromedp.Run(ctx,
		chromedp.ActionFunc(func(ctx context.Context) error {
			_, exp, err := runtime.Evaluate(`
				// Remove webdriver property
				Object.defineProperty(navigator, 'webdriver', {
					get: () => undefined,
				});
				
				// Mock languages and plugins
				Object.defineProperty(navigator, 'languages', {
					get: () => ['en-US', 'en'],
				});
				
				Object.defineProperty(navigator, 'plugins', {
					get: () => [1, 2, 3, 4, 5],
				});
				
				// Override permissions API
				Object.defineProperty(navigator, 'permissions', {
					get: () => ({
						query: () => Promise.resolve({ state: 'granted' }),
					}),
				});
				
				// Mock chrome object
				window.chrome = {
					runtime: {},
					loadTimes: function() {},
					csi: function() {},
					app: {}
				};
				
				// Hide automation indicators
				Object.defineProperty(window, 'outerHeight', {
					get: () => window.innerHeight,
				});
				Object.defineProperty(window, 'outerWidth', {
					get: () => window.innerWidth,
				});
				
				// Mock missing properties for stealth
				Object.defineProperty(navigator, 'hardwareConcurrency', {
					get: () => 4,
				});
				
				Object.defineProperty(navigator, 'deviceMemory', {
					get: () => 8,
				});
			`).Do(ctx)
			if err != nil {
				return err
			}
			if exp != nil {
				return exp
			}
			return nil
		}),
	)
	
	if err != nil {
		return nil, fmt.Errorf("failed to apply stealth script: %w", err)
	}

	// Login first
	if err := m.auth.Login(ctx); err != nil {
		return nil, fmt.Errorf("authentication failed: %w", err)
	}

	// Get list of mind maps
	return m.getMindMapsList(ctx)
}

func (m *MindMeisterDownloader) downloadViaWebScraping() error {
	// Create output directory
	if err := os.MkdirAll(m.config.OutputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Setup Chrome context with complete stealth options - build from scratch
	opts := []chromedp.ExecAllocatorOption{
		chromedp.NoFirstRun,
		chromedp.NoDefaultBrowserCheck,
		chromedp.Flag("headless", m.config.Headless),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("disable-extensions", true),
		chromedp.Flag("disable-background-timer-throttling", true),
		chromedp.Flag("disable-backgrounding-occluded-windows", true),
		chromedp.Flag("disable-renderer-backgrounding", true),
		chromedp.Flag("disable-blink-features", "AutomationControlled"),
		chromedp.Flag("disable-web-security", true),
		chromedp.Flag("disable-features", "VizDisplayCompositor"),
		chromedp.Flag("disable-ipc-flooding-protection", true),
		chromedp.Flag("disable-domain-reliability", true),
		chromedp.Flag("disable-component-extensions-with-background-pages", true),
		chromedp.Flag("disable-default-apps", true),
		chromedp.Flag("disable-sync", true),
		chromedp.Flag("metrics-recording-only", true),
		chromedp.Flag("password-store", "basic"),
		chromedp.Flag("use-mock-keychain", true),
		chromedp.Flag("disable-infobars", true),
		chromedp.Flag("disable-automation", true),
		chromedp.UserAgent("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"),
	}

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	// Add comprehensive stealth script to mask automation
	err := chromedp.Run(ctx,
		chromedp.ActionFunc(func(ctx context.Context) error {
			_, exp, err := runtime.Evaluate(`
				// Remove webdriver property
				Object.defineProperty(navigator, 'webdriver', {
					get: () => undefined,
				});
				
				// Mock languages and plugins
				Object.defineProperty(navigator, 'languages', {
					get: () => ['en-US', 'en'],
				});
				
				Object.defineProperty(navigator, 'plugins', {
					get: () => [1, 2, 3, 4, 5],
				});
				
				// Override permissions API
				Object.defineProperty(navigator, 'permissions', {
					get: () => ({
						query: () => Promise.resolve({ state: 'granted' }),
					}),
				});
				
				// Mock chrome object
				window.chrome = {
					runtime: {},
					loadTimes: function() {},
					csi: function() {},
					app: {}
				};
				
				// Hide automation indicators
				Object.defineProperty(window, 'outerHeight', {
					get: () => window.innerHeight,
				});
				Object.defineProperty(window, 'outerWidth', {
					get: () => window.innerWidth,
				});
				
				// Mock missing properties for stealth
				Object.defineProperty(navigator, 'hardwareConcurrency', {
					get: () => 4,
				});
				
				Object.defineProperty(navigator, 'deviceMemory', {
					get: () => 8,
				});
			`).Do(ctx)
			if err != nil {
				return err
			}
			if exp != nil {
				return exp
			}
			return nil
		}),
	)
	
	if err != nil {
		return fmt.Errorf("failed to apply stealth script: %w", err)
	}

	// Login first
	if err := m.auth.Login(ctx); err != nil {
		return fmt.Errorf("authentication failed: %w", err)
	}

	// Get list of mind maps
	mindMaps, err := m.getMindMapsList(ctx)
	if err != nil {
		return fmt.Errorf("failed to get mind maps list: %w", err)
	}

	// Download each mind map
	for _, mindMap := range mindMaps {
		if err := m.downloadMindMap(ctx, mindMap); err != nil {
			fmt.Printf("Failed to download %s: %v\n", mindMap.Title, err)
			continue
		}
		fmt.Printf("Downloaded: %s\n", mindMap.Title)
	}

	return nil
}

type MindMap struct {
	ID    string
	Title string
	URL   string
}

func (m *MindMeisterDownloader) getMindMapsList(ctx context.Context) ([]MindMap, error) {
	var mindMaps []MindMap
	
	fmt.Println("🔍 Navigating to mind maps dashboard...")
	err := chromedp.Run(ctx,
		chromedp.Navigate("https://www.mindmeister.com/folders"),
		chromedp.Sleep(3*time.Second),
	)

	if err != nil {
		return nil, fmt.Errorf("failed to navigate to mind maps page: %w", err)
	}

	// Wait for maps to load and extract map information
	fmt.Println("📋 Extracting mind map information...")
	
	var mapLinks []string
	var mapTitles []string
	
	err = chromedp.Run(ctx,
		// Wait for mind map elements to be visible
		chromedp.WaitVisible(`[data-testid="mindmap-card"], .mindmap-item, .map-item, [href*="/maps/"]`, chromedp.ByQuery),
		chromedp.Sleep(2*time.Second),
		
		// Extract all links that contain "/maps/" (mind map links)
		chromedp.Evaluate(`
			Array.from(document.querySelectorAll('a[href*="/maps/"]')).map(a => a.href)
		`, &mapLinks),
		
		// Extract titles 
		chromedp.Evaluate(`
			Array.from(document.querySelectorAll('a[href*="/maps/"]')).map(a => 
				a.textContent || a.title || a.getAttribute('aria-label') || 'Untitled'
			)
		`, &mapTitles),
	)

	if err != nil {
		return nil, fmt.Errorf("failed to extract mind map information: %w", err)
	}

	fmt.Printf("🔍 Found %d map links\n", len(mapLinks))
	
	// Process the extracted links to get map IDs
	for i, link := range mapLinks {
		// Extract map ID from URL (e.g., https://www.mindmeister.com/maps/123456789 -> 123456789)
		if mapID := extractMapIDFromURL(link); mapID != "" {
			title := "Untitled"
			if i < len(mapTitles) && mapTitles[i] != "" {
				title = mapTitles[i]
			}
			
			mindMaps = append(mindMaps, MindMap{
				ID:    mapID,
				Title: title,
				URL:   link,
			})
		}
	}

	// Remove duplicates
	mindMaps = removeDuplicateMaps(mindMaps)
	
	fmt.Printf("📋 Processed %d unique mind maps\n", len(mindMaps))
	for _, m := range mindMaps {
		fmt.Printf("   - %s (ID: %s)\n", m.Title, m.ID)
	}
	
	return mindMaps, nil
}

// extractMapIDFromURL extracts the map ID from a MindMeister URL
func extractMapIDFromURL(url string) string {
	// Look for patterns like:
	// https://www.mindmeister.com/maps/123456789
	// https://www.mindmeister.com/123456789
	
	// Simple regex-like approach using string operations
	if idx := strings.Index(url, "/maps/"); idx != -1 {
		start := idx + 6 // len("/maps/")
		remaining := url[start:]
		
		// Find the end of the ID (next slash, question mark, or end of string)
		end := len(remaining)
		for i, c := range remaining {
			if c == '/' || c == '?' || c == '#' {
				end = i
				break
			}
		}
		
		return remaining[:end]
	}
	
	// Also check for direct ID patterns like /123456789
	parts := strings.Split(url, "/")
	for _, part := range parts {
		if len(part) > 5 && isNumeric(part) {
			return part
		}
	}
	
	return ""
}

// isNumeric checks if a string contains only digits
func isNumeric(s string) bool {
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return len(s) > 0
}

// removeDuplicateMaps removes duplicate maps based on ID
func removeDuplicateMaps(maps []MindMap) []MindMap {
	seen := make(map[string]bool)
	var result []MindMap
	
	for _, m := range maps {
		if !seen[m.ID] {
			seen[m.ID] = true
			result = append(result, m)
		}
	}
	
	return result
}

func (m *MindMeisterDownloader) downloadMindMap(ctx context.Context, mindMap MindMap) error {
	filename := filepath.Join(m.config.OutputDir, fmt.Sprintf("%s.xmind", mindMap.Title))

	// TODO: Implement the actual download logic
	// This might involve:
	// 1. Navigating to the mind map
	// 2. Finding the export/download option
	// 3. Selecting .xmind format
	// 4. Triggering the download

	fmt.Printf("Downloading %s to %s\n", mindMap.Title, filename)
	return nil
}
