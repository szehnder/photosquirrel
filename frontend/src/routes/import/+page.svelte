<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/stores';
	import { goto } from '$app/navigation';
	import {
		StartImportFromDevice,
		GetImportSession,
		GetImportDecisions,
		UpdateImportDecision,
		ExecuteImport,
		GetBaselineFolder
	} from '../../../wailsjs/go/app/App';
	import ImageComparisonCard from '../../components/ImageComparisonCard.svelte';

	let session: any = null;
	let decisions: any[] = [];
	let targetFolder = '';
	let selectedTab = 'unique';
	let importing = false;
	let loading = true;
	let error = '';
	let selectedDecisions = new Set<number>();

	// Filtered decision lists
	$: uniqueDecisions = decisions.filter(
		(d) => d.decision === 'import' && !d.matched_baseline_image_id
	);
	$: duplicateDecisions = decisions.filter(
		(d) => d.matched_baseline_image_id && d.confidence > 85
	);
	$: exactDuplicates = decisions.filter((d) => d.confidence === 100);

	onMount(async () => {
		// Get device path from URL query params
		const devicePath = $page.url.searchParams.get('device');
		const sessionId = $page.url.searchParams.get('session');

		if (sessionId) {
			// Load existing session
			await loadSession(parseInt(sessionId));
		} else if (devicePath) {
			// Start new import from device
			await startImportSession(devicePath);
		} else {
			error = 'No device or session specified';
			loading = false;
		}

		// Load baseline folder for target
		await loadBaselineFolder();
	});

	async function startImportSession(devicePath: string) {
		loading = true;
		error = '';
		try {
			session = await StartImportFromDevice(devicePath);
			await loadDecisions(session.id);
		} catch (err) {
			error = 'Failed to start import session: ' + err;
		} finally {
			loading = false;
		}
	}

	async function loadSession(sessionId: number) {
		loading = true;
		error = '';
		try {
			session = await GetImportSession(sessionId);
			await loadDecisions(sessionId);
		} catch (err) {
			error = 'Failed to load import session: ' + err;
		} finally {
			loading = false;
		}
	}

	async function loadDecisions(sessionId: number) {
		try {
			decisions = await GetImportDecisions(sessionId);

			// Auto-select unique images by default
			selectedDecisions = new Set(
				decisions
					.filter((d) => d.decision === 'import' && !d.matched_baseline_image_id)
					.map((d) => d.id)
			);
		} catch (err) {
			error = 'Failed to load import decisions: ' + err;
		}
	}

	async function loadBaselineFolder() {
		try {
			targetFolder = await GetBaselineFolder();
		} catch (err) {
			// No baseline configured
			console.log('No baseline folder configured');
		}
	}

	function toggleSelection(decisionId: number) {
		if (selectedDecisions.has(decisionId)) {
			selectedDecisions.delete(decisionId);
		} else {
			selectedDecisions.add(decisionId);
		}
		selectedDecisions = selectedDecisions;
	}

	function selectAll() {
		const visibleDecisions =
			selectedTab === 'unique'
				? uniqueDecisions
				: selectedTab === 'duplicates'
				? duplicateDecisions
				: decisions;

		visibleDecisions.forEach((d) => {
			if (d.decision === 'import' || d.decision === 'pending') {
				selectedDecisions.add(d.id);
			}
		});
		selectedDecisions = selectedDecisions;
	}

	function deselectAll() {
		selectedDecisions.clear();
		selectedDecisions = selectedDecisions;
	}

	async function handleImport() {
		if (!targetFolder) {
			alert('Please configure a baseline folder in settings first');
			return;
		}

		if (selectedDecisions.size === 0) {
			alert('No images selected for import');
			return;
		}

		// Update decisions to reflect selection
		importing = true;
		error = '';
		try {
			for (const decision of decisions) {
				const newDecision = selectedDecisions.has(decision.id) ? 'import' : 'skip';
				if (decision.decision !== newDecision) {
					await UpdateImportDecision(decision.id, newDecision, '');
				}
			}

			const result = await ExecuteImport(session.id, targetFolder);
			alert(
				`Import complete!\n\nImported: ${result.imported_count}\nSkipped: ${result.skipped_count}\nErrors: ${result.errors?.length || 0}`
			);

			// Navigate back to home
			goto('/');
		} catch (err) {
			error = 'Import failed: ' + err;
		} finally {
			importing = false;
		}
	}

	function handleCancel() {
		if (confirm('Cancel import? This will not import any images.')) {
			goto('/');
		}
	}
</script>

<div class="import-review">
	{#if loading}
		<div class="loading-container">
			<div class="spinner"></div>
			<p>Loading import session...</p>
		</div>
	{:else if error && !session}
		<div class="error-container">
			<h2>Error</h2>
			<p>{error}</p>
			<button on:click={() => goto('/')} class="btn-primary">Go Home</button>
		</div>
	{:else if session}
		<header class="import-header">
			<div class="header-left">
				<h2>Import from {session.source_path || 'External Device'}</h2>
				<div class="summary-pills">
					<span class="pill pill-total"> {session.total_images} Total </span>
					<span class="pill pill-unique"> {uniqueDecisions.length} Unique </span>
					<span class="pill pill-duplicate">
						{duplicateDecisions.length} Possible Duplicates
					</span>
					<span class="pill pill-exact"> {exactDuplicates.length} Exact Duplicates </span>
				</div>
			</div>

			<div class="header-right">
				<span class="selected-count"> {selectedDecisions.size} selected </span>
			</div>
		</header>

		{#if error}
			<div class="error-banner">
				<strong>Error:</strong> {error}
			</div>
		{/if}

		<nav class="tab-nav">
			<button class:active={selectedTab === 'unique'} on:click={() => (selectedTab = 'unique')}>
				Unique ({uniqueDecisions.length})
			</button>
			<button
				class:active={selectedTab === 'duplicates'}
				on:click={() => (selectedTab = 'duplicates')}
			>
				Review Duplicates ({duplicateDecisions.length})
			</button>
			<button class:active={selectedTab === 'all'} on:click={() => (selectedTab = 'all')}>
				All Images ({decisions.length})
			</button>
		</nav>

		<div class="toolbar">
			<button on:click={selectAll} class="btn-secondary-small"> Select All </button>
			<button on:click={deselectAll} class="btn-secondary-small"> Deselect All </button>
		</div>

		<div class="image-grid">
			{#each selectedTab === 'unique' ? uniqueDecisions : selectedTab === 'duplicates' ? duplicateDecisions : decisions as decision (decision.id)}
				<ImageComparisonCard
					{decision}
					selected={selectedDecisions.has(decision.id)}
					on:toggle={() => toggleSelection(decision.id)}
				/>
			{/each}

			{#if (selectedTab === 'unique' ? uniqueDecisions : selectedTab === 'duplicates' ? duplicateDecisions : decisions).length === 0}
				<div class="empty-state">
					<p>No images in this category</p>
				</div>
			{/if}
		</div>

		<footer class="import-footer">
			<div class="target-folder">
				<label>Import to:</label>
				<input type="text" bind:value={targetFolder} placeholder="Baseline folder..." readonly />
			</div>

			<div class="footer-actions">
				<button on:click={handleCancel} class="btn-secondary"> Cancel </button>
				<button
					on:click={handleImport}
					disabled={importing || selectedDecisions.size === 0}
					class="btn-primary"
				>
					{importing ? 'Importing...' : `Import ${selectedDecisions.size} Images`}
				</button>
			</div>
		</footer>
	{/if}
</div>

<style>
	.import-review {
		display: flex;
		flex-direction: column;
		min-height: calc(100vh - 60px);
		background: #f9f9f9;
	}

	.loading-container,
	.error-container {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		min-height: 400px;
		padding: 2rem;
	}

	.spinner {
		width: 48px;
		height: 48px;
		border: 4px solid #e0e0e0;
		border-top-color: #1976d2;
		border-radius: 50%;
		animation: spin 0.8s linear infinite;
	}

	@keyframes spin {
		to {
			transform: rotate(360deg);
		}
	}

	.error-banner {
		background: #fee;
		border: 1px solid #fcc;
		padding: 1rem;
		margin: 1rem 1.5rem;
		border-radius: 4px;
		color: #c33;
	}

	.import-header {
		padding: 1.5rem;
		background: white;
		border-bottom: 1px solid #e0e0e0;
		display: flex;
		justify-content: space-between;
		align-items: flex-start;
		flex-wrap: wrap;
		gap: 1rem;
	}

	.import-header h2 {
		margin: 0 0 0.75rem 0;
		font-size: 1.5rem;
	}

	.summary-pills {
		display: flex;
		gap: 0.5rem;
		flex-wrap: wrap;
	}

	.pill {
		padding: 0.375rem 0.75rem;
		border-radius: 12px;
		font-size: 0.875rem;
		font-weight: 600;
	}

	.pill-total {
		background: #e0e0e0;
		color: #333;
	}

	.pill-unique {
		background: #c8e6c9;
		color: #2e7d32;
	}

	.pill-duplicate {
		background: #fff9c4;
		color: #f57f17;
	}

	.pill-exact {
		background: #ffcdd2;
		color: #c62828;
	}

	.selected-count {
		font-size: 1.125rem;
		font-weight: 600;
		color: #1976d2;
	}

	.tab-nav {
		display: flex;
		background: white;
		border-bottom: 2px solid #e0e0e0;
		gap: 0.5rem;
		padding: 0 1.5rem;
	}

	.tab-nav button {
		padding: 0.75rem 1.5rem;
		border: none;
		background: none;
		cursor: pointer;
		border-bottom: 3px solid transparent;
		font-weight: 600;
		color: #666;
		transition: all 0.2s;
		margin-bottom: -2px;
	}

	.tab-nav button:hover {
		color: #1976d2;
	}

	.tab-nav button.active {
		border-bottom-color: #1976d2;
		color: #1976d2;
	}

	.toolbar {
		padding: 0.75rem 1.5rem;
		background: white;
		border-bottom: 1px solid #e0e0e0;
		display: flex;
		gap: 0.5rem;
	}

	.image-grid {
		flex: 1;
		overflow-y: auto;
		padding: 1.5rem;
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
		gap: 1rem;
		align-content: start;
	}

	.empty-state {
		grid-column: 1 / -1;
		text-align: center;
		padding: 3rem;
		color: #999;
	}

	.import-footer {
		border-top: 1px solid #e0e0e0;
		padding: 1rem 1.5rem;
		background: white;
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 1rem;
		flex-wrap: wrap;
	}

	.target-folder {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		flex: 1;
		min-width: 250px;
	}

	.target-folder label {
		font-weight: 600;
		white-space: nowrap;
	}

	.target-folder input {
		flex: 1;
		padding: 0.5rem 0.75rem;
		border: 1px solid #ddd;
		border-radius: 4px;
		background: #f5f5f5;
		font-family: monospace;
		font-size: 0.875rem;
	}

	.footer-actions {
		display: flex;
		gap: 0.75rem;
	}

	.btn-primary {
		background: #1976d2;
		color: white;
		border: none;
		padding: 0.75rem 1.5rem;
		border-radius: 6px;
		cursor: pointer;
		font-weight: 600;
		font-size: 1rem;
		transition: background 0.2s;
	}

	.btn-primary:hover:not(:disabled) {
		background: #1565c0;
	}

	.btn-primary:disabled {
		opacity: 0.5;
		cursor: not-allowed;
	}

	.btn-secondary {
		background: white;
		color: #333;
		border: 1px solid #ddd;
		padding: 0.75rem 1.5rem;
		border-radius: 6px;
		cursor: pointer;
		font-weight: 600;
		font-size: 1rem;
		transition: all 0.2s;
	}

	.btn-secondary:hover {
		background: #f5f5f5;
		border-color: #bbb;
	}

	.btn-secondary-small {
		background: white;
		color: #333;
		border: 1px solid #ddd;
		padding: 0.5rem 1rem;
		border-radius: 4px;
		cursor: pointer;
		font-weight: 500;
		font-size: 0.875rem;
		transition: all 0.2s;
	}

	.btn-secondary-small:hover {
		background: #f5f5f5;
		border-color: #bbb;
	}

	/* Dark theme support */
	:global(.dark-theme) .import-review {
		background: #1a1a1a;
	}

	:global(.dark-theme) .import-header,
	:global(.dark-theme) .tab-nav,
	:global(.dark-theme) .toolbar,
	:global(.dark-theme) .import-footer {
		background: #2d2d2d;
		border-color: #404040;
	}

	:global(.dark-theme) .import-header h2 {
		color: #e0e0e0;
	}

	:global(.dark-theme) .tab-nav button {
		color: #999;
	}

	:global(.dark-theme) .tab-nav button.active {
		color: #64b5f6;
		border-bottom-color: #64b5f6;
	}

	:global(.dark-theme) .target-folder input {
		background: #1a1a1a;
		border-color: #404040;
		color: #e0e0e0;
	}

	:global(.dark-theme) .btn-secondary,
	:global(.dark-theme) .btn-secondary-small {
		background: #1a1a1a;
		color: #e0e0e0;
		border-color: #404040;
	}

	:global(.dark-theme) .btn-secondary:hover,
	:global(.dark-theme) .btn-secondary-small:hover {
		background: #404040;
	}
</style>
