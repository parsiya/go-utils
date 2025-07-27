package git

import (
	"os"
	"path/filepath"

	"github.com/go-git/go-git/v6"
)

// CloneType represents different types of git clone operations
type CloneType int

const (
	Normal CloneType = iota
	Shallow
	Mirror
)

// CloneConfig holds configuration for clone operations.
type CloneConfig struct {
	URL        string
	WorkingDir string
	Type       CloneType
	Verbose    bool
}

func internalClone(config CloneConfig) (*Repository, error) {
	// Extract repository name and create full path
	repoName, err := extractRepoName(config.URL)
	if err != nil {
		return nil, err
	}

	// Convert to absolute path and create directory structure
	absWorkingDir, err := filepath.Abs(config.WorkingDir)
	if err != nil {
		return nil, err
	}

	repoPath := filepath.Join(absWorkingDir, repoName)
	if err := os.MkdirAll(repoPath, 0755); err != nil {
		return nil, err
	}

	// Configure clone options
	opts := git.CloneOptions{URL: config.URL}

	if config.Verbose {
		opts.Progress = os.Stdout
	}

	// Apply clone type specific settings
	switch config.Type {
	case Shallow:
		opts.Depth = 1
	case Mirror:
		opts.Mirror = true
	case Normal:
		// Use default options
	}

	// Perform the clone
	repo, err := git.PlainClone(repoPath, &opts)
	if err != nil {
		return nil, err
	}

	// Return our wrapped Repository struct
	return &Repository{Repository: repo, Path: repoPath}, nil
}

// Clone the repository in URL to "workingDir/repoName". If the optional verbose
// parameter is true, progress will be sent to stdout.
func Clone(url, workingDir string, verbose ...bool) (*Repository, error) {
	return cloneWithType(url, workingDir, Normal, verbose...)
}

// Create a shallow clone like "--depth=1".
func CloneShallow(url, workingDir string, verbose ...bool) (*Repository, error) {
	return cloneWithType(url, workingDir, Shallow, verbose...)
}

// Create a bare mirror clone like "--mirror".
func CloneMirror(url, workingDir string, verbose ...bool) (*Repository, error) {
	return cloneWithType(url, workingDir, Mirror, verbose...)
}

// cloneWithType is a helper function that handles the common clone logic.
func cloneWithType(url, workingDir string, cloneType CloneType, verbose ...bool) (*Repository, error) {
	isVerbose := len(verbose) > 0 && verbose[0]

	config := CloneConfig{
		URL:        url,
		WorkingDir: workingDir,
		Type:       cloneType,
		Verbose:    isVerbose,
	}

	return internalClone(config)
}
