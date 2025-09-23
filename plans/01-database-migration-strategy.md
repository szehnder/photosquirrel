# Database Migration Strategy: External to Embedded

## Current State Analysis

### External Dependencies
- **PostgreSQL**: Primary database via TimescaleDB container
- **MongoDB**: Alternative database option
- **Database Features Used**:
  - GORM models with relationships
  - Custom views (`hash_distance_view`, `potential_match_details_view`)
  - Goose migrations
  - Complex queries for duplicate detection
  - JSON data types for match details
  - Decimal types for hash values

### Current Database Patterns
- Heavy read workload for image comparison queries
- Bulk inserts during scanning operations
- Complex joins for duplicate detection
- ACID transactions for data consistency
- Connection pooling (50 max open, 10 idle)

## Embedded Database Options Analysis

### Option 1: SQLite (Recommended)
**Pros:**
- Single file database, fully embedded
- ACID compliance with WAL mode
- Excellent Go support via `modernc.org/sqlite` or `github.com/mattn/go-sqlite3`
- Supports JSON columns (SQLite 3.38+)
- GORM compatibility
- Good performance for read-heavy workloads
- Built-in full-text search
- Cross-platform compatibility

**Cons:**
- No decimal type (can use TEXT with constraints)
- Limited concurrent writes (but reads are unlimited)
- No native TimescaleDB features (not currently used)

**Migration Complexity:** Low-Medium

### Option 2: Embedded PostgreSQL
**Pros:**
- Full PostgreSQL compatibility
- No query rewrites needed
- Decimal type support
- Complex query performance

**Cons:**
- Larger binary size
- More complex embedding process
- Platform-specific binaries
- Higher memory usage

**Migration Complexity:** Medium-High

### Option 3: DuckDB
**Pros:**
- Analytical database optimized for complex queries
- ACID compliance
- Excellent performance for aggregations
- Single file database

**Cons:**
- Limited GORM support
- Different SQL dialect
- Newer ecosystem

**Migration Complexity:** High

## Recommended Approach: SQLite Migration

### Phase 1: Database Abstraction Enhancement
1. **Create SQLite DAO Implementation**
   - New package: `pkg/dao/sqlite/`
   - Implement all existing DAO interfaces
   - Handle decimal-to-text conversion for hash values
   - Optimize queries for SQLite-specific features

2. **Configuration Updates**
   - Add SQLite option to `AppConfig`
   - Default to SQLite for embedded mode
   - Maintain PostgreSQL/MongoDB for advanced users

3. **Schema Translation**
   - Convert existing PostgreSQL migrations to SQLite
   - Handle data type differences (decimal → TEXT)
   - Recreate views as SQLite-compatible queries
   - Optimize indexes for SQLite query planner

### Phase 2: Query Optimization
1. **Duplicate Detection Queries**
   - Rewrite `hash_distance_view` logic for SQLite
   - Use SQLite's built-in mathematical functions
   - Optimize for single-threaded writes, multi-reader pattern

2. **Performance Tuning**
   - Enable WAL mode for better concurrency
   - Configure optimal cache sizes
   - Add appropriate indexes for image queries
   - Use prepared statements for repeated queries

### Phase 3: Data Migration Utilities
1. **Export/Import Tools**
   - Create utilities to export from PostgreSQL/MongoDB
   - Import into SQLite format
   - Validate data integrity during migration
   - Handle large datasets with batching

2. **Backwards Compatibility**
   - Maintain existing database support
   - Runtime database type detection
   - Seamless fallback mechanisms

## Implementation Details

### Database File Location
```
~/.local/share/photosquirrel/data.db        # Linux
~/Library/Application Support/photosquirrel/data.db  # macOS
%APPDATA%/photosquirrel/data.db              # Windows
```

### Connection Configuration
```go
type SQLiteConfig struct {
    DatabasePath    string
    WALMode        bool    // Enable Write-Ahead Logging
    CacheSize      int     // SQLite cache size
    BusyTimeout    int     // Timeout for locked database
    ForeignKeys    bool    // Enable foreign key constraints
    JournalMode    string  // WAL, DELETE, TRUNCATE, etc.
}
```

### Schema Adaptations

#### Decimal Handling
```sql
-- PostgreSQL
hash_value DECIMAL(65,0)

-- SQLite equivalent
hash_value TEXT CHECK(hash_value GLOB '[0-9]*')
```

#### JSON Columns
```sql
-- Both support JSON, but SQLite JSON functions differ
match_details JSON  -- Works in both with some function differences
```

### Migration Strategy

#### Data Type Conversions
1. **Decimal → TEXT**: Hash values stored as string representations
2. **Timestamps**: Use SQLite's datetime functions
3. **JSON**: Direct mapping with SQLite JSON1 extension

#### Index Recreations
```sql
-- Optimize for image duplicate detection
CREATE INDEX idx_image_files_hash ON image_files(hash_value, hash_kind);
CREATE INDEX idx_image_files_size ON image_files(file_size);
CREATE INDEX idx_potential_matches_confidence ON potential_matches(confidence);
```

### Performance Considerations

#### SQLite Optimizations
```sql
PRAGMA journal_mode = WAL;
PRAGMA synchronous = NORMAL;
PRAGMA cache_size = 10000;
PRAGMA foreign_keys = ON;
PRAGMA temp_store = MEMORY;
```

#### Application-Level Optimizations
- Use read-only connections for queries
- Batch inserts during scanning
- Connection pooling for read operations
- Prepared statement caching

## Testing Strategy

### Compatibility Testing
1. **Data Migration Tests**
   - Test PostgreSQL → SQLite migration
   - Test MongoDB → SQLite migration
   - Verify data integrity and relationships

2. **Performance Benchmarks**
   - Compare query performance vs PostgreSQL
   - Test with large image datasets (10k+ images)
   - Measure duplicate detection speed

3. **Concurrency Tests**
   - Test simultaneous reads during scans
   - Verify WAL mode performance
   - Test application responsiveness

## Rollback Strategy

### Fallback Mechanisms
1. **Configuration Flag**: `USE_EMBEDDED_DB=false` to revert
2. **Data Export**: Utility to export SQLite back to PostgreSQL
3. **Dual Support**: Keep existing database implementations

### Risk Mitigation
1. **Backup Requirements**: Automatic backup before migration
2. **Validation**: Comprehensive data integrity checks
3. **User Communication**: Clear migration progress and options

## Success Metrics

### Technical Goals
- Single binary deployment with no external database required
- <2 second startup time for embedded mode
- Query performance within 20% of PostgreSQL for typical workloads
- Data integrity maintained through migration

### User Experience Goals
- Zero-configuration startup for new users
- Seamless migration path for existing users
- Reduced system resource usage
- Simplified backup and restore process