package slices

import (
	"reflect"
	"testing"
)

func TestUnique(t *testing.T) {
	// Test with integers.
	intSlice := []int{1, 2, 2, 3, 1, 4, 3}
	expected := []int{1, 2, 3, 4}
	result := Unique(intSlice)
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Unique(%v) = %v, want %v", intSlice, result, expected)
	}

	// Test with strings.
	stringSlice := []string{"a", "b", "a", "c", "b"}
	expectedStrings := []string{"a", "b", "c"}
	result2 := Unique(stringSlice)
	if !reflect.DeepEqual(result2, expectedStrings) {
		t.Errorf("Unique(%v) = %v, want %v", stringSlice, result2, expectedStrings)
	}

	// Test with empty slice.
	emptySlice := []int{}
	result3 := Unique(emptySlice)
	if !reflect.DeepEqual(result3, emptySlice) {
		t.Errorf("Unique(%v) = %v, want %v", emptySlice, result3, emptySlice)
	}

	// Test with no duplicates.
	noDuplicates := []int{1, 2, 3}
	result4 := Unique(noDuplicates)
	if !reflect.DeepEqual(result4, noDuplicates) {
		t.Errorf("Unique(%v) = %v, want %v", noDuplicates, result4, noDuplicates)
	}
}

func TestChunk(t *testing.T) {
	// Test normal chunking.
	slice := []int{1, 2, 3, 4, 5}
	expected := [][]int{{1, 2}, {3, 4}, {5}}
	result := Chunk(slice, 2)
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Chunk(%v, 2) = %v, want %v", slice, result, expected)
	}

	// Test chunk size larger than slice.
	smallSlice := []int{1, 2, 3}
	expectedSmall := [][]int{{1, 2, 3}}
	result2 := Chunk(smallSlice, 5)
	if !reflect.DeepEqual(result2, expectedSmall) {
		t.Errorf("Chunk(%v, 5) = %v, want %v", smallSlice, result2, expectedSmall)
	}

	// Test empty slice.
	emptySlice := []int{}
	result3 := Chunk(emptySlice, 2)
	if result3 != nil {
		t.Errorf("Chunk(%v, 2) = %v, want nil", emptySlice, result3)
	}

	// Test invalid chunk size.
	result4 := Chunk(slice, 0)
	if result4 != nil {
		t.Errorf("Chunk(%v, 0) = %v, want nil", slice, result4)
	}

	result5 := Chunk(slice, -1)
	if result5 != nil {
		t.Errorf("Chunk(%v, -1) = %v, want nil", slice, result5)
	}

	// Test exact division.
	evenSlice := []int{1, 2, 3, 4}
	expectedEven := [][]int{{1, 2}, {3, 4}}
	result6 := Chunk(evenSlice, 2)
	if !reflect.DeepEqual(result6, expectedEven) {
		t.Errorf("Chunk(%v, 2) = %v, want %v", evenSlice, result6, expectedEven)
	}
}

func TestFilter(t *testing.T) {
	// Test filtering even numbers.
	numbers := []int{1, 2, 3, 4, 5, 6}
	isEven := func(n int) bool { return n%2 == 0 }
	expected := []int{2, 4, 6}
	result := Filter(numbers, isEven)
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Filter(%v, isEven) = %v, want %v", numbers, result, expected)
	}

	// Test filtering strings by length.
	words := []string{"go", "hello", "hi", "world"}
	longWords := func(s string) bool { return len(s) > 2 }
	expectedWords := []string{"hello", "world"}
	result2 := Filter(words, longWords)
	if !reflect.DeepEqual(result2, expectedWords) {
		t.Errorf("Filter(%v, longWords) = %v, want %v", words, result2, expectedWords)
	}

	// Test filter that matches nothing.
	alwaysFalse := func(n int) bool { return false }
	result3 := Filter(numbers, alwaysFalse)
	expected3 := []int{}
	if !reflect.DeepEqual(result3, expected3) {
		t.Errorf("Filter(%v, alwaysFalse) = %v, want %v", numbers, result3, expected3)
	}

	// Test filter that matches everything.
	alwaysTrue := func(n int) bool { return true }
	result4 := Filter(numbers, alwaysTrue)
	if !reflect.DeepEqual(result4, numbers) {
		t.Errorf("Filter(%v, alwaysTrue) = %v, want %v", numbers, result4, numbers)
	}

	// Test empty slice.
	emptySlice := []int{}
	result5 := Filter(emptySlice, isEven)
	if !reflect.DeepEqual(result5, emptySlice) {
		t.Errorf("Filter(%v, isEven) = %v, want %v", emptySlice, result5, emptySlice)
	}
}

// Benchmark tests.
func BenchmarkUnique(b *testing.B) {
	slice := make([]int, 1000)
	for i := range slice {
		slice[i] = i % 100 // Create duplicates
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Unique(slice)
	}
}

func BenchmarkChunk(b *testing.B) {
	slice := make([]int, 1000)
	for i := range slice {
		slice[i] = i
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Chunk(slice, 10)
	}
}

func BenchmarkFilter(b *testing.B) {
	slice := make([]int, 1000)
	for i := range slice {
		slice[i] = i
	}
	isEven := func(n int) bool { return n%2 == 0 }

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Filter(slice, isEven)
	}
}
