# gorp - Go PostgreSQL Partition Management

A Go library for managing PostgreSQL table partitions, providing utilities for partition lifecycle management, table migrations, and foreign key handling for partitioned tables.

## Features

- **Partition Management**: Create, list, attach, detach, and drop table partitions
- **Migration Support**: Migrate non-partitioned tables to partitioned tables with incremental data migration
- **Foreign Key Handling**: Analyze and migrate foreign keys for partitioned tables
- **Retention Policies**: Manage partition retention and clean up old data
- **Schema Utilities**: Verify table schemas, column definitions, and manage table renames
- **Dry-run Mode**: Test operations before applying changes

## Installation

```bash
go get github.com/neisw/gorp
```

## Requirements

- Go 1.20 or later
- PostgreSQL 11+ (for native partitioning support)
- [GORM](https://gorm.io/) v1.20+

## Usage

### Basic Setup

```go
import (
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
    "github.com/neisw/gorp"
)

// Connect to PostgreSQL using GORM
dsn := "host=localhost user=postgres password=postgres dbname=mydb port=5432 sslmode=disable"
gormDB, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
if err != nil {
    panic(err)
}

// Wrap with gorp
db := gorp.New(gormDB)
```

### Creating a Partitioned Table

```go
// Define a GORM model
type Event struct {
    ID        uint `gorm:"primaryKey"`
    CreatedAt time.Time
    Message   string
}

// Create a RANGE partitioned table on the created_at column
config := gorp.NewRangePartitionConfig("created_at")
sql, err := db.CreatePartitionedTable(&Event{}, "events", config, false)
if err != nil {
    log.Fatalf("Failed to create partitioned table: %v", err)
}
```

### Creating Partitions

```go
// Create daily partitions for a date range
startDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
endDate := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)

created, err := db.CreateMissingPartitions("events", startDate, endDate, false)
if err != nil {
    log.Fatalf("Failed to create partitions: %v", err)
}
log.Printf("Created %d partitions", created)
```

### Migrating to Partitioned Tables

```go
// Step 1: Initial migration (migrate data up to a specific date)
migrateUpTo := time.Date(2024, 11, 1, 0, 0, 0, 0, time.UTC)
err := db.MigrateToPartitionedTable(&Event{}, "events", "created_at", migrateUpTo, false)
if err != nil {
    log.Fatalf("Failed to migrate: %v", err)
}

// Step 2: Update migration (incrementally catch up)
migrateUpTo = time.Date(2024, 12, 1, 0, 0, 0, 0, time.UTC)
err = db.UpdatePartitionedTableMigration("events", "created_at", migrateUpTo, false)
if err != nil {
    log.Fatalf("Failed to update migration: %v", err)
}

// Step 3: Finalize migration (swap tables)
finalMigrateUpTo := time.Now()
err = db.FinalizePartitionedTableMigration("events", "created_at", finalMigrateUpTo, true, false)
if err != nil {
    log.Fatalf("Failed to finalize migration: %v", err)
}
```

### Managing Partition Retention

```go
// List partitions older than 90 days
retentionDays := 90
partitions, err := db.GetPartitionsForRemoval("events", retentionDays, true)
if err != nil {
    log.Fatalf("Failed to get partitions: %v", err)
}

// Detach old partitions (safer than dropping)
count, err := db.DetachOldPartitions("events", retentionDays, false)
if err != nil {
    log.Fatalf("Failed to detach partitions: %v", err)
}
log.Printf("Detached %d partitions", count)

// Drop detached partitions
count, err = db.DropOldDetachedPartitions("events", retentionDays, false)
if err != nil {
    log.Fatalf("Failed to drop partitions: %v", err)
}
log.Printf("Dropped %d detached partitions", count)
```

### Foreign Key Analysis

```go
// Analyze the impact of partitioning a table on foreign keys
err := db.AnalyzePartitioningImpact("events")
if err != nil {
    log.Fatalf("Failed to analyze: %v", err)
}
```

## Key Concepts

### Partition Strategies

gorp supports PostgreSQL's native partitioning strategies:

- **RANGE**: Partition by value ranges (e.g., date ranges) - most common for time-series data
- **LIST**: Partition by discrete value lists (e.g., by region)
- **HASH**: Partition by hash of partition key (for load distribution)

### Daily Partitions

The library assumes daily partitions with the naming convention: `tablename_YYYY_MM_DD`

For example:
- `events_2024_01_01`
- `events_2024_01_02`
- etc.

### Dry-run Mode

Most operations support a `dryRun` parameter. When set to `true`, the operation will:
- Validate the operation
- Log what would be executed
- Return without making any changes

This is useful for testing migrations and understanding the impact before applying changes.

### Foreign Keys on Partitioned Tables

PostgreSQL has restrictions on foreign keys with partitioned tables:

- **Outbound FKs** (partitioned table → non-partitioned table): Allowed ✅
- **Outbound FKs** (partitioned table → partitioned table): Not supported ❌
- **Inbound FKs** (non-partitioned table → partitioned table): Requires expanding FK to include partition key

gorp provides utilities to analyze and handle these cases during migrations.

## API Documentation

See the [GoDoc](https://pkg.go.dev/github.com/neisw/gorp) for full API documentation.

### Main Types

- `DB`: Main database wrapper providing all partition management methods
- `PartitionConfig`: Configuration for creating partitioned tables
- `PartitionInfo`: Metadata about a partition
- `PartitionStats`: Aggregate statistics about partitions
- `RetentionSummary`: Summary of retention policy impact

### Key Methods

#### Partition Creation and Management
- `CreatePartitionedTable()`: Create a new partitioned table from a GORM model
- `UpdatePartitionedTable()`: Update an existing partitioned table schema
- `CreateMissingPartitions()`: Create partitions for a date range
- `ListPartitionedTables()`: List all partitioned tables
- `ListTablePartitions()`: List partitions for a table
- `AttachPartition()`: Attach a detached partition
- `DetachPartition()`: Detach a partition (safer than dropping)
- `DropPartition()`: Drop a partition permanently

#### Migration
- `MigrateToPartitionedTable()`: Initial migration to partitioned table
- `UpdatePartitionedTableMigration()`: Incremental migration update
- `FinalizePartitionedTableMigration()`: Finalize migration and swap tables
- `MigrateTableData()`: Migrate all data between tables
- `MigrateTableDataRange()`: Migrate data for a specific date range

#### Foreign Keys
- `AnalyzePartitioningImpact()`: Analyze FK impact of partitioning
- `GetFKRelationships()`: Get all FK relationships for a table
- `MoveForeignKeys()`: Move FKs when swapping tables

#### Retention Management
- `GetPartitionsForRemoval()`: List partitions older than retention period
- `GetRetentionSummary()`: Summary of retention policy impact
- `ValidateRetentionPolicy()`: Validate retention policy safety
- `DetachOldPartitions()`: Detach old partitions
- `DropOldDetachedPartitions()`: Drop detached partitions

#### Utilities
- `GetTableColumns()`: Get column information
- `VerifyTablesHaveSameColumns()`: Verify schema compatibility
- `GetTableRowCount()`: Get row count for a table
- `RenameTables()`: Atomically rename multiple tables
- `SyncIdentityColumn()`: Sync IDENTITY sequence after migration

## Testing

Run tests with:

```bash
go test -v
```

**Note**: Integration tests require a PostgreSQL database connection. Set the database connection string via environment variable or configure in test files.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

This library was extracted from the [OpenShift Sippy](https://github.com/openshift/sippy) project.

## Related Projects

- [GORM](https://gorm.io/) - The ORM library used by gorp
- [lib/pq](https://github.com/lib/pq) - PostgreSQL driver for Go
