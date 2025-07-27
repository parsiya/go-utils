package git

import (
	gogit "github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/object"
)

// Repository wraps and embeds a go-git Repository and its local path.
// Embedded go-git methods are available directly on Repository.
type Repository struct {
	*gogit.Repository
	// Path is the filesystem path to the repository.
	Path string
}

// Opens an existing git repository at the given path and returns a
// Repository wrapper.
func Open(path string) (*Repository, error) {
	r, err := gogit.PlainOpen(path)
	if err != nil {
		return nil, err
	}
	return &Repository{r, path}, nil
}

// AllBlobs retrieves all blob objects from the repository.
// Returns enhanced Blob objects including both commit-referenced and orphaned blobs.
func (r *Repository) AllBlobs() ([]*Blob, error) {
	commitBlobs, orphanedBlobs, err := r.categorizeBlobs()
	if err != nil {
		return nil, err
	}

	// Combine commit blobs and orphaned blobs
	allBlobs := make([]*Blob, 0, len(commitBlobs)+len(orphanedBlobs))
	allBlobs = append(allBlobs, commitBlobs...)
	allBlobs = append(allBlobs, orphanedBlobs...)

	return allBlobs, nil
}

// CommitBlobs retrieves all blob objects from the repository by walking through commits.
// Returns enhanced Blob objects with commit context and file path information.
func (r *Repository) CommitBlobs() ([]*Blob, error) {
	// Get all commits
	commitIter, err := r.Log(&gogit.LogOptions{All: true})
	if err != nil {
		return nil, err
	}
	defer commitIter.Close()

	var blobs []*Blob
	seenBlobs := make(map[plumbing.Hash]bool) // Track seen blobs to avoid duplicates

	err = commitIter.ForEach(func(commit *object.Commit) error {
		// Get the tree for this commit
		tree, err := commit.Tree()
		if err != nil {
			return err
		}

		// Walk through all files in the tree
		return tree.Files().ForEach(func(file *object.File) error {
			// Skip if we've already seen this blob
			if seenBlobs[file.Hash] {
				return nil
			}
			seenBlobs[file.Hash] = true

			// Get the blob object
			blob, err := r.BlobObject(file.Hash)
			if err != nil {
				return err
			}

			// Create enhanced blob with metadata
			enhancedBlob := r.newCommitBlob(blob, file, commit)
			blobs = append(blobs, enhancedBlob)
			return nil
		})
	})

	if err != nil {
		return nil, err
	}

	return blobs, nil
}

// Creates a Blob struct for a commit-referenced blob.
func (r *Repository) newCommitBlob(blob *object.Blob, file *object.File, commit *object.Commit) *Blob {
	return &Blob{
		Blob:          blob,
		Hash:          file.Hash,
		Path:          file.Name,
		Size:          blob.Size,
		IsOrphaned:    false,
		CommitHash:    commit.Hash,
		CommitMessage: commit.Message,
		Author:        commit.Author,
		Committer:     commit.Committer,
	}
}

// OrphanedBlobs retrieves only the orphaned blob objects from the repository.
// Returns enhanced Blob objects that exist in the object database but are not referenced by any commit.
func (r *Repository) OrphanedBlobs() ([]*Blob, error) {
	_, orphanedBlobs, err := r.categorizeBlobs()
	if err != nil {
		return nil, err
	}
	return orphanedBlobs, nil
}

// categorizeBlobs is a helper function that categorizes all blobs into commit-referenced and orphaned.
// Returns two slices: commit blobs and orphaned blobs.
func (r *Repository) categorizeBlobs() ([]*Blob, []*Blob, error) {
	// First get all blobs from commits with metadata
	commitBlobs, err := r.CommitBlobs()
	if err != nil {
		return nil, nil, err
	}

	// Create a map of blob hashes from commits for quick lookup
	commitBlobHashes := make(map[plumbing.Hash]bool)
	for _, blob := range commitBlobs {
		commitBlobHashes[blob.Hash] = true
	}

	// Get all blob objects from the object database
	iter, err := r.BlobObjects()
	if err != nil {
		return nil, nil, err
	}
	defer iter.Close()

	var orphanedBlobs []*Blob
	err = iter.ForEach(func(blob *object.Blob) error {
		blobHash := blob.Hash
		// If this blob is not referenced by any commit, it's orphaned
		if !commitBlobHashes[blobHash] {
			orphanedBlob := r.newOrphanedBlob(blob, blobHash)
			orphanedBlobs = append(orphanedBlobs, orphanedBlob)
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}

	return commitBlobs, orphanedBlobs, nil
}

// Creates a Blob struct for an orphaned blob.
func (r *Repository) newOrphanedBlob(blob *object.Blob, blobHash plumbing.Hash) *Blob {
	return &Blob{
		Blob:       blob,
		Hash:       blobHash,
		Path:       "", // No path for orphaned blobs
		Size:       blob.Size,
		IsOrphaned: true,
		// No commit information for orphaned blobs
		CommitHash:    plumbing.ZeroHash,
		CommitMessage: "",
		Author:        object.Signature{},
		Committer:     object.Signature{},
	}
}
