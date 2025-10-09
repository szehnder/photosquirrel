# Plan 005: Frontend Flagging UI Components

## Objective
Add UI elements to flag/unflag images throughout the application.

## Implementation Steps

### 1. Create FlagButton Component

Create `frontend/src/components/FlagButton.svelte`:

```svelte
<script lang="ts">
    import { FlagImage, UnflagImage, IsFlagged } from '../../wailsjs/go/app/App';
    import { createEventDispatcher } from 'svelte';

    export let imageFileId: number;
    export let initialFlagged: boolean = false;
    export let showLabel: boolean = false;
    export let size: 'sm' | 'md' | 'lg' = 'md';

    let isFlagged = $state(initialFlagged);
    let isLoading = $state(false);

    const dispatch = createEventDispatcher();

    const sizeClasses = {
        sm: 'w-4 h-4',
        md: 'w-6 h-6',
        lg: 'w-8 h-8'
    };

    async function toggleFlag() {
        isLoading = true;
        try {
            if (isFlagged) {
                await UnflagImage(imageFileId);
                isFlagged = false;
                dispatch('unflagged', { imageFileId });
            } else {
                await FlagImage(imageFileId, '', []);
                isFlagged = true;
                dispatch('flagged', { imageFileId });
            }
        } catch (err) {
            console.error('Failed to toggle flag:', err);
            // TODO: Show error toast
        } finally {
            isLoading = false;
        }
    }

    // Refresh flag status on mount
    $effect(() => {
        IsFlagged(imageFileId).then(flagged => {
            isFlagged = flagged;
        });
    });
</script>

<button
    class="flag-button {sizeClasses[size]}"
    class:flagged={isFlagged}
    class:loading={isLoading}
    onclick={toggleFlag}
    disabled={isLoading}
    title={isFlagged ? 'Unflag image' : 'Flag image'}
>
    {#if isLoading}
        <svg class="animate-spin" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" fill="none"></circle>
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
        </svg>
    {:else if isFlagged}
        <!-- Filled star icon -->
        <svg viewBox="0 0 24 24" fill="currentColor">
            <path d="M12 2l3.09 6.26L22 9.27l-5 4.87 1.18 6.88L12 17.77l-6.18 3.25L7 14.14 2 9.27l6.91-1.01L12 2z"/>
        </svg>
    {:else}
        <!-- Outline star icon -->
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M12 2l3.09 6.26L22 9.27l-5 4.87 1.18 6.88L12 17.77l-6.18 3.25L7 14.14 2 9.27l6.91-1.01L12 2z"/>
        </svg>
    {/if}
</button>

{#if showLabel}
    <span class="flag-label">{isFlagged ? 'Flagged' : 'Flag'}</span>
{/if}

<style>
    .flag-button {
        display: inline-flex;
        align-items: center;
        justify-content: center;
        background: transparent;
        border: none;
        cursor: pointer;
        color: #9ca3af;
        transition: color 0.2s, transform 0.1s;
        padding: 0.25rem;
    }

    .flag-button:hover:not(:disabled) {
        color: #fbbf24;
        transform: scale(1.1);
    }

    .flag-button.flagged {
        color: #fbbf24;
    }

    .flag-button:disabled {
        opacity: 0.5;
        cursor: not-allowed;
    }

    .flag-label {
        margin-left: 0.5rem;
        font-size: 0.875rem;
    }
</style>
```

### 2. Add Flag Button to Image Grid

In `frontend/src/components/ImagesGrid.svelte`:

```svelte
<!-- Add to image card overlay -->
<div class="image-actions">
    <FlagButton
        imageFileId={image.id}
        initialFlagged={image.is_flagged}
        size="md"
        on:flagged={handleImageFlagged}
        on:unflagged={handleImageUnflagged}
    />
</div>

<script>
import FlagButton from './FlagButton.svelte';

function handleImageFlagged(event) {
    const { imageFileId } = event.detail;
    // Update local state
    const idx = images.findIndex(img => img.id === imageFileId);
    if (idx >= 0) {
        images[idx].is_flagged = true;
    }
    // Update flagged count in header
    updateFlaggedCount();
}

function handleImageUnflagged(event) {
    const { imageFileId } = event.detail;
    const idx = images.findIndex(img => img.id === imageFileId);
    if (idx >= 0) {
        images[idx].is_flagged = false;
    }
    updateFlaggedCount();
}
</script>

<style>
.image-actions {
    position: absolute;
    top: 0.5rem;
    right: 0.5rem;
    display: flex;
    gap: 0.5rem;
    opacity: 0;
    transition: opacity 0.2s;
}

.image-card:hover .image-actions {
    opacity: 1;
}
</style>
```

### 3. Add Flag Button to Comparison Modal

In `frontend/src/components/ImageComparisonModal.svelte`:

```svelte
<!-- Add below each image in side-by-side view -->
<div class="comparison-actions">
    <FlagButton
        imageFileId={leftImage.id}
        initialFlagged={leftImage.is_flagged}
        size="lg"
        showLabel={true}
    />
</div>
```

### 4. Create Flagged Images Counter Badge

Create `frontend/src/components/FlaggedCountBadge.svelte`:

```svelte
<script lang="ts">
    import { GetFlaggedImagesCount } from '../../wailsjs/go/app/App';
    import { createEventDispatcher } from 'svelte';

    let count = $state(0);
    const dispatch = createEventDispatcher();

    async function refreshCount() {
        try {
            count = await GetFlaggedImagesCount();
        } catch (err) {
            console.error('Failed to get flagged count:', err);
        }
    }

    // Refresh on mount
    $effect(() => {
        refreshCount();
    });

    // Export refresh function for parent components
    export function refresh() {
        refreshCount();
    }
</script>

<button
    class="flagged-badge"
    class:has-items={count > 0}
    onclick={() => dispatch('click')}
    title="View flagged images"
>
    <svg class="icon" viewBox="0 0 24 24" fill="currentColor">
        <path d="M12 2l3.09 6.26L22 9.27l-5 4.87 1.18 6.88L12 17.77l-6.18 3.25L7 14.14 2 9.27l6.91-1.01L12 2z"/>
    </svg>
    {#if count > 0}
        <span class="badge-count">{count}</span>
    {/if}
</button>

<style>
    .flagged-badge {
        position: relative;
        display: inline-flex;
        align-items: center;
        padding: 0.5rem 1rem;
        background: #374151;
        border: 1px solid #4b5563;
        border-radius: 0.5rem;
        cursor: pointer;
        transition: all 0.2s;
        color: #9ca3af;
    }

    .flagged-badge.has-items {
        color: #fbbf24;
        border-color: #fbbf24;
    }

    .flagged-badge:hover {
        background: #4b5563;
    }

    .icon {
        width: 1.5rem;
        height: 1.5rem;
    }

    .badge-count {
        margin-left: 0.5rem;
        font-weight: 600;
        font-size: 0.875rem;
    }
</style>
```

### 5. Add Badge to Header

In `frontend/src/App.svelte` or main layout:

```svelte
<div class="header-actions">
    <FlaggedCountBadge
        bind:this={flaggedCountBadge}
        on:click={openFlaggedImagesModal}
    />
</div>
```

## Testing Checklist
- [ ] Flag button appears on image hover
- [ ] Can flag/unflag from grid view
- [ ] Can flag/unflag from comparison modal
- [ ] Badge shows correct count
- [ ] Badge updates when images flagged/unflagged
- [ ] Visual feedback on interaction
- [ ] Icons render correctly
- [ ] Accessibility (keyboard navigation, labels)

## Files to Create/Modify
- `frontend/src/components/FlagButton.svelte` (new)
- `frontend/src/components/FlaggedCountBadge.svelte` (new)
- `frontend/src/components/ImagesGrid.svelte` (modify)
- `frontend/src/components/ImageComparisonModal.svelte` (modify)
- `frontend/src/App.svelte` (modify)

## Completion Criteria
- Flag button component working
- Badge component showing count
- Integrated into all relevant views
- Smooth animations
- Proper state management
- Event handling working
