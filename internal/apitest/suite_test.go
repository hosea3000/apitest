package apitest

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestRunDirectoryRunsSortedScenariosWithIndependentVariables(t *testing.T) {
	var received []string
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received = append(received, r.URL.Query().Get("value"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"value":"` + r.URL.Query().Get("value") + `"}`))
	}))
	defer target.Close()

	root := t.TempDir()
	writeScene(t, root, "b.yml", "b")
	writeScene(t, root, "a.yml", "a")

	result, err := RunDirectory(root, RunOptions{Base: target.URL})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Success || result.Total != 2 || result.Passed != 2 || result.Failed != 0 {
		t.Fatalf("result = %+v, want two passing scenarios", result)
	}
	paths := []string{result.Scenarios[0].Path, result.Scenarios[1].Path}
	if want := []string{"a.yml", "b.yml"}; !reflect.DeepEqual(paths, want) {
		t.Fatalf("paths = %#v, want %#v", paths, want)
	}
	if want := []string{"a", "b"}; !reflect.DeepEqual(received, want) {
		t.Fatalf("received values = %#v, want %#v", received, want)
	}
}

func TestRunDirectoryContinuesAfterParseFailure(t *testing.T) {
	var calls int
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"value":"ok"}`))
	}))
	defer target.Close()

	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a-bad.yml"), []byte("steps: [\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	writeSceneWithBody(t, root, "b-good.yml", target.URL, "ok")

	result, err := RunDirectory(root, RunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Success || result.Total != 2 || result.Passed != 1 || result.Failed != 1 {
		t.Fatalf("result = %+v, want one failed and one passing scenario", result)
	}
	if calls != 1 {
		t.Fatalf("target calls = %d, want 1", calls)
	}
	if result.Scenarios[0].Error == "" {
		t.Fatal("bad scenario error is empty")
	}
}

func writeScene(t *testing.T, root, name, value string) {
	t.Helper()
	writeSceneWithBody(t, root, name, "http://127.0.0.1:1", value)
}

func writeSceneWithBody(t *testing.T, root, name, base, value string) {
	t.Helper()
	scene := "base: " + base + "\nvars:\n  value: " + value + "\nsteps:\n  - name: echo\n    path: /echo\n    query:\n      value: \"{{value}}\"\n    status: 200\n    expect:\n      value: \"{{value}}\"\n"
	if err := os.WriteFile(filepath.Join(root, name), []byte(scene), 0o600); err != nil {
		t.Fatal(err)
	}
}
