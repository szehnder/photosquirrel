<script lang="ts">
    import { createEventDispatcher, onMount } from 'svelte';

    export let message: string;
    export let type: 'success' | 'error' | 'info' = 'success';
    export let duration: number = 3000;
    export let show: boolean = false;

    const dispatch = createEventDispatcher();

    let timeoutId: ReturnType<typeof setTimeout>;

    $: if (show && duration > 0) {
        if (timeoutId) clearTimeout(timeoutId);
        timeoutId = setTimeout(() => {
            show = false;
            dispatch('close');
        }, duration);
    }

    onMount(() => {
        return () => {
            if (timeoutId) clearTimeout(timeoutId);
        };
    });

    function handleClose() {
        show = false;
        dispatch('close');
    }

    const typeClasses = {
        success: 'bg-green-500 text-white',
        error: 'bg-red-500 text-white',
        info: 'bg-blue-500 text-white'
    };

    const iconClasses = {
        success: 'text-green-100',
        error: 'text-red-100',
        info: 'text-blue-100'
    };
</script>

{#if show}
    <div
        class="toast-container {typeClasses[type]}"
        role="alert"
        aria-live="assertive"
    >
        <div class="toast-content">
            <div class="flex items-center gap-3">
                <div class="flex-shrink-0">
                    {#if type === 'success'}
                        <svg class="w-6 h-6" fill="currentColor" viewBox="0 0 20 20">
                            <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd"></path>
                        </svg>
                    {:else if type === 'error'}
                        <svg class="w-6 h-6" fill="currentColor" viewBox="0 0 20 20">
                            <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd"></path>
                        </svg>
                    {:else}
                        <svg class="w-6 h-6" fill="currentColor" viewBox="0 0 20 20">
                            <path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7-4a1 1 0 11-2 0 1 1 0 012 0zM9 9a1 1 0 000 2v3a1 1 0 001 1h1a1 1 0 100-2v-3a1 1 0 00-1-1H9z" clip-rule="evenodd"></path>
                        </svg>
                    {/if}
                </div>
                <div class="flex-1 min-w-0">
                    <p class="text-sm font-semibold">
                        {message}
                    </p>
                </div>
                <div class="flex-shrink-0">
                    <button
                        class="toast-close-btn"
                        on:click={handleClose}
                        aria-label="Close notification"
                    >
                        <svg class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
                            <path fill-rule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clip-rule="evenodd"></path>
                        </svg>
                    </button>
                </div>
            </div>
        </div>
    </div>
{/if}

<style>
    .toast-container {
        position: fixed;
        top: 5rem;
        right: 1.5rem;
        z-index: 99999;
        max-width: 420px;
        min-width: 320px;
        border-radius: 0.75rem;
        box-shadow: 0 20px 25px -5px rgba(0, 0, 0, 0.3), 0 10px 10px -5px rgba(0, 0, 0, 0.2);
        transform: translateX(0);
        opacity: 1;
        transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
        animation: slideIn 0.3s ease-out;
        backdrop-filter: blur(8px);
    }

    @keyframes slideIn {
        from {
            transform: translateX(100%);
            opacity: 0;
        }
        to {
            transform: translateX(0);
            opacity: 1;
        }
    }

    .toast-content {
        padding: 1rem 1.25rem;
    }

    .toast-close-btn {
        background: transparent;
        border: none;
        cursor: pointer;
        color: inherit;
        opacity: 0.8;
        transition: opacity 0.2s;
        padding: 0.25rem;
        border-radius: 0.25rem;
    }

    .toast-close-btn:hover {
        opacity: 1;
        background-color: rgba(0, 0, 0, 0.1);
    }

    /* Positioning for mobile */
    @media (max-width: 640px) {
        .toast-container {
            right: 1rem;
            left: 1rem;
            max-width: none;
            min-width: auto;
        }
    }
</style> 