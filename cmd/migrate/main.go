package main

import (
	"database/sql"
	"flag"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	// Parse command line flags
	action := flag.String("action", "up", "Migration action (up, down, force, version)")
	steps := flag.Int("steps", 0, "Number of migration steps (for down)")
	version := flag.Int("version", 0, "Version for force action")
	flag.Parse()

	// Get DSN
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "root@tcp(10.93.123.133:3306)/asznime?parseTime=true"
	}

	// Open database connection
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Create migration driver
	driver, err := mysql.WithInstance(db, &mysql.Config{})
	if err != nil {
		log.Fatalf("Could not create migration driver: %v", err)
	}

	// Initialize migrator
	m, err := migrate.NewWithDatabaseInstance(
		"file://database/sql/migrations",
		"mysql", driver)
	if err != nil {
		log.Fatalf("Migration initialization failed: %v", err)
	}

	// Execute requested action
	switch *action {
	case "up":
		if err := m.Up(); err != nil && err != migrate.ErrNoChange {
			log.Fatalf("Migration up failed: %v", err)
		}
		log.Println("Migrations applied successfully")
		
	case "down":
		if *steps == 0 {
			log.Fatal("Please specify -steps for down migration")
		}
		if err := m.Steps(-1 * *steps); err != nil {
			log.Fatalf("Migration down failed: %v", err)
		}
		log.Printf("Reverted %d migrations", *steps)
		
	case "force":
		if *version == 0 {
			log.Fatal("Please specify -version for force action")
		}
		if err := m.Force(*version); err != nil {
			log.Fatalf("Force migration failed: %v", err)
		}
		log.Printf("Forced migration to version %d", *version)
		
	case "version":
		v, dirty, err := m.Version()
		if err != nil {
			log.Fatalf("Version check failed: %v", err)
		}
		log.Printf("Current version: %d (dirty: %v)", v, dirty)
		
	default:
		log.Fatalf("Unknown action: %s", *action)
	}
}