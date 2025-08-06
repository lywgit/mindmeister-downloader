// Extract Map IDs from MindMeister Dashboard (IDs only - titles fetched via API)
// Run this script in your browser's developer console while on the MindMeister dashboard

(function() {
    console.log('� MindMeister Map ID Extractor');
    console.log('===============================');
    console.log('ℹ️  Map titles will be automatically fetched via API during download.');
    console.log('');
    
    const mapIds = new Set(); // Use Set to avoid duplicates
    
    // Method 1: Look for checkboxes with map IDs in name attribute
    const checkboxes = document.querySelectorAll('input[type="checkbox"][name]');
    checkboxes.forEach(checkbox => {
        const mapId = checkbox.getAttribute('name');
        if (mapId && /^\d{8,12}$/.test(mapId)) {
            mapIds.add(mapId);
        }
    });
    
    // Method 2: Look for links with /app/map/ pattern
    const mapLinks = document.querySelectorAll('a[href*="/app/map/"]');
    mapLinks.forEach(link => {
        const href = link.getAttribute('href');
        const match = href.match(/\/app\/map\/(\d+)/);
        if (match) {
            mapIds.add(match[1]);
        }
    });
    
    // Method 3: Look for elements with data-testid="map-row" (table rows)
    const mapRows = document.querySelectorAll('[data-testid="map-row"]');
    mapRows.forEach(row => {
        // Find map ID from checkbox in this row
        const checkbox = row.querySelector('input[type="checkbox"][name]');
        if (checkbox) {
            const mapId = checkbox.getAttribute('name');
            if (mapId && /^\d{8,12}$/.test(mapId)) {
                mapIds.add(mapId);
            }
        }
        
        // Also check for links in this row
        const link = row.querySelector('a[href*="/app/map/"]');
        if (link) {
            const href = link.getAttribute('href');
            const match = href.match(/\/app\/map\/(\d+)/);
            if (match) {
                mapIds.add(match[1]);
            }
        }
    });
    
    // Convert to array and sort
    const mapsArray = Array.from(mapIds).sort((a, b) => a.localeCompare(b));
    
    if (mapsArray.length > 0) {
        console.log(`✅ Found ${mapsArray.length} map IDs:`);
        console.log('');
        
        mapsArray.forEach((id, index) => {
            console.log(`   ${index + 1}. ID: ${id}`);
        });
        
        const mapIdsString = mapsArray.join(',');
        
        console.log('');
        console.log('📋 Add this to your .env file:');
        console.log(`MAP_IDS=${mapIdsString}`);
        console.log('');
        console.log(' Summary:');
        console.log(`   Maps found: ${mapsArray.length}`);
        console.log('   Map titles will be automatically fetched from the MindMeister API during download.');
        
        // Copy to clipboard if possible
        try {
            navigator.clipboard.writeText(mapIdsString).then(() => {
                console.log('✅ Map IDs copied to clipboard!');
            }).catch(() => {
                console.log('ℹ️  Could not copy to clipboard automatically. Please copy the MAP_IDS line manually.');
            });
        } catch (e) {
            console.log('ℹ️  Could not copy to clipboard automatically. Please copy the MAP_IDS line manually.');
        }
    } else {
        console.log('❌ No map IDs found. Make sure you are on the MindMeister dashboard page with your maps visible.');
        console.log('💡 Try zooming out (Ctrl/Cmd + -) to make sure all maps are loaded on the page.');
    }
})();
