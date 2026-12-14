// Ranjeet Kumar Gupta 251ADB005
// Resources used: ChatGPT (https://chatgpt.com/share/6b203ac8-efb0-83ed-951c-1335d5d06831), Tour of Go (https://go.dev/tour), Effective Go (https://go.dev/doc/effective_go), Go stdlib docs (math, sync, strings, strconv, fmt)
// Reference links consulted to understand Go concepts and standard library functions:
//   https://go.dev/tour/moretypes/7 (Slices)
//   https://go.dev/tour/moretypes/8 (Slices are like references to arrays)
//   https://go.dev/tour/moretypes/15 (Appending to a slice)
//   https://go.dev/tour/concurrency/1 (Goroutines)
//   https://go.dev/doc/effective_go (Effective Go)
//   https://pkg.go.dev/math (math.Sqrt, math.Ceil)
//   https://pkg.go.dev/sync (sync.WaitGroup)
//   https://pkg.go.dev/strings (strings.Split, strings.TrimSpace)
//   https://pkg.go.dev/strconv (strconv.Atoi)
//   https://pkg.go.dev/fmt (fmt.Errorf)
// I used ChatGPT and the official Go documentation above as references to understand
// the assignment concepts, slice handling, goroutine synchronization, and error formatting.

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
//
// References: https://pkg.go.dev/math
// AI (ChatGPT): prompt "Explain how to implement the ChunkCount() function in Go. I am a beginner, so explain how to calculate the ceiling of the square root of a number and why the minimum number of chunks must be 4. Show a simple implementation and a few examples."
// Link: https://chatgpt.com/share/6b203ac8-efb0-83ed-951c-1335d5d06831
// Took reference from the math package docs and ChatGPT to understand ceil(sqrt(n)) and the minimum of 4 chunks.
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
// References: https://go.dev/tour/moretypes/7 , https://go.dev/doc/effective_go
// AI (ChatGPT): prompt "Teach me how to split a slice of integers into a given number of chunks in Go. Explain how to distribute elements evenly, why larger chunks should come first, and how to handle empty chunks. Show beginner-friendly code and examples."
// Link: https://chatgpt.com/share/6b203ac8-efb0-83ed-951c-1335d5d06831
// Took reference from Tour of Go and ChatGPT to understand distributing n/k elements with the first n%k chunks getting one extra element.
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
//
// References: https://go.dev/tour/moretypes/15
// AI (ChatGPT): prompt "Explain how to merge two already sorted integer slices into one sorted slice in Go. Teach me the two-pointer approach step by step. Make sure the original slices are not modified. Use a simple example and beginner-friendly code."
// Link: https://chatgpt.com/share/6b203ac8-efb0-83ed-951c-1335d5d06831
// Took reference from Tour of Go (append) and ChatGPT to understand the two-pointer merge without modifying inputs.
func MergeTwo(a, b []int) []int {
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
//
// References: https://go.dev/doc/effective_go
// AI (ChatGPT): prompt "Help me understand how to merge multiple sorted slices into one sorted slice in Go. Explain how to reuse the MergeTwo() function, handle empty chunks, and handle cases where there are no chunks. Show a simple implementation."
// Link: https://chatgpt.com/share/6b203ac8-efb0-83ed-951c-1335d5d06831
// Took reference from Effective Go and ChatGPT to understand reusing MergeTwo and handling empty/zero chunks; implemented pairwise merging below.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}
	if len(chunks) == 1 {
		out := make([]int, len(chunks[0]))
		copy(out, chunks[0])
		return out
	}

	current := chunks
	for len(current) > 1 {
		next := make([][]int, 0, (len(current)+1)/2)
		for i := 0; i < len(current); i += 2 {
			if i+1 < len(current) {
				next = append(next, MergeTwo(current[i], current[i+1]))
			} else {
				next = append(next, current[i])
			}
		}
		current = next
	}
	return current[0]
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
//
// References: https://go.dev/tour/concurrency/1 , https://pkg.go.dev/sync
// AI (ChatGPT): prompt "Teach me how goroutines work in Go using a practical example. I need to sort each chunk of a slice concurrently using one goroutine per chunk. Explain sync.WaitGroup, Add(), Done(), Wait(), and why we need to wait for every goroutine before continuing. Use simple code and explain every important line."
// Link: https://chatgpt.com/share/6b203ac8-efb0-83ed-951c-1335d5d06831
// Took reference from Go concurrency docs, pkg.go.dev/sync, and ChatGPT to understand goroutines and sync.WaitGroup.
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
//
// References: https://go.dev/tour/moretypes/8 , https://pkg.go.dev/builtin#copy
// Took reference from Tour of Go (slices share underlying arrays) to understand copying nums first so the caller's slice stays unchanged.
func ConcurrentSort(nums []int) []int {
	numsCopy := make([]int, len(nums))
	copy(numsCopy, nums)

	k := ChunkCount(len(numsCopy))
	chunks := SplitChunks(numsCopy, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
//
// References: https://pkg.go.dev/strings , https://pkg.go.dev/strconv , https://pkg.go.dev/fmt
// Took reference from Go standard library docs to understand strings.Split, strings.TrimSpace, strconv.Atoi, and fmt.Errorf.
func ParseNumbers(text string) ([]int, error) {
	lines := strings.Split(text, "\n")
	var nums []int
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		val, err := strconv.Atoi(trimmed)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, trimmed)
		}
		nums = append(nums, val)
	}
	return nums, nil
}
