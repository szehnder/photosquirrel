<script lang="ts">
	import { onMount } from 'svelte';
	import { GetBaselineFolder, SetBaselineFolder, GetBaselineScan, OpenDirectoryDialog } from '../../../wailsjs/go/app/App';

	let baselineFolder = '';
	let baselineScan: any = null;
	let isScanning = false;
	let scanProgress = 0;
	let loading = true;
	let error = '';

	onMount(async () => {
		await loadBaseline();
	});

	async function loadBaseline() {
		loading = true;
		error = '';
		try {
			baselineFolder = await GetBaselineFolder();
			if (baselineFolder) {
				baselineScan = await GetBaselineScan();
			}
		} catch (err) {
			// No baseline configured yet
			console.log('No baseline configured:', err);
		} finally {
			loading = false;
		}
	}

	async function handleSelectFolder() {
		try {
			const folder = await OpenDirectoryDialog();
			if (folder) {
				await setBaseline(folder);
			}
		} catch (err) {
			error = 'Failed to select folder: ' + err;
		}
	}

	async function setBaseline(folder: string) {
		isScanning = true;
		error = '';
		try {
			await SetBaselineFolder(folder);
			baselineFolder = folder;
			// Poll for scan completion
			await waitForScanComplete();
			await loadBaseline();
		} catch (err) {
			error = 'Failed to set baseline folder: ' + err;
		} finally {
			isScanning = false;
		}
	}

	async function waitForScanComplete() {
		// Poll for scan completion - in a real implementation,
		// you'd want to listen for events or poll the scan status
		return new Promise((resolve) => {
			let attempts = 0;
			const maxAttempts = 60; // 60 seconds max

			const interval = setInterval(async () => {
				attempts++;
				scanProgress = Math.min((attempts / maxAttempts) * 100, 95);

				try {
					const scan = await GetBaselineScan();
					if (scan && scan.completed_at) {
						scanProgress = 100;
						clearInterval(interval);
						resolve(null);
					}
				} catch (err) {
					// Continue polling
				}

				if (attempts >= maxAttempts) {
					clearInterval(interval);
					resolve(null);
				}
			}, 1000);
		});
	}

	function formatDate(dateStr: string): string {
		if (!dateStr) return 'Never';
		const date = new Date(dateStr);
		return date.toLocaleDateString() + ' ' + date.toLocaleTimeString();
	}

	function formatNumber(num: number): string {
		return num?.toLocaleString() || '0';
	}
</script>

<div class="settings-page">
	<div class="page-header">
		<h1>Settings</h1>
		<p class="subtitle">Manage your Photo Squirrel configuration</p>
	</div>

	{#if error}
		<div class="error-banner">
			<strong>Error:</strong> {error}
		</div>
	{/if}

	<div class="settings-sections">
		<!-- Baseline Folder Section -->
		<section class="settings-section">
			<div class="section-header">
				<h2>Baseline Folder</h2>
				<span class="help-icon" title="Your baseline folder is your clean, organized photo library">?</span>
			</div>

			<p class="help-text">
				Your baseline folder is your clean, organized photo library. Photo Squirrel helps
				you import new photos while avoiding duplicates and organizing them by date.
			</p>

			{#if loading}
				<div class="loading">
					<p>Loading settings...</p>
				</div>
			{:else if baselineFolder}
				<div class="baseline-info">
					<div class="folder-path">
						<label><strong>Current Baseline:</strong></label>
						<code>{baselineFolder}</code>
					</div>

					{#if baselineScan}
						<div class="baseline-stats">
							<div class="stat-card">
								<div class="stat-value">{formatNumber(baselineScan.total_images)}</div>
								<div class="stat-label">Images</div>
							</div>
							<div class="stat-card">
								<div class="stat-value">{formatNumber(baselineScan.total_unique)}</div>
								<div class="stat-label">Unique</div>
							</div>
							<div class="stat-card">
								<div class="stat-value">{formatNumber(baselineScan.total_duplicates)}</div>
								<div class="stat-label">Duplicates</div>
							</div>
							<div class="stat-card">
								<div class="stat-value">{formatDate(baselineScan.completed_at)}</div>
								<div class="stat-label">Last Scanned</div>
							</div>
						</div>
					{/if}

					<div class="actions">
						<button on:click={handleSelectFolder} class="btn-secondary" disabled={isScanning}>
							Change Baseline Folder
						</button>
						<button on:click={() => setBaseline(baselineFolder)} class="btn-secondary" disabled={isScanning}>
							Rescan Baseline
						</button>
					</div>
				</div>
			{:else}
				<div class="baseline-empty">
					<p>No baseline folder configured.</p>
					<button on:click={handleSelectFolder} class="btn-primary">
						Set Baseline Folder
					</button>
				</div>
			{/if}

			{#if isScanning}
				<div class="scanning-overlay">
					<h3>Scanning Baseline Folder</h3>
					<div class="progress-bar">
						<div class="progress-fill" style="width: {scanProgress}%"></div>
					</div>
					<p class="progress-text">{Math.round(scanProgress)}%</p>
					<p class="note">This may take a few minutes for large libraries...</p>
				</div>
			{/if}
		</section>

		<!-- Future sections can be added here -->
		<!-- <section class="settings-section">
			<h2>Classification Settings</h2>
		</section> -->
	</div>
</div>

<style>
	.settings-page {
		max-width: 900px;
		margin: 0 auto;
		padding: 2rem 1rem;
	}

	.page-header {
		margin-bottom: 2rem;
	}

	.page-header h1 {
		font-size: 2rem;
		margin: 0 0 0.5rem 0;
		color: #333;
	}

	.subtitle {
		color: #666;
		margin: 0;
		font-size: 1rem;
	}

	.error-banner {
		background: #fee;
		border: 1px solid #fcc;
		border-radius: 8px;
		padding: 1rem;
		margin-bottom: 1rem;
		color: #c33;
	}

	.settings-sections {
		display: flex;
		flex-direction: column;
		gap: 2rem;
	}

	.settings-section {
		background: white;
		border: 1px solid #e0e0e0;
		border-radius: 12px;
		padding: 1.5rem;
		box-shadow: 0 1px 3px rgba(0, 0, 0, 0.05);
	}

	.section-header {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		margin-bottom: 0.75rem;
	}

	.section-header h2 {
		margin: 0;
		font-size: 1.5rem;
		color: #333;
	}

	.help-icon {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: 20px;
		height: 20px;
		border-radius: 50%;
		background: #e0e0e0;
		color: #666;
		font-size: 12px;
		cursor: help;
		font-weight: bold;
	}

	.help-text {
		color: #666;
		margin-bottom: 1.5rem;
		line-height: 1.6;
	}

	.loading {
		text-align: center;
		padding: 2rem;
		color: #666;
	}

	.baseline-info {
		background: #f9f9f9;
		padding: 1.5rem;
		border-radius: 8px;
	}

	.folder-path {
		margin-bottom: 1.5rem;
	}

	.folder-path label {
		display: block;
		margin-bottom: 0.5rem;
	}

	.folder-path code {
		display: block;
		background: white;
		padding: 0.75rem;
		border-radius: 4px;
		border: 1px solid #ddd;
		font-family: 'Monaco', 'Courier New', monospace;
		font-size: 0.9rem;
		word-break: break-all;
	}

	.baseline-stats {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
		gap: 1rem;
		margin: 1.5rem 0;
	}

	.stat-card {
		background: white;
		padding: 1rem;
		border-radius: 6px;
		border: 1px solid #e0e0e0;
		text-align: center;
	}

	.stat-value {
		font-size: 1.5rem;
		font-weight: bold;
		color: #1976d2;
		margin-bottom: 0.25rem;
	}

	.stat-label {
		font-size: 0.875rem;
		color: #666;
		text-transform: uppercase;
		letter-spacing: 0.5px;
	}

	.baseline-empty {
		text-align: center;
		padding: 3rem 1rem;
		background: #f9f9f9;
		border-radius: 8px;
		border: 2px dashed #ddd;
	}

	.baseline-empty p {
		color: #666;
		margin-bottom: 1rem;
	}

	.actions {
		display: flex;
		gap: 1rem;
		flex-wrap: wrap;
	}

	.btn-primary {
		background: #1976d2;
		color: white;
		border: none;
		padding: 0.75rem 1.5rem;
		border-radius: 6px;
		cursor: pointer;
		font-size: 1rem;
		font-weight: 600;
		transition: background 0.2s;
	}

	.btn-primary:hover {
		background: #1565c0;
	}

	.btn-secondary {
		background: white;
		color: #333;
		border: 1px solid #ddd;
		padding: 0.75rem 1.5rem;
		border-radius: 6px;
		cursor: pointer;
		font-size: 1rem;
		font-weight: 600;
		transition: all 0.2s;
	}

	.btn-secondary:hover {
		background: #f5f5f5;
		border-color: #bbb;
	}

	button:disabled {
		opacity: 0.5;
		cursor: not-allowed;
	}

	.scanning-overlay {
		margin-top: 1.5rem;
		padding: 1.5rem;
		background: #fff9e6;
		border-radius: 8px;
		border: 1px solid #ffe0a3;
	}

	.scanning-overlay h3 {
		margin: 0 0 1rem 0;
		color: #856404;
	}

	.progress-bar {
		width: 100%;
		height: 24px;
		background: #f0f0f0;
		border-radius: 12px;
		overflow: hidden;
		margin-bottom: 0.5rem;
	}

	.progress-fill {
		height: 100%;
		background: linear-gradient(90deg, #1976d2, #42a5f5);
		transition: width 0.3s ease;
	}

	.progress-text {
		text-align: center;
		font-weight: bold;
		color: #1976d2;
		margin: 0.5rem 0;
	}

	.note {
		font-size: 0.875rem;
		color: #856404;
		text-align: center;
		margin: 0.5rem 0 0 0;
	}

	/* Dark theme support */
	:global(.dark-theme) .settings-page {
		color: #e0e0e0;
	}

	:global(.dark-theme) .page-header h1,
	:global(.dark-theme) .section-header h2 {
		color: #e0e0e0;
	}

	:global(.dark-theme) .settings-section {
		background: #2d2d2d;
		border-color: #404040;
	}

	:global(.dark-theme) .baseline-info {
		background: #1a1a1a;
	}

	:global(.dark-theme) .folder-path code {
		background: #2d2d2d;
		border-color: #404040;
		color: #e0e0e0;
	}

	:global(.dark-theme) .stat-card {
		background: #1a1a1a;
		border-color: #404040;
	}

	:global(.dark-theme) .btn-secondary {
		background: #2d2d2d;
		color: #e0e0e0;
		border-color: #404040;
	}

	:global(.dark-theme) .btn-secondary:hover {
		background: #404040;
	}
</style>
