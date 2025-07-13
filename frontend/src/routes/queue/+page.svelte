<script lang="ts">
    // Queue page that embeds asyncmon in an iframe
</script>

<div class="queue-page">
    <div class="page-header">
        <h1>Queue Monitor</h1>
        <p>Redis queue management and monitoring</p>
    </div>
    
    <div class="iframe-container">
        <iframe 
            src="http://localhost:8080" 
            title="AsyncMon Queue Monitor"
            class="queue-iframe"
            frameborder="0"
        ></iframe>
    </div>
</div>

<style>
    .queue-page {
        padding: 1rem;
        height: calc(100vh - 75px - 2rem);
        display: flex;
        flex-direction: column;
    }
    
    .page-header {
        margin-bottom: 1rem;
    }
    
    .page-header h1 {
        color: #333;
        margin-bottom: 0.5rem;
    }
    
    .page-header p {
        color: #666;
        margin: 0;
    }
    
    .iframe-container {
        flex: 1;
        border-radius: 0.5rem;
        overflow: hidden;
        border: 1px solid #e0e0e0;
        background-color: #f8f9fa;
    }
    
    .queue-iframe {
        width: 100%;
        height: 100%;
        border: none;
    }
</style> 