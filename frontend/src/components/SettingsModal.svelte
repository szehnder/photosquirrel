<script lang="ts">
	import { GetSettings, SaveSettings, GetClassificationConfig, SaveClassificationConfig, TestClassificationConnection, GetClassificationProviders, GetDefaultModelsForProvider, GetDataResetInfo, GetDataResetConfirmation, PerformDataReset, GetDefaultExportPath, SetDefaultExportPath, OpenDirectoryDialog } from '../../wailsjs/go/app/App.js';
	import { models, database } from '../../wailsjs/go/models';

	type AppSettings = models.AppSettings;
	type ClassificationConfig = models.ClassificationConfig;
	import { onMount } from 'svelte';

	export let isOpen = false;

	let settings: AppSettings | null = null;
	let classificationConfig: ClassificationConfig | null = null;
	let loading = false;
	let saving = false;
	let testing = false;
	let testResult: { success: boolean; message: string } | null = null;
	let error: string | null = null;
	let showResetConfirmation = false;
	let resetOptions: database.ResetOptions = {
		database: true,
		backups: false,
		queue_data: true,
		create_backup: false,
		confirm_delete: true
	};
	let resetInfo: any = null;
	let resetting = false;

	let availableProviders: string[] = [];
	let availableModels: string[] = [];

	// Form data
	let provider = '';
	let apiKey = '';
	let baseUrl = '';
	let model = '';
	let maxRetries = 3;
	let timeout = 30;
	let defaultExportPath = '';

	onMount(async () => {
		if (isOpen) {
			await loadSettings();
		}
	});

	$: if (isOpen && !settings) {
		loadSettings();
	}

	$: if (provider) {
		loadModelsForProvider();
	}

	async function loadSettings() {
		try {
			loading = true;
			error = null;

			const [settingsData, classificationData, providers, exportPath] = await Promise.all([
				GetSettings(),
				GetClassificationConfig(),
				GetClassificationProviders(),
				GetDefaultExportPath()
			]);

			settings = settingsData;
			classificationConfig = classificationData;
			availableProviders = providers;
			defaultExportPath = exportPath;

			// Populate form data
			provider = classificationData.provider || 'ollama';
			apiKey = classificationData.api_key || '';
			baseUrl = classificationData.base_url || '';
			model = classificationData.model || '';
			maxRetries = classificationData.max_retries || 3;
			timeout = classificationData.timeout || 30;

			await loadModelsForProvider();
		} catch (err) {
			error = `Failed to load settings: ${err}`;
			console.error('Error loading settings:', err);
		} finally {
			loading = false;
		}
	}

	async function loadModelsForProvider() {
		try {
			availableModels = await GetDefaultModelsForProvider(provider);
		} catch (err) {
			console.error('Error loading models for provider:', err);
			availableModels = [];
		}
	}

	async function handleSave() {
		try {
			saving = true;
			error = null;
			testResult = null;

			const newConfig: ClassificationConfig = {
				provider,
				api_key: apiKey,
				base_url: baseUrl,
				model,
				max_retries: maxRetries,
				timeout
			};

			await Promise.all([
				SaveClassificationConfig(newConfig),
				SetDefaultExportPath(defaultExportPath)
			]);

			// Show success message
			testResult = { success: true, message: 'Settings saved successfully!' };

			// Auto-close after a short delay
			setTimeout(() => {
				close();
			}, 1500);
		} catch (err) {
			error = `Failed to save settings: ${err}`;
			console.error('Error saving settings:', err);
		} finally {
			saving = false;
		}
	}

	async function handleTestConnection() {
		try {
			testing = true;
			error = null;
			testResult = null;

			// First save the current config temporarily
			const tempConfig: ClassificationConfig = {
				provider,
				api_key: apiKey,
				base_url: baseUrl,
				model,
				max_retries: maxRetries,
				timeout
			};

			await SaveClassificationConfig(tempConfig);
			await TestClassificationConnection();

			testResult = { success: true, message: 'Connection test successful!' };
		} catch (err) {
			testResult = { success: false, message: `Connection test failed: ${err}` };
			console.error('Connection test failed:', err);
		} finally {
			testing = false;
		}
	}

	function handleProviderChange() {
		// Clear API key when switching providers
		apiKey = '';

		// Set default base URL and model based on provider
		switch (provider) {
			case 'ollama':
				baseUrl = 'http://localhost:11434';
				model = 'llava:7b';
				break;
			case 'openai':
				baseUrl = '';
				model = 'gpt-4o';
				break;
			case 'anthropic':
				baseUrl = '';
				model = 'claude-3-5-sonnet-20241022';
				break;
			case 'google':
				baseUrl = '';
				model = 'gemini-pro-vision';
				break;
			default:
				baseUrl = '';
				model = '';
		}
	}

	async function handleResetData() {
		try {
			resetInfo = await GetDataResetInfo();
			showResetConfirmation = true;
		} catch (err) {
			error = `Failed to get reset info: ${err}`;
		}
	}

	async function confirmReset() {
		try {
			resetting = true;
			error = null;
			await PerformDataReset(resetOptions);
			showResetConfirmation = false;
			testResult = { success: true, message: 'Data reset successfully! Application may need to be restarted.' };
		} catch (err) {
			error = `Failed to reset data: ${err}`;
		} finally {
			resetting = false;
		}
	}

	function cancelReset() {
		showResetConfirmation = false;
		resetInfo = null;
	}

	async function handleBrowseExportPath() {
		try {
			const path = await OpenDirectoryDialog();
			if (path) {
				defaultExportPath = path;
			}
		} catch (err) {
			console.error('Error opening directory dialog:', err);
		}
	}

	function close() {
		isOpen = false;
		testResult = null;
		error = null;
		showResetConfirmation = false;
		resetInfo = null;
	}

	function handleBackdropClick(event: MouseEvent) {
		if (event.target === event.currentTarget) {
			close();
		}
	}
</script>

<style>
	.settings-modal-overlay {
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

	.settings-modal-content {
		background-color: var(--color-bg-1, #ffffff);
		border-radius: 0.75rem;
		box-shadow: 0 25px 50px -12px rgba(0, 0, 0, 0.25);
		max-width: 42rem;
		width: 100%;
		max-height: 90vh;
		overflow: hidden;
		display: flex;
		flex-direction: column;
		border: 1px solid #e5e7eb;
	}

	.settings-modal-content :global(.modal-header) {
		padding: 1.5rem 2rem;
		border-bottom: 1px solid #e5e7eb;
	}

	.settings-modal-content :global(.modal-body) {
		padding: 2rem;
		overflow-y: auto;
		flex: 1;
	}

	.settings-modal-content :global(.modal-footer) {
		padding: 1.5rem 2rem;
		border-top: 1px solid #e5e7eb;
	}

	.settings-modal-content :global(.section) {
		margin-bottom: 2.5rem;
	}

	.settings-modal-content :global(.section:last-child) {
		margin-bottom: 0;
	}

	.settings-modal-content :global(.section-header) {
		margin-bottom: 1rem;
	}

	.settings-modal-content :global(.section-description) {
		margin-bottom: 1.5rem;
	}

	.settings-modal-content :global(.form-group) {
		margin-bottom: 1.5rem;
	}

	.settings-modal-content :global(.form-group:last-child) {
		margin-bottom: 0;
	}

	.settings-modal-content :global(.form-label) {
		display: block;
		margin-bottom: 0.5rem;
	}

	.settings-modal-content :global(.section-divider) {
		padding-top: 2.5rem;
		margin-top: 0.5rem;
		border-top: 1px solid #e5e7eb;
	}

	/* Dark theme support */
	:global(.dark-theme) .settings-modal-content {
		background-color: #1f2937;
		border-color: #374151;
	}

	:global(.dark-theme) .settings-modal-content :global(.modal-header),
	:global(.dark-theme) .settings-modal-content :global(.modal-footer) {
		border-color: #374151;
	}

	:global(.dark-theme) .settings-modal-content :global(.section-divider) {
		border-color: #374151;
	}

	/* Fix select dropdown option visibility in dark mode */
	:global(.dark-theme) select option {
		background-color: rgb(55, 65, 81) !important; /* gray-700 */
		color: white !important;
	}

	:global(.dark-theme) select option:checked,
	:global(.dark-theme) select option:hover {
		background-color: rgb(37, 99, 235) !important; /* blue-600 */
		color: white !important;
	}
</style>

{#if isOpen}
	<div
		class="settings-modal-overlay"
		on:click={handleBackdropClick}
		role="dialog"
		aria-modal="true"
		aria-labelledby="settings-title"
	>
		<div class="settings-modal-content">
			<!-- Header -->
			<div class="modal-header flex items-center justify-between">
				<h2 id="settings-title" class="text-xl font-semibold text-gray-900 dark:text-white">
					Settings
				</h2>
				<button
					on:click={close}
					class="text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 transition-colors"
					aria-label="Close settings"
				>
					<svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
						<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
					</svg>
				</button>
			</div>

			<!-- Content -->
			<div class="modal-body">
				{#if loading}
					<div class="flex items-center justify-center py-8">
						<div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
						<span class="ml-3 text-gray-600 dark:text-gray-300">Loading settings...</span>
					</div>
				{:else if error}
					<div class="bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-800 rounded-lg p-4 mb-6">
						<div class="flex">
							<svg class="w-5 h-5 text-red-400 mt-0.5" fill="currentColor" viewBox="0 0 20 20">
								<path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
							</svg>
							<div class="ml-3">
								<p class="text-sm text-red-800 dark:text-red-200">{error}</p>
							</div>
						</div>
					</div>
				{:else}
					<!-- Classification Settings -->
					<div class="section">
						<div class="section-header">
							<h3 class="text-lg font-medium text-gray-900 dark:text-white">
								🤖 AI Image Categorization
							</h3>
						</div>
						<p class="section-description text-sm text-gray-600 dark:text-gray-400">
							Choose how images are automatically sorted into categories like photos, screenshots, logos, etc.
						</p>

						<!-- Provider Selection -->
						<div class="form-group">
							<label for="provider" class="form-label text-sm font-medium text-gray-700 dark:text-gray-300">
								AI Service
							</label>
							<select
								id="provider"
								bind:value={provider}
								on:change={handleProviderChange}
								class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500 bg-white dark:bg-gray-700 text-gray-900 dark:text-white"
							>
								{#each availableProviders as providerOption}
									<option value={providerOption}>{providerOption}</option>
								{/each}
							</select>
						</div>

						<!-- API Key (hidden for Ollama) -->
						{#if provider !== 'ollama'}
							<div class="form-group">
								<label for="apiKey" class="form-label text-sm font-medium text-gray-700 dark:text-gray-300">
									API Key
								</label>
								<input
									id="apiKey"
									type="password"
									bind:value={apiKey}
									placeholder="Enter your API key"
									class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500 dark:bg-gray-700 text-gray-900 dark:text-white placeholder-gray-400 dark:placeholder-gray-400"
								/>
							</div>
						{/if}

						<!-- Base URL (mainly for Ollama) -->
						{#if provider === 'ollama'}
							<div class="form-group">
								<label for="baseUrl" class="form-label text-sm font-medium text-gray-700 dark:text-gray-300">
									Base URL
								</label>
								<input
									id="baseUrl"
									type="url"
									bind:value={baseUrl}
									placeholder="http://localhost:11434"
									class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500 dark:bg-gray-700 text-gray-900 dark:text-white placeholder-gray-400 dark:placeholder-gray-400"
								/>
							</div>
						{/if}

						<!-- Model Selection -->
						<div class="form-group">
							<label for="model" class="form-label text-sm font-medium text-gray-700 dark:text-gray-300">
								Model
							</label>
							<select
								id="model"
								bind:value={model}
								class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500 bg-white dark:bg-gray-700 text-gray-900 dark:text-white"
							>
								{#each availableModels as modelOption}
									<option value={modelOption}>{modelOption}</option>
								{/each}
							</select>
						</div>

						<!-- Advanced Settings -->
						<div class="form-group grid grid-cols-2 gap-4">
							<div>
								<label for="maxRetries" class="form-label text-sm font-medium text-gray-700 dark:text-gray-300">
									Max Retries
								</label>
								<input
									id="maxRetries"
									type="number"
									bind:value={maxRetries}
									min="1"
									max="10"
									class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500 dark:bg-gray-700 text-gray-900 dark:text-white"
								/>
							</div>
							<div>
								<label for="timeout" class="form-label text-sm font-medium text-gray-700 dark:text-gray-300">
									Timeout (seconds)
								</label>
								<input
									id="timeout"
									type="number"
									bind:value={timeout}
									min="10"
									max="300"
									class="w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500 dark:bg-gray-700 text-gray-900 dark:text-white"
								/>
							</div>
						</div>
					</div>

						<!-- Test Result -->
						{#if testResult}
							<div class="bg-{testResult.success ? 'green' : 'red'}-50 dark:bg-{testResult.success ? 'green' : 'red'}-900/20 border border-{testResult.success ? 'green' : 'red'}-200 dark:border-{testResult.success ? 'green' : 'red'}-800 rounded-lg p-4">
								<div class="flex">
									<svg class="w-5 h-5 text-{testResult.success ? 'green' : 'red'}-400 mt-0.5" fill="currentColor" viewBox="0 0 20 20">
										{#if testResult.success}
											<path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
										{:else}
											<path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
										{/if}
									</svg>
									<div class="ml-3">
										<p class="text-sm text-{testResult.success ? 'green' : 'red'}-800 dark:text-{testResult.success ? 'green' : 'red'}-200">
											{testResult.message}
										</p>
									</div>
								</div>
							</div>
						{/if}

					<!-- Export Settings Section -->
					<div class="section section-divider">
						<div class="section-header">
							<h3 class="text-lg font-medium text-gray-900 dark:text-white">
								📂 Export Settings
							</h3>
						</div>
						<p class="section-description text-sm text-gray-600 dark:text-gray-400">
							Configure where flagged images are exported when you save them.
						</p>

						<div class="form-group">
							<label for="exportPath" class="form-label text-sm font-medium text-gray-700 dark:text-gray-300">
								Default Export Folder
							</label>
							<div class="flex space-x-2">
								<input
									id="exportPath"
									type="text"
									bind:value={defaultExportPath}
									placeholder="./flagged_exports"
									class="flex-1 px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500 dark:bg-gray-700 text-gray-900 dark:text-white placeholder-gray-400 dark:placeholder-gray-400"
								/>
								<button
									on:click={handleBrowseExportPath}
									class="px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 border border-gray-300 dark:border-gray-600 rounded-md hover:bg-gray-50 dark:hover:bg-gray-700 focus:outline-none focus:ring-2 focus:ring-blue-500 transition-colors"
								>
									Browse...
								</button>
							</div>
							<p class="mt-2 text-xs text-gray-500 dark:text-gray-400">
								Path where flagged images will be copied. Can be absolute or relative to the application directory.
							</p>
						</div>
					</div>

					<!-- Data Management Section -->
					<div class="section section-divider">
						<div class="section-header">
							<h3 class="text-lg font-medium text-gray-900 dark:text-white">
								🗑️ Data Management
							</h3>
						</div>
						<p class="section-description text-sm text-gray-600 dark:text-gray-400">
							Reset application data to start fresh. This will remove all scan results, duplicates, and queue data.
						</p>

						<button
							on:click={handleResetData}
							disabled={loading || saving || testing}
							class="px-4 py-2 text-sm font-medium text-red-600 dark:text-red-400 border border-red-600 dark:border-red-400 rounded-md hover:bg-red-50 dark:hover:bg-red-900/20 focus:outline-none focus:ring-2 focus:ring-red-500 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
						>
							Reset All Data
						</button>
					</div>
				{/if}
			</div>

			<!-- Footer -->
			<div class="modal-footer flex items-center justify-between">
				<button
					on:click={handleTestConnection}
					disabled={testing || loading}
					class="px-4 py-2 text-sm font-medium text-blue-600 dark:text-blue-400 border border-blue-600 dark:border-blue-400 rounded-md hover:bg-blue-50 dark:hover:bg-blue-900/20 focus:outline-none focus:ring-2 focus:ring-blue-500 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
				>
					{#if testing}
						<div class="flex items-center">
							<div class="animate-spin rounded-full h-4 w-4 border-b-2 border-blue-600 mr-2"></div>
							Testing...
						</div>
					{:else}
						Test Connection
					{/if}
				</button>

				<div class="flex space-x-3">
					<button
						on:click={close}
						disabled={saving}
						class="px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 border border-gray-300 dark:border-gray-600 rounded-md hover:bg-gray-50 dark:hover:bg-gray-700 focus:outline-none focus:ring-2 focus:ring-gray-500 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
					>
						Cancel
					</button>
					<button
						on:click={handleSave}
						disabled={saving || loading}
						class="px-4 py-2 text-sm font-medium text-white bg-blue-600 border border-transparent rounded-md hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-blue-500 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
					>
						{#if saving}
							<div class="flex items-center">
								<div class="animate-spin rounded-full h-4 w-4 border-b-2 border-white mr-2"></div>
								Saving...
							</div>
						{:else}
							Save Settings
						{/if}
					</button>
				</div>
			</div>
		</div>
	</div>
{/if}

<!-- Reset Confirmation Modal -->
{#if showResetConfirmation}
	<div
		class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-[60] p-4"
		on:click={cancelReset}
		role="dialog"
		aria-modal="true"
		aria-labelledby="reset-title"
	>
		<div
			class="bg-white dark:bg-gray-800 rounded-lg shadow-xl max-w-md w-full"
			on:click|stopPropagation
		>
			<!-- Header -->
			<div class="flex items-center justify-between p-6 border-b border-gray-200 dark:border-gray-600">
				<div class="flex items-center">
					<div class="w-10 h-10 bg-red-100 dark:bg-red-900/20 rounded-full flex items-center justify-center mr-3">
						<svg class="w-5 h-5 text-red-600 dark:text-red-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
							<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-2.5L13.732 4c-.77-.833-1.964-.833-2.732 0L3.732 16.5c-.77.833.192 2.5 1.732 2.5z" />
						</svg>
					</div>
					<h2 id="reset-title" class="text-lg font-semibold text-gray-900 dark:text-white">
						Reset All Data
					</h2>
				</div>
				<button
					on:click={cancelReset}
					class="text-gray-400 hover:text-gray-600 dark:hover:text-gray-300 transition-colors"
					aria-label="Close reset dialog"
				>
					<svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
						<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
					</svg>
				</button>
			</div>

			<!-- Content -->
			<div class="p-6">
				<p class="text-sm text-gray-600 dark:text-gray-400 mb-4">
					This action will permanently delete all application data. This cannot be undone.
				</p>

				{#if resetInfo}
					<div class="bg-yellow-50 dark:bg-yellow-900/20 border border-yellow-200 dark:border-yellow-800 rounded-lg p-4 mb-4">
						<h4 class="text-sm font-medium text-yellow-800 dark:text-yellow-200 mb-2">
							The following data will be removed:
						</h4>
						<ul class="text-sm text-yellow-700 dark:text-yellow-300 space-y-1">
							{#if resetInfo.scan_passes > 0}
								<li>• {resetInfo.scan_passes} scan passes</li>
							{/if}
							{#if resetInfo.image_files > 0}
								<li>• {resetInfo.image_files} image files</li>
							{/if}
							{#if resetInfo.potential_matches > 0}
								<li>• {resetInfo.potential_matches} potential matches</li>
							{/if}
							{#if resetInfo.queue_tasks > 0}
								<li>• {resetInfo.queue_tasks} queue tasks</li>
							{/if}
							{#if resetInfo.database_size}
								<li>• Database ({resetInfo.database_size})</li>
							{/if}
						</ul>
					</div>
				{/if}

				<!-- Reset Options -->
				<div class="space-y-3 mb-4">
					<label class="flex items-center">
						<input
							type="checkbox"
							bind:checked={resetOptions.database}
							class="w-4 h-4 text-red-600 bg-gray-100 border-gray-300 rounded focus:ring-red-500 dark:focus:ring-red-600 dark:ring-offset-gray-800 focus:ring-2 dark:bg-gray-700 dark:border-gray-600"
						/>
						<span class="ml-2 text-sm text-gray-700 dark:text-gray-300">
							Reset database (scan results, duplicates)
						</span>
					</label>
					<label class="flex items-center">
						<input
							type="checkbox"
							bind:checked={resetOptions.queue_data}
							class="w-4 h-4 text-red-600 bg-gray-100 border-gray-300 rounded focus:ring-red-500 dark:focus:ring-red-600 dark:ring-offset-gray-800 focus:ring-2 dark:bg-gray-700 dark:border-gray-600"
						/>
						<span class="ml-2 text-sm text-gray-700 dark:text-gray-300">
							Reset queue data
						</span>
					</label>
					<label class="flex items-center">
						<input
							type="checkbox"
							bind:checked={resetOptions.backups}
							class="w-4 h-4 text-red-600 bg-gray-100 border-gray-300 rounded focus:ring-red-500 dark:focus:ring-red-600 dark:ring-offset-gray-800 focus:ring-2 dark:bg-gray-700 dark:border-gray-600"
						/>
						<span class="ml-2 text-sm text-gray-700 dark:text-gray-300">
							Reset backup files
						</span>
					</label>
					<label class="flex items-center">
						<input
							type="checkbox"
							bind:checked={resetOptions.create_backup}
							class="w-4 h-4 text-blue-600 bg-gray-100 border-gray-300 rounded focus:ring-blue-500 dark:focus:ring-blue-600 dark:ring-offset-gray-800 focus:ring-2 dark:bg-gray-700 dark:border-gray-600"
						/>
						<span class="ml-2 text-sm text-gray-700 dark:text-gray-300">
							Create backup before reset
						</span>
					</label>
				</div>

				<p class="text-xs text-gray-500 dark:text-gray-400">
					Note: Your original image files will not be affected, only the application's database and analysis.
				</p>
			</div>

			<!-- Footer -->
			<div class="flex items-center justify-end space-x-3 p-6 border-t border-gray-200 dark:border-gray-600">
				<button
					on:click={cancelReset}
					disabled={resetting}
					class="px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 border border-gray-300 dark:border-gray-600 rounded-md hover:bg-gray-50 dark:hover:bg-gray-700 focus:outline-none focus:ring-2 focus:ring-gray-500 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
				>
					Cancel
				</button>
				<button
					on:click={confirmReset}
					disabled={resetting || (!resetOptions.database && !resetOptions.queue_data && !resetOptions.backups)}
					class="px-4 py-2 text-sm font-medium text-white bg-red-600 border border-transparent rounded-md hover:bg-red-700 focus:outline-none focus:ring-2 focus:ring-red-500 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
				>
					{#if resetting}
						<div class="flex items-center">
							<div class="animate-spin rounded-full h-4 w-4 border-b-2 border-white mr-2"></div>
							Resetting...
						</div>
					{:else}
						Reset Data
					{/if}
				</button>
			</div>
		</div>
	</div>
{/if}