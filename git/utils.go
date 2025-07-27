package git

import (
	"fmt"
	"net/url"
	"strings"
)

// extractRepoName extracts the repository name from a git URL.
func extractRepoName(gitURL string) (string, error) {
	// First, try to parse as a normal URL
	u, err := url.Parse(gitURL)
	if err == nil && u.Path != "" {
		// Get the path and remove leading/trailing slashes
		path := strings.Trim(u.Path, "/")

		// Split by / and get the last part
		parts := strings.Split(path, "/")
		if len(parts) > 0 && parts[len(parts)-1] != "" {
			return parts[len(parts)-1], nil
		}
	}

	// If normal URL parsing failed or didn't yield a path, try SSH URL format
	// SSH URL format: git@github.com:user/repo.git
	if strings.Contains(gitURL, "@") && strings.Contains(gitURL, ":") {
		parts := strings.Split(gitURL, ":")
		if len(parts) >= 2 {
			// Get the path part after the colon
			path := parts[len(parts)-1]

			// Split by / and get the last part
			pathParts := strings.Split(path, "/")
			if len(pathParts) > 0 && pathParts[len(pathParts)-1] != "" {
				return pathParts[len(pathParts)-1], nil
			}
		}
	}

	return "", fmt.Errorf("cannot extract repository name from URL: %s", gitURL)
}
