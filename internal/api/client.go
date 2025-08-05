package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"mindmeister-downloader/internal/config"
)

const (
	APIBaseURL = "https://www.mindmeister.com/api/v2"
)

type Client struct {
	config     *config.Config
	httpClient *http.Client
}

type Map struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type MapsResponse struct {
	Maps []Map `json:"maps"`
}

func NewClient(cfg *config.Config) *Client {
	return &Client{
		config: cfg,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) makeRequest(endpoint string) (*http.Response, error) {
	url := fmt.Sprintf("%s%s", APIBaseURL, endpoint)
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.config.APIToken))
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "MindMeister-Downloader/1.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	return resp, nil
}

func (c *Client) GetUserMaps() ([]Map, error) {
	fmt.Println("🔍 Fetching your mind maps from MindMeister API...")
	
	resp, err := c.makeRequest("/maps")
	if err != nil {
		return nil, fmt.Errorf("failed to get maps: %w", err)
	}
	defer resp.Body.Close()

	var mapsResp MapsResponse
	if err := json.NewDecoder(resp.Body).Decode(&mapsResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	fmt.Printf("📋 Found %d mind maps\n", len(mapsResp.Maps))
	return mapsResp.Maps, nil
}

func (c *Client) DownloadMapAsXMind(mapID, title string) error {
	fmt.Printf("⬇️  Downloading: %s\n", title)
	
	endpoint := fmt.Sprintf("/maps/%s.xmind", mapID)
	resp, err := c.makeRequest(endpoint)
	if err != nil {
		return fmt.Errorf("failed to download map %s: %w", title, err)
	}
	defer resp.Body.Close()

	// Create output directory if it doesn't exist
	if err := os.MkdirAll(c.config.OutputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Sanitize filename
	filename := fmt.Sprintf("%s.xmind", sanitizeFilename(title))
	filepath := filepath.Join(c.config.OutputDir, filename)

	// Create the file
	file, err := os.Create(filepath)
	if err != nil {
		return fmt.Errorf("failed to create file %s: %w", filepath, err)
	}
	defer file.Close()

	// Copy the response body to the file
	_, err = io.Copy(file, resp.Body)
	if err != nil {
		return fmt.Errorf("failed to write file %s: %w", filepath, err)
	}

	fmt.Printf("✅ Saved: %s\n", filepath)
	return nil
}

func (c *Client) DownloadAllMaps() error {
	maps, err := c.GetUserMaps()
	if err != nil {
		return err
	}

	if len(maps) == 0 {
		fmt.Println("📭 No mind maps found in your account")
		return nil
	}

	fmt.Printf("🚀 Starting download of %d mind maps...\n", len(maps))
	
	successCount := 0
	for i, m := range maps {
		fmt.Printf("\n[%d/%d] ", i+1, len(maps))
		
		if err := c.DownloadMapAsXMind(m.ID, m.Title); err != nil {
			fmt.Printf("❌ Failed to download '%s': %v\n", m.Title, err)
			continue
		}
		successCount++
		
		// Add a small delay to be respectful to the API
		time.Sleep(500 * time.Millisecond)
	}

	fmt.Printf("\n🎉 Download complete! %d/%d maps downloaded successfully\n", successCount, len(maps))
	return nil
}

// sanitizeFilename removes or replaces characters that are invalid in filenames
func sanitizeFilename(filename string) string {
	// Replace common problematic characters
	replacements := map[rune]string{
		'/':  "_",
		'\\': "_",
		':':  "_",
		'*':  "_",
		'?':  "_",
		'"':  "_",
		'<':  "_",
		'>':  "_",
		'|':  "_",
	}

	var result []rune
	for _, r := range filename {
		if replacement, exists := replacements[r]; exists {
			for _, newR := range replacement {
				result = append(result, newR)
			}
		} else {
			result = append(result, r)
		}
	}

	return string(result)
}
