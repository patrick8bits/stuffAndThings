package sorting

// FILE GUIDE: Trace tests verify operation counters, snapshots, and original-input isolation.
// The comments are study notes; code paths and APIs remain unchanged.

import (
	"slices"
	"testing"
)

// TestTraceBubbleSort checks a tiny input with hand-checkable events.
// Use this example in an interview to explain why traces include comparisons
// AND swaps, as well as explicit start/done frames.
func TestTraceBubbleSort(t *testing.T) {
	numbers := []int{3, 1, 2}

	trace := TraceBubbleSort(numbers)
	t.Logf("Execution time: %d ns", trace.DurationNS)

	if trace.Comparisons != 3 {
		t.Errorf("Expected 3 comparisons, got %d",
			trace.Comparisons)
	}

	if trace.Swaps != 2 {
		t.Errorf("Expected 2 swaps, got %d",
			trace.Swaps)
	}

	// For [3,1,2]: start + 3 compares + 2 swaps + done = 7 frames.
	if len(trace.Steps) != 7 {
		t.Fatalf("Expected 7 steps, got %d",
			len(trace.Steps))
	}

	first := trace.Steps[0].Values
	last := trace.Steps[len(trace.Steps)-1].Values

	if !slices.Equal(first, []int{3, 1, 2}) {
		t.Errorf("Incorrect initial frame: %v", first)
	}

	if !slices.Equal(last, []int{1, 2, 3}) {
		t.Errorf("Incorrect final frame: %v", last)
	}

	// The tracing wrapper must not change the user's original slice.
	if !slices.Equal(numbers, []int{3, 1, 2}) {
		t.Error("Original input was modified")
	}
}

// TestRemainingTraces verifies operation counts for insertion and quick sort.
// These expectations also help catch accidental changes to what each callback
// considers a 'comparison', 'swap', or 'shift'.
func TestRemainingTraces(t *testing.T) {
	tests := []struct {
		name        string
		sort        func([]int) Trace
		comparisons int
		swaps       int
		shifts      int
	}{
		{"InsertionSort", TraceInsertionSort, 3, 0, 2},
		{"QuickSort", TraceQuickSort, 2, 2, 0},
	}

	// t.Run gives each named algorithm its own isolated test subcase.
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			numbers := []int{3, 1, 2}
			trace := tt.sort(numbers)

			if trace.Comparisons != tt.comparisons {
				t.Errorf("Expected %d comparisons, got %d",
					tt.comparisons, trace.Comparisons)
			}

			if trace.Swaps != tt.swaps {
				t.Errorf("Expected %d swaps, got %d",
					tt.swaps, trace.Swaps)
			}

			if trace.Shifts != tt.shifts {
				t.Errorf("Expected %d shifts, got %d",
					tt.shifts, trace.Shifts)
			}

			last := trace.Steps[len(trace.Steps)-1].Values

			if !slices.Equal(last, []int{1, 2, 3}) {
				t.Errorf("Incorrect final frame: %v", last)
			}

			if !slices.Equal(numbers, []int{3, 1, 2}) {
				t.Error("Original input was modified")
			}
		})
	}
}
