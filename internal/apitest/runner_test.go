package apitest

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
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
