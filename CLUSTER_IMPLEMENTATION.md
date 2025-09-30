# Cluster-Based Duplicate Detection Implementation

## Status: IN PROGRESS (Phase 3 of 5)

## Problem Statement
The app currently shows 4000+ individual duplicate pairs, making it overwhelming to review. With clustering enabled, groups of similar images (e.g., 100 similar photos) should appear as a single cluster instead of 4,950 pairwise comparisons.

## Implementation Progress

### ✅ Phase 1: Commit Current UI Improvements
- [x] Committed Tailwind v4 fixes and modernized UI

### ✅ Phase 2: Backend - Enable & Verify Clustering
- [x] Updated config to enable clustering by default (`CLUSTERING_ENABLED=true`)
- [x] Added `GetDuplicateClusters(scanPassID)` API method
- [x] Added `GetClusterDetails(clusterID)` API method
- [x] Fixed unused variable warning in `compare.go`
- [x] Generated TypeScript definitions

**Backend API Added:**
```go
// Returns cluster summaries for UI
type ClusterSummary struct {
    ClusterID              uint
    RepresentativeImageID  uint
    RepresentativeThumbnail string
    RepresentativeFilename  string
    Size                    int     // Number of images in cluster
    Confidence              float64
    Status                  string  // "pending" or "resolved"
}

func (a *App) GetDuplicateClusters(scanPassID uint) ([]ClusterSummary, error)
func (a *App) GetClusterDetails(clusterID uint) (*ClusterDetails, error)
```

### ⚠️ Phase 3: Frontend - Cluster View (IN PROGRESS)
- [x] Import cluster types and API methods
- [x] Add `clusters` state variable
- [x] Add `loadScanClusters()` function
- [x] Update scan loading logic to use clusters
- [x] Add `useClustering` flag (defaults to `true`)
- [x] Update loading indicator to show before API call
- [ ] **NEXT:** Update `PotentialMatchGrid` component to display clusters
- [ ] **NEXT:** Transform clusters into table rows

**Current State:**
- Frontend calls `GetDuplicateClusters()` when loading a scan
- UI shows correct count ("X groups found" vs "X matches found")
- Loading indicator works properly
- `PotentialMatchGrid` receives clusters but doesn't render them yet

### ⏳ Phase 4: Update ImageComparisonModal (TODO)
- [ ] Modify modal to accept cluster data
- [ ] Show all cluster members in expandable view
- [ ] Allow multi-select within cluster (keep/duplicate)
- [ ] Update decision handling for clusters

### ⏳ Phase 5: UI Polish (TODO)
- [ ] Add cluster size badges (e.g., "5 images" pill)
- [ ] Expand/collapse cluster members in modal
- [ ] Batch decision handling
- [ ] Update transitions and animations

## Remaining Technical Tasks

### 1. Update PotentialMatchGrid Component
**File:** `frontend/src/components/PotentialMatchGrid.svelte`

**Changes Needed:**
```typescript
export let matches: models.PotentialMatchDetails[] = [];
export let clusters: app.ClusterSummary[] = [];  // NEW
export let useClustering: boolean = false;        // NEW
export let loading: boolean = false;

// Transform clusters into table rows
$: displayData = useClustering
    ? transformClustersToRows(clusters)
    : transformMatchesToRows(matches);

function transformClustersToRows(clusters: app.ClusterSummary[]) {
    return clusters.map(cluster => ({
        sourceImage: cluster.representative_thumbnail,
        targetImage: cluster.representative_thumbnail,
        confidence: `${(cluster.confidence * 100).toFixed(0)}%`,
        clusterSize: cluster.size,
        filename: cluster.representative_filename,
        status: cluster.status,
        clusterId: cluster.cluster_id
    }));
}
```

### 2. Update Column Definitions
Add "Cluster Size" column when in cluster mode:
```typescript
const clusterColumns = [
    { id: 'representativeImage', header: 'Representative' },
    { id: 'clusterSize', header: 'Images', render: (row) => `${row.size} images` },
    { id: 'confidence', header: 'Similarity' },
    { id: 'status', header: 'Status' }
];
```

### 3. Update Click Handler
When clicking a cluster row, load cluster details:
```typescript
async function handleClusterClick(cluster: app.ClusterSummary) {
    const details = await GetClusterDetails(cluster.cluster_id);
    // Open modal with all cluster members
    openClusterModal(details);
}
```

### 4. Database Schema Notes
Tables exist in SQLite:
- `duplicate_clusters` - Stores cluster metadata
- `cluster_members` - Maps images to clusters (many-to-many)
- `lsh_buckets` - LSH index for fast lookups

## Testing Notes
1. **Verify clustering runs:** After enabling, new scans should populate `duplicate_clusters` table
2. **Check cluster count:** Should see ~100-200 clusters instead of 4000+ pairs
3. **Representative selection:** Highest quality image should be cluster representative
4. **Confidence scores:** Should be calculated based on inter-cluster similarity

## Known Issues
- [ ] Loading indicator needs to show immediately (even if backend returns instantly)
- [ ] Need fallback to legacy view if no clusters exist
- [ ] Decision handling needs to mark entire cluster as resolved

## Expected Outcome
**Before:** 4041 duplicate pairs → overwhelming
**After:** ~150 duplicate groups → manageable

When user clicks a cluster → see all related images → decide which to keep/duplicate