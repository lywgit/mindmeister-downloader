# Manual Map ID Collection

Since the API doesn't provide a "list maps" endpoint and web scraping triggers bot detection, 
here's a simple manual approach:

## Step 1: Get Your Map IDs Manually

1. **Open your browser** and go to https://www.mindmeister.com/folders
2. **Login normally** (no automation, no detection)
3. **Right-click** on each mind map and select "Inspect Element" 
4. **Look for the map ID** in the URL or data attributes (usually a long number like `3613199641`)
5. **Copy the map IDs** and add them to the list below

## Step 2: Add Your Map IDs

Edit this file and add your map IDs:

```
# MindMeister Map IDs

This file contains the map IDs extracted from dashboard_inspect.html.

## Complete list of 30 map IDs:
- 2419795556 (News)
- 2472837361 (CI Big O)
- 2481025989 (Skill Map)
- 2567698963 (2023)
- 2815591494 (OOP)
- 2933059358 (SQL)
- 3005708957 (敏捷開發（scrum）)
- 3134096684 (MLOps)
- 3529501802 (Domain-Driven Design 筆記)
- 3533635238 (My Misc.)
- 3533936137 (Domain Driven Design 讀後)
- 3535209499 (內在英雄)
- 3536588483 (Functional Programming 筆記)
- 3538098709 (Functional Programming 讀後)
- 3545061578 (rlbook 動手做深度強化學習)
- 3551056465 (SW Architecture)
- 3551057574 (CI Algorithm)
- 3551061560 (統計)
- 3551063168 (Design Pattern)
- 3551067270 (Predictive Modeling)
- 3551071633 (CI Overview)
- 3551072768 (DS interview)
- 3551080006 (思考框架)
- 3551084987 (提香行館管委會)
- 3569248624 (CI Q)
- 3569249630 (CI Data Structure)
- 3586457758 (system design)
- 3613199641 (leetcode)
- 3617574091 (Behavioral questions)
- 3661699624 (Network)

## Next steps:
1. Add MAP_IDS environment variable to .env file with comma-separated list
2. Run downloader with API-only mode using: `go run cmd/downloader/main.go`

Example .env addition:
```
MAP_IDS=2419795556,2472837361,2481025989,2567698963,2815591494,2933059358,3005708957,3134096684,3529501802,3533635238,3533936137,3535209499,3536588483,3538098709,3545061578,3551056465,3551057574,3551061560,3551063168,3551067270,3551071633,3551072768,3551080006,3551084987,3569248624,3569249630,3586457758,3613199641,3617574091,3661699624
```
```

## Step 3: Run the Downloader

The program will use these IDs to download via API (no browser needed!)

## Alternative: Find Map IDs in Browser

You can also find map IDs by:
1. Opening each mind map
2. Looking at the URL: `https://www.mindmeister.com/maps/123456789`
3. The number `123456789` is your map ID
