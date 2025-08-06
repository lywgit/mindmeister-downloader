# How to Find Your MindMeister Map IDs

Since Cloudflare is blocking automation, here are manual ways to get your map IDs:

## Method 1: Browser Developer Tools

1. **Open MindMeister** in your regular browser
2. **Go to your Dashboard** where you see all your maps
3. **Right-click** on any map → **Inspect Element**
4. **Look for the map ID** in the HTML:
   - Look for `data-id="3613199641"` 
   - Or `href="/map/3613199641"`
   - Or in URLs like `mindmeister.com/maps/3613199641`

## Method 2: URL Method

1. **Click on any mind map** to open it
2. **Look at the URL** in your browser address bar
3. **Extract the number** from URLs like:
   - `https://www.mindmeister.com/maps/3613199641/my-map-name`
   - The number `3613199641` is your map ID

## Method 3: Browser Network Tab

1. **Open Developer Tools** (F12)
2. **Go to Network tab**
3. **Refresh your dashboard**
4. **Look for API calls** to find map IDs in the responses

## Method 4: Export/Share Links

1. **Right-click on a map** → **Share**
2. **Copy the sharing link**
3. **Extract the ID** from the URL

## How to Add Map IDs to the Tool

Once you have the IDs, add them to your `.env` file:

```bash
# Add your map IDs here (comma-separated)
MAP_IDS=3613199641,1234567890,9876543210
```

## Test with Known Working ID

You already have one working ID: `3613199641`
Let's test the API-only approach with this ID first.
