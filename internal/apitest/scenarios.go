package apitest

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ScenarioFile identifies a scenario relative to its configured root.
type ScenarioFile struct {
	Path     string
	FullPath string
}

// DiscoverScenarioFiles recursively finds regular YAML files below root.
func DiscoverScenarioFiles(root string) ([]ScenarioFile, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve scenario dir: %w", err)
	}
	info, err := os.Stat(absRoot)
	if err != nil {
		return nil, fmt.Errorf("read scenario dir: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("scenario dir is not a directory: %s", root)
	}

	files := make([]ScenarioFile, 0)
	err = filepath.WalkDir(absRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == absRoot {
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		fileInfo, err := entry.Info()
		if err != nil {
			return err
		}
		if !fileInfo.Mode().IsRegular() || !IsScenarioFile(entry.Name()) {
			return nil
		}
		relative, err := filepath.Rel(absRoot, path)
		if err != nil {
			return err
		}
		files = append(files, ScenarioFile{
			Path:     filepath.ToSlash(relative),
			FullPath: path,
		})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("discover scenarios: %w", err)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files, nil
}

// ResolveScenarioPath maps a relative scenario path into root safely.
func ResolveScenarioPath(root, name string) (string, error) {
	if name == "" || name == "." || strings.ContainsAny(name, `\\`) || !IsScenarioFile(name) {
		return "", fmt.Errorf("invalid scenario path")
	}
	for _, part := range strings.Split(name, "/") {
		if part == "" || part == "." || part == ".." {
			return "", fmt.Errorf("invalid scenario path")
		}
	}
	relative := filepath.FromSlash(name)
	if filepath.IsAbs(relative) {
		return "", fmt.Errorf("invalid scenario path")
	}

	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("resolve scenario dir: %w", err)
	}
	path := filepath.Join(absRoot, relative)
	if err := ensureWithin(absRoot, path); err != nil {
		return "", err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return "", fmt.Errorf("read scenario: %w", err)
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("invalid scenario path")
	}

	realRoot, err := filepath.EvalSymlinks(absRoot)
	if err != nil {
		return "", fmt.Errorf("resolve scenario dir: %w", err)
	}
	realPath, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", fmt.Errorf("resolve scenario path: %w", err)
	}
	if err := ensureWithin(realRoot, realPath); err != nil {
		return "", err
	}
	return path, nil
}

func ensureWithin(root, path string) error {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return fmt.Errorf("resolve scenario path: %w", err)
	}
	if relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) || filepath.IsAbs(relative) {
		return fmt.Errorf("invalid scenario path")
	}
	return nil
}

// IsScenarioFile reports whether name has a supported scenario extension.
func IsScenarioFile(name string) bool {
	extension := strings.ToLower(filepath.Ext(name))
	return extension == ".yml" || extension == ".yaml"
}
