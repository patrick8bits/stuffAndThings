package sorting

// FILE GUIDE: Bubble sort repeatedly compares adjacent items, pushing large values rightward.
// The comments are study notes; code paths and APIs remain unchanged.

// BubbleSort is the public, non-tracing entry point.
// The []int argument is a slice: the caller's underlying array is modified in place.
// Returns the same slice after ascending-order sorting (not an allocated copy).
func BubbleSort(numbers []int) []int {
	return bubbleSort(numbers, nil)
}

// TraceBubbleSort wraps the same algorithm with a callback that records frames.
// traceSort clones the input, so this traced variant does NOT modify its caller's slice.
func TraceBubbleSort(numbers []int) Trace {
	return traceSort(numbers, bubbleSort)
}

// bubbleSort is the shared implementation for traced and untraced operation.
// Time: O(n^2) in the worst and current best cases (no early-exit flag).
// Extra algorithmic memory: O(1), excluding optional trace snapshots.
func bubbleSort(numbers []int, record recordFunc) []int {
	n := len(numbers)

	// Each outer pass settles one more of the largest values at the right end.
	// The final i elements are already in their final positions.
	for i := 0; i < n-1; i++ {
		// Only compare the still-unsorted prefix. j+1 remains in bounds.
		// Nested loops explain the quadratic comparison count.
		for j := 0; j < n-i-1; j++ {

			// A nil record callback means normal sorting with no visualization overhead.
			// When present, this callback captures the comparison before any swap.
			if record != nil {
				record("compare", j, j+1)
			}

			// Strict > keeps equal values in their original relative order: stable sort.
			// Go's multi-assignment swaps the two slice elements without a temp variable.
			if numbers[j] > numbers[j+1] {
				numbers[j], numbers[j+1] =
					numbers[j+1], numbers[j]

				if record != nil {
					record("swap", j, j+1)
				}
			}
		}
	}

	return numbers
}
