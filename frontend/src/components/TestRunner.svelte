<script lang="ts">
    import { onMount } from 'svelte';
    import { testState, uiTestRunner, type TestResult, type TestStep } from '$lib/test-runner';
    import { GetTestSpecs, IsTestMode, RunTestSpec, GetTestState } from '$lib/wailsjs/go/testing/TestRunner';

    let isVisible = false;
    let testSpecs: string[] = [];
    let selectedSpec = '';
    let results: TestResult[] = [];
    let isExpanded = true;
    let showResults = false;
    let errorDetails: string = '';

    // Auto-refresh test state
    let stateInterval: NodeJS.Timeout;

    onMount(async () => {
        try {
            const testMode = await IsTestMode();
            if (testMode) {
                isVisible = true;
                await loadTestSpecs();

                // Start polling test state
                stateInterval = setInterval(updateTestState, 500);
            }
        } catch (error) {
            console.error('Failed to initialize test runner:', error);
        }

        return () => {
            if (stateInterval) {
                clearInterval(stateInterval);
            }
        };
    });

    async function loadTestSpecs() {
        try {
            testSpecs = await GetTestSpecs();
        } catch (error) {
            console.error('Failed to load test specs:', error);
        }
    }

    async function updateTestState() {
        try {
            const state = await GetTestState();
            testState.update(s => ({
                ...s,
                isTestMode: state.is_test_mode,
                isRunning: state.is_running,
                currentTest: state.current_test,
                currentStep: state.current_step,
                progress: state.progress,
                total: state.total
            }));
        } catch (error) {
            // Silently handle polling errors
        }
    }

    async function runTest() {
        if (!selectedSpec) return;

        try {
            testState.update(state => ({ ...state, isRunning: true }));
            results = [];
            errorDetails = '';
            showResults = true;

            // Start the test
            await RunTestSpec(selectedSpec);

            // Get final results
            // Note: In a full implementation, we'd get detailed step results
            results = [{
                name: selectedSpec,
                success: true,
                timestamp: new Date().toISOString(),
                duration: 0
            }];

        } catch (error) {
            console.error('Test failed:', error);
            errorDetails = error instanceof Error ? error.message : String(error);

            results = [{
                name: selectedSpec,
                success: false,
                error: errorDetails,
                timestamp: new Date().toISOString(),
                duration: 0
            }];
        } finally {
            testState.update(state => ({ ...state, isRunning: false }));
        }
    }

    function toggleExpanded() {
        isExpanded = !isExpanded;
    }

    function clearResults() {
        results = [];
        showResults = false;
        errorDetails = '';
    }

    // Keyboard shortcuts
    function handleKeydown(event: KeyboardEvent) {
        if (event.ctrlKey && event.altKey && event.key === 't') {
            isVisible = !isVisible;
            event.preventDefault();
        }
    }
</script>

<svelte:window on:keydown={handleKeydown} />

{#if isVisible}
<div class="test-overlay" class:running={$testState.isRunning} class:collapsed={!isExpanded}>
    <div class="test-header" on:click={toggleExpanded}>
        <h3>🧪 Test Runner</h3>
        <button class="toggle-btn" type="button">
            {isExpanded ? '−' : '+'}
        </button>
    </div>

    {#if isExpanded}
    <div class="test-content">
        <div class="test-controls">
            <select bind:value={selectedSpec} disabled={$testState.isRunning}>
                <option value="">Select test spec...</option>
                {#each testSpecs as spec}
                    <option value={spec}>{spec}</option>
                {/each}
            </select>

            <div class="button-group">
                <button
                    on:click={runTest}
                    disabled={!selectedSpec || $testState.isRunning}
                    class="run-btn"
                >
                    {$testState.isRunning ? 'Running...' : 'Run Test'}
                </button>

                <button on:click={clearResults} disabled={$testState.isRunning} class="clear-btn">
                    Clear
                </button>
            </div>
        </div>

        {#if $testState.currentTest}
        <div class="current-test">
            <div class="test-info">
                <strong>Test:</strong> {$testState.currentTest}
            </div>
            {#if $testState.currentStep}
            <div class="step-info">
                <strong>Step:</strong> {$testState.currentStep}
            </div>
            {/if}
            {#if $testState.total > 0}
            <div class="progress-info">
                <strong>Progress:</strong> {$testState.progress}/{$testState.total}
                <div class="progress-bar">
                    <div
                        class="progress-fill"
                        style="width: {($testState.progress / $testState.total) * 100}%"
                    ></div>
                </div>
            </div>
            {/if}
        </div>
        {/if}

        {#if showResults && results.length > 0}
        <div class="test-results">
            <h4>Results</h4>
            {#each results as result}
                <div class="result-item" class:success={result.success} class:failed={!result.success}>
                    <span class="result-icon">{result.success ? '✅' : '❌'}</span>
                    <span class="result-name">{result.name}</span>

                    {#if result.error}
                        <details class="error-details">
                            <summary>Error Details</summary>
                            <pre>{result.error}</pre>
                        </details>
                    {/if}

                    {#if result.duration > 0}
                        <span class="duration">{result.duration}ms</span>
                    {/if}
                </div>
            {/each}
        </div>
        {/if}

        <div class="test-footer">
            <small>Ctrl+Alt+T to toggle | Test Mode Active</small>
        </div>
    </div>
    {/if}
</div>
{/if}

<style>
    .test-overlay {
        position: fixed;
        top: 10px;
        right: 10px;
        width: 320px;
        background: rgba(0, 0, 0, 0.95);
        color: white;
        border-radius: 8px;
        border: 1px solid #333;
        z-index: 10000;
        font-size: 12px;
        font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
        box-shadow: 0 4px 12px rgba(0, 0, 0, 0.5);
    }

    .test-overlay.running {
        border: 2px solid #00ff00;
        box-shadow: 0 0 15px rgba(0, 255, 0, 0.3);
    }

    .test-overlay.collapsed {
        width: 150px;
    }

    .test-header {
        display: flex;
        justify-content: space-between;
        align-items: center;
        padding: 12px 16px;
        background: rgba(255, 255, 255, 0.1);
        border-radius: 8px 8px 0 0;
        cursor: pointer;
        user-select: none;
    }

    .test-header h3 {
        margin: 0;
        font-size: 14px;
        font-weight: bold;
    }

    .toggle-btn {
        background: none;
        border: none;
        color: white;
        font-size: 16px;
        cursor: pointer;
        padding: 0;
        width: 20px;
        height: 20px;
        display: flex;
        align-items: center;
        justify-content: center;
    }

    .test-content {
        padding: 16px;
    }

    .test-controls {
        display: flex;
        flex-direction: column;
        gap: 12px;
        margin-bottom: 16px;
    }

    .test-controls select {
        background: rgba(255, 255, 255, 0.1);
        border: 1px solid #555;
        color: white;
        padding: 8px;
        border-radius: 4px;
        font-size: 12px;
    }

    .test-controls select:disabled {
        opacity: 0.5;
        cursor: not-allowed;
    }

    .button-group {
        display: flex;
        gap: 8px;
    }

    .run-btn, .clear-btn {
        flex: 1;
        padding: 8px 12px;
        border: none;
        border-radius: 4px;
        font-size: 12px;
        cursor: pointer;
        transition: all 0.2s;
    }

    .run-btn {
        background: #00aa00;
        color: white;
    }

    .run-btn:hover:not(:disabled) {
        background: #00cc00;
    }

    .run-btn:disabled {
        background: #666;
        cursor: not-allowed;
    }

    .clear-btn {
        background: #666;
        color: white;
    }

    .clear-btn:hover:not(:disabled) {
        background: #888;
    }

    .current-test {
        background: rgba(255, 255, 255, 0.05);
        padding: 12px;
        border-radius: 4px;
        margin-bottom: 16px;
        border-left: 3px solid #00ff00;
    }

    .test-info, .step-info, .progress-info {
        margin-bottom: 8px;
    }

    .test-info:last-child, .step-info:last-child, .progress-info:last-child {
        margin-bottom: 0;
    }

    .progress-bar {
        background: rgba(255, 255, 255, 0.1);
        height: 4px;
        border-radius: 2px;
        margin-top: 4px;
        overflow: hidden;
    }

    .progress-fill {
        background: #00ff00;
        height: 100%;
        transition: width 0.3s ease;
    }

    .test-results {
        background: rgba(255, 255, 255, 0.05);
        padding: 12px;
        border-radius: 4px;
        margin-bottom: 16px;
    }

    .test-results h4 {
        margin: 0 0 12px 0;
        font-size: 13px;
        color: #ccc;
    }

    .result-item {
        display: flex;
        align-items: flex-start;
        gap: 8px;
        margin-bottom: 8px;
        padding: 8px;
        border-radius: 4px;
        background: rgba(255, 255, 255, 0.05);
    }

    .result-item:last-child {
        margin-bottom: 0;
    }

    .result-item.success {
        border-left: 3px solid #00ff00;
    }

    .result-item.failed {
        border-left: 3px solid #ff4444;
    }

    .result-icon {
        flex-shrink: 0;
    }

    .result-name {
        flex: 1;
        font-weight: bold;
    }

    .duration {
        font-size: 11px;
        color: #888;
        flex-shrink: 0;
    }

    .error-details {
        width: 100%;
        margin-top: 8px;
    }

    .error-details summary {
        cursor: pointer;
        color: #ff8888;
        font-size: 11px;
    }

    .error-details pre {
        background: rgba(255, 0, 0, 0.1);
        padding: 8px;
        border-radius: 4px;
        margin-top: 4px;
        font-size: 10px;
        white-space: pre-wrap;
        word-break: break-word;
        max-height: 100px;
        overflow-y: auto;
    }

    .test-footer {
        text-align: center;
        color: #888;
        padding-top: 12px;
        border-top: 1px solid #333;
    }

    /* Global styles for test highlighting */
    :global(.test-highlight) {
        outline: 3px solid #00ff00 !important;
        background: rgba(0, 255, 0, 0.1) !important;
        transition: all 0.3s ease !important;
        animation: test-pulse 1s ease-in-out;
    }

    :global(@keyframes test-pulse) {
        0% {
            outline-color: #00ff00;
            background: rgba(0, 255, 0, 0.1);
        }
        50% {
            outline-color: #00ff44;
            background: rgba(0, 255, 0, 0.2);
        }
        100% {
            outline-color: #00ff00;
            background: rgba(0, 255, 0, 0.1);
        }
    }
</style>