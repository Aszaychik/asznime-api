package main

import (
	"log"

	"github.com/Aszaychik/asznime-api/database/sql"
)

func main() {
	// Initialize database and run migrations
	db := sql.InitDB()
	defer db.Close()

	// Start server
	log.Println("Server running on :8080")
}