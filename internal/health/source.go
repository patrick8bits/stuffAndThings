package health

// FILE GUIDE: Embed the actual health implementation for the browser source viewer.
// The comments are study notes; code paths and APIs remain unchanged.

import "embed"

// go:embed is a compiler directive, not a runtime filesystem lookup.
// Keep it adjacent to its embed.FS variable. Rebuild to publish new comments.
//
//go:embed monitor.go simulator.go sequential.go concurrent.go
var sourceFiles embed.FS

// Source retrieves one of four approved Go files, returning ok=false otherwise.
// The allowlist prevents arbitrary paths being requested through the HTTP API.
func Source(component string) (string, bool) {
	switch component {
	case "monitor", "simulator", "sequential", "concurrent":
		data, err := sourceFiles.ReadFile(component + ".go")

		if err != nil {
			return "", false
		}

		return string(data), true

	default:
		return "", false
	}
}
