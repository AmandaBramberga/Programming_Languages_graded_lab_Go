// Amanda Laima Bramberga 251RDC071
// Resources used: Tour of Go (go.dev/tour); AI: Claude (Anthropic), link to the chat: https://claude.ai/share/6343ba98-f644-4437-bb47-5ec29117ba13

package main

import "math"

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Amanda"
	StudentSurname = "Bramberga"
	StudentID      = "251RDC071"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	// math.Sqrt needs a float64, so convert n first.
	// math.Ceil rounds up; int(...) converts back, because we must return an int.
	k := int(math.Ceil(math.Sqrt(float64(n))))
	// Never fewer than 4 chunks.
	return max(k, 4)
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k) // room for exactly k chunks
	base := len(nums) / k      // every chunk gets at least this many numbers
	extra := len(nums) % k     // numbers left over after giving each chunk "base"
	start := 0                 // where the next chunk begins in nums
	for i := 0; i < k; i++ {
		size := base
		// The leftover numbers go one each to the first "extra" chunks,
		// so the larger chunks come first.
		if i < extra {
			size++
		}
		// nums[start:start+size] does not copy; it is a view into nums.
		// That is why ConcurrentSort must copy nums before splitting.
		chunks[i] = nums[start : start+size]
		start += size // move forward to where the next chunk begins
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	// A brand-new slice, so a and b are never changed.
	// Length 0, but room for all the numbers, so append does not need to grow it.
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0 // one "finger" in a, one in b
	// While both slices still have numbers, take the smaller front number.
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] { // "<=": when equal, take from a first
			result = append(result, a[i])
			i++ // move only the finger we took from
		} else {
			result = append(result, b[j])
			j++
		}
	}
	// One slice is finished. The rest of the other is already sorted
	// and bigger than everything in result, so add it as it is.
	// One of these two is empty, and adding an empty slice does nothing.
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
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
