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
