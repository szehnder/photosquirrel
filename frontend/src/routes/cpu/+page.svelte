<script lang="ts">
    import { onMount } from 'svelte';
    import Terminal from '../../components/Terminal.svelte';
    import { CheckCPUMonitoringAvailability, GetRecommendedCPUCommand } from '../../../wailsjs/go/app/App.js';

    let cpuCommand = '';
    let cpuDescription = '';
    let loading = true;
    let error = '';
    let availableTools: Record<string, boolean> = {};

    onMount(async () => {
        try {
            console.log('CPU page: Starting onMount');

            // Check what CPU monitoring tools are available
            console.log('CPU page: Calling CheckCPUMonitoringAvailability');
            availableTools = await CheckCPUMonitoringAvailability();
            console.log('CPU page: availableTools =', availableTools);

            // Get the recommended command
            console.log('CPU page: Calling GetRecommendedCPUCommand');
            const result = await GetRecommendedCPUCommand();
            console.log('CPU page: GetRecommendedCPUCommand raw result =', result, 'type =', typeof result);

            // In Wails, Go functions with multiple returns only send the first non-error value
            // So GetRecommendedCPUCommand() only returns the command string, not the description
            cpuCommand = result;
            console.log('CPU page: assigned cpuCommand =', cpuCommand);

            // Set description based on the command
            if (cpuCommand === 'htop') {
                cpuDescription = "Interactive process viewer with colors and graphs";
            } else if (cpuCommand === 'top') {
                cpuDescription = "Basic process information (built-in)";
            } else {
                cpuDescription = "CPU monitoring tool";
            }

            console.log('CPU page: Final state - cpuCommand =', cpuCommand, 'cpuDescription =', cpuDescription);
        } catch (err) {
            console.error('CPU monitoring error:', err);
            error = err instanceof Error ? err.message : 'Unknown error occurred';
        } finally {
            loading = false;
            console.log('CPU page: onMount completed, loading =', loading);
        }
    });

    function getInstallInstructions(): string[] {
        const instructions: string[] = [];

        if (!availableTools['htop']) {
            instructions.push('htop (recommended): sudo apt install htop  # or  brew install htop');
        }
        if (!availableTools['top'] && !availableTools['htop']) {
            instructions.push('top: Should be available by default on most systems');
        }

        return instructions;
    }
</script>

<div class="terminal-page">
    <div class="page-header">
        <h1>System Performance</h1>
        {#if loading}
            <p>Checking available CPU monitoring tools...</p>
        {:else if error}
            <p class="error-text">⚠️ No CPU monitoring tools available</p>
        {:else}
            <p>📊 {cpuDescription}</p>
        {/if}
    </div>

    {#if loading}
        <div class="loading-container">
            <div class="loading-spinner"></div>
            <p>Detecting CPU monitoring capabilities...</p>
        </div>
    {:else if error}
        <div class="error-container">
            <h3>🔧 CPU Monitoring Setup Required</h3>
            <p>No CPU monitoring tools were found on your system. To enable CPU monitoring, install one of these tools:</p>

            <div class="install-instructions">
                <h4>📦 Installation Options:</h4>
                <ul>
                    {#each getInstallInstructions() as instruction}
                        <li><code>{instruction}</code></li>
                    {/each}
                </ul>
            </div>

            <div class="tool-info">
                <h4>🔍 Tool Information:</h4>
                <ul>
                    <li><strong>htop</strong> - Best option: Interactive process viewer with colors, graphs, and better navigation</li>
                    <li><strong>top</strong> - Basic option: Built-in process information tool available on most systems</li>
                </ul>
            </div>

            <div class="alternative-info">
                <h4>💡 Alternative Monitoring:</h4>
                <p>You can also monitor system performance through:</p>
                <ul>
                    <li>System monitor applications (Activity Monitor on macOS, Task Manager on Windows)</li>
                    <li>Command line: <code>ps aux</code> to see running processes</li>
                    <li>System load: <code>uptime</code> or <code>w</code> commands</li>
                </ul>
            </div>
        </div>
    {:else}
        <div class="terminal-wrapper">
            {#if cpuCommand}
                <p>Debug: About to create Terminal with command: "{cpuCommand}"</p>
                <Terminal height="600px" width="100%" defaultCommand={cpuCommand} />
            {:else}
                <p>Debug: No cpuCommand available yet</p>
            {/if}
        </div>

        <div class="status-info">
            <h4>✅ Available CPU Monitoring Tools:</h4>
            <ul class="tool-status">
                {#each Object.entries(availableTools) as [tool, available]}
                    <li class:available class:unavailable={!available}>
                        {available ? '✅' : '❌'} {tool}
                    </li>
                {/each}
            </ul>
        </div>
    {/if}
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
    .error-text {
        color: #e74c3c !important;
        font-weight: 600;
    }
    .terminal-wrapper {
        margin-bottom: 2rem;
    }

    .loading-container {
        display: flex;
        flex-direction: column;
        align-items: center;
        padding: 3rem;
        gap: 1rem;
    }

    .loading-spinner {
        width: 40px;
        height: 40px;
        border: 3px solid #f3f3f3;
        border-top: 3px solid #8a2be2;
        border-radius: 50%;
        animation: spin 1s linear infinite;
    }

    @keyframes spin {
        0% { transform: rotate(0deg); }
        100% { transform: rotate(360deg); }
    }

    .error-container {
        background: linear-gradient(135deg, #fff8f0, #fef3e2);
        border: 1px solid #f39c12;
        border-radius: 0.75rem;
        padding: 2rem;
        margin: 1rem 0;
    }

    .error-container h3 {
        color: #d68910;
        margin-bottom: 1rem;
        font-size: 1.2rem;
    }

    .install-instructions, .tool-info, .alternative-info {
        margin: 1.5rem 0;
        padding: 1rem;
        background: rgba(255, 255, 255, 0.7);
        border-radius: 0.5rem;
        border-left: 4px solid #3498db;
    }

    .install-instructions h4, .tool-info h4, .alternative-info h4 {
        color: #2c3e50;
        margin-bottom: 0.75rem;
        font-size: 1rem;
    }

    .install-instructions code, .alternative-info code {
        background: #2c3e50;
        color: #ecf0f1;
        padding: 0.25rem 0.5rem;
        border-radius: 0.25rem;
        font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
        font-size: 0.9rem;
    }

    .install-instructions ul, .tool-info ul, .alternative-info ul {
        margin: 0.5rem 0;
        padding-left: 1.5rem;
    }

    .install-instructions li, .tool-info li, .alternative-info li {
        margin-bottom: 0.5rem;
        line-height: 1.6;
    }

    .status-info {
        background: linear-gradient(135deg, #f0f8ff, #e6f3ff);
        border: 1px solid #3498db;
        border-radius: 0.75rem;
        padding: 1.5rem;
        margin-top: 2rem;
    }

    .status-info h4 {
        color: #2980b9;
        margin-bottom: 1rem;
    }

    .tool-status {
        list-style: none;
        padding: 0;
        display: grid;
        grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
        gap: 0.5rem;
    }

    .tool-status li {
        padding: 0.5rem;
        border-radius: 0.25rem;
        font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
        font-size: 0.9rem;
    }

    .tool-status li.available {
        background: #d5f4e6;
        color: #27ae60;
    }

    .tool-status li.unavailable {
        background: #fdeaea;
        color: #e74c3c;
    }

    /* Dark theme support */
    :global(.dark-theme) .error-container {
        background: linear-gradient(135deg, #2c1810, #3d2317);
        border-color: #f39c12;
    }

    :global(.dark-theme) .install-instructions,
    :global(.dark-theme) .tool-info,
    :global(.dark-theme) .alternative-info {
        background: rgba(0, 0, 0, 0.3);
        border-left-color: #3498db;
    }

    :global(.dark-theme) .status-info {
        background: linear-gradient(135deg, #1a1a2e, #16213e);
        border-color: #3498db;
    }

    :global(.dark-theme) .tool-status li.available {
        background: #1e3a2e;
        color: #58d68d;
    }

    :global(.dark-theme) .tool-status li.unavailable {
        background: #3c1a1a;
        color: #ec7063;
    }
</style> 