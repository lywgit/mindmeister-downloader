// MindMeister Map ID Extractor
// Run this script in your browser's developer console while on the MindMeister dashboard

(function() {
    console.log('🗺️ MindMeister Map ID Extractor');
    console.log('================================');
    
    // Look for map links and data attributes
    const mapLinks = document.querySelectorAll('a[href*="/map/"], [data-map-id], [data-id*="map"]');
    const mapIds = new Set();
    
    // Extract IDs from href attributes
    mapLinks.forEach(link => {
        const href = link.getAttribute('href');
        if (href && href.includes('/map/')) {
            const match = href.match(/\/map\/(\d+)/);
            if (match) {
                mapIds.add(match[1]);
            }
        }
        
        // Extract from data attributes
        const dataMapId = link.getAttribute('data-map-id');
        if (dataMapId) {
            mapIds.add(dataMapId);
        }
        
        // Extract from other possible data attributes
        const dataId = link.getAttribute('data-id');
        if (dataId && /^\d+$/.test(dataId)) {
            mapIds.add(dataId);
        }
    });
    
    // Look for any numeric IDs in the page content that look like map IDs
    const pageText = document.body.innerText;
    const numericMatches = pageText.match(/\b\d{8,12}\b/g);
    if (numericMatches) {
        numericMatches.forEach(id => {
            if (id.length >= 8) { // MindMeister map IDs are typically 10+ digits
                mapIds.add(id);
            }
        });
    }
    
    const mapIdArray = Array.from(mapIds);
    
    if (mapIdArray.length > 0) {
        console.log(`✅ Found ${mapIdArray.length} potential map IDs:`);
        mapIdArray.forEach((id, index) => {
            console.log(`   ${index + 1}. ${id}`);
        });
        
        const mapIdsString = mapIdArray.join(',');
        console.log('\n📋 Copy this to your .env file:');
        console.log(`MAP_IDS=${mapIdsString}`);
        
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
