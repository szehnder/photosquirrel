<script lang="ts">
	import { createEventDispatcher } from 'svelte';
	import { SetBaselineFolder, OpenDirectoryDialog } from '../../wailsjs/go/app/App';

	const dispatch = createEventDispatcher();

	let step = 1;
	let baselineFolder = '';
	let isScanning = false;

	async function handleSelectFolder() {
		const folder = await OpenDirectoryDialog();
		if (folder) {
			baselineFolder = folder;
		}
	}

	function showToast(message: string, type: 'success' | 'error' | 'info' = 'error') {
		window.dispatchEvent(new CustomEvent('showToast', { detail: { message, type } }));
	}

	async function handleContinue() {
		if (step === 1) {
			step = 2;
		} else if (step === 2) {
			if (!baselineFolder) {
				showToast('Please select a folder', 'info');
				return;
			}

			isScanning = true;
			try {
				await SetBaselineFolder(baselineFolder);
				step = 3;
			} catch (err) {
				showToast('Setup failed: ' + err);
			} finally {
				isScanning = false;
			}
		} else if (step === 3) {
			dispatch('complete');
		}
	}

	function handleSkip() {
		dispatch('skip');
	}
</script>

<div class="wizard-overlay">
	<div class="wizard-modal">
		{#if step === 1}
			<div class="wizard-step">
				<h2>Welcome to Photo Squirrel!</h2>
				<p>
					Photo Squirrel helps you manage your photo collection by finding
					duplicates and organizing your images.
				</p>
				<p>
					To get started, let's set up your "baseline folder" - this is your
					clean, organized photo library that we'll protect from duplicates.
				</p>
				<div class="actions">
					<button on:click={handleContinue} class="btn-primary">
						Get Started
					</button>
					<button on:click={handleSkip} class="btn-secondary">
						Skip Setup
					</button>
				</div>
			</div>
		{:else if step === 2}
			<div class="wizard-step">
				<h2>Select Your Baseline Folder</h2>
				<p>
					Choose the folder where you keep your organized, clean photo library.
					This could be your Photos folder, iCloud Photos, or any other location.
				</p>

				{#if baselineFolder}
					<div class="selected-folder">
						<strong>Selected:</strong>
						<code>{baselineFolder}</code>
					</div>
				{/if}

				<button on:click={handleSelectFolder} class="btn-secondary">
					Choose Folder
				</button>

				<div class="actions">
					<button on:click={handleContinue} disabled={!baselineFolder || isScanning}>
						{isScanning ? 'Scanning...' : 'Continue'}
					</button>
				</div>

				{#if isScanning}
					<div class="scanning">
						<p>Scanning your baseline folder...</p>
						<p class="note">This may take a few minutes for large libraries.</p>
					</div>
				{/if}
			</div>
		{:else if step === 3}
			<div class="wizard-step">
				<h2>Setup Complete!</h2>
				<p>
					Your baseline folder is now configured. Photo Squirrel will:
				</p>
				<ul>
					<li>Prevent duplicate imports when you insert SD cards or external drives</li>
					<li>Organize your photos by date using EXIF metadata</li>
					<li>Help you maintain a clean, organized photo library</li>
				</ul>
				<div class="actions">
					<button on:click={handleContinue} class="btn-primary">
						Start Using Photo Squirrel
					</button>
				</div>
			</div>
		{/if}
	</div>
</div>

<style>
	.wizard-overlay {
		position: fixed;
		top: 0;
		left: 0;
		right: 0;
		bottom: 0;
		background: rgba(0, 0, 0, 0.5);
		display: flex;
		align-items: center;
		justify-content: center;
		z-index: 9999;
	}

	.wizard-modal {
		background: white;
		color: #333;
		border-radius: 12px;
		padding: 32px;
		max-width: 600px;
		box-shadow: 0 8px 32px rgba(0, 0, 0, 0.2);
	}

	.wizard-step h2 {
		margin-bottom: 16px;
	}

	.wizard-step p {
		margin-bottom: 12px;
		line-height: 1.6;
	}

	.wizard-step ul {
		margin: 16px 0;
		padding-left: 24px;
	}

	.wizard-step li {
		margin-bottom: 8px;
	}

	.selected-folder {
		background: #f5f5f5;
		padding: 12px;
		border-radius: 4px;
		margin: 16px 0;
	}

	.selected-folder code {
		display: block;
		margin-top: 4px;
		font-family: monospace;
	}

	.actions {
		margin-top: 24px;
		display: flex;
		gap: 12px;
	}

	.note {
		font-size: 14px;
		color: #666;
	}

	.btn-primary {
		background: #1976d2;
		color: white;
		border: none;
		padding: 12px 24px;
		border-radius: 4px;
		cursor: pointer;
		font-size: 16px;
	}

	.btn-primary:hover {
		background: #1565c0;
	}

	.btn-secondary {
		background: #f5f5f5;
		color: #333;
		border: 1px solid #ddd;
		padding: 12px 24px;
		border-radius: 4px;
		cursor: pointer;
		font-size: 16px;
	}

	.btn-secondary:hover {
		background: #e0e0e0;
	}

	button:disabled {
		opacity: 0.5;
		cursor: not-allowed;
	}

	.scanning {
		margin-top: 16px;
		padding: 16px;
		background: #fff9c4;
		border-radius: 4px;
		color: #333;
	}

	/* Dark theme support */
	:global(.dark-theme) .wizard-modal {
		background: #2d2d2d;
		color: #e0e0e0;
		box-shadow: 0 8px 32px rgba(0, 0, 0, 0.6);
	}

	:global(.dark-theme) .wizard-step h2 {
		color: #e0e0e0;
	}

	:global(.dark-theme) .wizard-step p {
		color: #d0d0d0;
	}

	:global(.dark-theme) .wizard-step li {
		color: #d0d0d0;
	}

	:global(.dark-theme) .selected-folder {
		background: #404040;
		color: #e0e0e0;
	}

	:global(.dark-theme) .selected-folder code {
		color: #a0d0ff;
	}

	:global(.dark-theme) .note {
		color: #aaa;
	}

	:global(.dark-theme) .btn-secondary {
		background: #404040;
		color: #e0e0e0;
		border-color: #555;
	}

	:global(.dark-theme) .btn-secondary:hover {
		background: #505050;
	}

	:global(.dark-theme) .scanning {
		background: #4a4522;
		color: #fff9c4;
	}
</style>
