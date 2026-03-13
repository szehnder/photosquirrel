<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { browser } from '$app/environment';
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
	import { EventsOn, EventsOff } from '../../../wailsjs/runtime/runtime';
	import ImageComparisonCard from '../../components/ImageComparisonCard.svelte';

	let session: any = null;
	let decisions: any[] = [];
	let targetFolder = '';
	let selectedTab = 'unique';
	let importing = false;
	let loading = true;
	let error = '';
	let selectedDecisions = new Set<number>();
	let loadingMessage = 'Loading import session...';
	let showImportResults = false;
	let importResult: any = null;

	// Filtered decision lists
	$: uniqueDecisions = decisions.filter(
		(d) => d.decision === 'import' && !d.matched_baseline_image_id
	);
	$: duplicateDecisions = decisions.filter(
		(d) => d.matched_baseline_image_id && d.confidence > 85
	);
	$: exactDuplicates = decisions.filter((d) => d.confidence === 100);

	onMount(async () => {
		// Listen for import progress events
		if (browser) {
			EventsOn('import:progress', handleImportProgress);
			EventsOn('import:ready', handleImportReady);
			EventsOn('import:error', handleImportError);
		}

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

	onDestroy(() => {
		if (browser) {
			EventsOff('import:progress');
			EventsOff('import:ready');
			EventsOff('import:error');
		}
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

	function handleImportProgress(data: any) {
		if (session && data.session_id === session.id) {
			session.status = data.status;
			if (data.message) {
				loadingMessage = data.message;
			}
			session = session; // Trigger Svelte reactivity
		}
	}

	function handleImportReady(data: any) {
		if (session && data.session_id === session.id) {
			session.status = 'ready';
			loadingMessage = 'Ready for review!';
			loadDecisions(session.id);
		}
	}

	function handleImportError(data: any) {
		if (session && data.session_id === session.id) {
			error = data.error || 'Import failed';
			loading = false;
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

	function showToast(message: string, type: 'success' | 'error' | 'info' = 'error') {
		window.dispatchEvent(new CustomEvent('showToast', { detail: { message, type } }));
	}

	async function handleImport() {
		if (!targetFolder) {
			showToast('Please configure a baseline folder in settings first');
			return;
		}

		if (selectedDecisions.size === 0) {
			showToast('No images selected for import', 'info');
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
			importResult = result;
			showImportResults = true; // Show modal instead of alert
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
			<p>{loadingMessage}</p>
			{#if session}
				<small class="status-detail" style="margin-top: 0.5rem; color: #666;">
					Status: {session.status}
				</small>
			{/if}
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

	{#if showImportResults && importResult}
		<div class="modal-overlay" on:click={() => goto('/')}>
			<div class="results-modal" on:click|stopPropagation>
				<h2>✓ Import Complete!</h2>

				<div class="results-summary">
					<div class="result-stat success">
						<div class="stat-value">{importResult.imported_count}</div>
						<div class="stat-label">Imported</div>
					</div>

					<div class="result-stat skipped">
						<div class="stat-value">{importResult.skipped_count}</div>
						<div class="stat-label">Skipped (Duplicates)</div>
					</div>

					{#if importResult.errors && importResult.errors.length > 0}
						<div class="result-stat error">
							<div class="stat-value">{importResult.errors.length}</div>
							<div class="stat-label">Errors</div>
						</div>
					{/if}
				</div>

				{#if importResult.errors && importResult.errors.length > 0}
					<div class="error-list">
						<h3>Errors:</h3>
						<ul>
							{#each importResult.errors as error}
								<li>{error}</li>
							{/each}
						</ul>
					</div>
				{/if}

				<div class="modal-actions">
					<button on:click={() => goto('/settings')} class="btn-secondary">
						View Baseline Folder
					</button>
					<button on:click={() => goto('/')} class="btn-primary">
						Done
					</button>
				</div>
			</div>
		</div>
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
		color: #333;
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
		color: #333;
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
		color: #333;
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
		color: #333;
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
		color: #333;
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

	:global(.dark-theme) .loading-container,
	:global(.dark-theme) .error-container {
		color: #e0e0e0;
	}

	:global(.dark-theme) .spinner {
		border-color: #404040;
		border-top-color: #64b5f6;
	}

	:global(.dark-theme) .error-banner {
		background: #3d1f1f;
		border-color: #5c2e2e;
		color: #ef9a9a;
	}

	:global(.dark-theme) .import-header,
	:global(.dark-theme) .tab-nav,
	:global(.dark-theme) .toolbar,
	:global(.dark-theme) .import-footer {
		background: #2d2d2d;
		border-color: #404040;
		color: #e0e0e0;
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

	/* Import Results Modal */
	.modal-overlay {
		position: fixed;
		top: 0;
		left: 0;
		right: 0;
		bottom: 0;
		background: rgba(0, 0, 0, 0.5);
		display: flex;
		align-items: center;
		justify-content: center;
		z-index: 1000;
	}

	.results-modal {
		background: white;
		color: #333;
		border-radius: 8px;
		padding: 2rem;
		max-width: 500px;
		width: 90%;
		box-shadow: 0 4px 16px rgba(0, 0, 0, 0.3);
	}

	.results-modal h2 {
		margin: 0 0 1.5rem 0;
		color: #2e7d32;
		font-size: 1.75rem;
	}

	.results-summary {
		display: flex;
		gap: 1rem;
		margin-bottom: 1.5rem;
	}

	.result-stat {
		flex: 1;
		text-align: center;
		padding: 1rem;
		border-radius: 8px;
		background: #f5f5f5;
	}

	.result-stat.success {
		background: #c8e6c9;
	}

	.result-stat.skipped {
		background: #fff9c4;
	}

	.result-stat.error {
		background: #ffcdd2;
	}

	.stat-value {
		font-size: 2rem;
		font-weight: 700;
		margin-bottom: 0.25rem;
	}

	.stat-label {
		font-size: 0.875rem;
		color: #666;
		font-weight: 600;
	}

	.error-list {
		margin-bottom: 1.5rem;
		padding: 1rem;
		background: #fee;
		border: 1px solid #fcc;
		border-radius: 4px;
	}

	.error-list h3 {
		margin: 0 0 0.5rem 0;
		font-size: 1rem;
		color: #c33;
	}

	.error-list ul {
		margin: 0;
		padding-left: 1.5rem;
	}

	.error-list li {
		color: #c33;
		font-size: 0.875rem;
	}

	.modal-actions {
		display: flex;
		gap: 0.75rem;
		justify-content: flex-end;
	}

	/* Dark theme for modal */
	:global(.dark-theme) .results-modal {
		background: #2d2d2d;
		color: #e0e0e0;
	}

	:global(.dark-theme) .results-modal h2 {
		color: #81c784;
	}

	:global(.dark-theme) .result-stat {
		background: #404040;
		color: #e0e0e0;
	}

	:global(.dark-theme) .result-stat.success {
		background: #2e5c3a;
		color: #a5d6a7;
	}

	:global(.dark-theme) .result-stat.skipped {
		background: #4a4522;
		color: #fff59d;
	}

	:global(.dark-theme) .result-stat.error {
		background: #5c2e2e;
		color: #ef9a9a;
	}

	:global(.dark-theme) .stat-label {
		color: #bbb;
	}

	:global(.dark-theme) .error-list {
		background: #3d1f1f;
		border-color: #5c2e2e;
		color: #ef9a9a;
	}

	:global(.dark-theme) .error-list h3 {
		color: #ef9a9a;
	}

	:global(.dark-theme) .error-list li {
		color: #ffcdd2;
	}
</style>
