package apitest

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestDiscoverScenarioFilesRecursesAndSorts(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "smoke", "nested"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		"z.yml",
		"smoke/nested/a.yaml",
		"smoke/middle.yml",
		"README.md",
	} {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.WriteFile(path, []byte("steps: []\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(root, "z.yml"), filepath.Join(root, "linked.yml")); err != nil {
		t.Fatal(err)
	}

	files, err := DiscoverScenarioFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	paths := make([]string, 0, len(files))
	for _, file := range files {
		paths = append(paths, file.Path)
	}

	want := []string{"smoke/middle.yml", "smoke/nested/a.yaml", "z.yml"}
	if !reflect.DeepEqual(paths, want) {
		t.Fatalf("paths = %#v, want %#v", paths, want)
	}
}

func TestResolveScenarioPathRejectsTraversalAndOutsideSymlink(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "nested"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "nested", "case.yml"), []byte("steps: []\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside.yml")
	if err := os.WriteFile(outside, []byte("steps: []\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "outside.yml")); err != nil {
		t.Fatal(err)
	}

	path, err := ResolveScenarioPath(root, "nested/case.yml")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(root, "nested", "case.yml"); path != want {
		t.Fatalf("path = %q, want %q", path, want)
	}

	for _, name := range []string{"../outside.yml", "nested/../../outside.yml", "outside.yml", "nested\\case.yml", "/tmp/case.yml"} {
		if _, err := ResolveScenarioPath(root, name); err == nil {
			t.Fatalf("ResolveScenarioPath(%q) succeeded, want error", name)
		}
	}
}
