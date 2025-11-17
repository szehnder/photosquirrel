# Plan 001: Baseline Folder & Database Schema

## Objective
Establish the concept of a "clean target folder" (baseline) that serves as the reference for duplicate detection during imports and exports. This folder represents the user's curated, deduplicated collection.

## Context
Currently, Photo Squirrel compares images within a scan or across all scans. We need to introduce a special "baseline" scan that represents the user's clean folder, and provide the ability to compare incoming images ONLY against this baseline.

## Implementation Steps

### 1. Database Schema Changes

**Add new table: `baseline_scans`**
```sql
CREATE TABLE baseline_scans (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    scan_pass_id INTEGER NOT NULL,
    folder_path TEXT NOT NULL,
    enabled BOOLEAN DEFAULT 1,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (scan_pass_id) REFERENCES scan_passes(id) ON DELETE CASCADE
);

CREATE INDEX idx_baseline_scans_enabled ON baseline_scans(enabled);
CREATE UNIQUE INDEX idx_baseline_scans_folder ON baseline_scans(folder_path) WHERE enabled = 1;
```

**Add field to `scan_passes` table:**
```sql
ALTER TABLE scan_passes ADD COLUMN scan_type TEXT DEFAULT 'standard';
-- Values: 'standard', 'baseline', 'import'
```

**Add field to `image_files` table:**
```sql
ALTER TABLE image_files ADD COLUMN is_baseline BOOLEAN DEFAULT 0;
CREATE INDEX idx_image_files_baseline ON image_files(is_baseline) WHERE is_baseline = 1;
```

**Add table: `import_sessions`**
```sql
CREATE TABLE import_sessions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    source_path TEXT NOT NULL,
    scan_pass_id INTEGER,
    baseline_scan_id INTEGER,
    status TEXT DEFAULT 'scanning', -- scanning, comparing, ready, importing, completed, cancelled
    total_images INTEGER DEFAULT 0,
    duplicate_count INTEGER DEFAULT 0,
    unique_count INTEGER DEFAULT 0,
    imported_count INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (scan_pass_id) REFERENCES scan_passes(id) ON DELETE CASCADE,
    FOREIGN KEY (baseline_scan_id) REFERENCES baseline_scans(id) ON DELETE SET NULL
);
```

**Add table: `import_decisions`**
```sql
CREATE TABLE import_decisions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    import_session_id INTEGER NOT NULL,
    image_file_id INTEGER NOT NULL,
    decision TEXT DEFAULT 'pending', -- pending, import, skip
    matched_baseline_image_id INTEGER,
    confidence REAL,
    notes TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (import_session_id) REFERENCES import_sessions(id) ON DELETE CASCADE,
    FOREIGN KEY (image_file_id) REFERENCES image_files(id) ON DELETE CASCADE,
    FOREIGN KEY (matched_baseline_image_id) REFERENCES image_files(id) ON DELETE SET NULL
);

CREATE INDEX idx_import_decisions_session ON import_decisions(import_session_id);
CREATE INDEX idx_import_decisions_decision ON import_decisions(decision);
```

### 2. Go Models

**File: `pkg/models/baseline-scan.go`** (new file)
```go
package models

import (
    "time"
)

type BaselineScan struct {
    ID          int64     `json:"id" gorm:"primaryKey;autoIncrement"`
    ScanPassID  int64     `json:"scan_pass_id" gorm:"not null;index"`
    FolderPath  string    `json:"folder_path" gorm:"not null;index"`
    Enabled     bool      `json:"enabled" gorm:"default:true;index"`
    CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
    UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`

    // Relations
    ScanPass    *ScanPass `json:"scan_pass,omitempty" gorm:"foreignKey:ScanPassID;constraint:OnDelete:CASCADE"`
}

func (BaselineScan) TableName() string {
    return "baseline_scans"
}
```

**File: `pkg/models/import-session.go`** (new file)
```go
package models

import (
    "time"
)

type ImportSession struct {
    ID              int64     `json:"id" gorm:"primaryKey;autoIncrement"`
    SourcePath      string    `json:"source_path" gorm:"not null"`
    ScanPassID      *int64    `json:"scan_pass_id" gorm:"index"`
    BaselineScanID  *int64    `json:"baseline_scan_id" gorm:"index"`
    Status          string    `json:"status" gorm:"default:'scanning';index"` // scanning, comparing, ready, importing, completed, cancelled
    TotalImages     int       `json:"total_images" gorm:"default:0"`
    DuplicateCount  int       `json:"duplicate_count" gorm:"default:0"`
    UniqueCount     int       `json:"unique_count" gorm:"default:0"`
    ImportedCount   int       `json:"imported_count" gorm:"default:0"`
    CreatedAt       time.Time `json:"created_at" gorm:"autoCreateTime"`
    UpdatedAt       time.Time `json:"updated_at" gorm:"autoUpdateTime"`

    // Relations
    ScanPass       *ScanPass     `json:"scan_pass,omitempty" gorm:"foreignKey:ScanPassID"`
    BaselineScan   *BaselineScan `json:"baseline_scan,omitempty" gorm:"foreignKey:BaselineScanID"`
}

func (ImportSession) TableName() string {
    return "import_sessions"
}

type ImportDecision struct {
    ID                      int64      `json:"id" gorm:"primaryKey;autoIncrement"`
    ImportSessionID         int64      `json:"import_session_id" gorm:"not null;index"`
    ImageFileID             int64      `json:"image_file_id" gorm:"not null;index"`
    Decision                string     `json:"decision" gorm:"default:'pending';index"` // pending, import, skip
    MatchedBaselineImageID  *int64     `json:"matched_baseline_image_id" gorm:"index"`
    Confidence              float64    `json:"confidence"`
    Notes                   string     `json:"notes"`
    CreatedAt               time.Time  `json:"created_at" gorm:"autoCreateTime"`

    // Relations
    ImportSession          *ImportSession `json:"import_session,omitempty" gorm:"foreignKey:ImportSessionID"`
    ImageFile              *ImageFile     `json:"image_file,omitempty" gorm:"foreignKey:ImageFileID"`
    MatchedBaselineImage   *ImageFile     `json:"matched_baseline_image,omitempty" gorm:"foreignKey:MatchedBaselineImageID"`
}

func (ImportDecision) TableName() string {
    return "import_decisions"
}
```

**Update: `pkg/models/scan-pass.go`**
```go
// Add field
ScanType string `json:"scan_type" gorm:"default:'standard'"` // standard, baseline, import
```

**Update: `pkg/models/image-file.go`**
```go
// Add field
IsBaseline bool `json:"is_baseline" gorm:"default:false;index"`
```

### 3. Configuration Updates

**Update: `pkg/config/app-config.go`**
```go
// Add to AppConfig struct
type AppConfig struct {
    // ... existing fields ...

    Baseline BaselineConfig `yaml:"baseline" mapstructure:"baseline"`
}

type BaselineConfig struct {
    // Path to the clean target folder
    FolderPath string `yaml:"folder_path" mapstructure:"folder_path"`

    // Auto-compare imports against baseline
    AutoCompare bool `yaml:"auto_compare" mapstructure:"auto_compare"`

    // Confidence threshold for duplicate detection (0-100)
    DuplicateThreshold float64 `yaml:"duplicate_threshold" mapstructure:"duplicate_threshold"`
}

// Default values
func DefaultBaselineConfig() BaselineConfig {
    return BaselineConfig{
        FolderPath:         "",
        AutoCompare:        true,
        DuplicateThreshold: 85.0,
    }
}
```

### 4. Database Migration

**File: `migrations/YYYYMMDDHHMMSS_add_baseline_and_import_tables.sql`**
- Add all the SQL schema changes above
- Support both up and down migrations

### 5. DAO Layer Updates

**Update: `pkg/interfaces/dao.go`**
```go
// Add new interfaces
type BaselineScanDAO interface {
    Create(ctx context.Context, baseline *models.BaselineScan) error
    GetByID(ctx context.Context, id int64) (*models.BaselineScan, error)
    GetEnabled(ctx context.Context) (*models.BaselineScan, error)
    SetEnabled(ctx context.Context, id int64, enabled bool) error
    List(ctx context.Context) ([]*models.BaselineScan, error)
    Delete(ctx context.Context, id int64) error
}

type ImportSessionDAO interface {
    Create(ctx context.Context, session *models.ImportSession) error
    GetByID(ctx context.Context, id int64) (*models.ImportSession, error)
    Update(ctx context.Context, session *models.ImportSession) error
    List(ctx context.Context, limit int) ([]*models.ImportSession, error)
    Delete(ctx context.Context, id int64) error
}

type ImportDecisionDAO interface {
    Create(ctx context.Context, decision *models.ImportDecision) error
    CreateBatch(ctx context.Context, decisions []*models.ImportDecision) error
    GetBySessionID(ctx context.Context, sessionID int64) ([]*models.ImportDecision, error)
    Update(ctx context.Context, decision *models.ImportDecision) error
    GetPendingCount(ctx context.Context, sessionID int64) (int, error)
}
```

**Implement: `pkg/dao/sqlite/baseline_scan_dao.go`** (new file)
**Implement: `pkg/dao/sqlite/import_session_dao.go`** (new file)
**Implement: `pkg/dao/sqlite/import_decision_dao.go`** (new file)

### 6. App Settings Persistence

**Update: `pkg/models/app-settings.go`**
```go
// Add field
BaselineFolderPath string `json:"baseline_folder_path"`
```

## Files to Create/Modify

### New Files
- `migrations/YYYYMMDDHHMMSS_add_baseline_and_import_tables.sql`
- `pkg/models/baseline-scan.go`
- `pkg/models/import-session.go`
- `pkg/dao/sqlite/baseline_scan_dao.go`
- `pkg/dao/sqlite/import_session_dao.go`
- `pkg/dao/sqlite/import_decision_dao.go`

### Modified Files
- `pkg/models/scan-pass.go` (add `ScanType` field)
- `pkg/models/image-file.go` (add `IsBaseline` field)
- `pkg/config/app-config.go` (add `BaselineConfig`)
- `pkg/interfaces/dao.go` (add new DAO interfaces)
- `pkg/models/app-settings.go` (add baseline path)

## Testing Checklist

- [ ] Database migration runs successfully (up and down)
- [ ] BaselineScan CRUD operations work
- [ ] ImportSession CRUD operations work
- [ ] ImportDecision batch creation works
- [ ] Only one baseline can be enabled at a time (unique index)
- [ ] Foreign key cascades work correctly
- [ ] App config loads baseline settings from YAML
- [ ] App settings persists baseline folder path
- [ ] `task gen-ts` generates correct TypeScript types
- [ ] No breaking changes to existing scan functionality

## Completion Criteria

1. All database tables created with proper indexes and constraints
2. Go models implemented with correct GORM tags
3. DAO interfaces defined and SQLite implementations working
4. Configuration system updated with baseline settings
5. Migrations tested (both up and down)
6. TypeScript types generated and verified
7. All tests passing

## Notes

- This plan focuses solely on data structures and persistence
- No UI or business logic changes in this phase
- Ensures backward compatibility with existing scans
- Sets foundation for import and export workflows in subsequent phases
