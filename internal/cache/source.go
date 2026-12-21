package cache

// FILE GUIDE: The cache source viewer uses embedded source text, not runtime files.
// The comments are study notes; code paths and APIs remain unchanged.

import "embed"

// Keep //go:embed directly above var sourceFiles: this is compiler syntax.
// The compiled binary includes the current file bytes (including comments);
// a Docker rebuild/redeploy is needed after changing these source files.
//
//go:embed lru.go origin.go service.go workload.go
var sourceFiles embed.FS

// Source returns the embedded Go source for an allowed component.
// Source implements a strict allowlist for file lookup by component name.
// The bool reports whether a valid source was found to the HTTP handler.
func Source(component string) (string, bool) {
	switch component {
	case "lru", "origin", "service", "workload":
		data, err := sourceFiles.ReadFile(component + ".go")

		if err != nil {
			return "", false
		}

		return string(data), true

	default:
		return "", false
	}
}
