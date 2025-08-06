# 🗺️ MindMeister Downloader

A simple tool to download your MindMeister mind maps using the official API.

## 🚀 Quick Start

### 1. Extract Your Map IDs

Since MindMeister has bot detection, you'll need to manually extract your map IDs:

1. **Login to MindMeister** in your browser
2. **Go to your dashboard** where you can see all your maps
3. **Zoom out the browser** (Ctrl/Cmd + -) until all maps are visible on screen
4. **Open Developer Tools** (F12) and go to the Console tab
5. **Copy and paste** the content of `extract_map_ids.js` into the console
6. **Press Enter** - the script will find your map IDs and copy them to clipboard

### 2. Get Your API Token

1. Visit https://www.mindmeister.com/api
2. Create a Personal Access Token
3. Select the `mindmeister.readonly` scope
4. Copy the token

### 3. Configure and Run

1. **Clone and setup:**
   ```bash
   git clone <repository>
   cd mindmeister-downloader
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

## � How to Extract Map IDs

Use the provided `extract_map_ids.js` script:

1. Open MindMeister dashboard in your browser
2. Zoom out to see all your maps
3. Open Developer Tools (F12) → Console tab  
4. Copy and paste the entire content of `extract_map_ids.js`
5. Press Enter - map IDs will be extracted and copied to clipboard
6. Paste the result into your `.env` file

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
├── extract_map_ids.js       # Map ID extraction script
└── downloads/               # Downloaded maps
```

## 🛠️ Troubleshooting

- **API Error 401**: Check your API token
- **API Error 403**: Ensure you have a Personal subscription  
- **No maps downloaded**: Verify your MAP_IDS in .env file
- **No map IDs found**: Make sure you're on the dashboard page and try zooming out to load all maps

## 📖 Files

- `extract_map_ids.js` - Browser console script to extract map IDs from dashboard
- `.env.example` - Configuration template
- `README.md` - This documentation
