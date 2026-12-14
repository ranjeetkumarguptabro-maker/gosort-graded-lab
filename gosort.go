// Ranjeet Kumar Gupta 251ADB005
// Resources used: ChatGPT (https://chatgpt.com/share/6b203ac8-efb0-83ed-951c-1335d5d06831), Tour of Go (https://go.dev/tour), Effective Go (https://go.dev/doc/effective_go), Go docs (https://pkg.go.dev), GeeksforGeeks (https://www.geeksforgeeks.org/go-language/strings-in-golang/)
//
// Links I used as reference to understand Go concepts and packages:
// https://go.dev/tour/moretypes/7
// https://go.dev/tour/concurrency/1
// https://go.dev/doc/effective_go
// https://pkg.go.dev/math
// https://pkg.go.dev/sync
// https://pkg.go.dev/strconv
// https://www.geeksforgeeks.org/go-language/strings-in-golang/
// I used ChatGPT to help understand the assignment requirements and Go concepts.

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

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
// AI (ChatGPT): prompt "Explain how to implement the ChunkCount() function in Go. I am a beginner, so explain how to calculate the ceiling of the square root of a number and why the minimum number of chunks must be 4. Show a simple implementation and a few examples."
// Link: https://chatgpt.com/share/6b203ac8-efb0-83ed-951c-1335d5d06831
// Also checked https://pkg.go.dev/math for Sqrt and Ceil.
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
// AI (ChatGPT): prompt "Teach me how to split a slice of integers into a given number of chunks in Go. Explain how to distribute elements evenly, why larger chunks should come first, and how to handle empty chunks. Show beginner-friendly code and examples."
// Link: https://chatgpt.com/share/6b203ac8-efb0-83ed-951c-1335d5d06831
// Used the n/k and n%k idea to put the larger chunks first, and copied each chunk so nums is not modified.
func SplitChunks(nums []int, k int) [][]int {
	if k <= 0 {
		return nil
	}
	n := len(nums)
	base := n / k
	rem := n % k

	chunks := make([][]int, k)
	start := 0
	for i := 0; i < k; i++ {
		size := base
		if i < rem {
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
// AI (ChatGPT): prompt "Explain how to merge two already sorted integer slices into one sorted slice in Go. Teach me the two-pointer approach step by step. Make sure the original slices are not modified. Use a simple example and beginner-friendly code."
// Link: https://chatgpt.com/share/6b203ac8-efb0-83ed-951c-1335d5d06831
// Followed the two-index idea from ChatGPT and appended whatever elements are left at the end.
func MergeTwo(a, b []int) []int {
	res := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			res = append(res, a[i])
			i++
		} else {
			res = append(res, b[j])
			j++
		}
	}
	res = append(res, a[i:]...)
	res = append(res, b[j:]...)
	return res
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
// AI (ChatGPT): prompt "Help me understand how to merge multiple sorted slices into one sorted slice in Go. Explain how to reuse the MergeTwo() function, handle empty chunks, and handle cases where there are no chunks. Show a simple implementation."
// Link: https://chatgpt.com/share/6b203ac8-efb0-83ed-951c-1335d5d06831
// Merges chunks in pairs using MergeTwo until only one sorted slice is left.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}
	if len(chunks) == 1 {
		out := make([]int, len(chunks[0]))
		copy(out, chunks[0])
		return out
	}

	cur := chunks
	for len(cur) > 1 {
		next := make([][]int, 0, (len(cur)+1)/2)
		for i := 0; i < len(cur); i += 2 {
			if i+1 < len(cur) {
				next = append(next, MergeTwo(cur[i], cur[i+1]))
			} else {
				next = append(next, cur[i])
			}
		}
		cur = next
	}
	return cur[0]
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
// AI (ChatGPT): prompt "Teach me how goroutines work in Go using a practical example. I need to sort each chunk of a slice concurrently using one goroutine per chunk. Explain sync.WaitGroup, Add(), Done(), Wait(), and why we need to wait for every goroutine before continuing. Use simple code and explain every important line."
// Link: https://chatgpt.com/share/6b203ac8-efb0-83ed-951c-1335d5d06831
// Also read https://pkg.go.dev/sync to understand WaitGroup (Add, Done, Wait).
func SortChunks(chunks [][]int, sortFn func([]int)) {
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
// Checked https://go.dev/tour/moretypes/8 so I copy nums first and leave the input slice unchanged.
func ConcurrentSort(nums []int) []int {
	copied := make([]int, len(nums))
	copy(copied, nums)

	k := ChunkCount(len(copied))
	chunks := SplitChunks(copied, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
// Used https://www.geeksforgeeks.org/go-language/strings-in-golang/ and https://pkg.go.dev/strconv
// as reference for splitting lines, trimming whitespace, and parsing ints with strconv.Atoi.
func ParseNumbers(text string) ([]int, error) {
	lines := strings.Split(text, "\n")
	var nums []int
	for i, line := range lines {
		s := strings.TrimSpace(line)
		if s == "" {
			continue
		}
		val, err := strconv.Atoi(s)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, s)
		}
		nums = append(nums, val)
	}
	return nums, nil
}
