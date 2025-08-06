# JavaScript Bookmarklet for Map ID Extraction

After you manually log into MindMeister, you can use this JavaScript bookmarklet to automatically extract all your map IDs.

## How to Use:

1. **Manually log into MindMeister** in your browser
2. **Go to your dashboard** where you see all your maps
3. **Paste this JavaScript code** in your browser's console (F12 → Console tab)
4. **Copy the results** and add them to your `.env` file

## JavaScript Code to Run in Browser Console:

```javascript
// MindMeister Map ID Extractor
(function() {
    console.log('🔍 Extracting MindMeister Map IDs...');
    
    const mapIds = [];
    const mapTitles = {};
    
    // Method 1: Look for map links in the dashboard
    document.querySelectorAll('a[href*="/maps/"]').forEach(link => {
        const match = link.href.match(/\/maps\/(\d+)/);
        if (match) {
            const id = match[1];
            const title = link.textContent.trim() || link.title || `Map_${id}`;
            mapIds.push(id);
            mapTitles[id] = title;
        }
    });
    
    // Method 2: Look for data attributes
    document.querySelectorAll('[data-map-id]').forEach(el => {
        const id = el.getAttribute('data-map-id');
        if (id && /^\d+$/.test(id)) {
            mapIds.push(id);
            if (!mapTitles[id]) {
                mapTitles[id] = `Map_${id}`;
            }
        }
    });
    
    // Method 3: Look for any element with data-id that looks like a map ID
    document.querySelectorAll('[data-id]').forEach(el => {
        const id = el.getAttribute('data-id');
        if (id && /^\d{10,}$/.test(id)) { // Map IDs are usually 10+ digits
            mapIds.push(id);
            if (!mapTitles[id]) {
                mapTitles[id] = `Map_${id}`;
            }
        }
    });
    
    // Remove duplicates
    const uniqueIds = [...new Set(mapIds)];
    
    console.log(`✅ Found ${uniqueIds.length} maps:`);
    
    // Display results
    uniqueIds.forEach(id => {
        console.log(`   - ${mapTitles[id]} (ID: ${id})`);
    });
    
    // Create the MAP_IDS string for .env file
    const mapIdsString = uniqueIds.join(',');
    console.log('\n📋 Copy this line to your .env file:');
    console.log(`MAP_IDS=${mapIdsString}`);
    
    // Try to copy to clipboard (if browser allows)
    try {
        navigator.clipboard.writeText(`MAP_IDS=${mapIdsString}`).then(() => {
            console.log('✅ Copied to clipboard!');
        });
    } catch (e) {
        console.log('ℹ️  Manual copy required (clipboard access denied)');
    }
    
    return uniqueIds;
})();
```

## Alternative: Save as Bookmarklet

1. **Create a new bookmark** in your browser
2. **Set the URL to:**
```javascript
javascript:(function(){const mapIds=[];const mapTitles={};document.querySelectorAll('a[href*="/maps/"]').forEach(link=>{const match=link.href.match(/\/maps\/(\d+)/);if(match){const id=match[1];const title=link.textContent.trim()||link.title||`Map_${id}`;mapIds.push(id);mapTitles[id]=title;}});document.querySelectorAll('[data-map-id]').forEach(el=>{const id=el.getAttribute('data-map-id');if(id&&/^\d+$/.test(id)){mapIds.push(id);if(!mapTitles[id]){mapTitles[id]=`Map_${id}`;}}});document.querySelectorAll('[data-id]').forEach(el=>{const id=el.getAttribute('data-id');if(id&&/^\d{10,}$/.test(id)){mapIds.push(id);if(!mapTitles[id]){mapTitles[id]=`Map_${id}`;}}});const uniqueIds=[...new Set(mapIds)];console.log(`Found ${uniqueIds.length} maps:`);uniqueIds.forEach(id=>{console.log(`   - ${mapTitles[id]} (ID: ${id})`);});const mapIdsString=uniqueIds.join(',');console.log(`MAP_IDS=${mapIdsString}`);try{navigator.clipboard.writeText(`MAP_IDS=${mapIdsString}`).then(()=>{alert('Map IDs copied to clipboard!');});}catch(e){alert(`Found ${uniqueIds.length} maps. Check console for MAP_IDS string.`);}return uniqueIds;})();
```

3. **Click the bookmarklet** when you're on your MindMeister dashboard

## Steps:

1. **Log into MindMeister** manually (no automation = no detection!)
2. **Go to your dashboard**
3. **Run the JavaScript** (either in console or as bookmarklet)
4. **Copy the MAP_IDS** line to your `.env` file
5. **Run the Go tool** with API-only mode

This approach gives you the best of both worlds:
- ✅ No bot detection (you're using a real browser session)
- ✅ Automated extraction (JavaScript does the tedious work)
- ✅ Works with the reliable API downloads
