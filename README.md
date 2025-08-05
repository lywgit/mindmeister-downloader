# MindMeister Downloader

Automatically download your mind maps from MindMeister as .xmind files.

## Setup

1. Clone the repository
2. Copy `.env.example` to `.env` and fill in your credentials
3. Install dependencies:
   ```bash
   go mod tidy
   ```

## Usage

```bash
go run cmd/downloader/main.go
```

## Configuration

Set the following environment variables in your `.env` file:

- `MINDMEISTER_EMAIL`: Your MindMeister email
- `MINDMEISTER_PASSWORD`: Your MindMeister password
- `OUTPUT_DIR`: Directory to save downloaded files (default: ./downloads)
- `HEADLESS`: Run browser in headless mode (default: true)

## Requirements

- Go 1.21+
- Chrome/Chromium browser installed

## Note

This tool uses web scraping with headless Chrome. Make sure you have the right to download your own mind maps and comply with MindMeister's terms of service.
