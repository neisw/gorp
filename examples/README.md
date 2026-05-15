# gorp Examples

This directory contains example code showing how to use the gorp library for PostgreSQL partition management.

## Prerequisites

Before running these examples, you need:

1. A PostgreSQL database (version 11 or later)
2. Go 1.20 or later
3. Access credentials for the database

## Examples

### basic.go

Demonstrates basic partition management operations:
- Creating a partitioned table
- Creating partitions for a date range
- Listing partitioned tables
- Getting partition statistics
- Managing retention policies

To run:
```bash
# Update the database connection string in basic.go
go run basic.go
```

### migration.go

Demonstrates migrating an existing non-partitioned table to a partitioned table:
- Analyzing foreign key impact
- Initial migration with historical data
- Incremental migration updates
- Finalizing the migration (table swap)
- Setting up ongoing partition management

To run:
```bash
# Update the database connection string in migration.go
go run migration.go
```

## Database Setup

Before running the examples, create a test database:

```sql
-- Connect to PostgreSQL
psql -U postgres

-- Create database
CREATE DATABASE example;

-- Connect to the database
\c example

-- The examples will create tables automatically
```

## Customization

Each example file contains a database connection string:

```go
dsn := "host=localhost user=postgres password=postgres dbname=example port=5432 sslmode=disable"
```

Update this to match your PostgreSQL configuration.

## Notes

- The examples use `dryRun=false` to actually execute operations
- For testing, you can change operations to use `dryRun=true` to see what would happen without making changes
- The migration example creates backup tables (e.g., `table_old`) - don't forget to clean these up after verifying the migration
- Always test migrations on a copy of your production data first!
