<script lang="ts">
	import { GetFlaggedImages, UpdateFlaggedImageNotes, GetImageThumbnail } from '../../wailsjs/go/app/App';
	import { models } from '../../wailsjs/go/models';
	import FlagButton from './FlagButton.svelte';
	import ExportDialog from './ExportDialog.svelte';

	let { isOpen = $bindable(false) } = $props();

	let flaggedImages = $state<models.FlaggedImage[]>([]);
	let isLoading = $state(false);
	let selectedImages = $state<Set<number>>(new Set());
	let showExportDialog = $state(false);
	let editingNotes = $state<Map<number, string>>(new Map());
	let thumbnails = $state<Map<number, string>>(new Map()); // Map of image_file_id to base64 thumbnail

	async function loadFlaggedImages() {
		isLoading = true;
		try {
			flaggedImages = await GetFlaggedImages();
			// Load thumbnails for each image
			await loadThumbnails();
		} catch (err) {
			console.error('Failed to load favorited images:', err);
		} finally {
			isLoading = false;
		}
	}

	async function loadThumbnails() {
		// Load thumbnails in parallel for all images
		const thumbnailPromises = flaggedImages.map(async (flagged) => {
			try {
				const thumbnailData = await GetImageThumbnail(flagged.image_file_id);
				thumbnails.set(flagged.image_file_id, thumbnailData);
			} catch (err) {
				console.error(`Failed to load thumbnail for image ${flagged.image_file_id}:`, err);
			}
		});
		await Promise.all(thumbnailPromises);
		// Trigger reactivity
		thumbnails = thumbnails;
	}

	function toggleSelection(imageId: number) {
		if (selectedImages.has(imageId)) {
			selectedImages.delete(imageId);
		} else {
			selectedImages.add(imageId);
		}
		selectedImages = selectedImages; // Trigger reactivity
	}

	function selectAll() {
		selectedImages = new Set(flaggedImages.map(f => f.image_file_id));
	}

	function deselectAll() {
		selectedImages = new Set();
	}

	async function saveNotes(imageFileId: number) {
		const notes = editingNotes.get(imageFileId) || '';
		try {
			await UpdateFlaggedImageNotes(imageFileId, notes);
			// Update local state
			const idx = flaggedImages.findIndex(f => f.image_file_id === imageFileId);
			if (idx >= 0) {
				flaggedImages[idx].notes = notes;
			}
		} catch (err) {
			console.error('Failed to save notes:', err);
		}
	}

	function handleUnfavorited(event: CustomEvent) {
		const { imageFileId } = event.detail;
		flaggedImages = flaggedImages.filter(f => f.image_file_id !== imageFileId);
		selectedImages.delete(imageFileId);
		selectedImages = selectedImages;
	}

	function openExportDialog() {
		showExportDialog = true;
	}

	function handleExportComplete(event: CustomEvent) {
		showExportDialog = false;
		const { successCount, exportPath } = event.detail;

		// Refresh the flagged images list to update export status
		loadFlaggedImages();

		// Clear selections
		selectedImages = new Set();

		// Dispatch a custom event to show toast notification
		window.dispatchEvent(new CustomEvent('showToast', {
			detail: {
				message: `Successfully exported ${successCount} image${successCount !== 1 ? 's' : ''} to ${exportPath}`,
				type: 'success'
			}
		}));
	}

	function handleClose() {
		isOpen = false;
	}

	// Load images when modal opens
	$effect(() => {
		if (isOpen) {
			loadFlaggedImages();
		}
	});
</script>

{#if isOpen}
<div class="modal-overlay" onclick={handleClose} role="dialog" aria-modal="true">
	<div class="modal-content" onclick={(e) => e.stopPropagation()}>
		<div class="modal-header">
			<h2>Favorite Images ({flaggedImages.length})</h2>
			<button class="close-button" onclick={handleClose} title="Close">×</button>
		</div>

		<div class="modal-toolbar">
			<div class="selection-controls">
				<button class="btn-secondary btn-sm" onclick={selectAll}>Select All</button>
				<button class="btn-secondary btn-sm" onclick={deselectAll}>Deselect All</button>
				<span class="selection-count">{selectedImages.size} selected</span>
			</div>

			<button
				class="btn-primary"
				onclick={openExportDialog}
				disabled={flaggedImages.length === 0}
			>
				Export Images ({selectedImages.size > 0 ? selectedImages.size : 'All'})
			</button>
		</div>

		<div class="modal-body">
			{#if isLoading}
				<div class="loading">Loading favorite images...</div>
			{:else if flaggedImages.length === 0}
				<div class="empty-state">
					<p>No favorite images yet.</p>
					<p class="text-sm text-gray-400">Click the heart icon on any image to add it to your favorites.</p>
				</div>
			{:else}
				<div class="flagged-images-grid">
					{#each flaggedImages as flagged (flagged.id)}
						<div class="flagged-image-card" class:selected={selectedImages.has(flagged.image_file_id)}>
							<div class="image-checkbox">
								<input
									type="checkbox"
									checked={selectedImages.has(flagged.image_file_id)}
									onchange={() => toggleSelection(flagged.image_file_id)}
								/>
							</div>

							<div class="image-preview">
								{#if thumbnails.get(flagged.image_file_id)}
									<img
										src={`data:image/jpeg;base64,${thumbnails.get(flagged.image_file_id)}`}
										alt={flagged.image_file?.filename}
									/>
								{:else}
									<div class="loading-placeholder">Loading...</div>
								{/if}
							</div>

							<div class="image-details">
								<div class="image-filename" title={flagged.image_file?.full_path}>
									{flagged.image_file?.filename}
								</div>

								<div class="image-meta">
									<span class="meta-item">
										{flagged.image_file?.width}×{flagged.image_file?.height}
									</span>
									<span class="meta-item">
										{((flagged.image_file?.file_size || 0) / 1024 / 1024).toFixed(2)} MB
									</span>
								</div>

								<div class="flagged-date">
									Added: {new Date(flagged.flagged_at).toLocaleDateString()}
								</div>

								<textarea
									class="notes-input"
									placeholder="Add notes..."
									value={editingNotes.get(flagged.image_file_id) ?? flagged.notes}
									oninput={(e) => editingNotes.set(flagged.image_file_id, e.currentTarget.value)}
									onblur={() => saveNotes(flagged.image_file_id)}
								></textarea>

								<div class="image-actions">
									<FlagButton
										imageFileId={flagged.image_file_id}
										initialFlagged={true}
										size="md"
										showLabel={true}
										on:unfavorited={handleUnfavorited}
									/>
								</div>
							</div>
						</div>
					{/each}
				</div>
			{/if}
		</div>
	</div>
</div>
{/if}

{#if showExportDialog}
	<ExportDialog
		bind:isOpen={showExportDialog}
		selectedImageIds={selectedImages.size > 0 ? Array.from(selectedImages) : null}
		on:complete={handleExportComplete}
	/>
{/if}

<style>
	.modal-overlay {
		position: fixed;
		top: 0;
		left: 0;
		right: 0;
		bottom: 0;
		background-color: rgba(0, 0, 0, 0.6);
		display: flex;
		justify-content: center;
		align-items: center;
		z-index: 10000;
		padding: 1rem;
	}

	.modal-content {
		background-color: white;
		border-radius: 1rem;
		width: 90vw;
		max-width: 1200px;
		max-height: 90vh;
		display: flex;
		flex-direction: column;
		box-shadow: 0 25px 50px -12px rgba(0, 0, 0, 0.25);
		position: relative;
		z-index: 10000;
		border: 1px solid #e5e7eb;
	}

	:global(.dark-theme) .modal-content {
		background-color: #1f2937;
		border-color: #374151;
	}

	.modal-header {
		display: flex;
		justify-content: space-between;
		align-items: center;
		padding: 1.5rem;
		border-bottom: 1px solid #e5e7eb;
	}

	:global(.dark-theme) .modal-header {
		border-bottom-color: #374151;
	}

	.modal-header h2 {
		color: #1f2937;
		margin: 0;
	}

	:global(.dark-theme) .modal-header h2 {
		color: #fff;
	}

	.modal-toolbar {
		display: flex;
		justify-content: space-between;
		align-items: center;
		padding: 1rem 1.5rem;
		border-bottom: 1px solid #e5e7eb;
		background: #f9fafb;
	}

	:global(.dark-theme) .modal-toolbar {
		border-bottom-color: #374151;
		background: #111827;
	}

	.selection-controls {
		display: flex;
		gap: 0.5rem;
		align-items: center;
	}

	.selection-count {
		margin-left: 0.5rem;
		color: #6b7280;
		font-size: 0.875rem;
	}

	:global(.dark-theme) .selection-count {
		color: #9ca3af;
	}

	.modal-body {
		flex: 1;
		overflow-y: auto;
		padding: 1.5rem;
		background: white;
		/* Optimize for large lists */
		will-change: scroll-position;
		-webkit-overflow-scrolling: touch;
	}

	:global(.dark-theme) .modal-body {
		background: #1f2937;
	}

	/* Smooth scrolling for large lists */
	.modal-body::-webkit-scrollbar {
		width: 10px;
	}

	.modal-body::-webkit-scrollbar-track {
		background: #f3f4f6;
	}

	:global(.dark-theme) .modal-body::-webkit-scrollbar-track {
		background: #111827;
	}

	.modal-body::-webkit-scrollbar-thumb {
		background: #d1d5db;
		border-radius: 5px;
	}

	:global(.dark-theme) .modal-body::-webkit-scrollbar-thumb {
		background: #4b5563;
	}

	.modal-body::-webkit-scrollbar-thumb:hover {
		background: #9ca3af;
	}

	:global(.dark-theme) .modal-body::-webkit-scrollbar-thumb:hover {
		background: #6b7280;
	}

	.flagged-images-grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
		gap: 1.5rem;
		/* GPU acceleration for smooth scrolling with many items */
		transform: translateZ(0);
		backface-visibility: hidden;
	}

	.flagged-image-card {
		background: #f9fafb;
		border: 2px solid #e5e7eb;
		border-radius: 0.5rem;
		overflow: hidden;
		transition: all 0.2s;
		position: relative;
		/* Optimize rendering for large lists */
		contain: layout style paint;
	}

	:global(.dark-theme) .flagged-image-card {
		background: #111827;
		border-color: #374151;
	}

	.flagged-image-card.selected {
		border-color: #3b82f6;
		box-shadow: 0 0 0 3px rgba(59, 130, 246, 0.2);
	}

	.image-checkbox {
		position: absolute;
		top: 0.5rem;
		left: 0.5rem;
		z-index: 10;
	}

	.image-checkbox input {
		width: 1.25rem;
		height: 1.25rem;
		cursor: pointer;
	}

	.image-preview {
		width: 100%;
		height: 200px;
		overflow: hidden;
		background: #1f2937;
		display: flex;
		align-items: center;
		justify-content: center;
	}

	:global(.dark-theme) .image-preview {
		background: #000;
	}

	.image-preview img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}

	.image-details {
		padding: 1rem;
	}

	.image-filename {
		font-weight: 600;
		margin-bottom: 0.5rem;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
		color: #1f2937;
	}

	:global(.dark-theme) .image-filename {
		color: #fff;
	}

	.image-meta {
		display: flex;
		gap: 1rem;
		font-size: 0.75rem;
		color: #6b7280;
		margin-bottom: 0.5rem;
	}

	:global(.dark-theme) .image-meta {
		color: #9ca3af;
	}

	.flagged-date {
		font-size: 0.75rem;
		color: #fbbf24;
		margin-bottom: 0.75rem;
	}

	.notes-input {
		width: 100%;
		min-height: 60px;
		padding: 0.5rem;
		background: white;
		border: 1px solid #d1d5db;
		border-radius: 0.25rem;
		color: #1f2937;
		font-size: 0.875rem;
		resize: vertical;
		margin-bottom: 0.75rem;
	}

	:global(.dark-theme) .notes-input {
		background: #1f2937;
		border-color: #374151;
		color: #fff;
	}

	.notes-input:focus {
		outline: none;
		border-color: #3b82f6;
		ring: 2px;
		ring-color: rgba(59, 130, 246, 0.2);
	}

	.image-actions {
		display: flex;
		align-items: center;
	}

	.close-button {
		background: none;
		border: none;
		font-size: 2rem;
		cursor: pointer;
		color: #6b7280;
		line-height: 1;
		transition: color 0.2s;
	}

	.close-button:hover {
		color: #1f2937;
	}

	:global(.dark-theme) .close-button {
		color: #9ca3af;
	}

	:global(.dark-theme) .close-button:hover {
		color: #fff;
	}

	.empty-state {
		text-align: center;
		padding: 3rem;
		color: #6b7280;
	}

	:global(.dark-theme) .empty-state {
		color: #9ca3af;
	}

	.text-gray-400 {
		color: #9ca3af;
	}

	.loading {
		text-align: center;
		padding: 3rem;
		color: #6b7280;
	}

	:global(.dark-theme) .loading {
		color: #9ca3af;
	}

	.btn-primary,
	.btn-secondary {
		padding: 0.5rem 1rem;
		border-radius: 0.375rem;
		font-weight: 500;
		cursor: pointer;
		transition: all 0.2s;
	}

	.btn-primary {
		background: #3b82f6;
		border: none;
		color: #fff;
	}

	.btn-primary:hover:not(:disabled) {
		background: #2563eb;
	}

	.btn-primary:disabled {
		opacity: 0.5;
		cursor: not-allowed;
	}

	.btn-secondary {
		background: transparent;
		border: 1px solid #d1d5db;
		color: #6b7280;
	}

	:global(.dark-theme) .btn-secondary {
		border-color: #4b5563;
		color: #9ca3af;
	}

	.btn-secondary:hover:not(:disabled) {
		background: #f3f4f6;
		border-color: #9ca3af;
		color: #1f2937;
	}

	:global(.dark-theme) .btn-secondary:hover:not(:disabled) {
		background: #374151;
		border-color: #6b7280;
		color: #fff;
	}

	.btn-sm {
		padding: 0.375rem 0.75rem;
		font-size: 0.875rem;
	}

	.loading-placeholder {
		display: flex;
		align-items: center;
		justify-content: center;
		color: #9ca3af;
		font-size: 0.875rem;
	}

	:global(.dark-theme) .loading-placeholder {
		color: #6b7280;
	}
</style>
