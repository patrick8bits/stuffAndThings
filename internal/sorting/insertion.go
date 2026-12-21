package sorting

// FILE GUIDE: Insertion sort builds a sorted prefix by shifting larger elements to the right.
// The comments are study notes; code paths and APIs remain unchanged.

// InsertionSort sorts the original []int slice in place.
// Like bubble sort, the ordinary variant supplies nil for the trace callback.
func InsertionSort(numbers []int) []int {
	return insertionSort(numbers, nil)
}

// TraceInsertionSort records comparisons, shifts, insertions, and array snapshots.
// The wrapper's cloned working slice keeps the caller's input untouched.
func TraceInsertionSort(numbers []int) Trace {
	return traceSort(numbers, insertionSort)
}

// insertionSort performs O(n^2) work in the worst case but O(n) on
// already-sorted input. It uses O(1) extra algorithmic storage.
// This is stable because equal elements are not shifted past each other.
func insertionSort(numbers []int, record recordFunc) []int {
	// Invariant: numbers[0:i] is sorted before each iteration.
	// Start at 1: a single-element prefix is already sorted.
	for i := 1; i < len(numbers); i++ {
		// Save the current value before shifting anything; otherwise shifts would
		// overwrite the value we ultimately want to insert.
		key := numbers[i]
		j := i - 1

		// Walk backward through the sorted prefix, stopping at its beginning
		// or when the correct insertion position has been reached.
		for j >= 0 {
			if record != nil {
				record("compare", j)
			}

			// Using <= stops on equal keys and preserves their original order.
			if numbers[j] <= key {
				break
			}

			// Shift the larger element one slot right to make room for key.
			// This is a move rather than a swap, so the tracer records 'shift'.
			numbers[j+1] = numbers[j]

			if record != nil {
				record("shift", j, j+1)
			}

			j--
		}

		// When the loop stops, j+1 is the new key's correct position.
		// If every preceding element was larger, j == -1 and the key goes at 0.
		numbers[j+1] = key

		if record != nil {
			record("insert", j+1)
		}
	}

	return numbers
}
