# Browser Extension Approach for Map ID Collection

If you want to automate map ID discovery, we could create a simple browser extension:

## Chrome Extension Code

### manifest.json
```json
{
  "manifest_version": 3,
  "name": "MindMeister Map ID Extractor",
  "version": "1.0",
  "permissions": ["activeTab"],
  "action": {
    "default_popup": "popup.html"
  },
  "content_scripts": [{
    "matches": ["https://www.mindmeister.com/*"],
    "js": ["content.js"]
  }]
}
```

### content.js
```javascript
// Extract map IDs from the current page
function extractMapIDs() {
  const mapIds = [];
  
  // Method 1: Look for data-id attributes
  document.querySelectorAll('[data-id]').forEach(el => {
    const id = el.getAttribute('data-id');
    if (id && /^\d+$/.test(id)) {
      mapIds.push(id);
    }
  });
  
  // Method 2: Look for map URLs
  document.querySelectorAll('a[href*="/maps/"]').forEach(link => {
    const match = link.href.match(/\/maps\/(\d+)/);
    if (match) {
      mapIds.push(match[1]);
    }
  });
  
  return [...new Set(mapIds)]; // Remove duplicates
}

// Send map IDs to popup
chrome.runtime.onMessage.addListener((request, sender, sendResponse) => {
  if (request.action === 'getMapIds') {
    sendResponse({mapIds: extractMapIDs()});
  }
});
```

### popup.html
```html
<!DOCTYPE html>
<html>
<head>
  <style>
    body { width: 300px; padding: 10px; }
    #mapIds { margin: 10px 0; }
    button { padding: 5px 10px; margin: 5px; }
  </style>
</head>
<body>
  <h3>MindMeister Map IDs</h3>
  <button id="extract">Extract Map IDs</button>
  <div id="mapIds"></div>
  <button id="copy">Copy to Clipboard</button>
  <script src="popup.js"></script>
</body>
</html>
```

This extension would run in your real browser session (no automation detection) and extract map IDs for you to use with the API.
