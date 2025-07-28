package git

import (
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/object"
)

// Blob wraps a go-git blob with additional metadata.
type Blob struct {
	*object.Blob
	// SHA-1 hash of the blob.
	Hash plumbing.Hash
	// Size of the blob content in bytes.
	Size int64
	// True if this blob is not referenced by any commit.
	IsOrphaned bool
	// File path in the repository (empty for orphaned blobs).
	Path string
	// Hash of the commit (empty for orphaned blobs).
	CommitHash plumbing.Hash
	// Message of the commit (empty for orphaned blobs).
	CommitMessage string
	// Author of the commit (empty for orphaned blobs).
	Author object.Signature
	// Committer of the commit (empty for orphaned blobs).
	Committer object.Signature
}

// The contents of the blob as a byte slice.
func (b *Blob) Contents() ([]byte, error) {
	reader, err := b.Reader()
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	// Read all content from the blob
	content := make([]byte, b.Size)
	_, err = reader.Read(content)
	if err != nil {
		return nil, err
	}

	return content, nil
}

// Contents of the blob as a string.
func (b *Blob) ContentsAsString() (string, error) {
	content, err := b.Contents()
	if err != nil {
		return "", err
	}
	return string(content), nil
}
