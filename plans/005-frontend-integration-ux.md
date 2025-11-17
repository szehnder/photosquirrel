# Plan 005: Frontend Integration & UX

## Objective
Create a cohesive user experience that ties together baseline folder management, external storage detection, import workflow, and export deduplication into an intuitive, user-friendly interface.

## Context
Plans 001-004 established the backend infrastructure. This plan focuses on:
1. Baseline folder configuration UI
2. Import notification system
3. Enhanced import review interface
4. Export workflow improvements
5. Settings and preferences
6. User education and onboarding

## User Experience Flow

### First-Time Setup
```
App Launch (first time)
  ↓
[Welcome Screen]
"Let's set up your clean photo library"
  ↓
[Select Baseline Folder]
"Choose the folder where you keep your organized photos"
  ↓
[Scan Baseline - Progress]
  ↓
[Setup Complete]
"Photo Squirrel is now protecting your clean library"
```

### Daily Usage
```
Working with photos
  ↓
[Insert SD Card]
  ↓
[Toast Notification]
"SD Card with 145 photos detected"
[Review Import] [Dismiss]
  ↓
[Import Review Screen]
- 145 total images
- 89 unique (auto-select)
- 56 duplicates (manual review)
  ↓
[Import Selected]
  ↓
[Success]
"Imported 92 photos to your library"
```

### Export Workflow
```
Browse images → Flag interesting ones
  ↓
[Export Button]
  ↓
[Export Options]
- Target folder (defaults to baseline)
- Duplicate protection: ON
  ↓
[Check Duplicates]
  ↓
[Warning: 5 duplicates found]
- "vacation.jpg already in library"
- Show existing file details
  ↓
[Export 15 unique images] or [Cancel]
  ↓
[Success]
```

## Implementation Steps

### 1. Baseline Folder Management

**File: `frontend/src/routes/settings/+page.svelte`** (enhance existing)
```svelte
<script lang="ts">
    import { onMount } from 'svelte';
    import { GetBaselineFolder, SetBaselineFolder, GetBaselineScan } from '../../wailsjs/go/app/App';
    import { SelectDirectory } from '../../wailsjs/go/app/App';

    let baselineFolder = '';
    let baselineScan: any = null;
    let isScanning = false;
    let scanProgress = 0;

    onMount(async () => {
        await loadBaseline();
    });

    async function loadBaseline() {
        try {
            baselineFolder = await GetBaselineFolder();
            if (baselineFolder) {
                baselineScan = await GetBaselineScan();
            }
        } catch (err) {
            // No baseline configured yet
        }
    }

    async function handleSelectFolder() {
        const folder = await SelectDirectory();
        if (folder) {
            await setBaseline(folder);
        }
    }

    async function setBaseline(folder: string) {
        isScanning = true;
        try {
            await SetBaselineFolder(folder);
            baselineFolder = folder;
            // Poll for scan progress
            await waitForScanComplete();
            await loadBaseline();
        } catch (err) {
            alert('Failed to set baseline folder: ' + err);
        } finally {
            isScanning = false;
        }
    }

    async function waitForScanComplete() {
        // Poll scan status
        // Similar to existing scan progress monitoring
    }
</script>

<div class="settings-section">
    <h2>Baseline Folder</h2>
    <p class="help-text">
        Your baseline folder is your "clean" photo library. Photo Squirrel will
        protect this folder from duplicates during imports and exports.
    </p>

    {#if baselineFolder}
        <div class="baseline-info">
            <div class="folder-path">
                <strong>Current Baseline:</strong>
                <code>{baselineFolder}</code>
            </div>

            {#if baselineScan}
                <div class="baseline-stats">
                    <div class="stat">
                        <span class="label">Images:</span>
                        <span class="value">{baselineScan.total_images.toLocaleString()}</span>
                    </div>
                    <div class="stat">
                        <span class="label">Last Scanned:</span>
                        <span class="value">{new Date(baselineScan.completed_at).toLocaleDateString()}</span>
                    </div>
                </div>
            {/if}

            <button on:click={handleSelectFolder} class="btn-secondary">
                Change Baseline Folder
            </button>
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
            <progress value={scanProgress} max="100"></progress>
            <p>This may take a few minutes for large libraries...</p>
        </div>
    {/if}
</div>

<style>
    .settings-section {
        padding: 24px;
        max-width: 800px;
    }

    .help-text {
        color: #666;
        margin-bottom: 16px;
    }

    .baseline-info {
        background: #f5f5f5;
        padding: 16px;
        border-radius: 8px;
    }

    .folder-path {
        margin-bottom: 12px;
    }

    .folder-path code {
        display: block;
        background: white;
        padding: 8px;
        border-radius: 4px;
        margin-top: 4px;
        font-family: monospace;
    }

    .baseline-stats {
        display: flex;
        gap: 24px;
        margin: 16px 0;
    }

    .stat {
        display: flex;
        flex-direction: column;
    }

    .stat .label {
        font-size: 12px;
        color: #666;
        text-transform: uppercase;
    }

    .stat .value {
        font-size: 20px;
        font-weight: bold;
    }
</style>
```

### 2. First-Time Setup Wizard

**File: `frontend/src/components/WelcomeWizard.svelte`** (new file)
```svelte
<script lang="ts">
    import { createEventDispatcher } from 'svelte';
    import { SetBaselineFolder, SelectDirectory } from '../wailsjs/go/app/App';

    const dispatch = createEventDispatcher();

    let step = 1;
    let baselineFolder = '';
    let isScanning = false;

    async function handleSelectFolder() {
        const folder = await SelectDirectory();
        if (folder) {
            baselineFolder = folder;
        }
    }

    async function handleContinue() {
        if (step === 1) {
            step = 2;
        } else if (step === 2) {
            if (!baselineFolder) {
                alert('Please select a folder');
                return;
            }

            isScanning = true;
            try {
                await SetBaselineFolder(baselineFolder);
                step = 3;
            } catch (err) {
                alert('Setup failed: ' + err);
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
                    <li>Warn you before creating duplicates during exports</li>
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
</style>
```

### 3. Enhanced Import Notification

**File: `frontend/src/components/DeviceNotificationManager.svelte`** (new file)
```svelte
<script lang="ts">
    import { onMount, onDestroy } from 'svelte';
    import { EventsOn, EventsOff } from '../wailsjs/runtime/runtime';
    import DeviceNotificationToast from './DeviceNotificationToast.svelte';

    let devices: any[] = [];

    onMount(() => {
        EventsOn('storage:device-inserted', handleDeviceInserted);
        EventsOn('storage:device-removed', handleDeviceRemoved);
    });

    onDestroy(() => {
        EventsOff('storage:device-inserted');
        EventsOff('storage:device-removed');
    });

    function handleDeviceInserted(device: any) {
        // Only show if has images
        if (device.has_images && device.image_count > 0) {
            devices = [...devices, device];
        }
    }

    function handleDeviceRemoved(device: any) {
        devices = devices.filter(d => d.id !== device.id);
    }

    function handleDismiss(deviceId: string) {
        devices = devices.filter(d => d.id !== deviceId);
    }
</script>

<div class="notification-container">
    {#each devices as device (device.id)}
        <DeviceNotificationToast
            {device}
            on:dismiss={() => handleDismiss(device.id)}
        />
    {/each}
</div>

<style>
    .notification-container {
        position: fixed;
        top: 20px;
        right: 20px;
        z-index: 1000;
        display: flex;
        flex-direction: column;
        gap: 12px;
    }
</style>
```

**File: `frontend/src/components/DeviceNotificationToast.svelte`** (new file)
```svelte
<script lang="ts">
    import { createEventDispatcher } from 'svelte';
    import { goto } from '$app/navigation';

    export let device: any;

    const dispatch = createEventDispatcher();

    function handleReview() {
        goto(`/import?device=${encodeURIComponent(device.path)}`);
        dispatch('dismiss');
    }

    function handleDismiss() {
        dispatch('dismiss');
    }
</script>

<div class="toast" in:fly={{ y: -20, duration: 300 }} out:fade>
    <div class="toast-icon">
        {#if device.type === 'sd_card'}
            📷
        {:else if device.type === 'usb'}
            💾
        {:else}
            💿
        {/if}
    </div>

    <div class="toast-content">
        <h4>{device.name}</h4>
        <p>{device.image_count} photo{device.image_count !== 1 ? 's' : ''} detected</p>
    </div>

    <div class="toast-actions">
        <button on:click={handleReview} class="btn-primary-small">
            Review Import
        </button>
        <button on:click={handleDismiss} class="btn-icon" title="Dismiss">
            ✕
        </button>
    </div>
</div>

<style>
    .toast {
        background: white;
        border-radius: 8px;
        box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
        padding: 16px;
        display: flex;
        align-items: center;
        gap: 12px;
        min-width: 320px;
        animation: slideIn 0.3s ease-out;
    }

    .toast-icon {
        font-size: 32px;
    }

    .toast-content {
        flex: 1;
    }

    .toast-content h4 {
        margin: 0 0 4px 0;
        font-size: 16px;
    }

    .toast-content p {
        margin: 0;
        font-size: 14px;
        color: #666;
    }

    .toast-actions {
        display: flex;
        gap: 8px;
    }

    @keyframes slideIn {
        from {
            transform: translateY(-20px);
            opacity: 0;
        }
        to {
            transform: translateY(0);
            opacity: 1;
        }
    }
</style>
```

### 4. Import Review Interface Enhancements

**File: `frontend/src/components/ImportReviewGrid.svelte`** (enhance from Plan 003)
```svelte
<script lang="ts">
    import { UpdateImportDecision, ExecuteImport, GetBaselineFolder } from '../wailsjs/go/app/App';
    import ImageComparisonCard from './ImageComparisonCard.svelte';

    export let session: any;
    export let decisions: any[];

    let targetFolder = '';
    let selectedTab = 'unique';
    let importing = false;
    let selectedDecisions = new Set<number>();

    // Auto-select unique images by default
    $: {
        if (decisions.length > 0) {
            selectedDecisions = new Set(
                decisions
                    .filter(d => d.decision === 'import' && !d.matched_baseline_image_id)
                    .map(d => d.id)
            );
        }
    }

    $: uniqueDecisions = decisions.filter(
        d => d.decision === 'import' && !d.matched_baseline_image_id
    );
    $: duplicateDecisions = decisions.filter(
        d => d.matched_baseline_image_id && d.confidence > 85
    );
    $: exactDuplicates = decisions.filter(
        d => d.confidence === 100
    );

    async function loadBaselineFolder() {
        try {
            targetFolder = await GetBaselineFolder();
        } catch (err) {
            // No baseline configured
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
        const visibleDecisions = selectedTab === 'unique' ? uniqueDecisions :
                                selectedTab === 'duplicates' ? duplicateDecisions :
                                decisions;

        visibleDecisions.forEach(d => {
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
            alert('Please select a target folder');
            return;
        }

        if (selectedDecisions.size === 0) {
            alert('No images selected');
            return;
        }

        // Update decisions to reflect selection
        for (const decision of decisions) {
            const newDecision = selectedDecisions.has(decision.id) ? 'import' : 'skip';
            if (decision.decision !== newDecision) {
                await UpdateImportDecision(decision.id, newDecision, '');
            }
        }

        importing = true;
        try {
            const result = await ExecuteImport(session.id, targetFolder);
            alert(`Success!\n\nImported: ${result.imported_count}\nSkipped: ${result.skipped_count}`);

            // Navigate back or refresh
            window.location.href = '/';
        } catch (err) {
            alert('Import failed: ' + err);
        } finally {
            importing = false;
        }
    }

    loadBaselineFolder();
</script>

<div class="import-review">
    <header class="import-header">
        <div class="header-left">
            <h2>Import from {session.source_path}</h2>
            <div class="summary-pills">
                <span class="pill pill-total">
                    {session.total_images} Total
                </span>
                <span class="pill pill-unique">
                    {uniqueDecisions.length} Unique
                </span>
                <span class="pill pill-duplicate">
                    {duplicateDecisions.length} Possible Duplicates
                </span>
                <span class="pill pill-exact">
                    {exactDuplicates.length} Exact Duplicates
                </span>
            </div>
        </div>

        <div class="header-right">
            <span class="selected-count">
                {selectedDecisions.size} selected
            </span>
        </div>
    </header>

    <nav class="tab-nav">
        <button
            class:active={selectedTab === 'unique'}
            on:click={() => selectedTab = 'unique'}
        >
            Unique ({uniqueDecisions.length})
        </button>
        <button
            class:active={selectedTab === 'duplicates'}
            on:click={() => selectedTab = 'duplicates'}
        >
            Review Duplicates ({duplicateDecisions.length})
        </button>
        <button
            class:active={selectedTab === 'all'}
            on:click={() => selectedTab = 'all'}
        >
            All Images
        </button>
    </nav>

    <div class="toolbar">
        <button on:click={selectAll} class="btn-secondary-small">
            Select All
        </button>
        <button on:click={deselectAll} class="btn-secondary-small">
            Deselect All
        </button>
    </div>

    <div class="image-grid">
        {#each (selectedTab === 'unique' ? uniqueDecisions : selectedTab === 'duplicates' ? duplicateDecisions : decisions) as decision (decision.id)}
            <ImageComparisonCard
                {decision}
                selected={selectedDecisions.has(decision.id)}
                on:toggle={() => toggleSelection(decision.id)}
            />
        {/each}
    </div>

    <footer class="import-footer">
        <div class="target-folder">
            <label>Import to:</label>
            <input
                type="text"
                bind:value={targetFolder}
                placeholder="Select target folder..."
                readonly
            />
        </div>

        <div class="footer-actions">
            <button on:click={() => window.history.back()} class="btn-secondary">
                Cancel
            </button>
            <button
                on:click={handleImport}
                disabled={importing || selectedDecisions.size === 0}
                class="btn-primary"
            >
                {importing ? 'Importing...' : `Import ${selectedDecisions.size} Images`}
            </button>
        </div>
    </footer>
</div>

<style>
    .import-review {
        display: flex;
        flex-direction: column;
        height: 100vh;
    }

    .import-header {
        padding: 24px;
        border-bottom: 1px solid #ddd;
        display: flex;
        justify-content: space-between;
        align-items: center;
    }

    .summary-pills {
        display: flex;
        gap: 8px;
        margin-top: 8px;
    }

    .pill {
        padding: 4px 12px;
        border-radius: 12px;
        font-size: 14px;
        font-weight: 500;
    }

    .pill-total {
        background: #e0e0e0;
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

    .tab-nav {
        display: flex;
        border-bottom: 1px solid #ddd;
    }

    .tab-nav button {
        padding: 12px 24px;
        border: none;
        background: none;
        cursor: pointer;
        border-bottom: 2px solid transparent;
    }

    .tab-nav button.active {
        border-bottom-color: #1976d2;
        color: #1976d2;
    }

    .toolbar {
        padding: 12px 24px;
        border-bottom: 1px solid #eee;
        display: flex;
        gap: 8px;
    }

    .image-grid {
        flex: 1;
        overflow-y: auto;
        padding: 24px;
        display: grid;
        grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
        gap: 16px;
        align-content: start;
    }

    .import-footer {
        border-top: 1px solid #ddd;
        padding: 16px 24px;
        display: flex;
        justify-content: space-between;
        align-items: center;
        background: #f9f9f9;
    }

    .target-folder {
        display: flex;
        align-items: center;
        gap: 12px;
        flex: 1;
    }

    .target-folder input {
        flex: 1;
        padding: 8px 12px;
        border: 1px solid #ddd;
        border-radius: 4px;
        background: white;
    }

    .footer-actions {
        display: flex;
        gap: 12px;
    }
</style>
```

### 5. App Layout Integration

**Update: `frontend/src/routes/+layout.svelte`**
```svelte
<script lang="ts">
    import DeviceNotificationManager from '../components/DeviceNotificationManager.svelte';
    import WelcomeWizard from '../components/WelcomeWizard.svelte';
    import { onMount } from 'svelte';
    import { GetAppSettings, UpdateAppSettings } from '../wailsjs/go/app/App';

    let showWelcomeWizard = false;

    onMount(async () => {
        try {
            const settings = await GetAppSettings();
            if (!settings.setup_completed) {
                showWelcomeWizard = true;
            }
        } catch (err) {
            // Assume first run
            showWelcomeWizard = true;
        }
    });

    async function handleWizardComplete() {
        showWelcomeWizard = false;
        await UpdateAppSettings({ setup_completed: true });
    }

    function handleWizardSkip() {
        showWelcomeWizard = false;
    }
</script>

{#if showWelcomeWizard}
    <WelcomeWizard
        on:complete={handleWizardComplete}
        on:skip={handleWizardSkip}
    />
{/if}

<DeviceNotificationManager />

<slot />
```

### 6. App Settings Management

**Update: `pkg/app/app.go`**
```go
func (a *App) GetAppSettings() (*models.AppSettings, error) {
    // Load from database or config file
    return a.appSettings, nil
}

func (a *App) UpdateAppSettings(updates map[string]interface{}) error {
    // Update app settings
    // Persist to database
    return nil
}

func (a *App) GetBaselineScan() (*models.BaselineScan, error) {
    ctx := context.Background()
    return a.baselineScanDAO.GetEnabled(ctx)
}
```

## Files to Create/Modify

### New Files
- `frontend/src/components/WelcomeWizard.svelte`
- `frontend/src/components/DeviceNotificationManager.svelte`
- `frontend/src/components/DeviceNotificationToast.svelte`
- `frontend/src/components/ImageComparisonCard.svelte`

### Modified Files
- `frontend/src/routes/settings/+page.svelte`
- `frontend/src/components/ImportReviewGrid.svelte`
- `frontend/src/routes/+layout.svelte`
- `pkg/app/app.go` (add GetAppSettings, UpdateAppSettings, GetBaselineScan)
- `pkg/models/app-settings.go` (add setup_completed field)

## Testing Checklist

### First-Time Experience
- [ ] Welcome wizard appears on first launch
- [ ] User can skip wizard
- [ ] Baseline folder selection works
- [ ] Scan progress shown during setup
- [ ] Completion message displays correctly
- [ ] Wizard doesn't show again after completion

### Device Detection
- [ ] Toast notification appears when device inserted
- [ ] Notification shows correct device name and count
- [ ] Clicking "Review Import" navigates to import screen
- [ ] Dismiss removes notification
- [ ] Multiple devices show multiple toasts
- [ ] Notifications disappear when device removed

### Import Review
- [ ] Import screen loads with correct data
- [ ] Summary pills show accurate counts
- [ ] Unique tab shows only unique images
- [ ] Duplicates tab shows possible duplicates
- [ ] Images auto-selected based on uniqueness
- [ ] Select all/deselect all works
- [ ] Individual selection toggle works
- [ ] Target folder displays baseline by default
- [ ] Import button disabled when nothing selected
- [ ] Import executes successfully
- [ ] Success message shows correct counts

### Settings
- [ ] Baseline folder displays correctly
- [ ] Baseline stats accurate
- [ ] Change baseline folder works
- [ ] Settings persist across restarts

## Completion Criteria

1. Complete onboarding experience for new users
2. Real-time device notifications working
3. Import review interface functional and intuitive
4. Settings page for baseline management
5. All UI components responsive and polished
6. Smooth navigation between workflows
7. Clear user feedback at every step
8. All tests passing

## Notes

- Focus on clarity and safety throughout UX
- Always show what will happen before taking action
- Provide easy undo/cancel options
- Use clear, non-technical language in UI
- Visual indicators for duplicate status (colors, badges)
- Future: Add keyboard shortcuts for power users
- Future: Drag-and-drop for quick imports
