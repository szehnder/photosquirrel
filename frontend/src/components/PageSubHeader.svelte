<script lang="ts">
    export let title: string;
    export let subtitle: string = '';

    // Allow any slot content for controls
</script>

<div class="sub-header">
    <div class="sub-header-content">
        <div class="title-section">
            <h1 class="page-title">{title}</h1>
            {#if subtitle}
                <p class="page-subtitle">{subtitle}</p>
            {/if}
        </div>

        <div class="controls-section">
            <slot name="controls" />
        </div>
    </div>
</div>

<style>
    .sub-header {
        background: linear-gradient(135deg, #7c3aed 0%, #8b5cf6 100%);
        border-bottom: 1px solid rgba(139, 92, 246, 0.2);
        padding: 2.5rem 0 1rem; /* Extra top padding to prevent clipping by fixed header */
        position: relative;
        box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
        margin: 0 -1rem; /* Full width - counteract container padding */
        margin-top: 0.5rem; /* Additional top spacing */
        z-index: auto; /* Let it flow naturally */
    }

    .sub-header-content {
        display: flex;
        justify-content: space-between;
        align-items: center;
        padding: 0 1rem;
        gap: 1rem;
        width: 100%;
        box-sizing: border-box;
    }

    .title-section {
        display: flex;
        flex-direction: column;
        gap: 0.25rem;
    }

    .page-title {
        color: white;
        font-size: 1.5rem;
        font-weight: 600;
        margin: 0;
        line-height: 1.2;
        text-shadow: 0 1px 2px rgba(0, 0, 0, 0.1);
    }

    .page-subtitle {
        color: rgba(255, 255, 255, 0.9);
        font-size: 0.875rem;
        margin: 0;
        line-height: 1.3;
        opacity: 0.95;
    }

    .controls-section {
        display: flex;
        align-items: center;
        gap: 0.75rem;
        flex-shrink: 0;
    }

    /* Ensure controls maintain their styling */
    .controls-section :global(.select) {
        color: #1a1a1a;
    }

    .controls-section :global(button) {
        color: white;
    }

    .controls-section :global(.btn) {
        border: 1px solid rgba(255, 255, 255, 0.2);
    }

    .controls-section :global(.btn:hover) {
        border-color: rgba(255, 255, 255, 0.3);
    }

    /* Dark theme adjustments */
    :global(.dark-theme) .sub-header {
        background: linear-gradient(135deg, #6b46c1 0%, #7c3aed 100%);
        border-bottom-color: rgba(124, 58, 237, 0.3);
    }

    /* Responsive design */
    @media (max-width: 768px) {
        .sub-header-content {
            flex-direction: column;
            align-items: flex-start;
            gap: 0.75rem;
        }

        .controls-section {
            width: 100%;
            justify-content: flex-start;
            flex-wrap: wrap;
        }

        .page-title {
            font-size: 1.25rem;
        }

        .page-subtitle {
            font-size: 0.8rem;
        }
    }

    @media (max-width: 480px) {
        .controls-section {
            gap: 0.5rem;
        }

        .controls-section :global(.select) {
            max-width: 200px;
        }
    }
</style>