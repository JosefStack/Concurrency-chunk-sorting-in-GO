// Joseph Johnson 251ADB113
// Resources used: Copilot suggestions, ChatGPT (https://chatgpt.com/share/6b219b11-f5fc-83ed-a63a-2463372c03f3)

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Joseph"
	StudentSurname = "Johnson"
	StudentID      = "251ADB113"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	// Round up the square root, with at least four chunks.
	if n <= 16 {
		return 4
	}
	return int(math.Ceil(math.Sqrt(float64(n))))
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	// Give one extra number to each of the first extra chunks.
	chunks := make([][]int, k)
	size := len(nums) / k
	extra := len(nums) % k
	start := 0
	for i := 0; i < k; i++ {
		length := size
		if i < extra {
			length++
		}
		chunks[i] = nums[start : start+length]
		start += length
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	// Compare the next unused number in each slice.
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	// Merge each half, then merge the two sorted results.
	if len(chunks) == 0 {
		return nil
	}
	if len(chunks) == 1 {
		return MergeTwo(nil, chunks[0])
	}
	middle := len(chunks) / 2
	left := MergeAll(chunks[:middle])
	right := MergeAll(chunks[middle:])
	return MergeTwo(left, right)
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	// Start all goroutines before waiting for them.
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1)
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}
	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	// Chunks share an array, so sort a copy to preserve nums.
	numbers := make([]int, len(nums))
	copy(numbers, nums)
	k := ChunkCount(len(numbers))
	chunks := SplitChunks(numbers, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	// Count every line, including blank lines, for error messages.
	var numbers []int
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		number, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		numbers = append(numbers, number)
	}
	return numbers, nil
}
