# Testdata Reset System

This system provides a comprehensive way to reset your Photo Squirrel testdata to known, reproducible states for testing duplicate detection and image processing functionality.

## Quick Start

```bash
# Reset testdata to known state
task reset-testdata

# Scan the generated test images
task find-downloads testdata/reset-scenarios

# Start the app to test duplicate detection
wails dev
```

## Test Scenarios Generated

The reset system creates **105 test files** across 8 categories to comprehensively test Photo Squirrel's duplicate detection capabilities:

### 📁 `originals/` (10 files)
- Source images from EXIF sample collection
- High-quality originals that serve as the baseline for comparison
- Various camera models and image characteristics

### 📁 `duplicates/` (20 files)
- **Exact duplicates** with different naming patterns:
  - `filename_copy.jpg`
  - `filename (1).jpg`
  - `filename-duplicate.jpg`
  - `Copy of filename.jpg`
- Tests duplicate detection with identical content but different names

### 📁 `thumbnails/` (40 files)
- **Resized versions** at common web/thumbnail sizes:
  - `_thumb` (150x150px) - Profile picture size
  - `_small` (400x300px) - Small web image
  - `_medium` (800x600px) - Medium web image
  - `_web` (1024x768px) - Web-optimized size
- Tests detection of content-identical but differently sized images

### 📁 `cropped/` (9 files)
- **Slightly cropped versions** to test near-match detection:
  - `_crop_slight` (5% crop) - Minor edge trimming
  - `_crop_moderate` (15% crop) - Moderate cropping
  - `_crop_square` (Square crop) - Aspect ratio change
- Tests tolerance for minor content differences

### 📁 `compressed/` (12 files)
- **Different JPEG quality levels**:
  - `_low_quality` (30% quality) - Heavy compression artifacts
  - `_medium_quality` (60% quality) - Moderate compression
  - `_high_quality` (85% quality) - Light compression
- Tests detection across different compression levels

### 📁 `screenshots/` (2 files)
- **Screenshot simulations** with added borders
- PNG format with `screenshot_` prefix
- Tests detection of images embedded in screenshots

### 📁 `mixed-categories/` (6 files)
- **Different image categories** for classification testing:
  - `logo_` prefix - Logo-sized images (200x200px)
  - `icon_` prefix - Icon-sized images (64x64px)
  - `document_` prefix - Document aspect ratio (600x800px)
- Tests image classification accuracy

### 📁 `family-photos/` (6 files)
- **Realistic family photo scenario**:
  - `family_vacation_2023_original.jpg` - Original photo
  - `family_vacation_2023_edited.jpg` - Brightness adjusted
  - `family_vacation_2023_phone_backup.jpg` - Phone-sized backup
  - `family_vacation_2023_cloud_sync.jpg` - Cloud-optimized version
  - `IMG_0001.jpg` - Phone camera naming
  - `DSC_0001.jpg` - Digital camera naming
- Tests real-world duplicate scenarios with meaningful file names

## Testing Workflow

### 1. Reset & Clean Slate
```bash
task reset-testdata
```
This creates a fresh set of test images and cleans up any previous scan data.

### 2. Scan Test Images
```bash
task find-downloads testdata/reset-scenarios
```
This discovers all test images and processes them for hash generation and metadata extraction.

### 3. Run Duplicate Detection
```bash
task enqueue-comparison
task compare-server
```
This queues and processes all potential duplicate comparisons.

### 4. Test in Application
```bash
wails dev
```
Launch the application to review detected duplicates through the UI.

### 5. Reset & Repeat
Run `task reset-testdata` again to start fresh with a clean state.

## Expected Results

When scanning the reset test data, you should expect to find:

- **Exact matches**: 20 identical duplicates with different names
- **High confidence matches**: Resized versions of the same content
- **Medium confidence matches**: Slightly cropped versions
- **Lower confidence matches**: Different compression levels of same content
- **Screenshot matches**: Original images detected within screenshot borders
- **Classification examples**: Images properly categorized as logos, icons, documents, or photos

## File Locations

- **Reset script**: `scripts/reset-testdata.go`
- **Shell wrapper**: `scripts/reset-testdata.sh`
- **Task command**: `task reset-testdata` (defined in `Taskfile.yaml`)
- **Generated files**: `testdata/reset-scenarios/`

## Storage Considerations

- Total test files: **~15-20MB** (manageable for development)
- Files are generated, not copied, so they don't consume unnecessary disk space
- Safe to delete `testdata/reset-scenarios/` manually if needed
- Running reset again will clean up and regenerate everything

## Customization

To modify test scenarios, edit `scripts/reset-testdata.go`:

- Adjust image counts in each category
- Add new transformation types (blur, rotation, etc.)
- Modify file naming patterns
- Add new test categories

After modifications, run `task reset-testdata` to regenerate with your changes.

## Safety Features

- Only operates on `testdata/reset-scenarios/` directory
- Cleans up previous test runs automatically
- Does not modify source images in `testdata/exif-samples/`
- Includes database cleanup to ensure fresh application state
- All operations are reversible by running reset again