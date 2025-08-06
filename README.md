# 🗺️ MindMeister Downloader

A simple tool to download your MindMeister mind maps using the official API.

## 🚀 Quick Start

### 1. Manual Map ID Extraction

Since MindMeister has bot detection, you'll need to manually extract your map IDs:

1. **Login to MindMeister** in your browser
2. **Go to your dashboard** where you can see all your maps
3. **Zoom out the browser** (Ctrl/Cmd + -) until all maps are visible on screen
4. **Open Developer Tools** (F12)
5. **Copy the table HTML** containing your maps
6. **Use our bookmarklet** or console script to extract map IDs

### 2. Get Your API Token

1. Visit https://www.mindmeister.com/api
2. Create a Personal Access Token
3. Select the `mindmeister.readonly` scope
4. Copy the token

### 3. Configure and Run

1. **Clone and setup:**
   ```bash
   git clone <repository>
   cd scrap_mindmeister
   cp .env.example .env
   ```

2. **Edit `.env` file:**
   ```bash
   MINDMEISTER_API_TOKEN=your_api_token_here
   MAP_IDS=1234567890,9876543210,1122334455
   OUTPUT_DIR=./downloads
   ```

3. **Download your maps:**
   ```bash
   go run cmd/downloader/main.go
   ```

## 📚 Map ID Extraction Methods

### Method 1: Bookmarklet (Recommended)
Open `bookmarklet.html` in your browser and drag the bookmarklet to your bookmarks bar.

### Method 2: Manual Console Script
See `JAVASCRIPT_EXTRACTOR.md` for step-by-step instructions.

### Method 3: HTML Parsing
Copy dashboard HTML and parse manually - see documentation files.

## 📋 Features

- ✅ Downloads maps in `.xmind` format
- ✅ Uses official MindMeister API (no web scraping)
- ✅ Batch download multiple maps
- ✅ Handles API rate limiting
- ✅ Clean, simple codebase

## 🔧 Requirements

- Go 1.21+
- MindMeister Personal subscription (required for .xmind export)
- Personal Access Token

## 📁 Project Structure

```
├── cmd/downloader/          # Main application
├── internal/
│   ├── api/                 # API client
│   └── config/              # Configuration
├── bookmarklet.html         # Map ID extraction tool
└── docs/                    # Documentation
```

## 🛠️ Troubleshooting

- **API Error 401**: Check your API token
- **API Error 403**: Ensure you have a Personal subscription
- **No maps downloaded**: Verify your MAP_IDS in .env file

## 📖 Documentation

- `MAP_ID_DISCOVERY.md` - How to find your map IDs
- `JAVASCRIPT_EXTRACTOR.md` - Browser console extraction
- `bookmarklet.html` - Interactive extraction tool
