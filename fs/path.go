package fs

import (
	"fmt"
	"os"
)

// PathExists returns true if a path exists or cannot be accessed.
// Return the error if we cannot access because of a permission issue.
func PathExists(path string) (bool, error) {
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return true, fmt.Errorf("fs.PathExists: cannot access path %q: %w", path, err)
	}
	return true, nil
}
