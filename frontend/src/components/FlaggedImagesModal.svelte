<script lang="ts">
	import { GetFlaggedImages, UpdateFlaggedImageNotes, GetImageThumbnail, FlagImage, ImportFlaggedImagesToBaseline, GetBaselineFolder } from '../../wailsjs/go/app/App';
	import { models } from '../../wailsjs/go/models';
	import FlagButton from './FlagButton.svelte';

	let { isOpen = $bindable(false) } = $props();

	let flaggedImages = $state<models.FlaggedImage[]>([]);
	let isLoading = $state(false);
	let selectedImages = $state<Set<number>>(new Set());
	let editingNotes = $state<Map<number, string>>(new Map());
	let thumbnails = $state<Map<number, string>>(new Map());
	let baselineConfigured = $state(false);

	// Detail view state
	let selectedImageForDetail = $state<models.FlaggedImage | null>(null);
	let showDetailView = $state(false);

	// Undo toast state
	let showUndoToast = $state(false);
	let removedImage = $state<models.FlaggedImage | null>(null);
	let undoTimer: ReturnType<typeof setTimeout> | null = null;

	async function loadFlaggedImages() {
		isLoading = true;
		try {
			flaggedImages = await GetFlaggedImages();
			await loadThumbnails();
		} catch (err) {
			console.error('Failed to load favorite images:', err);
		} finally {
			isLoading = false;
		}
	}

	async function loadThumbnails() {
		const thumbnailPromises = flaggedImages.map(async (flagged) => {
			try {
				const thumbnailData = await GetImageThumbnail(flagged.image_file_id);
				thumbnails.set(flagged.image_file_id, thumbnailData);
			} catch (err) {
				console.error(`Failed to load thumbnail for image ${flagged.image_file_id}:`, err);
				// Mark as failed so we can show a placeholder
				thumbnails.set(flagged.image_file_id, 'error');
			}
		});
		await Promise.all(thumbnailPromises);
		thumbnails = thumbnails;
	}

	function toggleSelection(imageId: number) {
		if (selectedImages.has(imageId)) {
			selectedImages.delete(imageId);
		} else {
			selectedImages.add(imageId);
		}
		selectedImages = selectedImages;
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
			const idx = flaggedImages.findIndex(f => f.image_file_id === imageFileId);
			if (idx >= 0) {
				flaggedImages[idx].notes = notes;
			}
		} catch (err) {
			console.error('Failed to save notes:', err);
		}
	}

	function handleUnfavorite(event: CustomEvent) {
		const { imageFileId } = event.detail;

		// Store the removed image for undo
		const removed = flaggedImages.find(f => f.image_file_id === imageFileId);
		if (removed) {
			removedImage = removed;
			showUndoToast = true;

			// Clear any existing timer
			if (undoTimer) {
				clearTimeout(undoTimer);
			}

			// Auto-dismiss after 5 seconds
			undoTimer = setTimeout(() => {
				showUndoToast = false;
				removedImage = null;
			}, 5000);
		}

		flaggedImages = flaggedImages.filter(f => f.image_file_id !== imageFileId);
		selectedImages.delete(imageFileId);
		selectedImages = selectedImages;

		// If we're viewing this image in detail, go back to list
		if (selectedImageForDetail?.image_file_id === imageFileId) {
			showDetailView = false;
			selectedImageForDetail = null;
		}
	}

	async function undoUnfavorite() {
		if (!removedImage) return;

		try {
			// Re-favorite the image
			await FlagImage(removedImage.image_file_id, removedImage.notes || '', []);

			// Reload the list
			await loadFlaggedImages();

			// Dispatch event so other components know
			window.dispatchEvent(new CustomEvent('favoriteChanged'));
		} catch (err) {
			console.error('Failed to undo unfavorite:', err);
		} finally {
			// Close toast
			showUndoToast = false;
			removedImage = null;
			if (undoTimer) {
				clearTimeout(undoTimer);
				undoTimer = null;
			}
		}
	}

	function dismissUndoToast() {
		showUndoToast = false;
		removedImage = null;
		if (undoTimer) {
			clearTimeout(undoTimer);
			undoTimer = null;
		}
	}

	async function importToBaseline() {
		if (!baselineConfigured) {
			window.dispatchEvent(new CustomEvent('showToast', {
				detail: {
					message: 'Baseline folder not configured. Set up in Settings.',
					type: 'error'
				}
			}));
			return;
		}

		isLoading = true;
		try {
			const result = await ImportFlaggedImagesToBaseline();

			// Build success message
			let message = `Successfully imported ${result.imported_count} image${result.imported_count !== 1 ? 's' : ''} to baseline`;
			if (result.skipped_count > 0) {
				message += ` (${result.skipped_count} already imported)`;
			}

			// Show success toast
			window.dispatchEvent(new CustomEvent('showToast', {
				detail: {
					message: message,
					type: 'success'
				}
			}));

			// Show errors if any
			if (result.errors && result.errors.length > 0) {
				console.error('Import errors:', result.errors);
				window.dispatchEvent(new CustomEvent('showToast', {
					detail: {
						message: `Import completed with ${result.errors.length} error(s). Check console for details.`,
						type: 'warning'
					}
				}));
			}

			// Reload flagged images list to remove imported ones
			await loadFlaggedImages();
			selectedImages = new Set();
		} catch (err) {
			console.error('Import failed:', err);
			window.dispatchEvent(new CustomEvent('showToast', {
				detail: {
					message: `Import failed: ${err}`,
					type: 'error'
				}
			}));
		} finally {
			isLoading = false;
		}
	}

	function handleClose() {
		showDetailView = false;
		selectedImageForDetail = null;
		isOpen = false;
	}

	function showImageDetail(flagged: models.FlaggedImage) {
		selectedImageForDetail = flagged;
		showDetailView = true;
	}

	function backToList() {
		showDetailView = false;
		selectedImageForDetail = null;
	}

	function formatFileSize(bytes: number): string {
		if (bytes < 1024) return bytes + ' B';
		if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB';
		if (bytes < 1024 * 1024 * 1024) return (bytes / (1024 * 1024)).toFixed(2) + ' MB';
		return (bytes / (1024 * 1024 * 1024)).toFixed(2) + ' GB';
	}

	// Load images and check baseline when modal opens
	$effect(() => {
		if (isOpen) {
			loadFlaggedImages();
			checkBaselineConfiguration();
		}
	});

	async function checkBaselineConfiguration() {
		try {
			const folder = await GetBaselineFolder();
			baselineConfigured = !!folder;
		} catch (err) {
			baselineConfigured = false;
		}
	}
</script>

{#if isOpen}
<div class="modal-overlay" onclick={handleClose} role="dialog" aria-modal="true">
	<div class="modal-content" onclick={(e) => e.stopPropagation()}>
		<!-- List View Header -->
		{#if !showDetailView}
			<div class="modal-header">
				<h2>Favorite Images ({flaggedImages.length})</h2>
				<button class="close-button" onclick={handleClose} title="Close" aria-label="Close">×</button>
			</div>

			<div class="modal-toolbar">
				<div class="selection-controls">
					<button class="btn-secondary btn-sm" onclick={selectAll}>Select All</button>
					<button class="btn-secondary btn-sm" onclick={deselectAll}>Deselect All</button>
					<span class="selection-count">{selectedImages.size} selected</span>
				</div>

				<button
					class="btn-primary"
					onclick={importToBaseline}
					disabled={flaggedImages.length === 0 || !baselineConfigured || isLoading}
				>
					<svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
						<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4" />
						<polyline points="7 10 12 15 17 10" />
						<line x1="12" y1="15" x2="12" y2="3" />
					</svg>
					Import to Baseline ({flaggedImages.length})
				</button>
			</div>

			{#if !baselineConfigured}
			<div class="warning-banner">
				⚠️ Baseline folder not configured. Set up in Settings to import flagged images.
			</div>
			{/if}
		{:else}
			<!-- Detail View Header -->
			<div class="modal-header detail-header">
				<button class="back-button" onclick={backToList} aria-label="Back to list">
					<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
						<path d="M19 12H5M5 12l7 7M5 12l7-7"/>
					</svg>
					<span>Back</span>
				</button>
				<h2>Image Details</h2>
				<button class="close-button" onclick={handleClose} title="Close" aria-label="Close">×</button>
			</div>
		{/if}

		<!-- Modal Body -->
		<div class="modal-body">
			{#if isLoading}
				<div class="loading">Loading favorite images...</div>
			{:else if showDetailView && selectedImageForDetail}
				<!-- Detail View -->
				<div class="detail-view">
					<div class="detail-image-container">
						{#if thumbnails.get(selectedImageForDetail.image_file_id) && thumbnails.get(selectedImageForDetail.image_file_id) !== 'error'}
							<img
								src={`data:image/jpeg;base64,${thumbnails.get(selectedImageForDetail.image_file_id)}`}
								alt={selectedImageForDetail.image_file?.filename}
								class="detail-image"
							/>
						{:else if thumbnails.get(selectedImageForDetail.image_file_id) === 'error'}
							<div class="error-placeholder">
								<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
									<path d="M10 14l2-2m0 0l2-2m-2 2l-2-2m2 2l2 2m7-2a9 9 0 11-18 0 9 9 0 0118 0z"/>
								</svg>
								<span>Image not available</span>
							</div>
						{:else}
							<div class="loading-placeholder">Loading...</div>
						{/if}

						<!-- Unfavorite button -->
						<div class="detail-unfavorite-btn">
							<FlagButton
								imageFileId={selectedImageForDetail.image_file_id}
								initialFlagged={true}
								size="lg"
								on:unfavorited={handleUnfavorite}
							/>
						</div>
					</div>

					<div class="detail-info">
						<div class="detail-section">
							<h3>File Information</h3>
							<div class="info-grid">
								<div class="info-item">
									<span class="info-label">Filename:</span>
									<span class="info-value">{selectedImageForDetail.image_file?.filename}</span>
								</div>
								<div class="info-item">
									<span class="info-label">Path:</span>
									<span class="info-value path-value" title={selectedImageForDetail.image_file?.full_path}>
										{selectedImageForDetail.image_file?.full_path}
									</span>
								</div>
								<div class="info-item">
									<span class="info-label">Dimensions:</span>
									<span class="info-value">
										{selectedImageForDetail.image_file?.width}×{selectedImageForDetail.image_file?.height}
										{#if selectedImageForDetail.image_file?.width && selectedImageForDetail.image_file?.height}
											({((selectedImageForDetail.image_file.width * selectedImageForDetail.image_file.height) / 1000000).toFixed(1)}MP)
										{/if}
									</span>
								</div>
								<div class="info-item">
									<span class="info-label">File Size:</span>
									<span class="info-value">{formatFileSize(selectedImageForDetail.image_file?.file_size || 0)}</span>
								</div>
								<div class="info-item">
									<span class="info-label">Added to Favorites:</span>
									<span class="info-value favorite-date">
										{new Date(selectedImageForDetail.flagged_at).toLocaleString()}
									</span>
								</div>
							</div>
						</div>

						<div class="detail-section">
							<h3>Notes</h3>
							<textarea
								class="detail-notes-input"
								placeholder="Add notes about this image..."
								value={editingNotes.get(selectedImageForDetail.image_file_id) ?? selectedImageForDetail.notes}
								oninput={(e) => editingNotes.set(selectedImageForDetail.image_file_id, e.currentTarget.value)}
								onblur={() => saveNotes(selectedImageForDetail.image_file_id)}
							></textarea>
						</div>
					</div>
				</div>
			{:else if flaggedImages.length === 0}
				<div class="empty-state">
					<svg class="empty-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
						<path d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z"/>
					</svg>
					<p>No favorite images yet.</p>
					<p class="text-gray-400">Click the heart icon on any image to add it to your favorites.</p>
				</div>
			{:else}
				<!-- List View Grid -->
				<div class="flagged-images-grid">
					{#each flaggedImages as flagged (flagged.id)}
						<div class="flagged-image-card" class:selected={selectedImages.has(flagged.image_file_id)}>
							<div class="image-checkbox">
								<input
									type="checkbox"
									checked={selectedImages.has(flagged.image_file_id)}
									onchange={() => toggleSelection(flagged.image_file_id)}
									aria-label="Select image"
								/>
							</div>

							<!-- Unfavorite button in card -->
							<div class="card-unfavorite-btn">
								<div class="unfavorite-btn-wrapper">
									<FlagButton
										imageFileId={flagged.image_file_id}
										initialFlagged={true}
										size="md"
										on:unfavorited={handleUnfavorite}
									/>
								</div>
							</div>

							<button class="image-preview-btn" onclick={() => showImageDetail(flagged)} aria-label="View image details">
								{#if thumbnails.get(flagged.image_file_id) && thumbnails.get(flagged.image_file_id) !== 'error'}
									<img
										src={`data:image/jpeg;base64,${thumbnails.get(flagged.image_file_id)}`}
										alt={flagged.image_file?.filename}
									/>
								{:else if thumbnails.get(flagged.image_file_id) === 'error'}
									<div class="error-placeholder">
										<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
											<path d="M10 14l2-2m0 0l2-2m-2 2l-2-2m2 2l2 2m7-2a9 9 0 11-18 0 9 9 0 0118 0z"/>
										</svg>
										<span>Not available</span>
									</div>
								{:else}
									<div class="loading-placeholder">Loading...</div>
								{/if}
							</button>

							<div class="image-details">
								<div class="image-filename" title={flagged.image_file?.full_path}>
									{flagged.image_file?.filename}
								</div>

								<div class="image-meta">
									<span class="meta-item">
										{flagged.image_file?.width}×{flagged.image_file?.height}
									</span>
									<span class="meta-item">
										{formatFileSize(flagged.image_file?.file_size || 0)}
									</span>
								</div>

								<div class="flagged-date">
									Added: {new Date(flagged.flagged_at).toLocaleDateString()}
								</div>
							</div>
						</div>
					{/each}
				</div>
			{/if}
		</div>

		<!-- Undo Toast -->
		{#if showUndoToast && removedImage}
			<div class="undo-toast">
				<div class="undo-toast-content">
					<svg class="undo-icon" viewBox="0 0 24 24" fill="currentColor">
						<path d="M9 1v2h12V1H9zm0 16h12v-2H9v2zm3-8 8 8-8 8V1l8 8z"/>
					</svg>
					<span class="undo-message">
						Removed <strong>{removedImage.image_file?.filename || 'image'}</strong> from favorites
					</span>
					<div class="undo-actions">
						<button class="undo-button" onclick={undoUnfavorite}>
							<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
								<path d="M9 14l-4-4 4-4M5 10h9a4 4 0 0 1 0 8h-1"/>
							</svg>
							Undo
						</button>
						<button class="dismiss-button" onclick={dismissUndoToast} aria-label="Dismiss">
							×
						</button>
					</div>
				</div>
			</div>
		{/if}
	</div>
</div>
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

	.detail-header {
		display: grid;
		grid-template-columns: auto 1fr auto;
		gap: 1rem;
	}

	.back-button {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		padding: 0.5rem 1rem;
		background: transparent;
		border: 1px solid #d1d5db;
		border-radius: 0.5rem;
		color: #6b7280;
		cursor: pointer;
		transition: all 0.2s;
		font-weight: 500;
	}

	.back-button svg {
		width: 1.25rem;
		height: 1.25rem;
	}

	.back-button:hover {
		background: #f3f4f6;
		border-color: #9ca3af;
		color: #1f2937;
	}

	:global(.dark-theme) .back-button {
		border-color: #4b5563;
		color: #9ca3af;
	}

	:global(.dark-theme) .back-button:hover {
		background: #374151;
		border-color: #6b7280;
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

	.warning-banner {
		padding: 1rem 1.5rem;
		background-color: #fef3c7;
		color: #92400e;
		border-bottom: 1px solid #fbbf24;
		display: flex;
		align-items: center;
		gap: 0.5rem;
		font-weight: 500;
	}

	:global(.dark-theme) .warning-banner {
		background-color: #78350f;
		color: #fef3c7;
		border-bottom-color: #b45309;
	}

	.icon {
		width: 1rem;
		height: 1rem;
		display: inline-block;
		vertical-align: middle;
		margin-right: 0.25rem;
	}

	.modal-body {
		flex: 1;
		overflow-y: auto;
		padding: 1.5rem;
		background: white;
	}

	:global(.dark-theme) .modal-body {
		background: #1f2937;
	}

	.flagged-images-grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
		gap: 1.5rem;
	}

	.flagged-image-card {
		background: #f9fafb;
		border: 2px solid #e5e7eb;
		border-radius: 0.75rem;
		overflow: hidden;
		transition: all 0.2s;
		position: relative;
	}

	.flagged-image-card:hover {
		border-color: #d1d5db;
		box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1);
	}

	:global(.dark-theme) .flagged-image-card {
		background: #111827;
		border-color: #374151;
	}

	:global(.dark-theme) .flagged-image-card:hover {
		border-color: #4b5563;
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
		background: rgba(255, 255, 255, 0.9);
		border-radius: 0.25rem;
		padding: 0.25rem;
		box-shadow: 0 1px 3px rgba(0, 0, 0, 0.2);
	}

	.image-checkbox input {
		width: 1.25rem;
		height: 1.25rem;
		cursor: pointer;
		margin: 0;
	}

	.card-unfavorite-btn {
		position: absolute;
		top: 0.5rem;
		right: 0.5rem;
		z-index: 10;
	}

	.unfavorite-btn-wrapper {
		background-color: rgba(255, 255, 255, 0.9);
		border-radius: 50%;
		padding: 0;
		box-shadow: 0 2px 8px rgba(0, 0, 0, 0.25);
		transition: all 0.2s ease;
		border: 2px solid rgba(0, 0, 0, 0.08);
		display: flex;
		align-items: center;
		justify-content: center;
		width: 1.75rem;
		height: 1.75rem;
		overflow: hidden;
	}

	.unfavorite-btn-wrapper:hover {
		background-color: rgba(255, 255, 255, 1);
		transform: scale(1.1);
		box-shadow: 0 4px 12px rgba(0, 0, 0, 0.3);
		border-color: rgba(251, 191, 36, 0.3);
	}

	:global(.dark-theme) .unfavorite-btn-wrapper {
		background-color: rgba(31, 41, 55, 0.9);
		border-color: rgba(255, 255, 255, 0.15);
	}

	:global(.dark-theme) .unfavorite-btn-wrapper:hover {
		background-color: rgba(31, 41, 55, 1);
		border-color: rgba(251, 191, 36, 0.3);
	}

	.unfavorite-btn-wrapper :global(.flag-button) {
		padding: 0;
		width: 100%;
		height: 100%;
		border-radius: 50%;
	}

	.unfavorite-btn-wrapper :global(.flag-button svg) {
		width: 1.25rem;
		height: 1.25rem;
	}

	.image-preview-btn {
		width: 100%;
		height: 200px;
		overflow: hidden;
		background: #1f2937;
		display: flex;
		align-items: center;
		justify-content: center;
		border: none;
		padding: 0;
		cursor: pointer;
		transition: opacity 0.2s;
	}

	.image-preview-btn:hover {
		opacity: 0.9;
	}

	:global(.dark-theme) .image-preview-btn {
		background: #000;
	}

	.image-preview-btn img {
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
	}

	/* Detail View Styles */
	.detail-view {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 2rem;
		height: 100%;
	}

	@media (max-width: 1024px) {
		.detail-view {
			grid-template-columns: 1fr;
		}
	}

	.detail-image-container {
		position: relative;
		background: #1f2937;
		border-radius: 0.5rem;
		overflow: hidden;
		display: flex;
		align-items: center;
		justify-content: center;
		min-height: 400px;
	}

	:global(.dark-theme) .detail-image-container {
		background: #000;
	}

	.detail-image {
		max-width: 100%;
		max-height: 70vh;
		object-fit: contain;
	}

	.detail-unfavorite-btn {
		position: absolute;
		top: 1rem;
		right: 1rem;
		background: rgba(255, 255, 255, 0.95);
		border-radius: 50%;
		padding: 0.75rem;
		box-shadow: 0 4px 12px rgba(0, 0, 0, 0.3);
		transition: all 0.2s;
	}

	.detail-unfavorite-btn:hover {
		transform: scale(1.1);
	}

	.detail-info {
		overflow-y: auto;
		padding-right: 0.5rem;
	}

	.detail-section {
		margin-bottom: 2rem;
	}

	.detail-section h3 {
		color: #1f2937;
		font-size: 1.125rem;
		font-weight: 600;
		margin: 0 0 1rem 0;
		border-bottom: 2px solid #e5e7eb;
		padding-bottom: 0.5rem;
	}

	:global(.dark-theme) .detail-section h3 {
		color: #fff;
		border-color: #374151;
	}

	.info-grid {
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
	}

	.info-item {
		display: grid;
		grid-template-columns: 140px 1fr;
		gap: 1rem;
		align-items: start;
	}

	.info-label {
		font-weight: 600;
		color: #6b7280;
		font-size: 0.875rem;
	}

	:global(.dark-theme) .info-label {
		color: #9ca3af;
	}

	.info-value {
		color: #1f2937;
		font-size: 0.875rem;
		word-break: break-word;
	}

	:global(.dark-theme) .info-value {
		color: #e5e7eb;
	}

	.path-value {
		font-family: 'Courier New', monospace;
		font-size: 0.8rem;
		color: #6b7280;
	}

	:global(.dark-theme) .path-value {
		color: #9ca3af;
	}

	.favorite-date {
		color: #fbbf24;
		font-weight: 500;
	}

	.detail-notes-input {
		width: 100%;
		min-height: 150px;
		padding: 0.75rem;
		background: white;
		border: 1px solid #d1d5db;
		border-radius: 0.5rem;
		color: #1f2937;
		font-size: 0.875rem;
		resize: vertical;
		font-family: inherit;
	}

	:global(.dark-theme) .detail-notes-input {
		background: #111827;
		border-color: #374151;
		color: #fff;
	}

	.detail-notes-input:focus {
		outline: none;
		border-color: #3b82f6;
		box-shadow: 0 0 0 3px rgba(59, 130, 246, 0.1);
	}

	.close-button {
		background: none;
		border: none;
		font-size: 2rem;
		cursor: pointer;
		color: #6b7280;
		line-height: 1;
		transition: color 0.2s;
		padding: 0;
		width: 2rem;
		height: 2rem;
		display: flex;
		align-items: center;
		justify-content: center;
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

	.empty-icon {
		width: 4rem;
		height: 4rem;
		margin: 0 auto 1rem;
		color: #d1d5db;
	}

	:global(.dark-theme) .empty-icon {
		color: #6b7280;
	}

	.text-gray-400 {
		color: #9ca3af;
		font-size: 0.875rem;
	}

	.loading, .loading-placeholder {
		text-align: center;
		padding: 3rem;
		color: #6b7280;
	}

	:global(.dark-theme) .loading,
	:global(.dark-theme) .loading-placeholder {
		color: #9ca3af;
	}

	.error-placeholder {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 0.5rem;
		padding: 2rem;
		color: #dc2626;
		text-align: center;
	}

	.error-placeholder svg {
		width: 3rem;
		height: 3rem;
	}

	.error-placeholder span {
		font-size: 0.875rem;
	}

	:global(.dark-theme) .error-placeholder {
		color: #ef4444;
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

	/* Undo Toast Styles */
	.undo-toast {
		position: absolute;
		bottom: 1.5rem;
		left: 50%;
		transform: translateX(-50%);
		z-index: 10001;
		animation: slideUp 0.3s ease-out;
	}

	@keyframes slideUp {
		from {
			transform: translateX(-50%) translateY(100%);
			opacity: 0;
		}
		to {
			transform: translateX(-50%) translateY(0);
			opacity: 1;
		}
	}

	.undo-toast-content {
		background: #1f2937;
		color: white;
		padding: 1rem 1.5rem;
		border-radius: 0.75rem;
		box-shadow: 0 10px 25px rgba(0, 0, 0, 0.3);
		display: flex;
		align-items: center;
		gap: 1rem;
		border: 1px solid #374151;
		min-width: 400px;
		max-width: 600px;
	}

	:global(.dark-theme) .undo-toast-content {
		background: #374151;
		border-color: #4b5563;
	}

	.undo-icon {
		width: 1.25rem;
		height: 1.25rem;
		color: #fbbf24;
		flex-shrink: 0;
	}

	.undo-message {
		flex: 1;
		font-size: 0.875rem;
		line-height: 1.4;
	}

	.undo-message strong {
		color: #fff;
		font-weight: 600;
	}

	.undo-actions {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		flex-shrink: 0;
	}

	.undo-button {
		display: flex;
		align-items: center;
		gap: 0.375rem;
		padding: 0.5rem 1rem;
		background: #3b82f6;
		color: white;
		border: none;
		border-radius: 0.5rem;
		font-weight: 600;
		font-size: 0.875rem;
		cursor: pointer;
		transition: all 0.2s;
	}

	.undo-button svg {
		width: 1rem;
		height: 1rem;
	}

	.undo-button:hover {
		background: #2563eb;
		transform: scale(1.05);
	}

	.undo-button:active {
		transform: scale(0.98);
	}

	.dismiss-button {
		display: flex;
		align-items: center;
		justify-content: center;
		width: 2rem;
		height: 2rem;
		background: transparent;
		color: #9ca3af;
		border: none;
		border-radius: 0.375rem;
		font-size: 1.5rem;
		line-height: 1;
		cursor: pointer;
		transition: all 0.2s;
		padding: 0;
	}

	.dismiss-button:hover {
		background: rgba(255, 255, 255, 0.1);
		color: #fff;
	}

	@media (max-width: 640px) {
		.undo-toast-content {
			min-width: auto;
			max-width: calc(100vw - 2rem);
			flex-wrap: wrap;
		}

		.undo-message {
			flex-basis: 100%;
		}

		.undo-actions {
			width: 100%;
			justify-content: flex-end;
		}
	}
</style>
