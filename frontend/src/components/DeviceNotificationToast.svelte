<script lang="ts">
	import { createEventDispatcher } from 'svelte';
	import { fly, fade } from 'svelte/transition';
	import { goto } from '$app/navigation';

	export let device: any;

	const dispatch = createEventDispatcher();

	function handleReview() {
		goto(`/import?device=${encodeURIComponent(device.path)}`);
		dispatch('dismiss');
	}

	function handleDismiss() {
		dispatch('dismiss');
	}
</script>

<div class="toast" in:fly={{ y: -20, duration: 300 }} out:fade>
	<div class="toast-icon">
		{#if device.is_camera_card || device.type === 'sd_card'}
			📷
		{:else if device.type === 'usb'}
			💾
		{:else}
			💿
		{/if}
	</div>

	<div class="toast-content">
		<h4>{device.name}</h4>
		<p>{device.image_count_capped ? '100+' : device.image_count} photo{device.image_count !== 1 ? 's' : ''} detected</p>
	</div>

	<div class="toast-actions">
		<button on:click={handleReview} class="btn-primary-small">
			Review Import
		</button>
		<button on:click={handleDismiss} class="btn-icon" title="Dismiss">
			✕
		</button>
	</div>
</div>

<style>
	.toast {
		background: white;
		color: #333;
		border-radius: 8px;
		box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
		padding: 16px;
		display: flex;
		align-items: center;
		gap: 12px;
		min-width: 320px;
		animation: slideIn 0.3s ease-out;
	}

	.toast-icon {
		font-size: 32px;
	}

	.toast-content {
		flex: 1;
	}

	.toast-content h4 {
		margin: 0 0 4px 0;
		font-size: 16px;
	}

	.toast-content p {
		margin: 0;
		font-size: 14px;
		color: #666;
	}

	.toast-actions {
		display: flex;
		gap: 8px;
	}

	.btn-primary-small {
		background: #1976d2;
		color: white;
		border: none;
		padding: 8px 16px;
		border-radius: 4px;
		cursor: pointer;
		font-size: 14px;
	}

	.btn-primary-small:hover {
		background: #1565c0;
	}

	.btn-icon {
		background: transparent;
		border: none;
		cursor: pointer;
		font-size: 20px;
		padding: 4px 8px;
		color: #666;
	}

	.btn-icon:hover {
		color: #333;
	}

	@keyframes slideIn {
		from {
			transform: translateY(-20px);
			opacity: 0;
		}
		to {
			transform: translateY(0);
			opacity: 1;
		}
	}

	/* Dark theme support */
	:global(.dark-theme) .toast {
		background: #2d2d2d;
		color: #e0e0e0;
		box-shadow: 0 4px 12px rgba(0, 0, 0, 0.4);
	}

	:global(.dark-theme) .toast-content h4 {
		color: #e0e0e0;
	}

	:global(.dark-theme) .toast-content p {
		color: #aaa;
	}

	:global(.dark-theme) .btn-icon {
		color: #aaa;
	}

	:global(.dark-theme) .btn-icon:hover {
		color: #e0e0e0;
	}
</style>
