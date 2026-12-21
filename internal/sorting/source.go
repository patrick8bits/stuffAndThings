package sorting

// FILE GUIDE: Embedded source is served to the website source-code viewer.
// The comments are study notes; code paths and APIs remain unchanged.

import "embed"

// This directive MUST remain immediately associated with the following var.
// At build time, the Go compiler embeds these actual .go file bytes,
// including comments, into the binary. Rebuild/redeploy to see new comments.
//
//go:embed bubble.go insertion.go quick.go
var sourceFiles embed.FS

// Source returns (file text, found) for an explicit allowlist of algorithms.
// The bool lets HTTP handlers return 404 without exposing arbitrary filesystem paths.
func Source(algorithm string) (string, bool) {
	switch algorithm {
	case "bubble", "insertion", "quick":
		// ReadFile retrieves the embedded copy, not a file from disk at runtime.
		data, err := sourceFiles.ReadFile(algorithm + ".go")

		if err != nil {
			return "", false
		}

		return string(data), true

	default:
		return "", false
	}
}
