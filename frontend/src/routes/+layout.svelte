<!-- +layout.svelte -->
<script lang="ts">
    import '../app.css';
    import { page } from '$app/stores';
    import { onMount } from 'svelte';
    import { OpenDirectoryDialog, StartScan, GetScanPasses } from '../../wailsjs/go/app/App.js';
    import logo from '../assets/symbol.png';

    let isDarkMode = false;
    let showScanModal = false;
    let selectedFolder = '';
    let recentScans = [];

    onMount(() => {
        // Check for saved theme preference or system preference
        const savedTheme = localStorage.getItem('theme');
        const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches;
        
        isDarkMode = savedTheme ? savedTheme === 'dark' : prefersDark;
        updateTheme();
    });

    function toggleTheme() {
        isDarkMode = !isDarkMode;
        updateTheme();
        localStorage.setItem('theme', isDarkMode ? 'dark' : 'light');
    }

    function updateTheme() {
        document.documentElement.classList.toggle('dark-theme', isDarkMode);
    }

    function openScanModal() {
        showScanModal = true;
    }

    function closeScanModal() {
        showScanModal = false;
        selectedFolder = '';
    }

    async function browseFolder() {
        try {
            const result = await OpenDirectoryDialog();
            if (result) {
                selectedFolder = result;
            }
        } catch (err) {
            console.error('Error selecting directory:', err);
        }
    }

     function startScan() {
        if (selectedFolder) {
            StartScan(selectedFolder).then(() => {
                console.log('Scan started successfully');
                // Refresh the list of scans
                GetScanPasses().then((scans) => {
                    recentScans = scans;
                });
            }).catch((error) => {
                console.error('Error starting scan:', error);
                error = 'Failed to start scan: ' + (error instanceof Error ? error.message : String(error));
            });
        }
    }
</script>

<svelte:head>
    <link rel="preconnect" href="https://fonts.googleapis.com">
    <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin="anonymous">
    <link href="https://fonts.googleapis.com/css2?family=Manifold+CF:wght@600&display=swap" rel="stylesheet">
</svelte:head>

<header class="header">
    <div class="header-content">
        <div class="logo-container">
            <img src={logo} alt="Squirrel Application Logo" class="logo-image" />
            <div class="logo-text">
                <strong class="logo">Photo Squirrel</strong>
                <span class="subtitle">Image Organizer</span>
            </div>
        </div>
        <nav>
            <a href="/" class="nav-link" class:active={$page.url.pathname === '/'}>Home</a>
            <a href="/about" class="nav-link" class:active={$page.url.pathname === '/about'}>About</a>
            <a href="/test" class="nav-link" class:active={$page.url.pathname === '/test'}>Test</a>
            <button class="nav-button" on:click={openScanModal}>
                <span class="button-icon">+</span>
                Scan
            </button>
            <button class="theme-toggle" on:click={toggleTheme} aria-label="Toggle theme">
                {#if isDarkMode}
                    <span class="theme-icon">☀️</span>
                {:else}
                    <span class="theme-icon">🌙</span>
                {/if}
            </button>
        </nav>
    </div>
</header>

<main class="container">
    <slot />
</main>

{#if showScanModal}
    <div 
        class="modal-overlay" 
        on:click={closeScanModal} 
        on:keydown={(e) => e.key === 'Escape' && closeScanModal()}
        role="dialog"
        aria-modal="true"
        aria-label="Scan folder selection"
        tabindex="0"
    >
        <div 
            class="modal-content" 
            role="document"
            aria-labelledby="modal-title"
        >
            <h2 id="modal-title">Start New Scan</h2>
            <div class="modal-body">
                <div class="folder-input-group">
                    <label for="folder-path" class="sr-only">Folder path to scan</label>
                    <input 
                        type="text" 
                        id="folder-path" 
                        bind:value={selectedFolder}
                        placeholder="Enter folder path to scan..."
                        aria-required="true"
                        class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-md bg-white dark:bg-gray-800 text-gray-900 dark:text-gray-100 placeholder-gray-500 dark:placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-transparent"
                    />
                    <button 
                        class="browse-button" 
                        on:click={browseFolder}
                        aria-label="Browse for folder"
                    >
                        <span class="folder-icon" aria-hidden="true">📁</span>
                        Browse
                    </button>
                </div>
            </div>
            <div class="modal-actions">
                <button 
                    class="modal-button cancel" 
                    on:click={closeScanModal}
                    aria-label="Cancel scan"
                >
                    Cancel
                </button>
                <button 
                    class="modal-button confirm" 
                    on:click={startScan} 
                    disabled={!selectedFolder}
                    aria-label="Start scan"
                >
                    Start Scan
                </button>
            </div>
        </div>
    </div>
{/if}

<style>
    :global(:root) {
        /* Light theme variables */
        --color-bg-1: #ffffff;
        --color-bg-2: #f5f5f5;
        --color-text: #333333;
        --color-accent: #4a90e2;
        --color-border: #e0e0e0;
    }

    :global(.dark-theme) {
        --color-bg-1: #1a1a1a;
        --color-bg-2: #2d2d2d;
        --color-text: #ffffff;
        --color-accent: #64b5f6;
        --color-border: #404040;
    }

    .header {
        background-color: #590d82;
        padding: 1rem;
        box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
        color: var(--color-text);
        position: fixed;
        top: 0;
        left: 0;
        right: 0;
        z-index: 1000;
        height: 75px;
        width: 100%;
    }

    .header-content {
        max-width: 1200px;
        margin: 0 auto;
        display: flex;
        justify-content: space-between;
        align-items: center;
        height: 100%;
    }

    .logo-container {
        display: flex;
        align-items: center;
        gap: 0.5rem;
    }

    .logo-image {
        height: 48px;
        width: auto;
    }

    .logo-text {
        display: flex;
        flex-direction: column;
        align-items: flex-start;
        gap: 0px;
        line-height: 1;
    }

    .logo {
        font-family: "Avenir", sans-serif;
        font-weight: 500;
        font-size: 1.25rem;
        text-transform: uppercase;
        color: white;
        margin-bottom: 2px;
    }

    .subtitle {
        font-family: "Manifold CF", sans-serif;
        font-weight: 400;
        font-size: 0.75rem;
        color: white;
        opacity: 0.9;
        letter-spacing: 0.5px;
        padding-left: 2px;
    }

    .container {
        background-color: var(--color-bg-1);
        color: var(--color-text);
        height: calc(100vh - 75px); /* Viewport height minus header height */
        margin-top: 75px;
        box-sizing: border-box;
    }

    .nav-link {
        display: inline-block;
        padding: 0.5rem 1rem;
        margin: 0 0.25rem;
        text-decoration: none;
        color: white;
        border-radius: 0.25rem;
        transition: background-color 0.2s;
    }

    .nav-link:hover {
        background-color: rgba(255, 255, 255, 0.1);
    }

    .nav-link.active {
        background-color: #8a2be2;
        color: white;
    }

    .theme-toggle {
        background: none;
        border: none;
        cursor: pointer;
        padding: 0.5rem;
        margin-left: 1rem;
        border-radius: 0.25rem;
        transition: background-color 0.2s;
        color: white;
    }

    .theme-toggle:hover {
        background-color: rgba(255, 255, 255, 0.1);
    }

    .theme-icon {
        font-size: 1.25rem;
    }

    .nav-button {
        display: inline-flex;
        align-items: center;
        padding: 0.5rem 1rem;
        margin: 0 0.25rem;
        background-color: #8a2be2;
        color: white;
        border: none;
        border-radius: 0.25rem;
        cursor: pointer;
        transition: background-color 0.2s;
    }

    .nav-button:hover {
        background-color: #9d3cf3;
    }

    .button-icon {
        margin-right: 0.5rem;
    }

    .modal-overlay {
        position: fixed;
        top: 0;
        left: 0;
        right: 0;
        bottom: 0;
        background-color: rgba(0, 0, 0, 0.5);
        display: flex;
        justify-content: center;
        align-items: center;
        z-index: 1000;
    }

    .modal-content {
        background-color: var(--color-bg-1);
        padding: 2rem;
        border-radius: 0.5rem;
        box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
        width: 100%;
        max-width: 500px;
    }

    .modal-body {
        margin: 1.5rem 0;
    }

    .modal-body input {
        width: 100%;
        padding: 0.5rem;
        margin-top: 0.5rem;
        border: 1px solid var(--color-border);
        border-radius: 0.25rem;
        background-color: var(--color-bg-2);
        color: #000000;
    }

    :global(.dark-theme) .modal-body input {
        color: #000000;
        background-color: #ffffff;
    }

    .modal-actions {
        display: flex;
        justify-content: flex-end;
        gap: 1rem;
    }

    .modal-button {
        padding: 0.5rem 1rem;
        border: none;
        border-radius: 0.25rem;
        cursor: pointer;
        transition: background-color 0.2s;
    }

    .modal-button.cancel {
        background-color: var(--color-bg-2);
        color: var(--color-text);
    }

    .modal-button.confirm {
        background-color: var(--color-accent);
        color: var(--color-bg-1);
    }

    .modal-button.confirm:disabled {
        opacity: 0.5;
        cursor: not-allowed;
    }

    .folder-input-group {
        display: flex;
        gap: 0.5rem;
        margin: 1rem 0;
    }

    .folder-input-group input {
        flex: 1;
        padding: 0.5rem;
        border: 1px solid var(--color-border);
        border-radius: 0.25rem;
        background-color: var(--color-bg-2);
        color: var(--color-text);
    }

    .browse-button {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        padding: 0.5rem 1rem;
        background-color: var(--color-accent);
        color: var(--color-bg-1);
        border: none;
        border-radius: 0.25rem;
        cursor: pointer;
        transition: background-color 0.2s;
    }

    .browse-button:hover {
        background-color: var(--color-accent);
        opacity: 0.9;
    }

    .folder-icon {
        font-size: 1rem;
    }
</style> 