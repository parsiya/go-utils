package git

import (
	"os"
	"path/filepath"
	"testing"
)

func TestClone(t *testing.T) {

	// Test cloning a public repository
	url := "https://github.com/octocat/Hello-World.git"

	workingDir := "/home/parsia/dev/skeleton-key/.test/"
	repo, err := Clone(url, workingDir)
	if err != nil {
		t.Fatalf("Failed to clone repository: %v", err)
	}

	if repo == nil {
		t.Error("Expected repository to not be nil")
	}

	// Check if the directory was created
	if _, err := os.Stat(workingDir); os.IsNotExist(err) {
		t.Error("Expected working directory to exist after clone")
	}

	repoName, err := extractRepoName(url)
	if err != nil {
		t.Error("Couldn't extract repo name")
	}

	// Check if .git directory exists inside the cloned repository directory
	repoDir := filepath.Join(workingDir, repoName)
	gitDir := filepath.Join(repoDir, ".git")
	if _, err := os.Stat(gitDir); os.IsNotExist(err) {
		t.Error("Expected .git directory to exist inside the cloned repository after clone")
	}

	// Clean up: delete the cloned repository directory
	defer func() {
		if err := os.RemoveAll(repoDir); err != nil {
			t.Logf("Warning: Failed to clean up repository directory %s: %v", repoDir, err)
		}
	}()
}
