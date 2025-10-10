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
