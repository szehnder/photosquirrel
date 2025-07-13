<!-- +layout.svelte -->
<script lang="ts">
    import '../app.css';
    import { page } from '$app/stores';
    import { onMount } from 'svelte';
    import NewScanModal from '../components/NewScanModal.svelte';
    import { StartScan, GetScanPasses } from '../../wailsjs/go/app/App.js';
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

    function startScan(sizeThreshold?: number, enableClassification?: boolean) {
        console.log('startScan called with selectedFolder:', selectedFolder, 'sizeThreshold:', sizeThreshold, 'enableClassification:', enableClassification);
        if (selectedFolder) {
            console.log('Starting scan for folder:', selectedFolder);
            StartScan(selectedFolder, sizeThreshold, enableClassification)
                .then((result) => {
                    console.log('Scan started successfully, result:', result);
                    // Refresh the list of scans
                    return GetScanPasses();
                })
                .then((scans) => {
                    console.log('Got updated scan list:', scans);
                    recentScans = scans;
                    // Close the modal after successful scan start
                    closeScanModal();
                })
                .catch((error) => {
                    console.error('Error in scan process:', error);
                    // Show error to user
                    alert('Failed to start scan: ' + (error instanceof Error ? error.message : String(error)));
                });
        } else {
            console.warn('No folder selected for scan');
        }
    }
</script>

<svelte:head>
    <link rel="preconnect" href="https://fonts.googleapis.com">
    <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin="anonymous">
    <link href="https://fonts.googleapis.com/css2?family=Manifold+CF:wght@600&display=swap" rel="stylesheet">
</svelte:head>

<header class="main-header">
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
            <a href="/cpu" class="nav-link" class:active={$page.url.pathname === '/cpu'}>CPU</a>
            <a href="/gpu" class="nav-link" class:active={$page.url.pathname === '/gpu'}>GPU</a>
            <a href="/queue" class="nav-link" class:active={$page.url.pathname === '/queue'}>Queue</a>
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
    <NewScanModal
        bind:selectedFolder
        onClose={closeScanModal}
        onStart={startScan}
    />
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

    .main-header {
        background-color: #590d82;
        padding: 1rem;
        box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
        color: var(--color-text);
        position: fixed;
        top: 0;
        left: 0;
        right: 0;
        /* z-index: 1000; */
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
        margin-left: auto;
        margin-right: auto;
        max-width: 1200px; /* Maximum width for content */
        width: 100%;
        box-sizing: border-box;
        padding: 0 1rem; /* Add some padding on the sides */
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
</style> 