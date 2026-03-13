<!-- +layout.svelte -->
<script lang="ts">
    import '../app.css';
    import { page } from '$app/stores';
    import { onMount } from 'svelte';
    import NewScanModal from '../components/NewScanModal.svelte';
    import SettingsModal from '../components/SettingsModal.svelte';
    import TestRunner from '../components/TestRunner.svelte';
    import FlaggedCountBadge from '../components/FlaggedCountBadge.svelte';
    import FlaggedImagesModal from '../components/FlaggedImagesModal.svelte';
    import WelcomeWizard from '../components/WelcomeWizard.svelte';
    import DeviceNotificationManager from '../components/DeviceNotificationManager.svelte';
    import Toast from '../components/Toast.svelte';
    import { StartScan, GetScanPasses, GetAppSettings, UpdateAppSettings } from '../../wailsjs/go/app/App.js';
    import logo from '../assets/symbol.png';
    import headerBg from '../assets/header-background.png';

    let isDarkMode = false;
    let showScanModal = false;
    let showSettingsModal = false;
    let showFlaggedModal = false;
    let showMonitorDropdown = false;
    let selectedFolder = '';
    let recentScans = [];
    let flaggedCountBadge;
    let showWelcomeWizard = false;

    // Toast state
    let toastMessage = '';
    let toastType: 'success' | 'error' | 'info' = 'success';
    let showToast = false;

    onMount(async () => {
        // Check for saved theme preference or system preference
        const savedTheme = localStorage.getItem('theme');
        const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches;

        isDarkMode = savedTheme ? savedTheme === 'dark' : prefersDark;
        updateTheme();

        // Check if welcome wizard should be shown
        try {
            const settings = await GetAppSettings();
            if (!settings.setup_completed) {
                showWelcomeWizard = true;
            }
        } catch (err) {
            // Assume first run if settings can't be loaded
            console.log('Could not load settings, showing welcome wizard');
            showWelcomeWizard = true;
        }

        // Listen for custom event from home page to open scan modal
        const handleOpenScanModal = () => {
            openScanModal();
        };
        window.addEventListener('openScanModal', handleOpenScanModal);

        // Listen for toast events
        const handleShowToast = (event: CustomEvent) => {
            toastMessage = event.detail.message;
            toastType = event.detail.type || 'success';
            showToast = true;
        };
        window.addEventListener('showToast', handleShowToast as EventListener);

        // Add click outside listener for dropdown
        document.addEventListener('click', handleClickOutside);

        // Cleanup event listeners on unmount
        return () => {
            window.removeEventListener('openScanModal', handleOpenScanModal);
            window.removeEventListener('showToast', handleShowToast as EventListener);
            document.removeEventListener('click', handleClickOutside);
        };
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

    function openSettingsModal() {
        showSettingsModal = true;
    }

    function closeSettingsModal() {
        showSettingsModal = false;
    }

    function openFlaggedModal() {
        showFlaggedModal = true;
    }

    function closeFlaggedModal() {
        showFlaggedModal = false;
        // Refresh the badge count after closing
        if (flaggedCountBadge) {
            flaggedCountBadge.refresh();
        }
    }

    function toggleMonitorDropdown() {
        showMonitorDropdown = !showMonitorDropdown;
    }

    function closeMonitorDropdown() {
        showMonitorDropdown = false;
    }

    function handleClickOutside(event) {
        if (showMonitorDropdown && !event.target.closest('.monitor-dropdown-container')) {
            closeMonitorDropdown();
        }
    }

    function startScan(sizeThreshold?: number, enableClassification?: boolean) {
        if (selectedFolder) {
            StartScan(selectedFolder, sizeThreshold, enableClassification)
                .then((result) => {
                    // Refresh the list of scans
                    return GetScanPasses();
                })
                .then((scans) => {
                    recentScans = scans;
                    // Notify the main page that a scan has started
                    window.dispatchEvent(new CustomEvent('scanStarted'));
                    // Close the modal after successful scan start
                    closeScanModal();
                })
                .catch((error) => {
                    console.error('Error in scan process:', error);
                    window.dispatchEvent(new CustomEvent('showToast', {
                        detail: { message: 'Failed to start scan: ' + (error instanceof Error ? error.message : String(error)), type: 'error' }
                    }));
                });
        } else {
            console.warn('No folder selected for scan');
        }
    }

    async function handleWizardComplete() {
        showWelcomeWizard = false;
        await UpdateAppSettings({ setup_completed: true });
    }

    function handleWizardSkip() {
        showWelcomeWizard = false;
    }
</script>

<svelte:head>
    <link rel="preconnect" href="https://fonts.googleapis.com">
    <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin="anonymous">
    <link href="https://fonts.googleapis.com/css2?family=Manifold+CF:wght@600&display=swap" rel="stylesheet">
</svelte:head>

<header class="main-header" style:background-image="url({headerBg})">
    <div class="header-content">
        <div class="logo-container">
            <img src={logo} alt="Squirrel Application Logo" class="logo-image" />
            <div class="logo-text">
                <strong class="logo">Photo Squirrel</strong>
                <span class="subtitle">Image Organizer</span>
            </div>
        </div>
        <nav class="main-nav">
            <!-- Primary Navigation -->
            <div class="nav-section primary-nav">
                <a href="/" class="nav-link" class:active={$page.url.pathname === '/'}>
                    <svg class="nav-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                        <path d="M3 9L12 2L21 9V20C21 20.5304 20.7893 21.0391 20.4142 21.4142C20.0391 21.7893 19.5304 22 19 22H5C4.46957 22 3.96086 21.7893 3.58579 21.4142C3.21071 21.0391 3 20.5304 3 20V9Z"/>
                        <polyline points="9,22 9,12 15,12 15,22"/>
                    </svg>
                    <span class="nav-text">Home</span>
                </a>
                <a href="/about" class="nav-link" class:active={$page.url.pathname === '/about'}>
                    <svg class="nav-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                        <circle cx="12" cy="12" r="10"/>
                        <path d="M9.09 9C9.3251 8.33167 9.78915 7.76811 10.4 7.40913C11.0108 7.05016 11.7289 6.91894 12.4272 7.03871C13.1255 7.15849 13.7588 7.52152 14.2151 8.06353C14.6713 8.60553 14.9211 9.29152 14.92 10C14.92 12 11.92 13 11.92 13"/>
                        <path d="M12 17H12.01"/>
                    </svg>
                    <span class="nav-text">About</span>
                </a>
            </div>

            <!-- Action Button -->
            <div class="nav-section action-section">
                <button class="primary-action-btn" on:click={openScanModal}>
                    <svg class="action-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                        <path d="M3 7V5C3 3.89543 3.89543 3 5 3H9L11 5H19C20.1046 5 21 5.89543 21 7V7"/>
                        <path d="M3 7H21V17C21 18.1046 20.1046 19 19 19H5C3.89543 19 3 18.1046 3 17V7Z"/>
                        <circle cx="12" cy="12" r="2"/>
                    </svg>
                    <span class="scan-button-text">Start a Scan for Images</span>
                </button>
            </div>

            <!-- Utility Controls -->
            <div class="nav-section utility-nav">
                <!-- Flagged Images Badge -->
                <FlaggedCountBadge
                    bind:this={flaggedCountBadge}
                    on:click={openFlaggedModal}
                />

                <!-- Monitor Dropdown -->
                <div class="monitor-dropdown-container">
                    <button
                        class="utility-btn monitor-btn"
                        class:active={showMonitorDropdown}
                        on:click={toggleMonitorDropdown}
                        aria-label="System monitoring"
                        aria-expanded={showMonitorDropdown}
                    >
                        <svg class="utility-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                            <rect x="2" y="3" width="20" height="14" rx="2" ry="2"/>
                            <line x1="8" y1="21" x2="16" y2="21"/>
                            <line x1="12" y1="17" x2="12" y2="21"/>
                        </svg>
                        <svg class="dropdown-arrow" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                            <polyline points="6,9 12,15 18,9"/>
                        </svg>
                    </button>

                    {#if showMonitorDropdown}
                        <div class="dropdown-menu" role="menu">
                            <a href="/queue" class="dropdown-item" class:active={$page.url.pathname === '/queue'} role="menuitem" on:click={closeMonitorDropdown}>
                                <svg class="dropdown-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                                    <line x1="8" y1="6" x2="21" y2="6"/>
                                    <line x1="8" y1="12" x2="21" y2="12"/>
                                    <line x1="8" y1="18" x2="21" y2="18"/>
                                    <line x1="3" y1="6" x2="3.01" y2="6"/>
                                    <line x1="3" y1="12" x2="3.01" y2="12"/>
                                    <line x1="3" y1="18" x2="3.01" y2="18"/>
                                </svg>
                                Background Tasks
                            </a>
                            <a href="/cpu" class="dropdown-item" class:active={$page.url.pathname === '/cpu'} role="menuitem" on:click={closeMonitorDropdown}>
                                <svg class="dropdown-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                                    <rect x="4" y="4" width="16" height="16" rx="2" ry="2"/>
                                    <rect x="9" y="9" width="6" height="6"/>
                                    <line x1="9" y1="1" x2="9" y2="4"/>
                                    <line x1="15" y1="1" x2="15" y2="4"/>
                                    <line x1="9" y1="20" x2="9" y2="23"/>
                                    <line x1="15" y1="20" x2="15" y2="23"/>
                                    <line x1="20" y1="9" x2="23" y2="9"/>
                                    <line x1="20" y1="14" x2="23" y2="14"/>
                                    <line x1="1" y1="9" x2="4" y2="9"/>
                                    <line x1="1" y1="14" x2="4" y2="14"/>
                                </svg>
                                System Performance (Advanced)
                            </a>
                            <a href="/gpu" class="dropdown-item" class:active={$page.url.pathname === '/gpu'} role="menuitem" on:click={closeMonitorDropdown}>
                                <svg class="dropdown-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                                    <rect x="2" y="3" width="20" height="14" rx="2" ry="2"/>
                                    <line x1="8" y1="21" x2="16" y2="21"/>
                                    <line x1="12" y1="17" x2="12" y2="21"/>
                                    <path d="M7 7H17V13H7Z"/>
                                </svg>
                                Graphics Performance (Advanced)
                            </a>
                        </div>
                    {/if}
                </div>

                <!-- Settings Button -->
                <button class="utility-btn" on:click={openSettingsModal} aria-label="Open settings">
                    <svg class="utility-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                        <path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z"/>
                        <circle cx="12" cy="12" r="3"/>
                    </svg>
                </button>

                <!-- Theme Toggle -->
                <button class="utility-btn" on:click={toggleTheme} aria-label="Toggle theme">
                    {#if isDarkMode}
                        <svg class="utility-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                            <circle cx="12" cy="12" r="5"/>
                            <line x1="12" y1="1" x2="12" y2="3"/>
                            <line x1="12" y1="21" x2="12" y2="23"/>
                            <line x1="4.22" y1="4.22" x2="5.64" y2="5.64"/>
                            <line x1="18.36" y1="18.36" x2="19.78" y2="19.78"/>
                            <line x1="1" y1="12" x2="3" y2="12"/>
                            <line x1="21" y1="12" x2="23" y2="12"/>
                            <line x1="4.22" y1="19.78" x2="5.64" y2="18.36"/>
                            <line x1="18.36" y1="5.64" x2="19.78" y2="4.22"/>
                        </svg>
                    {:else}
                        <svg class="utility-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                            <path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"/>
                        </svg>
                    {/if}
                </button>
            </div>
        </nav>
    </div>
</header>

<main class="container">
    <div class="content-wrapper">
        <slot />
    </div>
</main>

{#if showScanModal}
    <NewScanModal
        bind:selectedFolder
        onClose={closeScanModal}
        onStart={startScan}
    />
{/if}

{#if showSettingsModal}
    <SettingsModal bind:isOpen={showSettingsModal} />
{/if}

{#if showFlaggedModal}
    <FlaggedImagesModal bind:isOpen={showFlaggedModal} />
{/if}

<!-- Welcome Wizard for first-time setup -->
{#if showWelcomeWizard}
    <WelcomeWizard
        on:complete={handleWizardComplete}
        on:skip={handleWizardSkip}
    />
{/if}

<!-- Device Notification Manager -->
<DeviceNotificationManager />

<!-- Test Runner (only shows in test mode) -->
<TestRunner />

<!-- Global Toast Notifications -->
<Toast bind:show={showToast} message={toastMessage} type={toastType} />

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
        background-size: cover;
        background-position: center center;
        background-repeat: no-repeat;
        padding: 0.75rem 1rem;
        box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
        color: var(--color-text);
        position: fixed;
        top: 0;
        left: 0;
        right: 0;
        z-index: 1000;
        height: 60px;
        width: 100%;
        box-sizing: border-box;
    }


    .header-content {
        max-width: 1200px;
        margin: 0 auto;
        display: flex;
        justify-content: space-between;
        align-items: center;
        height: 100%;
        position: relative;
        z-index: 1;
        gap: 0.5rem;
    }

    .logo-container {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        flex-shrink: 0;
        min-width: 0;
    }

    .logo-image {
        height: 40px;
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
        position: fixed;
        top: 60px; /* Start below the main header */
        left: 0;
        right: 0;
        bottom: 0;
        overflow-y: auto;
        overflow-x: hidden;
    }

    .content-wrapper {
        max-width: 1200px;
        margin: 0 auto;
        padding: 0 1rem;
        box-sizing: border-box;
        width: 100%;
    }

    /* Modern Navigation Styles */
    .main-nav {
        display: flex;
        align-items: center;
        gap: 0.75rem;
        flex: 1;
        justify-content: space-between;
        flex-wrap: nowrap;
        min-width: 0; /* Allow flex items to shrink */
    }

    .nav-section {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        flex-shrink: 0;
    }

    .primary-nav {
        gap: 0.25rem;
    }

    .action-section {
        flex-shrink: 1;
        min-width: 0;
    }

    .utility-nav {
        gap: 0.25rem;
    }

    /* Primary Navigation Links */
    .nav-link {
        display: flex;
        align-items: center;
        gap: 0.75rem;
        padding: 0.75rem 1rem;
        text-decoration: none;
        color: rgba(255, 255, 255, 0.9);
        border-radius: 0.5rem;
        transition: all 0.2s ease;
        font-size: 1rem;
        font-weight: 600;
        white-space: nowrap;
    }

    .nav-link:hover {
        background-color: rgba(255, 255, 255, 0.1);
        color: white;
        transform: translateY(-1px);
    }

    .nav-link.active {
        background-color: rgba(255, 255, 255, 0.15);
        color: white;
    }

    .nav-icon {
        width: 1.5rem;
        height: 1.5rem;
        flex-shrink: 0;
    }

    .nav-text {
        font-size: 1rem;
        font-weight: 600;
    }

    /* Primary Action Button */
    .primary-action-btn {
        display: flex;
        align-items: center;
        gap: 0.75rem;
        padding: 0.75rem 1.5rem;
        background: linear-gradient(135deg, #10b981 0%, #059669 100%);
        color: white;
        border: none;
        border-radius: 0.5rem;
        cursor: pointer;
        font-weight: 700;
        font-size: 1rem;
        transition: all 0.2s ease;
        box-shadow: 0 3px 6px rgba(16, 185, 129, 0.25);
        white-space: nowrap;
        border: 2px solid rgba(255, 255, 255, 0.2);
    }

    .primary-action-btn:hover {
        background: linear-gradient(135deg, #059669 0%, #047857 100%);
        transform: translateY(-2px);
        box-shadow: 0 6px 12px rgba(16, 185, 129, 0.35);
        border-color: rgba(255, 255, 255, 0.3);
    }

    .primary-action-btn:active {
        transform: translateY(-1px);
    }

    .action-icon {
        width: 1.5rem;
        height: 1.5rem;
        flex-shrink: 0;
    }

    .scan-button-text {
        font-weight: 700;
        letter-spacing: 0.025em;
    }

    /* Utility Buttons */
    .utility-btn {
        display: flex;
        align-items: center;
        justify-content: center;
        padding: 0.5rem;
        background: none;
        border: none;
        color: rgba(255, 255, 255, 0.8);
        border-radius: 0.375rem;
        cursor: pointer;
        transition: all 0.2s ease;
        position: relative;
    }

    .utility-btn:hover {
        background-color: rgba(255, 255, 255, 0.1);
        color: white;
        transform: translateY(-1px);
    }

    .utility-btn.active {
        background-color: rgba(255, 255, 255, 0.15);
        color: white;
    }

    .utility-icon {
        width: 1.25rem;
        height: 1.25rem;
        flex-shrink: 0;
    }

    /* Monitor Dropdown */
    .monitor-dropdown-container {
        position: relative;
    }

    .monitor-btn {
        gap: 0.25rem;
    }

    .dropdown-arrow {
        width: 0.75rem;
        height: 0.75rem;
        transition: transform 0.2s ease;
    }

    .monitor-btn.active .dropdown-arrow {
        transform: rotate(180deg);
    }

    .dropdown-menu {
        position: absolute;
        top: calc(100% + 0.5rem);
        right: 0;
        background: white;
        border-radius: 0.5rem;
        box-shadow: 0 10px 25px rgba(0, 0, 0, 0.1), 0 4px 6px rgba(0, 0, 0, 0.05);
        border: 1px solid rgba(0, 0, 0, 0.1);
        min-width: 180px;
        overflow: hidden;
        z-index: 1100;
        animation: dropdownFadeIn 0.15s ease-out;
    }

    @keyframes dropdownFadeIn {
        from {
            opacity: 0;
            transform: translateY(-10px);
        }
        to {
            opacity: 1;
            transform: translateY(0);
        }
    }

    .dropdown-item {
        display: flex;
        align-items: center;
        gap: 0.75rem;
        padding: 0.75rem 1rem;
        color: #374151;
        text-decoration: none;
        transition: all 0.15s ease;
        font-size: 0.875rem;
        font-weight: 500;
        border-bottom: 1px solid rgba(0, 0, 0, 0.05);
    }

    .dropdown-item:last-child {
        border-bottom: none;
    }

    .dropdown-item:hover {
        background-color: #f3f4f6;
        color: #590d82;
    }

    .dropdown-item.active {
        background-color: #faf5ff;
        color: #590d82;
    }

    .dropdown-icon {
        width: 1rem;
        height: 1rem;
        flex-shrink: 0;
    }

    /* Dark theme adjustments */
    :global(.dark-theme) .dropdown-menu {
        background: #374151;
        border-color: #4b5563;
    }

    :global(.dark-theme) .dropdown-item {
        color: #e5e7eb;
        border-color: #4b5563;
    }

    :global(.dark-theme) .dropdown-item:hover {
        background-color: #4b5563;
        color: #c4b5fd;
    }

    :global(.dark-theme) .dropdown-item.active {
        background-color: #312e81;
        color: #c4b5fd;
    }

    /* Responsive Design */
    @media (max-width: 1200px) {
        .scan-button-text {
            display: none;
        }

        .primary-action-btn {
            padding: 0.65rem;
        }

        .main-nav {
            gap: 0.5rem;
        }

        .subtitle {
            display: none;
        }
    }

    @media (max-width: 1024px) {
        .nav-text {
            display: none;
        }

        .nav-link {
            padding: 0.5rem;
        }
    }

    @media (max-width: 768px) {
        .main-nav {
            gap: 0.4rem;
        }

        .nav-section {
            gap: 0.25rem;
        }

        .primary-nav .nav-link:last-child {
            display: none; /* Hide About on mobile */
        }
    }

    @media (max-width: 640px) {
        .primary-action-btn {
            padding: 0.5rem;
        }
    }
</style> 