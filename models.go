// This is models.go
package main

import (
	"time"
	"gorm.io/gorm"
)

// Artifact stores the generated fake signals
type Artifact struct {
	gorm.Model
	Type    string // "github_repo"
	Value   string // The repo name, e.g., "user/repo-name"
	Content string // The URL
	Status  string // "created"
	TearDown string `gorm:"type:text"` // Info for deletion
}

// AuditLog tracks every action taken
type AuditLog struct {
	gorm.Model
	User      string    // "generator"
	Action    string    // "create_repo", "create_repo_failed"
	Reason    string    //
	Timestamp time.Time //
}