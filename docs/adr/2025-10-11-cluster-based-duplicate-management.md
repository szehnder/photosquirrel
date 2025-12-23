# ADR: Cluster-Based Duplicate Image Management

**Date**: 2025-10-11
**Status**: Implemented
**Context**: Managing thousands of duplicate image pairs

## Context and Problem Statement

Photo Squirrel needed a way to help users manage large collections of duplicate images without being overwhelmed. With collections containing 4000+ potential duplicate pairs, reviewing each pair individually is impractical.

Key user requirements:
- Safety first - no permanent deletion, fully reversible actions
- Quality preservation - always keep highest resolution/quality version
- Transparency - user sees exactly what will happen before actions
- Efficiency - process thousands of images quickly but carefully
- Future-proof - cleaned libraries ready for import into photo management apps

## Decision

Implemented a **cluster-based duplicate detection system** using:

1. **LSH (Locality-Sensitive Hashing)** - Groups similar images into buckets based on perceptual hashes
2. **Union-Find algorithm** - Clusters duplicate groups from LSH buckets
3. **Quality-based recommendations** - System automatically identifies highest quality image in each cluster based on:
   - File size
   - Image resolution
   - EXIF data quality
4. **Archive mechanism** - Duplicates moved to separate location rather than deleted

## Consequences

### Positive
- Reduced ~4000 duplicate pairs to ~150 manageable clusters
- Users can review and resolve entire clusters at once
- Safe, reversible operations (archive vs delete)
- Automated quality recommendations reduce decision fatigue
- Scalable to very large image collections

### Negative
- More complex implementation than simple pairwise comparison
- Requires additional database tables (lsh_buckets, duplicate_clusters)
- LSH algorithm parameters need tuning for optimal results

### Neutral
- Added database migration for cluster support
- Frontend modal interface for cluster review
- Backend API methods: `GetDuplicateClusters`, cluster detail endpoints

## Implementation Notes

- Clustering runs after initial image hashing during scan
- Configurable via `CLUSTERING_*` environment variables
- Supports multiple processing modes: fast, balanced, thorough
- Quality metrics weighted by file size + resolution + metadata completeness
