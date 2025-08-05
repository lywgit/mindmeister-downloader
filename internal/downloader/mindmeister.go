package downloader

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"mindmeister-downloader/internal/auth"
	"mindmeister-downloader/internal/config"

	"github.com/chromedp/chromedp"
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
	// Create output directory
	if err := os.MkdirAll(m.config.OutputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Setup Chrome context
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", m.config.Headless),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-gpu", true),
	)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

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

	err := chromedp.Run(ctx,
		chromedp.Navigate("https://www.mindmeister.com/folders"),
		chromedp.WaitVisible(`.mindmap-item`, chromedp.ByQuery),
		chromedp.Sleep(2*time.Second),
	)

	if err != nil {
		return nil, fmt.Errorf("failed to navigate to mind maps page: %w", err)
	}

	// TODO: Extract mind map links and titles from the page
	// This is a placeholder - you'll need to implement the actual scraping logic

	return mindMaps, nil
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
