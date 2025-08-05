# MindMeister Downloader Requirements

## Objective
Automatically download mind maps as .xmind files from MindMeister website

## Core Features
- [x] Project structure setup
- [x] Authentication with MindMeister account
- [ ] List available mind maps
- [ ] Download selected mind maps as .xmind format
- [ ] Handle multiple downloads
- [ ] Error handling and retry logic

## Technical Requirements
- Language: Go
- Authentication: Web scraping with chromedp
- Output format: .xmind files
- Configuration: Environment variables for credentials
- Dependencies: chromedp for browser automation, godotenv for config

## Implementation Status
- [x] Basic project structure
- [x] Configuration management
- [x] Authentication framework
- [ ] Mind map listing (needs implementation)
- [ ] Download logic (needs implementation)
- [ ] .xmind file handling

## Next Steps
1. Implement mind map listing scraping logic
2. Implement download functionality
3. Add proper error handling and retries
4. Test with actual MindMeister account
