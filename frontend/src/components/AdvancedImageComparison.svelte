<script lang="ts">
	import { onMount, onDestroy, createEventDispatcher } from 'svelte';
	import { writable } from 'svelte/store';

	const dispatch = createEventDispatcher();

	// Props
	export let images: ImageComparisonData[] = [];
	export let activeIndex = 0;
	export let showMetadata = true;
	export let showDifferences = false;
	export let syncZoom = true;
	export let maxImages = 4;

	// Internal state
	let containerElement: HTMLElement;
	let imageElements: HTMLImageElement[] = [];
	let canvasElements: HTMLCanvasElement[] = [];

	const zoomLevel = writable(1);
	const panOffset = writable({ x: 0, y: 0 });
	const isDragging = writable(false);
	const dragStart = writable({ x: 0, y: 0 });
	const hoveredImage = writable(-1);
	const selectedImages = writable(new Set<number>());

	// Advanced comparison state
	let comparisonMode: 'side-by-side' | 'overlay' | 'diff' | 'slider' = 'side-by-side';
	let overlayOpacity = 0.5;
	let showPixelGrid = false;
	let highlightDifferences = false;
	let diffThreshold = 10;

	// Keyboard shortcuts
	let keyboardShortcuts = {
		'KeyJ': () => navigateImage(-1),
		'KeyK': () => navigateImage(1),
		'KeyD': () => deleteSelected(),
		'KeyM': () => toggleMetadata(),
		'KeyF': () => toggleFullscreen(),
		'KeyR': () => resetZoom(),
		'Digit1': () => setComparisonMode('side-by-side'),
		'Digit2': () => setComparisonMode('overlay'),
		'Digit3': () => setComparisonMode('diff'),
		'Digit4': () => setComparisonMode('slider'),
		'Space': () => toggleImageSelection(),
		'Escape': () => closeComparison()
	};

	interface ImageComparisonData {
		id: string;
		url: string;
		thumbnail: string;
		filename: string;
		size: number;
		dimensions: { width: number; height: number };
		format: string;
		metadata: ImageMetadata;
		confidence?: number;
		similarity?: number;
	}

	interface ImageMetadata {
		fileSize: number;
		lastModified: Date;
		exif?: {
			camera?: string;
			lens?: string;
			settings?: string;
			timestamp?: Date;
			gps?: { lat: number; lng: number };
		};
		hash: {
			average?: string;
			difference?: string;
			perception?: string;
		};
		classification?: {
			category: string;
			confidence: number;
			tags: string[];
		};
	}

	// Component lifecycle
	onMount(() => {
		setupEventListeners();
		initializeComparison();
	});

	onDestroy(() => {
		cleanupEventListeners();
	});

	// Event listeners
	function setupEventListeners() {
		document.addEventListener('keydown', handleKeydown);
		document.addEventListener('wheel', handleWheel, { passive: false });
	}

	function cleanupEventListeners() {
		document.removeEventListener('keydown', handleKeydown);
		document.removeEventListener('wheel', handleWheel);
	}

	function handleKeydown(event: KeyboardEvent) {
		if (event.target instanceof HTMLInputElement || event.target instanceof HTMLTextAreaElement) {
			return;
		}

		const handler = keyboardShortcuts[event.code as keyof typeof keyboardShortcuts];
		if (handler) {
			event.preventDefault();
			handler();
		}
	}

	function handleWheel(event: WheelEvent) {
		if (!containerElement?.contains(event.target as Node)) return;

		event.preventDefault();

		const delta = event.deltaY > 0 ? 0.9 : 1.1;
		const newZoom = Math.max(0.1, Math.min(5, $zoomLevel * delta));

		if (syncZoom) {
			zoomLevel.set(newZoom);
		}

		// Calculate zoom center
		const rect = containerElement.getBoundingClientRect();
		const centerX = event.clientX - rect.left;
		const centerY = event.clientY - rect.top;

		// Adjust pan to zoom towards cursor
		const deltaZoom = newZoom - $zoomLevel;
		const newPanX = $panOffset.x - (centerX * deltaZoom) / newZoom;
		const newPanY = $panOffset.y - (centerY * deltaZoom) / newZoom;

		panOffset.set({ x: newPanX, y: newPanY });
	}

	// Image navigation
	function navigateImage(direction: number) {
		const newIndex = Math.max(0, Math.min(images.length - 1, activeIndex + direction));
		activeIndex = newIndex;
		dispatch('imageChanged', { index: newIndex });
	}

	function toggleImageSelection() {
		selectedImages.update(selected => {
			const newSelected = new Set(selected);
			if (newSelected.has(activeIndex)) {
				newSelected.delete(activeIndex);
			} else {
				newSelected.add(activeIndex);
			}
			return newSelected;
		});
	}

	// Zoom and pan controls
	function resetZoom() {
		zoomLevel.set(1);
		panOffset.set({ x: 0, y: 0 });
	}

	function zoomIn() {
		zoomLevel.update(zoom => Math.min(5, zoom * 1.2));
	}

	function zoomOut() {
		zoomLevel.update(zoom => Math.max(0.1, zoom / 1.2));
	}

	function handleMouseDown(event: MouseEvent) {
		isDragging.set(true);
		dragStart.set({ x: event.clientX - $panOffset.x, y: event.clientY - $panOffset.y });
	}

	function handleMouseMove(event: MouseEvent) {
		if (!$isDragging) return;

		const newX = event.clientX - $dragStart.x;
		const newY = event.clientY - $dragStart.y;
		panOffset.set({ x: newX, y: newY });
	}

	function handleMouseUp() {
		isDragging.set(false);
	}

	// Comparison modes
	function setComparisonMode(mode: typeof comparisonMode) {
		comparisonMode = mode;
		initializeComparison();
	}

	function initializeComparison() {
		if (comparisonMode === 'diff' && images.length >= 2) {
			requestAnimationFrame(() => generateDifferenceImage());
		}
	}

	async function generateDifferenceImage() {
		if (canvasElements.length < 2 || imageElements.length < 2) return;

		const canvas = canvasElements[0];
		const ctx = canvas.getContext('2d');
		if (!ctx) return;

		const img1 = imageElements[0];
		const img2 = imageElements[1];

		if (!img1.complete || !img2.complete) return;

		// Set canvas size to match images
		canvas.width = Math.max(img1.naturalWidth, img2.naturalWidth);
		canvas.height = Math.max(img1.naturalHeight, img2.naturalHeight);

		// Draw both images
		ctx.drawImage(img1, 0, 0);
		const imageData1 = ctx.getImageData(0, 0, canvas.width, canvas.height);

		ctx.clearRect(0, 0, canvas.width, canvas.height);
		ctx.drawImage(img2, 0, 0);
		const imageData2 = ctx.getImageData(0, 0, canvas.width, canvas.height);

		// Calculate differences
		const diffData = ctx.createImageData(canvas.width, canvas.height);

		for (let i = 0; i < imageData1.data.length; i += 4) {
			const r1 = imageData1.data[i];
			const g1 = imageData1.data[i + 1];
			const b1 = imageData1.data[i + 2];

			const r2 = imageData2.data[i];
			const g2 = imageData2.data[i + 1];
			const b2 = imageData2.data[i + 2];

			const diffR = Math.abs(r1 - r2);
			const diffG = Math.abs(g1 - g2);
			const diffB = Math.abs(b1 - b2);
			const diff = (diffR + diffG + diffB) / 3;

			if (diff > diffThreshold) {
				// Highlight differences in red
				diffData.data[i] = 255;
				diffData.data[i + 1] = 0;
				diffData.data[i + 2] = 0;
				diffData.data[i + 3] = Math.min(255, diff * 2);
			} else {
				// Show original image with reduced opacity
				diffData.data[i] = (r1 + r2) / 2;
				diffData.data[i + 1] = (g1 + g2) / 2;
				diffData.data[i + 2] = (b1 + b2) / 2;
				diffData.data[i + 3] = 128;
			}
		}

		ctx.putImageData(diffData, 0, 0);
	}

	// UI actions
	function toggleMetadata() {
		showMetadata = !showMetadata;
	}

	function toggleFullscreen() {
		if (document.fullscreenElement) {
			document.exitFullscreen();
		} else {
			containerElement?.requestFullscreen();
		}
	}

	function deleteSelected() {
		const selected = Array.from($selectedImages);
		if (selected.length > 0) {
			dispatch('deleteImages', { indices: selected });
		} else if (activeIndex >= 0) {
			dispatch('deleteImages', { indices: [activeIndex] });
		}
	}

	function closeComparison() {
		dispatch('close');
	}

	// Utility functions
	function formatFileSize(bytes: number): string {
		const units = ['B', 'KB', 'MB', 'GB'];
		let size = bytes;
		let unitIndex = 0;

		while (size >= 1024 && unitIndex < units.length - 1) {
			size /= 1024;
			unitIndex++;
		}

		return `${size.toFixed(1)} ${units[unitIndex]}`;
	}

	function formatDate(date: Date): string {
		return new Intl.DateTimeFormat('en-US', {
			year: 'numeric',
			month: 'short',
			day: 'numeric',
			hour: '2-digit',
			minute: '2-digit'
		}).format(date);
	}

	function getImageTransform() {
		return `scale(${$zoomLevel}) translate(${$panOffset.x / $zoomLevel}px, ${$panOffset.y / $zoomLevel}px)`;
	}
</script>

<div
	class="advanced-image-comparison"
	bind:this={containerElement}
	on:mousedown={handleMouseDown}
	on:mousemove={handleMouseMove}
	on:mouseup={handleMouseUp}
	on:mouseleave={handleMouseUp}
>
	<!-- Header with controls -->
	<div class="comparison-header">
		<div class="mode-selector">
			<button
				class:active={comparisonMode === 'side-by-side'}
				on:click={() => setComparisonMode('side-by-side')}
				title="Side by side (1)"
			>
				Side by Side
			</button>
			<button
				class:active={comparisonMode === 'overlay'}
				on:click={() => setComparisonMode('overlay')}
				title="Overlay (2)"
			>
				Overlay
			</button>
			<button
				class:active={comparisonMode === 'diff'}
				on:click={() => setComparisonMode('diff')}
				title="Difference (3)"
			>
				Diff
			</button>
			<button
				class:active={comparisonMode === 'slider'}
				on:click={() => setComparisonMode('slider')}
				title="Slider (4)"
			>
				Slider
			</button>
		</div>

		<div class="zoom-controls">
			<button on:click={zoomOut} title="Zoom out">−</button>
			<span class="zoom-level">{Math.round($zoomLevel * 100)}%</span>
			<button on:click={zoomIn} title="Zoom in">+</button>
			<button on:click={resetZoom} title="Reset zoom (R)">Reset</button>
		</div>

		<div class="view-controls">
			<button
				class:active={showMetadata}
				on:click={toggleMetadata}
				title="Toggle metadata (M)"
			>
				Metadata
			</button>
			<button
				class:active={showDifferences}
				on:click={() => showDifferences = !showDifferences}
				title="Highlight differences"
			>
				Differences
			</button>
			<button on:click={toggleFullscreen} title="Fullscreen (F)">⛶</button>
		</div>

		<button class="close-button" on:click={closeComparison} title="Close (Esc)">×</button>
	</div>

	<!-- Main comparison area -->
	<div class="comparison-content" class:overlay-mode={comparisonMode === 'overlay'}>
		{#if comparisonMode === 'side-by-side'}
			<div class="side-by-side-grid" style="grid-template-columns: repeat({Math.min(maxImages, images.length)}, 1fr);">
				{#each images.slice(0, maxImages) as image, index}
					<div
						class="image-container"
						class:active={index === activeIndex}
						class:selected={$selectedImages.has(index)}
						on:click={() => activeIndex = index}
						on:mouseenter={() => hoveredImage.set(index)}
						on:mouseleave={() => hoveredImage.set(-1)}
					>
						<img
							bind:this={imageElements[index]}
							src={image.url}
							alt={image.filename}
							style="transform: {getImageTransform()}"
							loading="lazy"
						/>
						{#if image.confidence !== undefined}
							<div class="confidence-badge">
								{Math.round(image.confidence * 100)}% match
							</div>
						{/if}
						{#if $selectedImages.has(index)}
							<div class="selection-indicator">✓</div>
						{/if}
					</div>
				{/each}
			</div>

		{:else if comparisonMode === 'overlay' && images.length >= 2}
			<div class="overlay-container">
				<img
					bind:this={imageElements[0]}
					src={images[0].url}
					alt={images[0].filename}
					style="transform: {getImageTransform()}"
					class="base-image"
				/>
				<img
					bind:this={imageElements[1]}
					src={images[1].url}
					alt={images[1].filename}
					style="transform: {getImageTransform()}; opacity: {overlayOpacity}"
					class="overlay-image"
				/>
				<div class="overlay-controls">
					<label>
						Opacity:
						<input
							type="range"
							min="0"
							max="1"
							step="0.1"
							bind:value={overlayOpacity}
						/>
						{Math.round(overlayOpacity * 100)}%
					</label>
				</div>
			</div>

		{:else if comparisonMode === 'diff' && images.length >= 2}
			<div class="diff-container">
				<canvas
					bind:this={canvasElements[0]}
					style="transform: {getImageTransform()}"
				></canvas>
				<div class="diff-controls">
					<label>
						Threshold:
						<input
							type="range"
							min="1"
							max="50"
							bind:value={diffThreshold}
							on:input={generateDifferenceImage}
						/>
						{diffThreshold}
					</label>
				</div>
			</div>

		{:else if comparisonMode === 'slider' && images.length >= 2}
			<div class="slider-container">
				<div class="slider-viewport">
					<img
						bind:this={imageElements[0]}
						src={images[0].url}
						alt={images[0].filename}
						style="transform: {getImageTransform()}"
						class="slider-base"
					/>
					<div class="slider-overlay" style="clip-path: inset(0 {100 - overlayOpacity * 100}% 0 0)">
						<img
							bind:this={imageElements[1]}
							src={images[1].url}
							alt={images[1].filename}
							style="transform: {getImageTransform()}"
						/>
					</div>
					<div class="slider-handle" style="left: {overlayOpacity * 100}%"></div>
				</div>
				<input
					type="range"
					min="0"
					max="1"
					step="0.01"
					bind:value={overlayOpacity}
					class="slider-control"
				/>
			</div>
		{/if}
	</div>

	<!-- Metadata panel -->
	{#if showMetadata && images[activeIndex]}
		<div class="metadata-panel">
			<h3>Image Details</h3>
			{@const image = images[activeIndex]}

			<div class="metadata-grid">
				<div class="metadata-group">
					<h4>File Information</h4>
					<div class="metadata-item">
						<span class="label">Filename:</span>
						<span class="value">{image.filename}</span>
					</div>
					<div class="metadata-item">
						<span class="label">Size:</span>
						<span class="value">{formatFileSize(image.size)}</span>
					</div>
					<div class="metadata-item">
						<span class="label">Dimensions:</span>
						<span class="value">{image.dimensions.width} × {image.dimensions.height}</span>
					</div>
					<div class="metadata-item">
						<span class="label">Format:</span>
						<span class="value">{image.format.toUpperCase()}</span>
					</div>
					<div class="metadata-item">
						<span class="label">Modified:</span>
						<span class="value">{formatDate(image.metadata.lastModified)}</span>
					</div>
				</div>

				{#if image.metadata.exif}
					<div class="metadata-group">
						<h4>EXIF Data</h4>
						{#if image.metadata.exif.camera}
							<div class="metadata-item">
								<span class="label">Camera:</span>
								<span class="value">{image.metadata.exif.camera}</span>
							</div>
						{/if}
						{#if image.metadata.exif.lens}
							<div class="metadata-item">
								<span class="label">Lens:</span>
								<span class="value">{image.metadata.exif.lens}</span>
							</div>
						{/if}
						{#if image.metadata.exif.settings}
							<div class="metadata-item">
								<span class="label">Settings:</span>
								<span class="value">{image.metadata.exif.settings}</span>
							</div>
						{/if}
						{#if image.metadata.exif.timestamp}
							<div class="metadata-item">
								<span class="label">Taken:</span>
								<span class="value">{formatDate(image.metadata.exif.timestamp)}</span>
							</div>
						{/if}
						{#if image.metadata.exif.gps}
							<div class="metadata-item">
								<span class="label">Location:</span>
								<span class="value">{image.metadata.exif.gps.lat.toFixed(6)}, {image.metadata.exif.gps.lng.toFixed(6)}</span>
							</div>
						{/if}
					</div>
				{/if}

				<div class="metadata-group">
					<h4>Hashes</h4>
					{#if image.metadata.hash.average}
						<div class="metadata-item">
							<span class="label">Average:</span>
							<span class="value hash">{image.metadata.hash.average}</span>
						</div>
					{/if}
					{#if image.metadata.hash.difference}
						<div class="metadata-item">
							<span class="label">Difference:</span>
							<span class="value hash">{image.metadata.hash.difference}</span>
						</div>
					{/if}
					{#if image.metadata.hash.perception}
						<div class="metadata-item">
							<span class="label">Perception:</span>
							<span class="value hash">{image.metadata.hash.perception}</span>
						</div>
					{/if}
				</div>

				{#if image.metadata.classification}
					<div class="metadata-group">
						<h4>Classification</h4>
						<div class="metadata-item">
							<span class="label">Category:</span>
							<span class="value">{image.metadata.classification.category}</span>
						</div>
						<div class="metadata-item">
							<span class="label">Confidence:</span>
							<span class="value">{Math.round(image.metadata.classification.confidence * 100)}%</span>
						</div>
						{#if image.metadata.classification.tags.length > 0}
							<div class="metadata-item">
								<span class="label">Tags:</span>
								<div class="tags">
									{#each image.metadata.classification.tags as tag}
										<span class="tag">{tag}</span>
									{/each}
								</div>
							</div>
						{/if}
					</div>
				{/if}
			</div>
		</div>
	{/if}

	<!-- Keyboard shortcuts help -->
	<div class="shortcuts-help">
		<div class="shortcut"><kbd>J</kbd>/<kbd>K</kbd> Navigate</div>
		<div class="shortcut"><kbd>D</kbd> Delete</div>
		<div class="shortcut"><kbd>M</kbd> Metadata</div>
		<div class="shortcut"><kbd>F</kbd> Fullscreen</div>
		<div class="shortcut"><kbd>R</kbd> Reset zoom</div>
		<div class="shortcut"><kbd>Space</kbd> Select</div>
		<div class="shortcut"><kbd>1-4</kbd> Modes</div>
	</div>
</div>

<style>
	.advanced-image-comparison {
		display: flex;
		flex-direction: column;
		height: 100vh;
		background: var(--color-background);
		color: var(--color-text);
		position: relative;
		overflow: hidden;
		user-select: none;
	}

	.comparison-header {
		display: flex;
		align-items: center;
		gap: 1rem;
		padding: 0.75rem 1rem;
		background: var(--color-surface);
		border-bottom: 1px solid var(--color-border);
		flex-shrink: 0;
	}

	.mode-selector {
		display: flex;
		gap: 0.25rem;
	}

	.mode-selector button {
		padding: 0.5rem 1rem;
		border: 1px solid var(--color-border);
		background: var(--color-background);
		color: var(--color-text);
		cursor: pointer;
		transition: all 0.2s ease;
	}

	.mode-selector button:first-child {
		border-radius: 0.375rem 0 0 0.375rem;
	}

	.mode-selector button:last-child {
		border-radius: 0 0.375rem 0.375rem 0;
	}

	.mode-selector button.active {
		background: var(--color-primary);
		color: var(--color-primary-text);
		border-color: var(--color-primary);
	}

	.zoom-controls {
		display: flex;
		align-items: center;
		gap: 0.5rem;
	}

	.zoom-controls button {
		padding: 0.25rem 0.5rem;
		border: 1px solid var(--color-border);
		background: var(--color-background);
		color: var(--color-text);
		cursor: pointer;
		border-radius: 0.25rem;
		transition: background-color 0.2s ease;
	}

	.zoom-controls button:hover {
		background: var(--color-surface);
	}

	.zoom-level {
		font-weight: 500;
		min-width: 3rem;
		text-align: center;
	}

	.view-controls {
		display: flex;
		gap: 0.5rem;
		margin-left: auto;
	}

	.view-controls button {
		padding: 0.5rem;
		border: 1px solid var(--color-border);
		background: var(--color-background);
		color: var(--color-text);
		cursor: pointer;
		border-radius: 0.25rem;
		transition: all 0.2s ease;
	}

	.view-controls button.active {
		background: var(--color-primary);
		color: var(--color-primary-text);
		border-color: var(--color-primary);
	}

	.close-button {
		padding: 0.5rem;
		border: none;
		background: var(--color-danger);
		color: white;
		cursor: pointer;
		border-radius: 0.25rem;
		font-size: 1.25rem;
		line-height: 1;
		transition: background-color 0.2s ease;
	}

	.close-button:hover {
		background: var(--color-danger-dark);
	}

	.comparison-content {
		flex: 1;
		display: flex;
		overflow: hidden;
		position: relative;
	}

	.side-by-side-grid {
		display: grid;
		gap: 1px;
		width: 100%;
		height: 100%;
		background: var(--color-border);
	}

	.image-container {
		position: relative;
		background: var(--color-background);
		overflow: hidden;
		cursor: pointer;
		display: flex;
		align-items: center;
		justify-content: center;
	}

	.image-container.active {
		outline: 2px solid var(--color-primary);
		outline-offset: -2px;
	}

	.image-container.selected {
		outline: 2px solid var(--color-success);
		outline-offset: -2px;
	}

	.image-container img {
		max-width: 100%;
		max-height: 100%;
		object-fit: contain;
		transition: transform 0.1s ease;
		transform-origin: center;
	}

	.confidence-badge {
		position: absolute;
		top: 0.5rem;
		right: 0.5rem;
		background: rgba(0, 0, 0, 0.7);
		color: white;
		padding: 0.25rem 0.5rem;
		border-radius: 0.25rem;
		font-size: 0.75rem;
		font-weight: 500;
	}

	.selection-indicator {
		position: absolute;
		top: 0.5rem;
		left: 0.5rem;
		background: var(--color-success);
		color: white;
		width: 1.5rem;
		height: 1.5rem;
		border-radius: 50%;
		display: flex;
		align-items: center;
		justify-content: center;
		font-size: 0.875rem;
		font-weight: bold;
	}

	.overlay-container,
	.diff-container,
	.slider-container {
		position: relative;
		width: 100%;
		height: 100%;
		display: flex;
		align-items: center;
		justify-content: center;
	}

	.overlay-container img {
		position: absolute;
		max-width: 100%;
		max-height: 100%;
		object-fit: contain;
	}

	.overlay-controls,
	.diff-controls {
		position: absolute;
		bottom: 1rem;
		left: 1rem;
		background: rgba(0, 0, 0, 0.7);
		color: white;
		padding: 0.5rem;
		border-radius: 0.25rem;
		backdrop-filter: blur(4px);
	}

	.slider-viewport {
		position: relative;
		width: 100%;
		height: 100%;
		display: flex;
		align-items: center;
		justify-content: center;
	}

	.slider-base {
		max-width: 100%;
		max-height: 100%;
		object-fit: contain;
	}

	.slider-overlay {
		position: absolute;
		top: 0;
		left: 0;
		width: 100%;
		height: 100%;
		overflow: hidden;
	}

	.slider-overlay img {
		max-width: 100%;
		max-height: 100%;
		object-fit: contain;
	}

	.slider-handle {
		position: absolute;
		top: 0;
		bottom: 0;
		width: 2px;
		background: var(--color-primary);
		pointer-events: none;
		z-index: 10;
	}

	.slider-control {
		position: absolute;
		bottom: 1rem;
		left: 50%;
		transform: translateX(-50%);
		width: 200px;
	}

	.metadata-panel {
		width: 300px;
		background: var(--color-surface);
		border-left: 1px solid var(--color-border);
		padding: 1rem;
		overflow-y: auto;
		flex-shrink: 0;
	}

	.metadata-panel h3 {
		margin: 0 0 1rem 0;
		font-size: 1.125rem;
		font-weight: 600;
	}

	.metadata-grid {
		display: flex;
		flex-direction: column;
		gap: 1.5rem;
	}

	.metadata-group h4 {
		margin: 0 0 0.75rem 0;
		font-size: 0.875rem;
		font-weight: 600;
		text-transform: uppercase;
		letter-spacing: 0.05em;
		color: var(--color-text-secondary);
	}

	.metadata-item {
		display: flex;
		flex-direction: column;
		gap: 0.25rem;
		margin-bottom: 0.75rem;
	}

	.metadata-item .label {
		font-size: 0.75rem;
		font-weight: 500;
		color: var(--color-text-secondary);
		text-transform: uppercase;
		letter-spacing: 0.05em;
	}

	.metadata-item .value {
		font-size: 0.875rem;
		word-break: break-all;
	}

	.metadata-item .value.hash {
		font-family: monospace;
		font-size: 0.75rem;
		background: var(--color-background);
		padding: 0.25rem;
		border-radius: 0.25rem;
	}

	.tags {
		display: flex;
		flex-wrap: wrap;
		gap: 0.25rem;
	}

	.tag {
		background: var(--color-primary);
		color: var(--color-primary-text);
		padding: 0.125rem 0.375rem;
		border-radius: 0.25rem;
		font-size: 0.75rem;
		font-weight: 500;
	}

	.shortcuts-help {
		position: absolute;
		bottom: 1rem;
		right: 1rem;
		background: rgba(0, 0, 0, 0.8);
		color: white;
		padding: 0.75rem;
		border-radius: 0.375rem;
		backdrop-filter: blur(4px);
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem;
		font-size: 0.75rem;
		opacity: 0.7;
		transition: opacity 0.2s ease;
	}

	.shortcuts-help:hover {
		opacity: 1;
	}

	.shortcut {
		display: flex;
		align-items: center;
		gap: 0.25rem;
	}

	kbd {
		background: rgba(255, 255, 255, 0.2);
		padding: 0.125rem 0.25rem;
		border-radius: 0.125rem;
		font-family: monospace;
		font-size: 0.625rem;
		font-weight: bold;
	}

	/* Responsive adjustments */
	@media (max-width: 768px) {
		.comparison-header {
			flex-wrap: wrap;
			gap: 0.5rem;
		}

		.metadata-panel {
			width: 250px;
		}

		.shortcuts-help {
			display: none;
		}
	}
</style>