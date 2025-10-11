<script lang="ts">
	import { GetFlaggedImagesCount } from '../../wailsjs/go/app/App';
	import { createEventDispatcher } from 'svelte';

	let count = $state(0);
	const dispatch = createEventDispatcher();

	async function refreshCount() {
		try {
			count = await GetFlaggedImagesCount();
		} catch (err) {
			console.error('Failed to get favorited count:', err);
		}
	}

	// Refresh on mount
	$effect(() => {
		refreshCount();

		// Listen for favorite changes from any component
		const handleFavoriteChange = () => {
			refreshCount();
		};
		window.addEventListener('favoriteChanged', handleFavoriteChange);

		// Cleanup event listener
		return () => {
			window.removeEventListener('favoriteChanged', handleFavoriteChange);
		};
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
	title="View favorited images"
>
	<svg class="icon" viewBox="0 0 24 24" fill="currentColor">
		<path d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z"/>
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
		border: 2px solid #4b5563;
		border-radius: 0.5rem;
		cursor: pointer;
		transition: all 0.2s;
		color: #9ca3af;
	}

	.flagged-badge.has-items {
		color: #fbbf24;
		border-color: #fbbf24;
		background: linear-gradient(135deg, #374151 0%, #451a03 100%);
		animation: pulse 2s ease-in-out infinite;
	}

	.flagged-badge:hover {
		background: #4b5563;
		transform: translateY(-1px);
	}

	.flagged-badge.has-items:hover {
		background: linear-gradient(135deg, #4b5563 0%, #78350f 100%);
	}

	.icon {
		width: 1.75rem;
		height: 1.75rem;
	}

	.badge-count {
		margin-left: 0.5rem;
		font-weight: 700;
		font-size: 1rem;
		background: #fbbf24;
		color: #1f2937;
		padding: 0.125rem 0.5rem;
		border-radius: 0.375rem;
		min-width: 1.5rem;
		text-align: center;
		box-shadow: 0 2px 4px rgba(0, 0, 0, 0.2);
	}

	@keyframes pulse {
		0%, 100% {
			box-shadow: 0 0 0 0 rgba(251, 191, 36, 0.4);
		}
		50% {
			box-shadow: 0 0 0 8px rgba(251, 191, 36, 0);
		}
	}
</style>
