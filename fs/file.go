package fs

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ReadFileByte reads the contents of a file.
func ReadFileByte(filename string) ([]byte, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("fs.ReadFileByte: cannot open file %q: %w", filename, err)
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		return nil, fmt.Errorf("fs.ReadFileByte: cannot read file %q: %w", filename, err)
	}
	return data, nil
}

// ReadFileString reads the contents of a file and it as a string.
func ReadFileString(filename string) (string, error) {
	data, err := ReadFileByte(filename)
	if err != nil {
		return "", fmt.Errorf("fs.ReadFileString: %w", err)
	}
	return string(data), nil
}

// WriteFile writes the contents of the input to the file.
// File will be overwritten if overwrite is set to true.
func WriteFile(filename string, data []byte, overwrite bool) error {
	if !overwrite {
		exists, err := PathExists(filename)
		if err != nil {
			return fmt.Errorf("fs.WriteFile: %w", err)
		}
		if exists {
			return fmt.Errorf("fs.WriteFile: file %q already exists", filename)
		}
	}

	if err := os.WriteFile(filename, data, 0644); err != nil {
		return fmt.Errorf("fs.WriteFile: cannot write file %q: %w", filename, err)
	}
	return nil
}

// WriteFileString writes the string contents to the file.
// File will be overwritten if overwrite is set to true.
func WriteFileString(filename string, data string, overwrite bool) error {
	return WriteFile(filename, []byte(data), overwrite)
}

// ListFiles all files with specific patterns under a path (recursively).
// Patterns are typical "shell file name patterns" (e.g. *.exe).
// Use "*" or "*.*" to list all files.
//
// Examples:
//
//	ListFiles("C:/Program Files/MyApp", "*.exe", "*.dll")
//	ListFiles("/home/user/documents", "*.txt")
//	ListFiles("D:/data", "*")
func ListFiles(searchPath string, patterns ...string) ([]string, error) {
	// Handle empty patterns - default to all files
	if len(patterns) == 0 {
		patterns = []string{"*"}
	}

	// Optimize: if any pattern is "*" or "*.*", just use "*" (matches all files)
	for _, pattern := range patterns {
		if pattern == "*" || pattern == "*.*" {
			patterns = []string{"*"}
			break
		}
	}

	// Validate all patterns early
	for _, pattern := range patterns {
		if _, err := filepath.Match(pattern, "test"); err != nil {
			return nil, fmt.Errorf("fs.ListFiles: invalid pattern %q: %w", pattern, err)
		}
	}

	// Clean the search path
	searchPath = filepath.Clean(searchPath)

	// Check if the search path exists
	if _, err := os.Stat(searchPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("fs.ListFiles: path %q does not exist", searchPath)
	} else if err != nil {
		return nil, fmt.Errorf("fs.ListFiles: cannot access path %q: %w", searchPath, err)
	}

	var files []string
	err := filepath.Walk(searchPath, func(filePath string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip files we can't access
		}
		if info.IsDir() {
			return nil // Continue walking
		}

		// Check if file matches any of the patterns
		for _, pattern := range patterns {
			if matched, _ := filepath.Match(pattern, info.Name()); matched {
				files = append(files, filePath)
				break // Don't add same file multiple times
			}
		}
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("fs.ListFiles: error walking directory: %w", err)
	}

	return files, nil
}

// RemoveExtension removes the file extension from a file path.
// the file path without extension.
//
// Examples:
//
//	RemoveExtension("document.txt")              // "document"
//	RemoveExtension("C:/files/photo.jpg")        // "C:/files/photo"
//	RemoveExtension("/home/user/file.tar.gz")    // "/home/user/file.tar"
func RemoveExtension(filePath string) string {
	ext := filepath.Ext(filePath)
	if ext == "" {
		return filePath // No extension to remove
	}
	return filePath[:len(filePath)-len(ext)]
}

// ReplaceExtension replaces the file extension with a new one.
// If the file has no extension, the new extension is added.
// The new extension can include the dot or not (dot will be added automatically).
//
// Examples:
//
//	ReplaceExtension("document.txt", ".pdf")       // "document.pdf"
//	ReplaceExtension("C:/files/photo.jpg", "png")  // "C:/files/photo.png"
//	ReplaceExtension("file", "txt")                // "file.txt"
//	ReplaceExtension("file", ".txt")               // "file.txt"
func ReplaceExtension(filePath, newExt string) (string, error) {
	if newExt == "" {
		return "", fmt.Errorf("fs.ReplaceExtension: new extension cannot be empty")
	}

	// Add dot if not present
	if !strings.HasPrefix(newExt, ".") {
		newExt = "." + newExt
	}

	baseWithoutExt := RemoveExtension(filePath)
	return baseWithoutExt + newExt, nil
}
