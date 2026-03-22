package safari

import "runtime"

// isMacOS returns whether we're running on macOS (Safari is macOS/iOS only).
func isMacOS() bool {
	return runtime.GOOS == "darwin"
}
