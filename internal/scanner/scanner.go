package scanner

import (
	"os"
	"path/filepath"
	"strings"
)

func Scan(dirs []string) ([]string, error) {
	if len(dirs) == 0 {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		dirs = []string{
			"/Applications",
			filepath.Join(home, "Applications"),
		}
	}

	seen := make(map[string]bool)
	var apps []string

	for _, dir := range dirs {
		info, err := os.Stat(dir)
		if err != nil {
			continue
		}
		if !info.IsDir() {
			continue
		}

		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			name := entry.Name()
			if !entry.IsDir() || !strings.HasSuffix(name, ".app") {
				if entry.IsDir() {
					innerApps, _ := scanSubdir(filepath.Join(dir, name), seen)
					apps = append(apps, innerApps...)
				}
				continue
			}

			fullPath := filepath.Join(dir, name)
			if seen[fullPath] {
				continue
			}
			seen[fullPath] = true
			apps = append(apps, fullPath)
		}
	}

	return apps, nil
}

func scanSubdir(dir string, seen map[string]bool) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var apps []string
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() || !strings.HasSuffix(name, ".app") {
			continue
		}
		fullPath := filepath.Join(dir, name)
		if seen[fullPath] {
			continue
		}
		seen[fullPath] = true
		apps = append(apps, fullPath)
	}
	return apps, nil
}

func FromAppBundles(paths []string) []string {
	var apps []string
	for _, p := range paths {
		info, err := os.Stat(p)
		if err != nil {
			continue
		}
		if info.IsDir() && strings.HasSuffix(p, ".app") {
			apps = append(apps, p)
		}
	}
	return apps
}
