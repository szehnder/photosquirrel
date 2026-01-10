<script lang="ts">
	import { createEventDispatcher } from 'svelte';
	import { BrowserOpenURL } from '../../wailsjs/runtime/runtime';

	export let decision: any;
	export let selected: boolean = false;

	const dispatch = createEventDispatcher();

	function handleToggle() {
		dispatch('toggle');
	}

	function handleViewImage() {
		if (decision.image_file?.file_path) {
			BrowserOpenURL(decision.image_file.file_path);
		}
	}

	$: confidenceClass = decision.confidence === 100 ? 'exact-duplicate' :
	                     decision.confidence > 85 ? 'likely-duplicate' :
	                     'unique';

	$: statusText = decision.confidence === 100 ? 'Exact Duplicate' :
	                decision.confidence > 85 ? `${decision.confidence}% Match` :
	                'Unique';
</script>

<div class="comparison-card" class:selected>
	<div class="card-header">
		<input
			type="checkbox"
			checked={selected}
			on:change={handleToggle}
		/>
		<span class="badge {confidenceClass}">
			{statusText}
		</span>
	</div>

	<div class="image-container" on:click={handleViewImage} role="button" tabindex="0">
		{#if decision.image_file?.thumbnail_path}
			<img
				src={decision.image_file.thumbnail_path}
				alt={decision.image_file?.file_name || 'Image'}
			/>
		{:else}
			<div class="no-thumbnail">
				<span>No Preview</span>
			</div>
		{/if}
	</div>

	<div class="card-body">
		<div class="file-name" title={decision.image_file?.file_name}>
			{decision.image_file?.file_name || 'Unknown'}
		</div>

		{#if decision.matched_baseline_image_id}
			<div class="duplicate-info">
				<small>Matches baseline image #{decision.matched_baseline_image_id}</small>
			</div>
		{/if}

		<div class="file-info">
			<small>
				{#if decision.image_file?.file_size}
					{(decision.image_file.file_size / 1024 / 1024).toFixed(2)} MB
				{/if}
			</small>
		</div>
	</div>
</div>

<style>
	.comparison-card {
		border: 2px solid #ddd;
		border-radius: 8px;
		overflow: hidden;
		background: white;
		transition: all 0.2s;
	}

	.comparison-card.selected {
		border-color: #1976d2;
		box-shadow: 0 0 0 2px rgba(25, 118, 210, 0.2);
	}

	.card-header {
		padding: 8px 12px;
		background: #f5f5f5;
		display: flex;
		align-items: center;
		justify-content: space-between;
	}

	.badge {
		padding: 4px 8px;
		border-radius: 4px;
		font-size: 12px;
		font-weight: 500;
	}

	.badge.unique {
		background: #c8e6c9;
		color: #2e7d32;
	}

	.badge.likely-duplicate {
		background: #fff9c4;
		color: #f57f17;
	}

	.badge.exact-duplicate {
		background: #ffcdd2;
		color: #c62828;
	}

	.image-container {
		width: 100%;
		height: 200px;
		overflow: hidden;
		cursor: pointer;
		background: #f5f5f5;
		display: flex;
		align-items: center;
		justify-content: center;
	}

	.image-container img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}

	.no-thumbnail {
		display: flex;
		align-items: center;
		justify-content: center;
		color: #999;
	}

	.card-body {
		padding: 12px;
	}

	.file-name {
		font-weight: 500;
		margin-bottom: 4px;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}

	.duplicate-info {
		margin-top: 8px;
		padding: 8px;
		background: #fff3cd;
		border-radius: 4px;
	}

	.duplicate-info small {
		color: #856404;
	}

	.file-info {
		margin-top: 4px;
		color: #666;
	}

	input[type="checkbox"] {
		width: 20px;
		height: 20px;
		cursor: pointer;
	}
</style>
