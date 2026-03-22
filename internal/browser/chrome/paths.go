package chrome

import (
	"os"
	"path/filepath"
	"runtime"
)

// profileDir returns the default Chrome profile directory for the current OS.
func profileDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}

	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "Google", "Chrome", "Default")
	case "linux":
		return filepath.Join(home, ".config", "google-chrome", "Default")
	case "windows":
		return filepath.Join(home, "AppData", "Local", "Google", "Chrome", "User Data", "Default")
	default:
		return ""
	}
}

// sessionsDir returns the directory containing Chrome session files.
func sessionsDir() string {
	pd := profileDir()
	if pd == "" {
		return ""
	}
	return filepath.Join(pd, "Sessions")
}

// currentSessionPath returns the path to Chrome's current session file.
// Chrome stores the active session in files named "Session_*" or "Tabs_*".
func findSessionFiles() ([]string, error) {
	dir := sessionsDir()
	if dir == "" {
		return nil, nil
	}

	// Look for Tabs_ files first (newer Chrome), then Session_ files
	patterns := []string{
		filepath.Join(dir, "Tabs_*"),
		filepath.Join(dir, "Session_*"),
	}

	var files []string
	for _, pattern := range patterns {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			continue
		}
		files = append(files, matches...)
	}

	return files, nil
}
