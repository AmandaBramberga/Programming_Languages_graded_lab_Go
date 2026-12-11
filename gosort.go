// Amanda Laima Bramberga 251RDC071
// Resources used: Tour of Go (go.dev/tour); AI: Claude (Anthropic), link to the chat: https://claude.ai/share/6343ba98-f644-4437-bb47-5ec29117ba13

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
	StudentName    = "Amanda"
	StudentSurname = "Bramberga"
	StudentID      = "251RDC071"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
//
// AI (Claude): prompt "I have this graded lab in Go language, which i need to complete. Do not give me the whole code, but guide me through, so i learn and understand. I am working on vs code which is connected to github when i push ccommits. So the repository is made already. I wanna now start with ChunkCount, so give me the idea of how to do that." Link: https://claude.ai/share/6343ba98-f644-4437-bb47-5ec29117ba13
// I used the idea of math.Sqrt + math.Ceil version that Claude suggested.
func ChunkCount(n int) int {
	// math.Sqrt needs a float64, so convert n first.
	// math.Ceil rounds up; int(...) converts back, because we must return an int.
	k := int(math.Ceil(math.Sqrt(float64(n))))
	// Never fewer than 4 chunks.
	return max(k, 4)
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
//
// AI (Claude): prompt "how to SplitChunks, give the idea" Link: https://claude.ai/share/6343ba98-f644-4437-bb47-5ec29117ba13
// I used the idea; I checked it with n=7, k=3 by hand (3, 2, 2).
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
//
// AI (Claude): prompt "how to do function MergeTwo?" Link: https://claude.ai/share/6343ba98-f644-4437-bb47-5ec29117ba13
// I used the idea of the two-index merge.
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
//
// AI (Claude): prompt "how does MergeAll function look like, give the idea" Link: https://claude.ai/share/6343ba98-f644-4437-bb47-5ec29117ba13
// I used the idea of merging in pairs.
func MergeAll(chunks [][]int) []int {
	// No chunks at all: return an empty slice.
	if len(chunks) == 0 {
		return []int{}
	}
	// Merge in pairs, like a tournament, until only one chunk is left.
	// Each round copies every number once, and the number of chunks halves,
	// so this is much faster than adding the chunks one by one.
	for len(chunks) > 1 {
		next := [][]int{} // this round's results
		for i := 0; i < len(chunks); i += 2 {
			if i+1 < len(chunks) {
				// A pair exists: merge the two chunks.
				next = append(next, MergeTwo(chunks[i], chunks[i+1]))
			} else {
				// Odd number of chunks: the last one waits for the next round.
				next = append(next, chunks[i])
			}
		}
		chunks = next // the next round works on the merged chunks
	}
	// One chunk is left. MergeTwo with an empty slice makes a new copy,
	// so the result never shares memory with an input chunk.
	return MergeTwo(chunks[0], nil)
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
//
// AI (Claude): prompt "how to do SortChunks function" Link: https://claude.ai/share/6343ba98-f644-4437-bb47-5ec29117ba13
// WaitGroup pattern from section 6 of the lab.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	// WaitGroup counts the goroutines that are not finished yet
	// (pattern from section 6 of the lab).
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1) // +1 BEFORE starting, so Wait cannot return too early
		// Each chunk gets its own goroutine, so all chunks are sorted at the same time.
		// The chunk is passed as a parameter, so it is clear which chunk each goroutine owns.
		go func(c []int) {
			defer wg.Done() // -1 when this goroutine is finished, even if something goes wrong
			sortFn(c)       // sorts this chunk in place
		}(chunk)
	}
	// Wait only once, after ALL goroutines are started.
	// Waiting inside the loop would sort the chunks one after another.
	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
//
// AI (Claude): prompt "idea of ConcurrentSort" Link: https://claude.ai/share/6343ba98-f644-4437-bb47-5ec29117ba13
// I used the idea of how this function puts everything together.
func ConcurrentSort(nums []int) []int {
	// Chunks are views into the same memory, and SortChunk sorts in place.
	// So we copy nums first; sorting the chunks then changes only the copy.
	work := make([]int, len(nums)) // new slice, same length
	copy(work, nums)               // copy(destination, source)

	k := ChunkCount(len(work))     // how many chunks
	chunks := SplitChunks(work, k) // split the copy, not nums
	// SortChunk without () passes the function itself; SortChunks calls it later.
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks) // one sorted slice
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
//
// AI (Claude): prompt "how to ParseNumbers" Link: https://claude.ai/share/6343ba98-f644-4437-bb47-5ec29117ba13
// I used the idea of how to do ParseNumbers.
func ParseNumbers(text string) ([]int, error) {
	nums := []int{}                    // start with an empty result
	lines := strings.Split(text, "\n") // cut the text into lines
	for i, line := range lines {
		// TrimSpace removes spaces, tabs and the "\r" from Windows line ends.
		line = strings.TrimSpace(line)
		if line == "" {
			continue // skip blank lines (they still have an index, so they are counted)
		}
		// Atoi turns text into an int; it also accepts signs like -7 and +5.
		n, err := strconv.Atoi(line)
		if err != nil {
			// i starts at 0, but lines are counted from 1, so use i+1.
			// %q puts quotes around the text.
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		nums = append(nums, n)
	}
	return nums, nil // nil error means "no error"
}
