package sorting

// FILE GUIDE: Quick sort partitions around a pivot, then recursively sorts both partitions.
// The comments are study notes; code paths and APIs remain unchanged.

// QuickSort sorts the supplied slice in place and returns it.
// The implementation picks the last element as each partition's pivot.
func QuickSort(numbers []int) []int {
	return quickSort(numbers, nil)
}

// TraceQuickSort runs quicksort through the shared tracing adapter.
// The adapter copies input before collecting animation frames.
func TraceQuickSort(numbers []int) Trace {
	return traceSort(numbers, quickSort)
}

// quickSort starts recursion across inclusive indices [0, len-1].
// For an empty slice, high=-1 and the recursive base case safely returns.
func quickSort(numbers []int, record recordFunc) []int {
	quickSortRange(numbers, 0, len(numbers)-1, record)
	return numbers
}

// quickSortRange is an in-place Lomuto-style partition and recursion.
// Average time O(n log n); worst-case O(n^2) if partitions are unbalanced.
// The call stack averages O(log n), worst-case O(n).
// Unlike the other two sorts here, this partitioning is not stable.
func quickSortRange(
	numbers []int,
	low int,
	high int,
	record recordFunc,
) {
	// Base case: a range of zero or one elements needs no sorting.
	// Crucial for ending recursion (and avoiding invalid pivot indexing).
	if low >= high {
		return
	}

	// The last element is the pivot. Simple and reproducible for a demo,
	// but already-sorted input may yield highly unbalanced partitions.
	pivot := numbers[high]
	// i marks the next slot for a value <= pivot. Elements to its left
	// are in the partition that will be recursively sorted first.
	i := low

	// j scans the range excluding the pivot at high; record the comparison
	// so the frontend can highlight both j and the pivot.
	for j := low; j < high; j++ {
		if record != nil {
			record("compare", j, high)
		}

		// A small value belongs in the left partition. If i != j we swap it
		// into place; either way, the left-partition boundary advances.
		if numbers[j] <= pivot {
			if i != j {
				numbers[i], numbers[j] =
					numbers[j], numbers[i]

				if record != nil {
					record("swap", i, j)
				}
			}

			i++
		}
	}

	// Place the pivot at its final sorted position, between the partitions.
	if i != high {
		numbers[i], numbers[high] =
			numbers[high], numbers[i]

		if record != nil {
			record("swap", i, high)
		}
	}

	// Recursion sorts only the elements left of the pivot.
	// The pivot itself is already final and must be excluded.
	quickSortRange(numbers, low, i-1, record)
	// Recursion sorts the right side. Both calls operate on the same slice
	// but on disjoint index ranges.
	quickSortRange(numbers, i+1, high, record)
}
