# Plan 002: Backend API for Image Flagging

## Objective
Expose Wails-bound Go methods for flagging, unflagging, and managing flagged images from the frontend.

## Implementation Steps

### 1. Add Methods to App Struct

In `pkg/app/app.go`, add:

```go
// FlagImage marks an image as flagged with optional notes and tags
func (a *App) FlagImage(imageFileID uint, notes string, tags []string) (*models.FlaggedImage, error) {
    logger := do.MustInvoke[interfaces.Logger](a.injector)
    dao := do.MustInvoke[interfaces.ImageFileDAO](a.injector)

    logger.Infof("Flagging image ID: %d", imageFileID)

    flagged, err := dao.FlagImage(imageFileID, notes, tags)
    if err != nil {
        logger.Errorf("Failed to flag image: %v", err)
        return nil, err
    }

    return flagged, nil
}

// UnflagImage removes the flag from an image
func (a *App) UnflagImage(imageFileID uint) error {
    logger := do.MustInvoke[interfaces.Logger](a.injector)
    dao := do.MustInvoke[interfaces.ImageFileDAO](a.injector)

    logger.Infof("Unflagging image ID: %d", imageFileID)

    err := dao.UnflagImage(imageFileID)
    if err != nil {
        logger.Errorf("Failed to unflag image: %v", err)
        return err
    }

    return nil
}

// UpdateFlaggedImageNotes updates the notes for a flagged image
func (a *App) UpdateFlaggedImageNotes(imageFileID uint, notes string) error {
    logger := do.MustInvoke[interfaces.Logger](a.injector)
    dao := do.MustInvoke[interfaces.ImageFileDAO](a.injector)

    err := dao.UpdateFlaggedImageNotes(imageFileID, notes)
    if err != nil {
        logger.Errorf("Failed to update notes: %v", err)
        return err
    }

    return nil
}

// UpdateFlaggedImageTags updates the tags for a flagged image
func (a *App) UpdateFlaggedImageTags(imageFileID uint, tags []string) error {
    logger := do.MustInvoke[interfaces.Logger](a.injector)
    dao := do.MustInvoke[interfaces.ImageFileDAO](a.injector)

    err := dao.UpdateFlaggedImageTags(imageFileID, tags)
    if err != nil {
        logger.Errorf("Failed to update tags: %v", err)
        return err
    }

    return nil
}

// GetFlaggedImages retrieves all flagged images with full details
func (a *App) GetFlaggedImages() ([]models.FlaggedImage, error) {
    logger := do.MustInvoke[interfaces.Logger](a.injector)
    dao := do.MustInvoke[interfaces.ImageFileDAO](a.injector)

    flagged, err := dao.GetAllFlaggedImages()
    if err != nil {
        logger.Errorf("Failed to get flagged images: %v", err)
        return nil, err
    }

    logger.Infof("Retrieved %d flagged images", len(flagged))
    return flagged, nil
}

// GetFlaggedImagesCount returns the count of flagged images
func (a *App) GetFlaggedImagesCount() (int, error) {
    dao := do.MustInvoke[interfaces.ImageFileDAO](a.injector)

    flagged, err := dao.GetAllFlaggedImages()
    if err != nil {
        return 0, err
    }

    return len(flagged), nil
}

// IsFlagged checks if an image is flagged
func (a *App) IsFlagged(imageFileID uint) (bool, error) {
    dao := do.MustInvoke[interfaces.ImageFileDAO](a.injector)
    return dao.IsFlagged(imageFileID)
}
```

### 2. Modify GetImages Methods

Update methods that return images to include `is_flagged` status:
- Modify `GetImagesByScanPass` in `pkg/app/app.go`
- Add join or subquery to check flagged_images table
- Populate `IsFlagged` field on ImageFile models

Example:
```go
// After loading images, populate IsFlagged field
for i := range images {
    isFlagged, _ := dao.IsFlagged(images[i].ID)
    images[i].IsFlagged = isFlagged
}
```

### 3. Generate TypeScript Bindings

After adding methods:
```bash
wails generate module
```

This will create TypeScript bindings in `frontend/wailsjs/go/app/App.js`

### 4. Test Wails Bindings

Verify methods are accessible from frontend:
- `FlagImage(imageFileID, notes, tags)`
- `UnflagImage(imageFileID)`
- `UpdateFlaggedImageNotes(imageFileID, notes)`
- `UpdateFlaggedImageTags(imageFileID, tags)`
- `GetFlaggedImages()`
- `GetFlaggedImagesCount()`
- `IsFlagged(imageFileID)`

## Testing Checklist
- [ ] Can flag image from API
- [ ] Can unflag image from API
- [ ] Can update notes
- [ ] Can update tags
- [ ] Can retrieve all flagged images
- [ ] Can get flagged count
- [ ] IsFlagged returns correct status
- [ ] TypeScript bindings generated correctly

## Files to Create/Modify
- `pkg/app/app.go` (modify - add methods)
- `frontend/wailsjs/go/app/App.js` (generated)
- `frontend/wailsjs/go/app/App.d.ts` (generated)

## Completion Criteria
- All API methods implemented
- TypeScript bindings generated
- Methods callable from frontend
- Error handling in place
- Logging added
