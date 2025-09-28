<script lang="ts">
	import { GetSettings, SaveSettings, GetClassificationConfig, SaveClassificationConfig, TestClassificationConnection, GetClassificationProviders, GetDefaultModelsForProvider } from '../../wailsjs/go/app/App.js';
	import { models } from '../../wailsjs/go/models';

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

	let availableProviders: string[] = [];
	let availableModels: string[] = [];

	// Form data
	let provider = '';
	let apiKey = '';
	let baseUrl = '';
	let model = '';
	let maxRetries = 3;
	let timeout = 30;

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

			const [settingsData, classificationData, providers] = await Promise.all([
				GetSettings(),
				GetClassificationConfig(),
				GetClassificationProviders()
			]);

			settings = settingsData;
			classificationConfig = classificationData;
			availableProviders = providers;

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

			await SaveClassificationConfig(newConfig);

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

	function close() {
		isOpen = false;
		testResult = null;
		error = null;
	}

	function handleBackdropClick(event: MouseEvent) {
		if (event.target === event.currentTarget) {
			close();
		}
	}
</script>

<style>
	/* Fix select dropdown option visibility in dark mode */
	:global(.dark) select option {
		background-color: rgb(55, 65, 81) !important; /* gray-700 */
		color: white !important;
	}

	:global(.dark) select option:checked,
	:global(.dark) select option:hover {
		background-color: rgb(37, 99, 235) !important; /* blue-600 */
		color: white !important;
	}
</style>

{#if isOpen}
	<div
		class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50 p-4"
		on:click={handleBackdropClick}
		role="dialog"
		aria-modal="true"
		aria-labelledby="settings-title"
	>
		<div class="bg-white dark:bg-gray-800 rounded-lg shadow-xl max-w-2xl w-full max-h-[90vh] overflow-hidden">
			<!-- Header -->
			<div class="flex items-center justify-between p-6 border-b border-gray-200 dark:border-gray-600">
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
			<div class="p-6 overflow-y-auto max-h-[calc(90vh-140px)]">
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
					<div class="space-y-6">
						<div>
							<h3 class="text-lg font-medium text-gray-900 dark:text-white mb-4">
								🤖 AI Image Categorization
							</h3>
							<p class="text-sm text-gray-600 dark:text-gray-400 mb-4">
								Choose how images are automatically sorted into categories like photos, screenshots, logos, etc.
							</p>

							<!-- Provider Selection -->
							<div class="grid grid-cols-1 gap-4">
								<div>
									<label for="provider" class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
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
									<div>
										<label for="apiKey" class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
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
									<div>
										<label for="baseUrl" class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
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
								<div>
									<label for="model" class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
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
								<div class="grid grid-cols-2 gap-4">
									<div>
										<label for="maxRetries" class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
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
										<label for="timeout" class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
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
					</div>
				{/if}
			</div>

			<!-- Footer -->
			<div class="flex items-center justify-between p-6 border-t border-gray-200 dark:border-gray-600">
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