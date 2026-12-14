// RanjeetKumar Gupta 251ADB005
// Resources used: ChatGPT (https://chatgpt.com/share/6b203ac8-efb0-83ed-951c-1335d5d06831) for understanding concepts, Tour of Go (https://go.dev/tour), Go standard library docs (https://pkg.go.dev/std)

package main

import "math"

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "RanjeetKumar"
	StudentSurname = "Gupta"
	StudentID      = "251ADB005"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
//
// AI (ChatGPT): prompt "Explain how to implement the ChunkCount() function in Go. I am a beginner, so explain how to calculate the ceiling of the square root of a number and why the minimum number of chunks must be 4. Show a simple implementation and a few examples."
// Link: https://chatgpt.com/share/6b203ac8-efb0-83ed-951c-1335d5d06831
// Used ChatGPT to understand math.Ceil(math.Sqrt(float64(n))) and the minimum bound of 4.
func ChunkCount(n int) int {
	if n <= 16 {
		return 4
	}
	k := int(math.Ceil(math.Sqrt(float64(n))))
	if k < 4 {
		return 4
	}
	return k
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
//
// AI (ChatGPT): prompt "Teach me how to split a slice of integers into a given number of chunks in Go. Explain how to distribute elements evenly, why larger chunks should come first, and how to handle empty chunks. Show beginner-friendly code and examples."
// Link: https://chatgpt.com/share/6b203ac8-efb0-83ed-951c-1335d5d06831
// Used ChatGPT to understand distributing n/k elements with the first n%k chunks getting one extra element.
func SplitChunks(nums []int, k int) [][]int {
	if k <= 0 {
		return nil
	}
	n := len(nums)
	baseSize := n / k
	remainder := n % k

	chunks := make([][]int, k)
	start := 0
	for i := 0; i < k; i++ {
		size := baseSize
		if i < remainder {
			size++
		}
		chunk := make([]int, size)
		copy(chunk, nums[start:start+size])
		chunks[i] = chunk
		start += size
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	// TODO
	return nil
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	// TODO
	return nil
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	// TODO
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	// TODO
	return nil
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	// TODO
	return nil, nil
}
