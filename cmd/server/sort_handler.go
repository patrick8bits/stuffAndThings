// Package main: HTTP adapter for the sorting demo. It validates untrusted JSON input,
// delegates computation to internal/sorting, and returns animation traces.
//
// Interview map: look for comments identifying the HTTP contract, Go language
// features, concurrency decisions, error handling, and test assertions.
package main

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/patrick8bits/stuffAndThings/internal/sorting"
)

// SortRequest models the incoming JSON object. The json struct tag maps the
// Go field Numbers to the lowercase JSON property "numbers".
type SortRequest struct {
	Numbers []int `json:"numbers"`
}

// SortResponse contains all three algorithms' traces. Each Trace includes
// steps/metrics that JavaScript can animate or compare.
type SortResponse struct {
	Bubble    sorting.Trace `json:"bubble"`
	Insertion sorting.Trace `json:"insertion"`
	Quick     sorting.Trace `json:"quick"`
}

// sortHandler accepts POST /api/sort and returns a JSON comparison of Bubble,
// Insertion, and Quick Sort. w is the HTTP response writer; r is the request.
func sortHandler(w http.ResponseWriter, r *http.Request) {

	// Method guard enforces the public API contract before parsing or
	// performing work. HTTP 405 and Allow help clients correct their requests.
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "Method not allowed",
			http.StatusMethodNotAllowed)
		return
	}

	// Limit the incoming request size.
	// MaxBytesReader caps the body at 4096 bytes to prevent oversized input from
	// consuming unbounded memory. This is a request safety limit, not array validation.
	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	var request SortRequest

	// Decoder streams JSON from io.Reader without first loading the entire body.
	// Malformed JSON yields HTTP 400 rather than an internal server error.
	decoder := json.NewDecoder(r.Body)

	if err := decoder.Decode(&request); err != nil {
		http.Error(w, "Invalid JSON",
			http.StatusBadRequest)
		return
	}

	// Decode a second time: io.EOF means there is no second JSON value. This
	// rejects payloads like {"numbers":[1,2]} {} that would otherwise be accepted.
	if decoder.Decode(&struct{}{}) != io.EOF {
		http.Error(w, "Unexpected request data",
			http.StatusBadRequest)
		return
	}

	// Validate the number of elements.
	// The demo expects 2..64 elements; this bounds the output trace size and
	// keeps the browser visualization manageable, particularly for O(n^2) sorts.
	if len(request.Numbers) < 2 ||
		len(request.Numbers) > 64 {
		http.Error(w, "Provide between 2 and 64 numbers",
			http.StatusBadRequest)
		return
	}

	// Limit values to our visualization range.
	// range iterates over each supplied integer. The 1..100 bound matches the
	// visualizer bar heights and is separate from checking the slice length.
	for _, number := range request.Numbers {
		if number < 1 || number > 100 {
			http.Error(w, "Numbers must be between 1 and 100",
				http.StatusBadRequest)
			return
		}
	}

	// The three sorting functions receive the same logical input; they return
	// independent traces so we can compare behavior step by step.
	response := SortResponse{
		Bubble:    sorting.TraceBubbleSort(request.Numbers),
		Insertion: sorting.TraceInsertionSort(request.Numbers),
		Quick:     sorting.TraceQuickSort(request.Numbers),
	}

	w.Header().Set("Content-Type", "application/json")

	// Encoder serializes Go structs using their json tags and writes the response.
	// The existing code does not check a late write/encoding error.
	json.NewEncoder(w).Encode(response)
}
