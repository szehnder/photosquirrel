<!-- +layout.svelte -->
<script lang="ts">
    import '../app.css';
</script>

<header class="header">
    <div class="header-content">
        <strong class="logo">ImageHoarder</strong>
        <nav>
            <a href="/" class="nav-link">Home</a>
            <a href="/scans" class="nav-link">Scan History</a>
        </nav>
    </div>
</header>

<main class="container">
    <slot />
</main>

<style>
    .header {
        background-color: var(--color-bg-2);
        padding: 1rem;
        box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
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
    }

    .container {
        max-width: 1200px;
        margin: 0 auto;
        padding: 1rem;
    }

    .nav-link {
        display: inline-block;
        padding: 0.5rem 1rem;
        margin: 0 0.25rem;
        text-decoration: none;
        color: inherit;
        border-radius: 0.25rem;
        transition: background-color 0.2s;
    }

    .nav-link:hover {
        background-color: rgba(255, 255, 255, 0.1);
    }
</style> 