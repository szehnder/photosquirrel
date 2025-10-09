# Plan 003: Settings for Default Export Folder

## Objective
Add a configurable default export folder setting for flagged images.

## Implementation Steps

### 1. Update AppSettings Model

In `pkg/models/app-settings.go`, add:

```go
// Export settings
DefaultFlaggedExportPath string `json:"default_flagged_export_path" yaml:"default_flagged_export_path"`
```

### 2. Update Configuration

In `pkg/config/app-config.go`:

```go
// Add to AppConfig struct
DefaultFlaggedExportPath string `mapstructure:"default_flagged_export_path"`

// Add to LoadConfig default values or viper binding
viper.SetDefault("default_flagged_export_path", "./flagged_exports")
```

### 3. Add Settings API Methods

In `pkg/app/settings.go` (or create if doesn't exist):

```go
// GetDefaultExportPath returns the configured default export path
func (a *App) GetDefaultExportPath() (string, error) {
    settings, err := a.GetSettings()
    if err != nil {
        return "", err
    }

    if settings.DefaultFlaggedExportPath == "" {
        return "./flagged_exports", nil
    }

    return settings.DefaultFlaggedExportPath, nil
}

// SetDefaultExportPath updates the default export path
func (a *App) SetDefaultExportPath(path string) error {
    logger := do.MustInvoke[interfaces.Logger](a.injector)

    // Validate path exists or can be created
    if err := os.MkdirAll(path, 0755); err != nil {
        logger.Errorf("Cannot create export path: %v", err)
        return fmt.Errorf("invalid export path: %w", err)
    }

    settings, err := a.GetSettings()
    if err != nil {
        return err
    }

    settings.DefaultFlaggedExportPath = path

    return a.SaveSettings(settings)
}
```

### 4. Update Frontend Settings Component

In `frontend/src/components/SettingsModal.svelte`:

```svelte
<div class="setting-row">
    <label for="export-path">Default Flagged Images Export Folder</label>
    <div class="setting-input-group">
        <input
            id="export-path"
            type="text"
            bind:value={settings.default_flagged_export_path}
            placeholder="./flagged_exports"
            class="setting-input"
        />
        <button
            class="btn-secondary"
            on:click={() => selectFolder('export-path')}
        >
            Browse...
        </button>
    </div>
    <small class="setting-help">
        Flagged images will be copied to this folder when exported.
        Leave empty to use './flagged_exports' in the application directory.
    </small>
</div>

<script>
// Add folder selection function
async function selectFolder(settingKey: string) {
    try {
        const result = await SelectDirectory();
        if (result) {
            if (settingKey === 'export-path') {
                settings.default_flagged_export_path = result;
            }
        }
    } catch (err) {
        console.error('Failed to select folder:', err);
    }
}
</script>
```

### 5. Add Wails Method for Folder Selection

In `pkg/app/app.go`:

```go
// SelectDirectory opens a native directory picker dialog
func (a *App) SelectDirectory() (string, error) {
    selection, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
        Title: "Select Export Folder",
    })

    if err != nil {
        return "", err
    }

    return selection, nil
}
```

### 6. Generate TypeScript Types
```bash
task gen-ts
wails generate module
```

## Testing Checklist
- [ ] Setting persists in app-settings.json
- [ ] Can set default export path
- [ ] Can browse for folder using native dialog
- [ ] Invalid paths are rejected gracefully
- [ ] Default value works when not set
- [ ] Settings UI displays correctly

## Files to Create/Modify
- `pkg/models/app-settings.go` (modify)
- `pkg/config/app-config.go` (modify)
- `pkg/app/settings.go` (modify or create)
- `pkg/app/app.go` (modify - add SelectDirectory)
- `frontend/src/components/SettingsModal.svelte` (modify)

## Completion Criteria
- Setting added to model
- UI allows configuration
- Folder picker works
- Setting persists
- Validation in place
