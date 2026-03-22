package firefox

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
)

// profilesDir returns the Firefox profiles root directory for the current OS.
func profilesDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}

	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "Firefox", "Profiles")
	case "linux":
		return filepath.Join(home, ".mozilla", "firefox")
	case "windows":
		return filepath.Join(home, "AppData", "Roaming", "Mozilla", "Firefox", "Profiles")
	default:
		return ""
	}
}

type sessionCandidate struct {
	path    string
	modTime int64 // unix timestamp
}

// findSessionFile locates the most recent Firefox session file across all profiles.
// Prefers the most recently modified file, checking recovery > sessionstore > previous.
func findSessionFile() (string, error) {
	root := profilesDir()
	if root == "" {
		return "", nil
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		return "", err
	}

	// Candidate file names in priority order.
	candidateNames := []string{
		"sessionstore-backups/recovery.jsonlz4",
		"sessionstore.jsonlz4",
		"sessionstore-backups/previous.jsonlz4",
	}

	var candidates []sessionCandidate

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		profileDir := filepath.Join(root, entry.Name())

		for _, name := range candidateNames {
			path := filepath.Join(profileDir, name)
			fi, err := os.Stat(path)
			if err != nil {
				continue
			}
			// Only consider files that are non-empty (>100 bytes; empty sessions are ~50 bytes).
			if fi.Size() < 100 {
				continue
			}
			candidates = append(candidates, sessionCandidate{
				path:    path,
				modTime: fi.ModTime().Unix(),
			})
		}
	}

	if len(candidates) == 0 {
		return "", nil
	}

	// Sort by modification time descending — most recent first.
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].modTime > candidates[j].modTime
	})

	return candidates[0].path, nil
}
