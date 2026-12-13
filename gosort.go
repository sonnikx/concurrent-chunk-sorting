// Shokhrukh Abdukhusenov 251ADB095
// Resources used: <every AI tool, website and book you used; details in comments where you used them>
// Resources used:go by example (https://gobyexample.com/)to do the exercise 5,for go code examples  
// Resources used:Official go documentation(https://go.dev/doc/)to do exercise 6, for programmiing explanation
// Resources used:geeksforgeeks(https://www.geeksforgeeks.org/)to do exercise 8,for programming explanations
// Resources used:tutorialsooint(https://www.tutorialspoint.com/go/)to do exercise 10,for go programming examples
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
	StudentName    = "Shokhrukh"
	StudentSurname = "Abdukhusenov"
	StudentID      = "251ADB095"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	if n <= 16 {
		return 4
	}
	return int(math.Ceil(math.Sqrt(float64(n))))
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	if k < 1 {
		return nil
	}

	chunks := make([][]int, k)
	base := len(nums) / k
	extra := len(nums) % k
	start := 0

	for i := 0; i < k; i++ {
		size := base
		if i < extra {
			size++
		}

		chunks[i] = make([]int, size)
		copy(chunks[i], nums[start:start+size])
		start += size
	}

	return chunks
}

// Resources used:go by example (https://gobyexample.com/)for go code examples

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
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

// Resources used:Official go documentation(https://go.dev/doc/)for programming explanation
// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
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
// Resources used:geeksforgeeks(https://www.geeksforgeeks.org/) for programming explanations
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	k := ChunkCount(len(nums))
	chunks := SplitChunks(nums, k)

	SortChunks(chunks, SortChunk)

	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	lines := strings.Split(text, "\n")
	numbers := make([]int, 0)

	for i, line := range lines {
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

// Resources used:tutorialsooint(https://www.tutorialspoint.com/go/)for go programming examples
