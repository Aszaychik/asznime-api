package sql

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

// InitDB initializes MySQL database and runs migrations
func InitDB() *sql.DB {
	// Get DSN from environment or use default
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "root@tcp(10.93.123.133:3306)/asznime?parseTime=true"
	}

	// Connect to MySQL
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)

	// Run migrations
	if err := runMigrations(db); err != nil {
		log.Fatalf("Migrations failed: %v", err)
	}

	return db
}

func runMigrations(db *sql.DB) error {
	// Get database name from DSN
	dbName := "asznime"
	if name := os.Getenv("DB_NAME"); name != "" {
		dbName = name
	}

	// Create MySQL driver instance
	driver, err := mysql.WithInstance(db, &mysql.Config{
		DatabaseName: dbName,
	})
	if err != nil {
		return fmt.Errorf("could not create migration driver: %w", err)
	}

	// Use absolute path for migrations
	migrationPath := "file://database/sql/migrations"

	m, err := migrate.NewWithDatabaseInstance(
		migrationPath,
		"mysql", driver)
	if err != nil {
		return fmt.Errorf("could not initialize migrator: %w", err)
	}

	// Run migrations
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("could not apply migrations: %w", err)
	}

	version, dirty, _ := m.Version()
	log.Printf("MySQL migrations applied. Current version: %d (dirty: %v)", version, dirty)
	
	return nil
}