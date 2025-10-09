# Plan 001: Database Schema for Flagged Images

## Objective
Add database support for flagging images and storing user notes.

## Implementation Steps

### 1. Create Migration File
- Create new migration in `migrations/` folder
- Migration number: next sequential number
- File: `YYYYMMDDHHMMSS_add_flagged_images.sql`

### 2. Database Schema Changes

#### New Table: `flagged_images`
```sql
CREATE TABLE flagged_images (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    image_file_id INTEGER NOT NULL,
    flagged_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    notes TEXT,
    tags TEXT, -- JSON array of custom tags
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (image_file_id) REFERENCES image_files(id) ON DELETE CASCADE,
    UNIQUE(image_file_id) -- Each image can only be flagged once
);
```

#### Add Index
```sql
CREATE INDEX idx_flagged_images_flagged_at ON flagged_images(flagged_at);
CREATE INDEX idx_flagged_images_image_file_id ON flagged_images(image_file_id);
```

### 3. Update Go Models

#### Add FlaggedImage Model (`pkg/models/flagged_image.go`)
```go
type FlaggedImage struct {
    ID          uint      `gorm:"primarykey" json:"id"`
    ImageFileID uint      `gorm:"not null;uniqueIndex" json:"image_file_id"`
    ImageFile   ImageFile `gorm:"foreignKey:ImageFileID" json:"image_file,omitempty"`
    FlaggedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"flagged_at"`
    Notes       string    `gorm:"type:text" json:"notes"`
    Tags        string    `gorm:"type:text" json:"tags"` // JSON array
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}
```

#### Add Field to ImageFile Model
```go
// In pkg/models/image-file.go
IsFlagged bool `gorm:"-" json:"is_flagged"` // Computed field
```

### 4. Add DAO Interface Methods

In `pkg/interfaces/dao.go`, add to ImageFileDAO:
```go
// Flag/Unflag operations
FlagImage(imageFileID uint, notes string, tags []string) (*models.FlaggedImage, error)
UnflagImage(imageFileID uint) error
UpdateFlaggedImageNotes(imageFileID uint, notes string) error
UpdateFlaggedImageTags(imageFileID uint, tags []string) error
GetFlaggedImage(imageFileID uint) (*models.FlaggedImage, error)
GetAllFlaggedImages() ([]models.FlaggedImage, error)
IsFlagged(imageFileID uint) (bool, error)
```

### 5. Implement DAO Methods

Implement in `pkg/dao/sqlite/image_file_dao.go`:
- FlagImage - Insert new flagged_images record
- UnflagImage - Delete flagged_images record
- UpdateFlaggedImageNotes - Update notes field
- UpdateFlaggedImageTags - Update tags field (JSON encode)
- GetFlaggedImage - Retrieve with joins to image_files
- GetAllFlaggedImages - List all with joins and preloading
- IsFlagged - Check existence

### 6. Run Migration
```bash
task db-up
```

### 7. Generate TypeScript Types
```bash
task gen-ts
```

## Testing Checklist
- [ ] Migration runs successfully
- [ ] Can flag an image
- [ ] Can unflag an image
- [ ] Can update notes
- [ ] Can update tags
- [ ] Can retrieve all flagged images
- [ ] Foreign key cascade works
- [ ] Unique constraint prevents double-flagging

## Files to Create/Modify
- `migrations/YYYYMMDDHHMMSS_add_flagged_images.sql`
- `pkg/models/flagged_image.go` (new)
- `pkg/models/image-file.go` (modify)
- `pkg/interfaces/dao.go` (modify)
- `pkg/dao/sqlite/image_file_dao.go` (modify)

## Completion Criteria
- Migration file created and tested
- Go models defined
- DAO methods implemented
- TypeScript types generated
- All tests passing
