# MindMeister Downloader

A simple tool to download your MindMeister mind maps using the official API. You need Go to run the tool.

## Background

If you have a personal subscription to MindMeister, you may find yourself wanting to export many of your mind maps for backup, migration, or other use. However, MindMeister only provides manual export functionality for individual maps in personal subscriptions - batch export is only available for business subscriptions.

This repository provides a solution that allows you to:
- Download multiple mind maps programmatically using their map IDs
- Export formats include MindMeister, FreeMind, XMind, MindManager ans specified in the MindMeister's [/maps/{id} as file API](https://developers.mindmeister.com/reference/maps-as-file)
- The tool automatically fetch map titles from the [/maps/{id} API](https://developers.mindmeister.com/reference/maps) to name the downloaded files

**Note:** Since MindMeister's API doesn't provide an endpoint to retrieve a list of all your maps, you'll need to collect them manually or extract the map IDs using the browser-based script provided in this repository.

## Quick Start

### 1. Extract Your Map IDs

A map ID is the last part of your map's URL, e.g., `https://www.mindmeister.com/app/map/1234567890` -> ID = `1234567890`. Since MindMeister has bot detection and I failed to automate the process, you may need to manually collect them or extract them with the helper js script provided in this repo:

1. **Login to MindMeister** in your browser
2. **Go to your dashboard** where you can see all your maps
3. **Zoom out the browser** (Ctrl/Cmd + -) until all maps are visible on screen
4. **Open Developer Tools** (F12) and go to the Console tab
5. **Copy and paste** the content of `extract_map_ids.js` into the console
6. **Press Enter** - the script will find your map IDs and copy them to clipboard

![Map ID Extraction Example](assets/extract_map_ids_screenshot.png)

The script will display all found map IDs and provide the MAP_IDS line to copy into your .env file. If clipboard access fails, simply copy the highlighted MAP_IDS line manually.

### 2. Get Your API Token

1. Visit https://www.mindmeister.com/api
2. Create a Personal Access Token
3. Select the `mindmeister.readonly` scope
4. Copy the token

![API Personal Access Token Example](assets/personal_access_token_screenshot.png)

### 3. Configure and Run Download

1. **Clone and setup:**
   ```bash
   git clone <repository>
   cd mindmeister-downloader
   cp .env.example .env
   ```

2. **Edit `.env` file:**
   ```bash
   MINDMEISTER_API_TOKEN=your_api_token_here
   MAP_IDS=1234567890,9876543210,1122334455 # your map IDs here
   OUTPUT_DIR=./downloads
   OUTPUT_FORMAT=xmind
   ```

3. **Download your maps:**
   ```bash
   go run cmd/downloader/main.go
   ```

## Output Formats

The downloader supports multiple export formats via the `OUTPUT_FORMAT` environment variable:

- `mind` - MindMeister format
- `mm` - FreeMind format
- `xmind` - XMind format (default of this tool)
- (`mmind`) - MindManager format 
   - According to MindMeister's API document this should be supported but I got an error in my test

**Note:** Format availability may depend on your MindMeister subscription level. If a format is not available, you'll receive a 406 Not Acceptable error.


## Features

- Batch download multiple maps
- Uses official MindMeister API (no web scraping)
- Support multiple formats (`.mind`, `.mm`, `.xmind`)
- Automatically fetches map titles from API

## Requirements

- Go 1.21+
- MindMeister Personal subscription (required for API permission)
- Personal Access Token

## Project Structure

```
├── cmd/downloader/          # Main application
├── internal/
│   ├── api/                 # API client
│   └── config/              # Configuration
├── extract_map_ids.js       # Map ID extraction script
└── downloads/               # Downloaded maps
```

## Troubleshooting

- **API Error 401**: Check your API token
- **API Error 403**: Ensure you have a Personal subscription  
- **API Error 406**: The requested format may not be available with your subscription
- **No maps downloaded**: Verify your MAP_IDS in .env file
- **No map IDs found**: Make sure you're on the dashboard page and try zooming out to load all maps

## Files

- `extract_map_ids.js` - Browser console script to extract map IDs from dashboard
- `.env.example` - Configuration template


## Developer Note

This repository is mostly written by Github Copilot in Agent mode with Claude sonnet 4 model under my instructions.  
