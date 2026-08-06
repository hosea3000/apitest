package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hosea3000/apitest/internal/apitest"
)

func TestWebListsOnlyScenarioFilesAndRejectsTraversal(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "case.yml"), []byte("steps: []\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("ignore"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "nested"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "nested", "case.yaml"), []byte("steps: []\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	handler := newWebHandler(dir)
	listResponse := httptest.NewRecorder()
	handler.ServeHTTP(listResponse, httptest.NewRequest(http.MethodGet, "/api/scenarios", nil))
	if listResponse.Code != http.StatusOK {
		t.Fatalf("list status = %d, want 200", listResponse.Code)
	}
	var listed struct {
		Scenarios []string `json:"scenarios"`
	}
	if err := json.Unmarshal(listResponse.Body.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	want := []string{"case.yml", "nested/case.yaml"}
	if len(listed.Scenarios) != len(want) || listed.Scenarios[0] != want[0] || listed.Scenarios[1] != want[1] {
		t.Fatalf("scenarios = %#v, want %#v", listed.Scenarios, want)
	}

	traversalResponse := httptest.NewRecorder()
	handler.ServeHTTP(traversalResponse, httptest.NewRequest(http.MethodGet, "/api/scenarios/%2e%2e%2fnotes.txt", nil))
	if traversalResponse.Code < 400 || traversalResponse.Code >= 500 {
		t.Fatalf("traversal status = %d, want 4xx", traversalResponse.Code)
	}
}

func TestWebReadsAndRunsNestedScenario(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer target.Close()

	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "smoke"), 0o700); err != nil {
		t.Fatal(err)
	}
	scene := "base: http://127.0.0.1:1\nsteps:\n  - name: nested\n    path: /check\n    status: 200\n    expect:\n      ok: true\n"
	if err := os.WriteFile(filepath.Join(dir, "smoke", "case.yml"), []byte(scene), 0o600); err != nil {
		t.Fatal(err)
	}

	handler := newWebHandler(dir)
	detailResponse := httptest.NewRecorder()
	handler.ServeHTTP(detailResponse, httptest.NewRequest(http.MethodGet, "/api/scenarios/smoke%2Fcase.yml", nil))
	if detailResponse.Code != http.StatusOK {
		t.Fatalf("detail status = %d, body=%s", detailResponse.Code, detailResponse.Body.String())
	}

	runResponse := httptest.NewRecorder()
	body := []byte(`{"scene":"smoke/case.yml","base":"` + target.URL + `"}`)
	handler.ServeHTTP(runResponse, httptest.NewRequest(http.MethodPost, "/api/run", bytesReader(body)))
	if runResponse.Code != http.StatusOK {
		t.Fatalf("run status = %d, body=%s", runResponse.Code, runResponse.Body.String())
	}
	var result apitest.RunResult
	if err := json.Unmarshal(runResponse.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if !result.Success || result.Total != 1 || result.Passed != 1 {
		t.Fatalf("result = %+v, want one passing nested step", result)
	}
}

func TestWebRunUsesOverridesAndReturnsStructuredResult(t *testing.T) {
	var receivedValue string
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedValue = r.URL.Query().Get("value")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"value":"overridden"}`))
	}))
	defer target.Close()

	dir := t.TempDir()
	scene := "base: http://127.0.0.1:1\nvars:\n  value: initial\nsteps:\n  - name: echo\n    path: /echo\n    query:\n      value: \"{{value}}\"\n    status: 200\n    expect:\n      value: overridden\n"
	scenePath := filepath.Join(dir, "case.yml")
	if err := os.WriteFile(scenePath, []byte(scene), 0o600); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(scenePath)
	if err != nil {
		t.Fatal(err)
	}

	handler := newWebHandler(dir)
	body := []byte(`{"scene":"case.yml","base":"` + target.URL + `","vars":{"value":"overridden"}}`)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/run", bytesReader(body)))
	if response.Code != http.StatusOK {
		t.Fatalf("run status = %d, body=%s", response.Code, response.Body.String())
	}
	var result apitest.RunResult
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if !result.Success || result.Total != 1 || result.Passed != 1 || result.Failed != 0 {
		t.Fatalf("result = %+v, want one passing step", result)
	}
	if result.Steps[0].Name != "echo" {
		t.Fatalf("step name = %q, want echo", result.Steps[0].Name)
	}
	if receivedValue != "overridden" {
		t.Fatalf("target received value = %q, want overridden", receivedValue)
	}
	updated, err := os.ReadFile(scenePath)
	if err != nil {
		t.Fatal(err)
	}
	if string(updated) != string(original) {
		t.Fatal("scenario file changed after Web run")
	}
}

func TestWebRunContinuesAfterFailureAndSupportsStepSelection(t *testing.T) {
	failCalls := 0
	passCalls := 0
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/fail":
			failCalls++
			_, _ = w.Write([]byte(`{"ok":false}`))
		case "/pass":
			passCalls++
			_, _ = w.Write([]byte(`{"ok":true}`))
		}
	}))
	defer target.Close()

	dir := t.TempDir()
	scene := "base: " + target.URL + "\nsteps:\n  - name: failure\n    path: /fail\n    expect:\n      ok: true\n  - name: success\n    path: /pass\n    expect:\n      ok: true\n"
	if err := os.WriteFile(filepath.Join(dir, "case.yml"), []byte(scene), 0o600); err != nil {
		t.Fatal(err)
	}
	handler := newWebHandler(dir)

	allResponse := httptest.NewRecorder()
	handler.ServeHTTP(allResponse, httptest.NewRequest(http.MethodPost, "/api/run", bytesReader([]byte(`{"scene":"case.yml"}`))))
	if allResponse.Code != http.StatusOK {
		t.Fatalf("all run status = %d, body=%s", allResponse.Code, allResponse.Body.String())
	}
	var allResult apitest.RunResult
	if err := json.Unmarshal(allResponse.Body.Bytes(), &allResult); err != nil {
		t.Fatal(err)
	}
	if allResult.Success || allResult.Total != 2 || allResult.Passed != 1 || allResult.Failed != 1 || len(allResult.Steps[0].Diagnostics) == 0 {
		t.Fatalf("all result = %+v, want one failure and one continued success", allResult)
	}
	if failCalls != 1 || passCalls != 1 {
		t.Fatalf("calls after full run = fail:%d pass:%d, want 1/1", failCalls, passCalls)
	}

	failCalls, passCalls = 0, 0
	selectedResponse := httptest.NewRecorder()
	handler.ServeHTTP(selectedResponse, httptest.NewRequest(http.MethodPost, "/api/run", bytesReader([]byte(`{"scene":"case.yml","step":"2"}`))))
	if selectedResponse.Code != http.StatusOK {
		t.Fatalf("selected run status = %d, body=%s", selectedResponse.Code, selectedResponse.Body.String())
	}
	var selectedResult apitest.RunResult
	if err := json.Unmarshal(selectedResponse.Body.Bytes(), &selectedResult); err != nil {
		t.Fatal(err)
	}
	if !selectedResult.Success || selectedResult.Total != 1 || selectedResult.Passed != 1 || failCalls != 0 || passCalls != 1 {
		t.Fatalf("selected result = %+v, calls fail:%d pass:%d", selectedResult, failCalls, passCalls)
	}
}

func TestWebScenarioDetailReturnsFullStepConfiguration(t *testing.T) {
	dir := t.TempDir()
	scene := `base: http://127.0.0.1:1
headers:
  X-Global: global
steps:
  - name: configured
    method: POST
    path: /configured
    query:
      q: value
    headers:
      X-Step: local
    remove_headers:
      - X-Remove
    body:
      value: body
    status: 201
    timeout: 4
    expect:
      ok: true
    save:
      token: token
`
	if err := os.WriteFile(filepath.Join(dir, "case.yml"), []byte(scene), 0o600); err != nil {
		t.Fatal(err)
	}

	response := httptest.NewRecorder()
	newWebHandler(dir).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/scenarios/case.yml", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("detail status = %d, body=%s", response.Code, response.Body.String())
	}
	var detail struct {
		Headers map[string]string `json:"headers"`
		Steps   []struct {
			Index         int                    `json:"index"`
			Name          string                 `json:"name"`
			Method        string                 `json:"method"`
			Path          string                 `json:"path"`
			Query         map[string]string      `json:"query"`
			Headers       map[string]string      `json:"headers"`
			RemoveHeaders []string               `json:"remove_headers"`
			Body          map[string]interface{} `json:"body"`
			Status        int                    `json:"status"`
			Timeout       int                    `json:"timeout"`
			Expect        map[string]interface{} `json:"expect"`
			Save          map[string]string      `json:"save"`
		} `json:"steps"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &detail); err != nil {
		t.Fatal(err)
	}
	if detail.Headers["X-Global"] != "global" || len(detail.Steps) != 1 {
		t.Fatalf("detail = %+v, want scene headers and one step", detail)
	}
	step := detail.Steps[0]
	if step.Index != 1 || step.Name != "configured" || step.Method != http.MethodPost || step.Path != "/configured" || step.Query["q"] != "value" || step.Headers["X-Step"] != "local" || len(step.RemoveHeaders) != 1 || step.RemoveHeaders[0] != "X-Remove" || step.Body["value"] != "body" || step.Status != 201 || step.Timeout != 4 || step.Expect["ok"] != true || step.Save["token"] != "token" {
		t.Fatalf("step = %+v, want complete configuration", step)
	}
}

func TestWebPageContainsOrderedStepComposer(t *testing.T) {
	response := httptest.NewRecorder()
	newWebHandler(t.TempDir()).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("page status = %d", response.Code)
	}
	page := response.Body.String()
	for _, marker := range []string{"step-input", "scenario-preview", "step-config-details", "config-step-content", "payload.step", "request.headers"} {
		if !strings.Contains(page, marker) {
			t.Fatalf("page does not contain %q", marker)
		}
	}
	for _, marker := range []string{"step-picker", "selected-steps", "payload.steps"} {
		if strings.Contains(page, marker) {
			t.Fatalf("page contains removed marker %q", marker)
		}
	}
}

func TestParseStepIndexes(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    []int
		wantErr string
	}{
		{name: "ordered numbers", input: "3, 1 ,2", want: []int{3, 1, 2}},
		{name: "empty part", input: "3,,1", wantErr: "invalid step"},
		{name: "non numeric", input: "3,登录", wantErr: "invalid step"},
		{name: "duplicate", input: "2,2", wantErr: "selected more than once"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseStepIndexes(test.input)
			if test.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantErr) {
					t.Fatalf("parseStepIndexes(%q) error = %v, want %q", test.input, err, test.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != len(test.want) {
				t.Fatalf("parseStepIndexes(%q) = %#v, want %#v", test.input, got, test.want)
			}
			for index := range got {
				if got[index] != test.want[index] {
					t.Fatalf("parseStepIndexes(%q) = %#v, want %#v", test.input, got, test.want)
				}
			}
		})
	}
}

func TestWebRunExecutesStepsInSubmittedOrder(t *testing.T) {
	var paths []string
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer target.Close()

	dir := t.TempDir()
	scene := "base: " + target.URL + "\nsteps:\n  - name: first\n    path: /first\n  - name: second\n    path: /second\n  - name: third\n    path: /third\n"
	if err := os.WriteFile(filepath.Join(dir, "case.yml"), []byte(scene), 0o600); err != nil {
		t.Fatal(err)
	}

	response := httptest.NewRecorder()
	body := []byte(`{"scene":"case.yml","step":"3, 1, 2"}`)
	newWebHandler(dir).ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/run", bytesReader(body)))
	if response.Code != http.StatusOK {
		t.Fatalf("run status = %d, body=%s", response.Code, response.Body.String())
	}
	if got, want := paths, []string{"/third", "/first", "/second"}; len(got) != len(want) || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Fatalf("request paths = %#v, want %#v", got, want)
	}
}

func TestWebRunRejectsDuplicateStepsBeforeRequest(t *testing.T) {
	calls := 0
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
	}))
	defer target.Close()

	dir := t.TempDir()
	scene := "base: " + target.URL + "\nsteps:\n  - path: /first\n  - path: /second\n"
	if err := os.WriteFile(filepath.Join(dir, "case.yml"), []byte(scene), 0o600); err != nil {
		t.Fatal(err)
	}

	response := httptest.NewRecorder()
	body := []byte(`{"scene":"case.yml","step":"2,2"}`)
	newWebHandler(dir).ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/run", bytesReader(body)))
	if response.Code < 400 || response.Code >= 500 {
		t.Fatalf("run status = %d, want 4xx", response.Code)
	}
	if !strings.Contains(response.Body.String(), "selected more than once") {
		t.Fatalf("error = %q, want duplicate-step error", response.Body.String())
	}
	if calls != 0 {
		t.Fatalf("target calls = %d, want 0", calls)
	}
}

func TestWebRunRejectsOutOfRangeStepsBeforeRequest(t *testing.T) {
	calls := 0
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
	}))
	defer target.Close()

	dir := t.TempDir()
	scene := "base: " + target.URL + "\nsteps:\n  - path: /only\n"
	if err := os.WriteFile(filepath.Join(dir, "case.yml"), []byte(scene), 0o600); err != nil {
		t.Fatal(err)
	}

	response := httptest.NewRecorder()
	body := []byte(`{"scene":"case.yml","step":"2,1"}`)
	newWebHandler(dir).ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/run", bytesReader(body)))
	if response.Code < 400 || response.Code >= 500 {
		t.Fatalf("run status = %d, want 4xx", response.Code)
	}
	if !strings.Contains(response.Body.String(), "out of range") {
		t.Fatalf("error = %q, want out-of-range error", response.Body.String())
	}
	if calls != 0 {
		t.Fatalf("target calls = %d, want 0", calls)
	}
}

func TestWebRunRejectsInvalidStepListBeforeRequest(t *testing.T) {
	calls := 0
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
	}))
	defer target.Close()

	dir := t.TempDir()
	scene := "base: " + target.URL + "\nsteps:\n  - path: /first\n  - path: /second\n"
	if err := os.WriteFile(filepath.Join(dir, "case.yml"), []byte(scene), 0o600); err != nil {
		t.Fatal(err)
	}

	response := httptest.NewRecorder()
	body := []byte(`{"scene":"case.yml","step":"3,,1"}`)
	newWebHandler(dir).ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/run", bytesReader(body)))
	if response.Code < 400 || response.Code >= 500 {
		t.Fatalf("run status = %d, want 4xx", response.Code)
	}
	if !strings.Contains(response.Body.String(), "invalid step") {
		t.Fatalf("error = %q, want invalid-step error", response.Body.String())
	}
	if calls != 0 {
		t.Fatalf("target calls = %d, want 0", calls)
	}
}

func bytesReader(value []byte) *bytes.Reader {
	return bytes.NewReader(value)
}
