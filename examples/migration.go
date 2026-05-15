package main

import (
	"log"
	"time"

	"github.com/neisw/gorp"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// ProwJobRun is an example GORM model representing a test job run
type ProwJobRun struct {
	ID        uint `gorm:"primaryKey"`
	CreatedAt time.Time
	JobName   string
	Status    string
	Duration  int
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

	// Scenario: We have an existing non-partitioned table "prow_job_runs"
	// and want to migrate it to a partitioned table without downtime

	// Step 1: Analyze foreign key impact before migration
	log.Println("Step 1: Analyzing foreign key impact...")
	err = db.AnalyzePartitioningImpact("prow_job_runs")
	if err != nil {
		log.Fatalf("Failed to analyze partitioning impact: %v", err)
	}

	// Step 2: Initial migration - migrate historical data up to a safe date
	// This creates prow_job_runs_partitioned and migrates old data
	log.Println("Step 2: Starting initial migration (historical data)...")
	migrateUpTo := time.Now().AddDate(0, 0, -7) // Migrate up to 7 days ago
	err = db.MigrateToPartitionedTable(
		&ProwJobRun{},
		"prow_job_runs",
		"created_at",
		migrateUpTo,
		false, // dryRun=false to actually execute
	)
	if err != nil {
		log.Fatalf("Failed to migrate to partitioned table: %v", err)
	}
	log.Println("Initial migration completed")

	// Step 3: Update migration - incrementally catch up (can be run multiple times)
	log.Println("Step 3: Updating migration (incremental catch-up)...")
	migrateUpTo = time.Now().AddDate(0, 0, -1) // Catch up to yesterday
	err = db.UpdatePartitionedTableMigration(
		"prow_job_runs",
		"created_at",
		migrateUpTo,
		false,
	)
	if err != nil {
		log.Fatalf("Failed to update migration: %v", err)
	}
	log.Println("Migration updated")

	// Step 4: Finalize migration - swap tables atomically
	// This renames:
	//   prow_job_runs -> prow_job_runs_old
	//   prow_job_runs_partitioned -> prow_job_runs
	log.Println("Step 4: Finalizing migration (table swap)...")
	finalMigrateUpTo := time.Now()
	moveForeignKeys := false // Set to true if FKs should be moved (check analysis first)
	err = db.FinalizePartitionedTableMigration(
		"prow_job_runs",
		"created_at",
		finalMigrateUpTo,
		moveForeignKeys,
		false,
	)
	if err != nil {
		log.Fatalf("Failed to finalize migration: %v", err)
	}
	log.Println("Migration finalized - table swap completed!")

	// Step 5: Set up ongoing partition management
	log.Println("Step 5: Setting up partition management...")

	// Create partitions for future dates (next 30 days)
	startDate := time.Now()
	endDate := time.Now().AddDate(0, 0, 30)
	created, err := db.CreateMissingPartitions("prow_job_runs", startDate, endDate, false)
	if err != nil {
		log.Fatalf("Failed to create future partitions: %v", err)
	}
	log.Printf("Created %d future partitions", created)

	// Set up retention policy - detach partitions older than 90 days
	retentionDays := 90
	log.Printf("Step 6: Detaching partitions older than %d days...", retentionDays)
	count, err := db.DetachOldPartitions("prow_job_runs", retentionDays, false)
	if err != nil {
		log.Fatalf("Failed to detach old partitions: %v", err)
	}
	log.Printf("Detached %d old partitions", count)

	// Optional: Drop detached partitions to reclaim space
	// (wait a few days after detaching to ensure backups are complete)
	log.Println("Step 7: Checking detached partitions...")
	detached, err := db.ListDetachedPartitions("prow_job_runs")
	if err != nil {
		log.Fatalf("Failed to list detached partitions: %v", err)
	}
	log.Printf("Found %d detached partitions", len(detached))

	// Show statistics
	log.Println("Final statistics:")
	stats, err := db.GetPartitionStats("prow_job_runs")
	if err != nil {
		log.Fatalf("Failed to get stats: %v", err)
	}
	log.Printf("Total attached partitions: %d", stats.TotalPartitions)
	log.Printf("Total size: %s", stats.TotalSizePretty)
	log.Printf("Average partition size: %s", stats.AvgSizePretty)
	if stats.OldestDate.Valid && stats.NewestDate.Valid {
		log.Printf("Date range: %s to %s",
			stats.OldestDate.Time.Format("2006-01-02"),
			stats.NewestDate.Time.Format("2006-01-02"))
	}

	log.Println("\nMigration complete! The application can now write to the partitioned table.")
	log.Println("Note: You may want to keep prow_job_runs_old for a while before dropping it.")
}
