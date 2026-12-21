package sorting

// FILE GUIDE: Traces turn algorithm operations into the JSON animation frames shown in the browser.
// The comments are study notes; code paths and APIs remain unchanged.

import (
	"slices"
	"time"
)

// Step captures one state transition for the visualization.
// Struct tags such as `json:"action"` set names used by JavaScript.
// Indices identify the elements involved (e.g. compared, swapped, inserted).
type Step struct {
	Action  string `json:"action"`
	Values  []int  `json:"values"`
	Indices []int  `json:"indices"`
}

// Trace packages frames, operation counts, and runtime measurements.
// DurationNS is nanoseconds; it times a separate non-recording run.
type Trace struct {
	Steps       []Step `json:"steps"`
	Comparisons int    `json:"comparisons"`
	Swaps       int    `json:"swaps"`
	Shifts      int    `json:"shifts"`
	DurationNS  int64  `json:"duration_ns"`
}

// recordFunc is a function type used as an optional callback (dependency).
// The variadic '...int' accepts zero or more element indices; nil disables tracing.
type recordFunc func(action string, indices ...int)

// traceSort is a higher-order function: an algorithm function is passed in.
// It runs twice on independent slice clones: once for timing without recording,
// and once with recording so animation allocations do not skew the timing as much.
// Timing still includes normal runtime variability; this is not a formal benchmark.
func traceSort(
	numbers []int,
	algorithm func([]int, recordFunc) []int,
) Trace {
	// slices.Clone avoids mutating the caller's backing array. It is
	// particularly important because the sorting algorithms themselves sort in place.
	working := slices.Clone(numbers)
	trace := Trace{}
	// Measure execution time without recording overhead.
	// A second clone ensures both runs start with IDENTICAL values.
	// Without this, timing on a previously sorted array would be misleading.
	timedInput := slices.Clone(numbers)

	// time.Now / time.Since use Go's monotonic time measurement when available.
	// A duration measured here excludes the callback-based trace collection.
	started := time.Now()

	algorithm(timedInput, nil)

	trace.DurationNS = time.Since(started).Nanoseconds()

	// This closure captures 'trace' and 'working' from its enclosing function.
	// Every algorithm event updates counters and stores a snapshot.
	record := func(action string, indices ...int) {
		if action == "compare" {
			trace.Comparisons++
		}

		if action == "swap" {
			trace.Swaps++
		}

		if action == "shift" {
			trace.Shifts++
		}

		// Clone the working values on every event: storing just the slice reference
		// would let later mutations change previously recorded animation frames.
		step := Step{
			Action: action,
			Values: slices.Clone(working),
			// Also copy variadic indices; each frame must own its index data.
			Indices: append([]int{}, indices...),
		}

		trace.Steps = append(trace.Steps, step)
	}

	// Explicit boundary frames let the viewer show both original and final states.
	record("start")

	algorithm(working, record)

	record("done")

	return trace
}
