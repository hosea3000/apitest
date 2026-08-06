package apitest

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestRunDoesNotMutateBodyTemplates(t *testing.T) {
	var bodies []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		bodies = append(bodies, body["value"])
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	scene := Scene{
		Base: server.URL,
		Vars: map[string]string{"value": "first"},
		Steps: []Step{{
			Method: http.MethodPost,
			Path:   "/echo",
			Body:   map[string]interface{}{"value": "{{value}}"},
		}},
	}

	if result, err := Run(scene, RunOptions{}); err != nil || !result.Success {
		t.Fatalf("first run failed: result=%+v err=%v", result, err)
	}
	secondVars := map[string]string{"value": "second"}
	if result, err := Run(scene, RunOptions{Vars: &secondVars}); err != nil || !result.Success {
		t.Fatalf("second run failed: result=%+v err=%v", result, err)
	}

	if got, want := bodies, []string{"first", "second"}; len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("request bodies = %#v, want %#v", got, want)
	}
}

func TestRunRollsBackSavedVariablesOnStepFailure(t *testing.T) {
	var secondQuery string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/first":
			_, _ = w.Write([]byte(`{"token":"new-token"}`))
		case "/second":
			secondQuery = r.URL.RawQuery
			_, _ = w.Write([]byte(`{"ok":true}`))
		}
	}))
	defer server.Close()

	scene := Scene{
		Base: server.URL,
		Steps: []Step{
			{Path: "/first", Save: map[string]string{"token": "token"}, Expect: map[string]interface{}{"missing": "value"}},
			{Path: "/second", Query: map[string]string{"token": "{{token}}"}},
		},
	}

	result, err := Run(scene, RunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Success || len(result.Steps) != 2 || result.Steps[0].Passed {
		t.Fatalf("unexpected result: %+v", result)
	}
	parsed, err := url.ParseQuery(secondQuery)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := parsed.Get("token"), "{{token}}"; got != want {
		t.Fatalf("second step token = %q, want %q", got, want)
	}
}

func TestRunRendersExpectTemplates(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"url":"https://dev.example.test/sso/auth","kind":"auth"}`))
	}))
	defer server.Close()

	scene := Scene{
		Base: server.URL,
		Vars: map[string]string{
			"authUrlHost": "https://dev.example.test",
			"kind":        "auth",
		},
		Steps: []Step{{
			Path: "/auth",
			Expect: map[string]interface{}{
				"url":  map[string]interface{}{"contains": "{{authUrlHost}}"},
				"kind": "{{kind}}",
			},
		}},
	}

	result, err := Run(scene, RunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Success || len(result.Steps) != 1 || !result.Steps[0].Passed {
		t.Fatalf("result = %+v, want a passing expect-template step", result)
	}
}

func TestRunAppliesSceneAndStepHeaders(t *testing.T) {
	received := make(map[string]http.Header)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received[r.URL.Path] = r.Header.Clone()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	raw := "base: " + server.URL + `
vars:
  token: abc
headers:
  Authorization: "Bearer {{token}}"
  X-Region: global
steps:
  - name: inherited
    path: /inherited
  - name: overridden
    path: /overridden
    headers:
      x-region: local
      Content-Type: application/custom+json
  - name: removed
    path: /removed
    remove_headers:
      - authorization
`
	scene, err := ParseScene([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	result, err := Run(scene, RunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Success {
		t.Fatalf("result = %+v, want all requests to pass", result)
	}
	if got, want := result.Steps[0].Request.Headers.Get("Authorization"), "Bearer abc"; got != want {
		t.Fatalf("result Authorization = %q, want %q", got, want)
	}
	if got := result.Steps[2].Request.Headers.Get("Authorization"); got != "" {
		t.Fatalf("result removed Authorization = %q, want empty", got)
	}

	if got, want := received["/inherited"].Get("Authorization"), "Bearer abc"; got != want {
		t.Fatalf("inherited Authorization = %q, want %q", got, want)
	}
	if got, want := received["/inherited"].Get("X-Region"), "global"; got != want {
		t.Fatalf("inherited X-Region = %q, want %q", got, want)
	}
	if got, want := received["/overridden"].Get("X-Region"), "local"; got != want {
		t.Fatalf("overridden X-Region = %q, want %q", got, want)
	}
	if got, want := received["/overridden"].Get("Content-Type"), "application/custom+json"; got != want {
		t.Fatalf("overridden Content-Type = %q, want %q", got, want)
	}
	if got := received["/removed"].Get("Authorization"); got != "" {
		t.Fatalf("removed Authorization = %q, want empty", got)
	}
}

func TestRunRendersHeadersFromSavedVariables(t *testing.T) {
	var authorization string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/me" {
			authorization = r.Header.Get("Authorization")
			_, _ = w.Write([]byte(`{"ok":true}`))
			return
		}
		_, _ = w.Write([]byte(`{"token":"saved-token"}`))
	}))
	defer server.Close()

	raw := "base: " + server.URL + `
headers:
  Authorization: "Bearer {{token}}"
steps:
  - name: login
    path: /login
    save:
      token: token
  - name: current user
    path: /me
`
	scene, err := ParseScene([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	result, err := Run(scene, RunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Success {
		t.Fatalf("result = %+v, want all requests to pass", result)
	}
	if got, want := authorization, "Bearer saved-token"; got != want {
		t.Fatalf("saved Authorization = %q, want %q", got, want)
	}
}

func TestRunRejectsCaseInsensitiveDuplicateHeaders(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
	}))
	defer server.Close()

	raw := "base: " + server.URL + `
headers:
  Authorization: one
  authorization: two
steps:
  - path: /check
`
	scene, err := ParseScene([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	result, err := Run(scene, RunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Success || len(result.Steps) != 1 {
		t.Fatalf("result = %+v, want a failed step", result)
	}
	if len(result.Steps[0].Diagnostics) == 0 || !strings.Contains(result.Steps[0].Diagnostics[0], "duplicate header names") {
		t.Fatalf("diagnostics = %#v, want duplicate-header error", result.Steps[0].Diagnostics)
	}
	if calls != 0 {
		t.Fatalf("target calls = %d, want 0", calls)
	}
}

func TestRunUsesOrderedStepIndexes(t *testing.T) {
	var paths []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	scene := Scene{
		Base: server.URL,
		Steps: []Step{
			{Name: "first", Path: "/first"},
			{Name: "second", Path: "/second"},
			{Name: "third", Path: "/third"},
		},
	}
	result, err := Run(scene, RunOptions{StepIndexes: []int{3, 1, 2}})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Success || len(result.Steps) != 3 {
		t.Fatalf("result = %+v, want three passing steps", result)
	}
	if got, want := paths, []string{"/third", "/first", "/second"}; len(got) != len(want) || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Fatalf("request paths = %#v, want %#v", got, want)
	}
}

func TestRunRejectsDuplicateOrderedStepIndexesBeforeRequest(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
	}))
	defer server.Close()

	scene := Scene{Base: server.URL, Steps: []Step{{Path: "/check"}, {Path: "/again"}}}
	if _, err := Run(scene, RunOptions{StepIndexes: []int{2, 2}}); err == nil {
		t.Fatal("Run error = nil, want duplicate-step error")
	}
	if calls != 0 {
		t.Fatalf("target calls = %d, want 0", calls)
	}
}

func TestRunRejectsOutOfRangeOrderedStepIndexesBeforeRequest(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
	}))
	defer server.Close()

	scene := Scene{Base: server.URL, Steps: []Step{{Path: "/check"}}}
	if _, err := Run(scene, RunOptions{StepIndexes: []int{2}}); err == nil {
		t.Fatal("Run error = nil, want out-of-range error")
	}
	if calls != 0 {
		t.Fatalf("target calls = %d, want 0", calls)
	}
}

func TestRunUsesAllStepsForEmptyOrderedStepIndexes(t *testing.T) {
	var paths []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	scene := Scene{
		Base:  server.URL,
		Steps: []Step{{Path: "/first"}, {Path: "/second"}},
	}
	result, err := Run(scene, RunOptions{StepIndexes: []int{}})
	if err != nil || !result.Success {
		t.Fatalf("result = %+v, err=%v; want all steps to pass", result, err)
	}
	if got, want := paths, []string{"/first", "/second"}; len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("request paths = %#v, want %#v", got, want)
	}
}
