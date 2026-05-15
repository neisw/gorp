package gorp

import (
	"gorm.io/gorm"
)

// DB wraps a GORM database connection and provides PostgreSQL partition management
// and migration utilities for partitioned tables.
type DB struct {
	DB *gorm.DB
}

// New creates a new gorp DB instance wrapping the provided GORM database connection.
// The provided *gorm.DB should already be connected to a PostgreSQL database.
//
// Example:
//
//	import (
//	    "gorm.io/driver/postgres"
//	    "gorm.io/gorm"
//	    "github.com/neisw/gorp"
//	)
//
//	// Connect to PostgreSQL using GORM
//	dsn := "host=localhost user=postgres password=postgres dbname=mydb port=5432 sslmode=disable"
//	gormDB, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
//	if err != nil {
//	    panic(err)
//	}
//
//	// Wrap with gorp
//	db := gorp.New(gormDB)
//
//	// Use gorp's partition management features
//	partitions, err := db.ListPartitionedTables()
func New(gormDB *gorm.DB) *DB {
	return &DB{DB: gormDB}
}
