// This is main.go
package main

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// DB is the global database connection
var DB *gorm.DB

func main() {
	log.Println("Starting GitHub Generator...")

	// 1. Load Config from config.yaml
	LoadConfig()
	log.Println("Config loaded.")

	// 2. Connect to Database (will create 'cloak.db' file)
	var err error
	DB, err = gorm.Open(sqlite.Open("cloak.db"), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %s", err)
	}
	log.Println("Database connection established.")

	// 3. Auto-migrate tables (creates Artifact and AuditLog tables)
	err = DB.AutoMigrate(&Artifact{}, &AuditLog{})
	if err != nil {
		log.Fatalf("Failed to migrate database: %s", err)
	}
	log.Println("Database models migrated successfully.")

	// 4. Initialize the GitHub API Client
	InitGitHubClient()
	log.Println("GitHub client initialized.")
	log.Println("---")

	// 5. Run the Generator!
	// We give it a unique name so we can run this multiple times
	repoToCreate := fmt.Sprintf("lab-repo-%d", time.Now().Unix())
	CreateGitHubRepo(repoToCreate)

	log.Println("---")
	log.Println("GitHub Generator run complete.")
}
