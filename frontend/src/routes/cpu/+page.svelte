<script lang="ts">
    import Terminal from '../../components/Terminal.svelte';
</script>

<div class="terminal-page">
    <div class="page-header">
        <h1>CPU Monitor</h1>
        <p>System process and CPU usage (htop)</p>
    </div>
    <div class="terminal-wrapper">
        <Terminal height="600px" width="100%" defaultCommand="htop" />
    </div>
</div>

<style>
    .terminal-page {
        padding: 1rem;
        max-width: 1200px;
        margin: 0 auto;
    }
    .page-header {
        margin-bottom: 2rem;
    }
    .page-header h1 {
        color: #333;
        margin-bottom: 0.5rem;
    }
    .page-header p {
        color: #666;
        margin: 0;
    }
    .terminal-wrapper {
        margin-bottom: 2rem;
    }
</style> 