<script lang="ts">
    export let title: string;
    export let subtitle: string = '';

    import headerBg from '../assets/header-background.png';

    // Allow any slot content for controls
</script>

<div class="sub-header-wrapper" style:background-image="url({headerBg})">
    <!-- Purple subheader strip at the top -->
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

    <!-- Green bokeh continuation peeking out below -->
    <div class="header-continuation"></div>
</div>

<style>
    .sub-header-wrapper {
        background-size: cover;
        background-position: center center;
        background-repeat: no-repeat;
        position: sticky;
        top: 0; /* Stick to top of scrolling container */
        z-index: 10; /* Above page content */
        width: 100vw;
        margin-left: calc(-50vw + 50%);
        margin-bottom: 1.25rem;
        box-sizing: border-box;
    }

    .sub-header {
        padding: 0.5rem 0;
        height: 45px;
        box-sizing: border-box;
        position: relative;
    }

    /* Blue-purple overlay ONLY on the subheader strip */
    .sub-header::before {
        content: '';
        position: absolute;
        top: 0;
        left: 0;
        right: 0;
        bottom: 0;
        background: linear-gradient(135deg, rgba(99, 102, 241, 0.75) 0%, rgba(139, 92, 246, 0.75) 100%);
        pointer-events: none;
        z-index: 0;
    }

    .sub-header-content {
        display: flex;
        justify-content: space-between;
        align-items: center;
        padding: 0 1rem;
        gap: 1rem;
        max-width: 1200px;
        margin: 0 auto;
        height: 100%;
        box-sizing: border-box;
        position: relative;
        z-index: 1;
    }

    .header-continuation {
        height: 8px;
        width: 100%;
        border-bottom: 1px solid rgba(0, 0, 0, 0.1);
        box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
    }

    .title-section {
        display: flex;
        flex-direction: column;
        gap: 0.1rem;
    }

    .page-title {
        color: white;
        font-size: 1.1rem;
        font-weight: 600;
        margin: 0;
        line-height: 1.2;
        text-shadow: 0 1px 2px rgba(0, 0, 0, 0.1);
    }

    .page-subtitle {
        color: rgba(255, 255, 255, 0.9);
        font-size: 0.75rem;
        margin: 0;
        line-height: 1.2;
        opacity: 0.95;
    }

    .controls-section {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        flex-shrink: 0;
    }

    /* Ensure controls maintain their styling */
    .controls-section :global(.select) {
        color: #1a1a1a;
    }

    .controls-section :global(button) {
        color: white;
        background: transparent;
        border: 1px solid transparent;
    }

    .controls-section :global(button:hover) {
        background: rgba(255, 255, 255, 0.2);
        border-color: rgba(255, 255, 255, 0.3);
    }

    .controls-section :global(.btn) {
        background: transparent;
        border: 1px solid transparent;
    }

    .controls-section :global(.btn:hover) {
        background: rgba(255, 255, 255, 0.2);
        border-color: rgba(255, 255, 255, 0.3);
    }

    /* Dark theme adjustments */
    :global(.dark-theme) .sub-header::before {
        background: linear-gradient(135deg, rgba(79, 70, 229, 0.85) 0%, rgba(124, 58, 237, 0.85) 100%);
    }

    :global(.dark-theme) .header-continuation {
        border-bottom-color: rgba(124, 58, 237, 0.3);
    }

    /* Responsive design */
    @media (max-width: 768px) {
        .sub-header {
            height: auto;
            min-height: 45px;
        }

        .header-continuation {
            height: 8px;
        }

        .sub-header-content {
            flex-direction: column;
            align-items: flex-start;
            gap: 0.5rem;
            padding: 0.5rem 1rem;
        }

        .controls-section {
            width: 100%;
            justify-content: flex-start;
            flex-wrap: wrap;
        }

        .page-title {
            font-size: 1rem;
        }

        .page-subtitle {
            font-size: 0.7rem;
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
