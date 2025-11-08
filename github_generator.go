// This is github_generator.go (Updated)
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/go-github/v77/github"
	"golang.org/x/oauth2"
)

// GitHubClient holds our authenticated client
var GitHubClient *github.Client

// InitGitHubClient sets up the client using our config token
func InitGitHubClient() {
	ctx := context.Background()
	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: AppConfig.GitHub.Token},
	)
	tc := oauth2.NewClient(ctx, ts)
	GitHubClient = github.NewClient(tc).WithAuthToken(AppConfig.GitHub.Token)
}

// CreateGitHubRepo creates a new repo, then calls CreateFakeCommit
func CreateGitHubRepo(repoName string) {
	ctx := context.Background()
	log.Printf("Attempting to create GitHub repo: %s", repoName)

	repo := &github.Repository{
		Name:     github.String(repoName),
		Private:  github.Bool(true),
		AutoInit: github.Bool(true), // This creates the 'main' branch
	}

	createdRepo, _, err := GitHubClient.Repositories.Create(ctx, "", repo)
	if err != nil {
		log.Printf("Error creating repo: %v", err)
		DB.Create(&AuditLog{
			User: "generator", Action: "create_repo_failed",
			Reason: err.Error(), Timestamp: time.Now(),
		})
		return
	}

	log.Printf("Successfully created repo: %s", *createdRepo.HTMLURL)

	// --- Save Repo Artifact ---
	artifact := Artifact{
		Type:    "github_repo",
		Value:   *createdRepo.FullName,
		Content: *createdRepo.HTMLURL,
		Status:  "created",
		TearDown: fmt.Sprintf(`{"name": "%s", "owner": "%s"}`,
			*createdRepo.Name, *createdRepo.Owner.Login),
	}
	DB.Create(&artifact)

	// --- Log Repo Creation ---
	DB.Create(&AuditLog{
		User: "generator", Action: "create_repo",
		Reason: "New artifact generation run", Timestamp: time.Now(),
	})
	log.Println("Repo artifact and audit log saved to database.")

	// --- NEW STEP: Create the fake commit in this new repo ---
	log.Println("Now creating fake commit...")
	CreateFakeCommit(ctx, createdRepo)
}

// CreateFakeCommit adds a new file to a repo with fake author metadata
func CreateFakeCommit(ctx context.Context, repo *github.Repository) {
	fileName := "DECEPTIVE_ARTIFACT.txt"
	fileContent := []byte("This file is a harmless, deceptive artifact.")
	commitMsg := "Add initial deceptive artifact"

	// --- This is the key part: setting fake author/committer ---
	author := &github.CommitAuthor{
		Name:  github.String("Suspicious Actor"),
		Email: github.String("suspicious@example.com"),
		// We can even fake the date!
		Date: &github.Timestamp{Time: time.Now().Add(-24 * time.Hour)}, // <-- FIXED: Added &
	}

	committer := &github.CommitAuthor{
		Name:  github.String("Lab Bot"),
		Email: github.String("bot@our-lab.com"),
		Date:  &github.Timestamp{Time: time.Now()}, // <-- FIXED: Added &
	}

	opts := &github.RepositoryContentFileOptions{
		Message:   github.String(commitMsg),
		Content:   fileContent,
		Branch:    github.String("main"), // Use the main branch
		Author:    author,
		Committer: committer,
	}

	// 2. --- Create the file (which creates the commit) ---
	content, _, err := GitHubClient.Repositories.CreateFile(ctx,
		*repo.Owner.Login, *repo.Name, fileName, opts)
	if err != nil {
		log.Printf("Error creating fake commit: %v", err)
		DB.Create(&AuditLog{
			User: "generator", Action: "create_commit_failed",
			Reason: err.Error(), Timestamp: time.Now(),
		})
		return
	}

	log.Printf("Successfully created fake commit: %s", *content.Commit.HTMLURL)

	// 3. --- Save Commit Artifact ---
	commitArtifact := Artifact{
		Type:    "github_commit",
		Value:   *content.Commit.SHA,
		Content: *content.Commit.HTMLURL,
		Status:  "created",
	}
	DB.Create(&commitArtifact)

	// 4. --- Log Commit Creation ---
	DB.Create(&AuditLog{
		User: "generator", Action: "create_commit",
		Reason: "Fake metadata artifact", Timestamp: time.Now(),
	})

	log.Println("Commit artifact and audit log saved to database.")
}
