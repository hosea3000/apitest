package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunCLIRejectsStepWithScenarioDirectory(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := runCLI([]string{"-scene-dir", t.TempDir(), "-step", "1"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2; stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "-step") {
		t.Fatalf("stderr = %q, want step validation error", stderr.String())
	}
}

func TestRunCLIRejectsConflictingSceneInputs(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := runCLI([]string{"-scene", "scene.yml", "-scene-dir", t.TempDir()}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2; stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "usage: apitest") {
		t.Fatalf("stderr = %q, want usage output", stderr.String())
	}
}

func TestRunCLIRejectsEmptyScenarioDirectory(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := runCLI([]string{"-scene-dir", t.TempDir()}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("exit code = %d, want 1; stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "no scenario files") {
		t.Fatalf("stderr = %q, want empty-directory error", stderr.String())
	}
}

func TestRunCLIRunsDirectoryAndPrintsSuiteSummary(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer target.Close()

	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "smoke"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"smoke/b.yml", "smoke/a.yml"} {
		scene := "base: " + target.URL + "\nsteps:\n  - name: check\n    path: /check\n    status: 200\n    expect:\n      ok: true\n"
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(name)), []byte(scene), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	var stdout, stderr bytes.Buffer
	code := runCLI([]string{"-scene-dir", root}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	output := stdout.String()
	if strings.Index(output, "smoke/a.yml") > strings.Index(output, "smoke/b.yml") {
		t.Fatalf("output order = %q, want a before b", output)
	}
	if !strings.Contains(output, "Suite: 2 scenes, 2 passed, 0 failed") {
		t.Fatalf("output = %q, want suite summary", output)
	}
}

func TestRunCLIRejectsRemovedScenarioDirectoryFlag(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := runCLI([]string{"-scenario-dir", t.TempDir()}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2; stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "scenario-dir") {
		t.Fatalf("stderr = %q, want removed flag error", stderr.String())
	}
}

func TestRunCLIRejectsRemovedBaseFlag(t *testing.T) {
	root := t.TempDir()
	scenePath := filepath.Join(root, "scene.yml")
	if err := os.WriteFile(scenePath, []byte("base: http://127.0.0.1:1\nsteps: []\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := runCLI([]string{"-scene", scenePath, "-base", "http://127.0.0.1:8003"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2; stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "base") {
		t.Fatalf("stderr = %q, want removed flag error", stderr.String())
	}
}

func TestRunCLIRejectsSceneWithoutBaseBeforeRequest(t *testing.T) {
	calls := 0
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
	}))
	defer target.Close()

	root := t.TempDir()
	scenePath := filepath.Join(root, "scene.yml")
	if err := os.WriteFile(scenePath, []byte("steps:\n  - path: /check\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := runCLI([]string{"-scene", scenePath}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("exit code = %d, want 1; stderr=%s", code, stderr.String())
	}
	if calls != 0 {
		t.Fatalf("target calls = %d, want 0", calls)
	}
	if !strings.Contains(stderr.String(), "base url required") {
		t.Fatalf("stderr = %q, want missing base error", stderr.String())
	}
}

func TestRunCLIRejectsBaseFlagInWebMode(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := runCLI([]string{"-web", "-base", "http://127.0.0.1:8003", "-listen", "bad"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2; stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "base") {
		t.Fatalf("stderr = %q, want removed flag error", stderr.String())
	}
}
