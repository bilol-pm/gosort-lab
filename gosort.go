// Biloliddin Gulomov 251ADB096
// Resources used: Claude (claude.ai) - conversation link: https://claude.ai/share/5817b0af-716a-4e22-83cb-810d87c98419, Tour of Go
package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Biloliddin"
	StudentSurname = "Gulomov"
	StudentID      = "251ADB096"
)

// Grade 4: number of chunks = ceil(sqrt(n)), but never fewer than 4.
func ChunkCount(n int) int {
	c := int(math.Ceil(math.Sqrt(float64(n))))
	if c < 4 {
		return 4
	}
	return c
}

// Grade 5: split nums into exactly k chunks, original order,
// larger chunks first (sizes differ by at most 1).
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, 0, k)
	base := len(nums) / k
	extra := len(nums) % k
	start := 0
	for i := 0; i < k; i++ {
		size := base
		if i < extra {
			size++
		}
		chunks = append(chunks, nums[start:start+size])
		start += size
	}
	return chunks
}

// Grade 6: merge two sorted slices into a new sorted slice.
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

// Grade 7: merge any number of sorted chunks using MergeTwo.
func MergeAll(chunks [][]int) []int {
	res := []int{}
	for _, c := range chunks {
		res = MergeTwo(res, c)
	}
	return res
}

// Grade 8: sort every chunk in its own goroutine, wait for all of them.
// AI (Claude): prompt "how do I wait for several goroutines in Go" - I used the WaitGroup idea.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, c := range chunks {
		wg.Add(1)
		go func(chunk []int) {
			defer wg.Done()
			sortFn(chunk)
		}(c)
	}
	wg.Wait()
}

// Grade 9: split -> sort concurrently -> merge. nums must stay unchanged.
func ConcurrentSort(nums []int) []int {
	cp := make([]int, len(nums))
	copy(cp, nums) // chunks are sub-slices, so sort a copy, not nums
	chunks := SplitChunks(cp, ChunkCount(len(cp)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// Grade 10: one integer per line; blank lines skipped; error names the line.
func ParseNumbers(text string) ([]int, error) {
	nums := []int{}
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
