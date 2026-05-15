package main

import (
	"log"
	"time"

	"github.com/neisw/gorp"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Event is an example GORM model for a time-series table
type Event struct {
	ID        uint `gorm:"primaryKey"`
	CreatedAt time.Time
	Message   string
	UserID    int
}

func main() {
	// Connect to PostgreSQL using GORM
	dsn := "host=localhost user=postgres password=postgres dbname=example port=5432 sslmode=disable"
	gormDB, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Wrap with gorp
	db := gorp.New(gormDB)

	// Example 1: Create a partitioned table
	log.Println("Creating partitioned table...")
	config := gorp.NewRangePartitionConfig("created_at")
	_, err = db.CreatePartitionedTable(&Event{}, "events", config, false)
	if err != nil {
		log.Fatalf("Failed to create partitioned table: %v", err)
	}
	log.Println("Partitioned table created successfully")

	// Example 2: Create daily partitions for 2024
	log.Println("Creating partitions for 2024...")
	startDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)

	created, err := db.CreateMissingPartitions("events", startDate, endDate, false)
	if err != nil {
		log.Fatalf("Failed to create partitions: %v", err)
	}
	log.Printf("Created %d partitions", created)

	// Example 3: List all partitioned tables
	log.Println("Listing partitioned tables...")
	tables, err := db.ListPartitionedTables()
	if err != nil {
		log.Fatalf("Failed to list tables: %v", err)
	}
	for _, table := range tables {
		log.Printf("Table: %s, Partitions: %d, Strategy: %s",
			table.TableName, table.PartitionCount, table.PartitionStrategy)
	}

	// Example 4: Get partition statistics
	log.Println("Getting partition statistics...")
	stats, err := db.GetPartitionStats("events")
	if err != nil {
		log.Fatalf("Failed to get stats: %v", err)
	}
	log.Printf("Total partitions: %d, Total size: %s",
		stats.TotalPartitions, stats.TotalSizePretty)

	// Example 5: Manage retention (dry-run to see what would be affected)
	log.Println("Checking retention policy impact (dry-run)...")
	retentionDays := 90
	summary, err := db.GetRetentionSummary("events", retentionDays, true)
	if err != nil {
		log.Fatalf("Failed to get retention summary: %v", err)
	}
	log.Printf("Retention policy would remove %d partitions, reclaiming %s",
		summary.PartitionsToRemove, summary.StoragePretty)

	// Example 6: Detach old partitions (safer than dropping)
	log.Println("Detaching old partitions (dry-run)...")
	count, err := db.DetachOldPartitions("events", retentionDays, true)
	if err != nil {
		log.Fatalf("Failed to detach partitions: %v", err)
	}
	log.Printf("Would detach %d partitions", count)
}
