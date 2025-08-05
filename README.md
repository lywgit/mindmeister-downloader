# MindMeister Downloader

Automatically download your mind maps from MindMeister as .xmind files.

## Two Approaches Available

### 🔗 API Access (Recommended)
- ✅ More reliable and faster
- ✅ No CAPTCHA issues
- ✅ Direct .xmind downloads
- ⚠️ Requires Personal subscription for .xmind export
- ⚠️ Requires API token setup

### 🌐 Web Scraping (Fallback)
- ⚠️ May encounter CAPTCHAs
- ⚠️ Requires manual intervention sometimes
- ✅ Works with any subscription level
- ✅ No API token needed

## Setup

1. Clone the repository
2. Copy `.env.example` to `.env` and configure your settings
3. Install dependencies:
   ```bash
   go mod tidy
   ```

## API Setup (Recommended)

1. Go to [https://www.mindmeister.com/api](https://www.mindmeister.com/api)
2. Create a Personal Access Token
3. Select the `mindmeister.readonly` scope
4. Copy the token to your `.env` file:
   ```bash
   MINDMEISTER_API_TOKEN=your-actual-token-here
   USE_API=true
   ```
5. Ensure you have a Personal subscription (required for .xmind export)

## Web Scraping Setup

Configure your login credentials in `.env`:
```bash
MINDMEISTER_EMAIL=your-email@example.com
GOOGLE_SIGNIN=true  # if you use Google sign-in
USE_API=false
HEADLESS=false  # recommended for manual CAPTCHA solving
```

## Usage

```bash
go run cmd/downloader/main.go
```

## Configuration

Set the following environment variables in your `.env` file:

### API Mode
- `USE_API=true`
- `MINDMEISTER_API_TOKEN`: Your personal access token

### Web Scraping Mode  
- `USE_API=false`
- `MINDMEISTER_EMAIL`: Your MindMeister email
- `MINDMEISTER_PASSWORD`: Your password (if not using Google sign-in)
- `GOOGLE_SIGNIN`: Set to true if you use "Sign in with Google"
- `HEADLESS`: Run browser in headless mode (set to false for manual intervention)

### General
- `OUTPUT_DIR`: Directory to save downloaded files (default: ./downloads)

## Requirements

- Go 1.21+
- For web scraping: Chrome/Chromium browser installed
- For API: Personal subscription for .xmind export

## Troubleshooting

- **API Issues**: Check `MINDMEISTER_API_TOKEN` is correct and you have a Personal subscription
- **Web Scraping Issues**: See `CAPTCHA_TROUBLESHOOTING.md`
- **General**: Ensure stable internet connection

## Note

This tool respects MindMeister's terms of service. Make sure you have the right to download your own mind maps. API access is the recommended approach as it's more reliable and officially supported.
