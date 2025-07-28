package slices

// Unique removes duplicate elements from a slice while preserving order.
// The first occurrence of each element is kept.
//
// Examples:
//
//	Unique([]int{1, 2, 2, 3, 1})           // [1, 2, 3]
//	Unique([]string{"a", "b", "a", "c"})   // ["a", "b", "c"]
//	Unique([]int{})                        // []
func Unique[T comparable](slice []T) []T {
	if len(slice) == 0 {
		return slice
	}

	seen := make(map[T]bool, len(slice))
	result := make([]T, 0, len(slice))

	for _, item := range slice {
		if !seen[item] {
			seen[item] = true
			result = append(result, item)
		}
	}

	return result
}

// Chunk splits a slice into smaller slices of the specified size.
// The last chunk may be smaller if the slice length is not evenly divisible.
//
// Examples:
//
//	Chunk([]int{1, 2, 3, 4, 5}, 2)        // [[1, 2], [3, 4], [5]]
//	Chunk([]string{"a", "b", "c"}, 2)     // [["a", "b"], ["c"]]
//	Chunk([]int{1, 2, 3}, 5)              // [[1, 2, 3]]
func Chunk[T any](slice []T, size int) [][]T {
	if size <= 0 || len(slice) == 0 {
		return nil
	}

	chunks := make([][]T, 0, (len(slice)+size-1)/size)

	for i := 0; i < len(slice); i += size {
		end := i + size
		if end > len(slice) {
			end = len(slice)
		}
		chunks = append(chunks, slice[i:end])
	}

	return chunks
}

// Filter returns a new slice containing only elements that satisfy the predicate function.
// The original slice is not modified.
//
// Examples:
//
//	Filter([]int{1, 2, 3, 4}, func(n int) bool { return n%2 == 0 })  // [2, 4]
//	Filter([]string{"hello", "world", "go"}, func(s string) bool { return len(s) > 2 })  // ["hello", "world"]
//	Filter([]int{}, func(n int) bool { return true })  // []
func Filter[T any](slice []T, predicate func(T) bool) []T {
	if len(slice) == 0 {
		return slice
	}

	result := make([]T, 0, len(slice))

	for _, item := range slice {
		if predicate(item) {
			result = append(result, item)
		}
	}

	return result
}
