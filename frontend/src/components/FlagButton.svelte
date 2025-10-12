<script lang="ts">
	import { FlagImage, UnflagImage, IsFlagged } from '../../wailsjs/go/app/App';
	import { createEventDispatcher } from 'svelte';

	let {
		imageFileId,
		initialFlagged = false,
		showLabel = false,
		size = 'md'
	}: {
		imageFileId: number;
		initialFlagged?: boolean;
		showLabel?: boolean;
		size?: 'sm' | 'md' | 'lg';
	} = $props();

	let isFlagged = $state(initialFlagged);
	let isLoading = $state(false);

	const dispatch = createEventDispatcher();

	const sizeClasses = {
		sm: 'icon-sm',
		md: 'icon-md',
		lg: 'icon-lg'
	};

	async function toggleFlag() {
		isLoading = true;
		try {
			if (isFlagged) {
				await UnflagImage(imageFileId);
				isFlagged = false;
				dispatch('unfavorited', { imageFileId });
				// Dispatch window-level event for other components (like FlaggedCountBadge)
				window.dispatchEvent(new CustomEvent('favoriteChanged'));
			} else {
				await FlagImage(imageFileId, '', []);
				isFlagged = true;
				dispatch('favorited', { imageFileId });
				// Dispatch window-level event for other components (like FlaggedCountBadge)
				window.dispatchEvent(new CustomEvent('favoriteChanged'));
			}
		} catch (err) {
			console.error('Failed to toggle favorite:', err);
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
	title={isFlagged ? 'Remove from favorites' : 'Add to favorites'}
>
	{#if isLoading}
		<svg class="animate-spin" viewBox="0 0 24 24">
			<circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" fill="none"></circle>
			<path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
		</svg>
	{:else if isFlagged}
		<!-- Filled heart icon -->
		<svg viewBox="0 0 24 24" fill="currentColor">
			<path d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z"/>
		</svg>
	{:else}
		<!-- Outline heart icon -->
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
			<path d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z"/>
		</svg>
	{/if}
</button>

{#if showLabel}
	<span class="flag-label">{isFlagged ? 'Favorited' : 'Favorite'}</span>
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
		transition: all 0.2s ease;
		padding: 0;
	}

	.flag-button svg {
		filter: drop-shadow(0 1px 2px rgba(0, 0, 0, 0.1));
	}

	.flag-button:hover:not(:disabled) {
		color: #f59e0b;
		transform: scale(1.1);
	}

	.flag-button:hover:not(:disabled) svg {
		filter: drop-shadow(0 2px 4px rgba(245, 158, 11, 0.4));
	}

	.flag-button.flagged {
		color: #f59e0b;
		animation: heartBeat 0.4s ease-in-out;
	}

	.flag-button.flagged svg {
		filter: drop-shadow(0 2px 4px rgba(245, 158, 11, 0.5));
	}

	:global(.dark-theme) .flag-button {
		color: #d1d5db;
	}

	:global(.dark-theme) .flag-button:hover:not(:disabled) {
		color: #fbbf24;
	}

	:global(.dark-theme) .flag-button:hover:not(:disabled) svg {
		filter: drop-shadow(0 2px 4px rgba(251, 191, 36, 0.5));
	}

	:global(.dark-theme) .flag-button.flagged {
		color: #fbbf24;
	}

	:global(.dark-theme) .flag-button.flagged svg {
		filter: drop-shadow(0 2px 4px rgba(251, 191, 36, 0.6));
	}

	/* Size variants */
	.icon-sm {
		width: 1rem;
		height: 1rem;
	}

	.icon-md {
		width: 1.5rem;
		height: 1.5rem;
	}

	.icon-lg {
		width: 2rem;
		height: 2rem;
	}

	@keyframes heartBeat {
		0%, 100% { transform: scale(1); }
		25% { transform: scale(1.2); }
		50% { transform: scale(1.1); }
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
