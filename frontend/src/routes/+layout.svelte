<!-- +layout.svelte -->
<script lang="ts">
    import '../app.css';
    import { page } from '$app/stores';
    import { onMount } from 'svelte';

    let isDarkMode = false;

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
</script>

<header class="header">
    <div class="header-content">
        <strong class="logo">ImageHoarder</strong>
        <nav>
            <a href="/" class="nav-link" class:active={$page.url.pathname === '/'}>Home</a>
            <a href="/about" class="nav-link" class:active={$page.url.pathname === '/about'}>About</a>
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
        background-color: var(--color-bg-2);
        padding: 1rem;
        box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
        color: var(--color-text);
    }

    .header-content {
        max-width: 1200px;
        margin: 0 auto;
        display: flex;
        justify-content: space-between;
        align-items: center;
    }

    .logo {
        font-size: 1.25rem;
        text-transform: uppercase;
        color: var(--color-accent);
    }

    .container {
        max-width: 1200px;
        margin: 0 auto;
        padding: 1rem;
        background-color: var(--color-bg-1);
        color: var(--color-text);
    }

    .nav-link {
        display: inline-block;
        padding: 0.5rem 1rem;
        margin: 0 0.25rem;
        text-decoration: none;
        color: var(--color-text);
        border-radius: 0.25rem;
        transition: background-color 0.2s;
    }

    .nav-link:hover {
        background-color: var(--color-border);
    }

    .nav-link.active {
        background-color: var(--color-accent);
        color: var(--color-bg-1);
    }

    .theme-toggle {
        background: none;
        border: none;
        cursor: pointer;
        padding: 0.5rem;
        margin-left: 1rem;
        border-radius: 0.25rem;
        transition: background-color 0.2s;
    }

    .theme-toggle:hover {
        background-color: var(--color-border);
    }

    .theme-icon {
        font-size: 1.25rem;
    }
</style> 