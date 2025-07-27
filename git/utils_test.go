package git

import "testing"

func TestExtractRepoName(t *testing.T) {
	tests := []struct {
		name     string
		url      string
		expected string
		hasError bool
	}{
		{
			name:     "Standard GitHub URL",
			url:      "https://github.com/user/repo.git",
			expected: "repo.git",
			hasError: false,
		},
		{
			name:     "GitHub URL without .git",
			url:      "https://github.com/user/repo",
			expected: "repo",
			hasError: false,
		},
		{
			name:     "URL with trailing slash",
			url:      "https://github.com/user/repo.git/",
			expected: "repo.git",
			hasError: false,
		},
		{
			name:     "URL with query parameters",
			url:      "https://github.com/user/repo.git?token=abc123",
			expected: "repo.git",
			hasError: false,
		},
		{
			name:     "URL with fragment",
			url:      "https://github.com/user/repo.git#main",
			expected: "repo.git",
			hasError: false,
		},
		{
			name:     "SSH URL",
			url:      "git@github.com:user/repo.git",
			expected: "repo.git",
			hasError: false,
		},
		{
			name:     "GitLab URL",
			url:      "https://gitlab.com/user/repo.git",
			expected: "repo.git",
			hasError: false,
		},
		{
			name:     "URL with only domain",
			url:      "https://github.com/",
			expected: "",
			hasError: true,
		},
		{
			name:     "Empty URL",
			url:      "",
			expected: "",
			hasError: true,
		},
		{
			name:     "Invalid URL",
			url:      "not-a-url",
			expected: "not-a-url",
			hasError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := extractRepoName(tt.url)

			if tt.hasError && err == nil {
				t.Errorf("Expected error but got none")
			}

			if !tt.hasError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("Expected %q, got %q", tt.expected, result)
			}
		})
	}
}
