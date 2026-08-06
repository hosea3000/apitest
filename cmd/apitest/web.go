package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/hosea3000/apitest/internal/apitest"
)

//go:embed web/index.html
var webAssets embed.FS

type webServer struct {
	scenarioDir string
}

func serveWeb(listen, scenarioDir string) error {
	if scenarioDir == "" {
		scenarioDir = "./scenarios"
	}
	server := &http.Server{
		Addr:    listen,
		Handler: newWebHandler(scenarioDir),
	}
	fmt.Printf("Web UI listening on http://%s\n", listen)
	return server.ListenAndServe()
}

func newWebHandler(scenarioDir string) http.Handler {
	return &webServer{scenarioDir: scenarioDir}
}

func (s *webServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/":
		if r.Method != http.MethodGet {
			methodNotAllowed(w, http.MethodGet)
			return
		}
		s.handleIndex(w)
	case r.URL.Path == "/api/scenarios":
		if r.Method != http.MethodGet {
			methodNotAllowed(w, http.MethodGet)
			return
		}
		s.handleScenarioList(w)
	case strings.HasPrefix(r.URL.Path, "/api/scenarios/"):
		if r.Method != http.MethodGet {
			methodNotAllowed(w, http.MethodGet)
			return
		}
		s.handleScenarioDetail(w, strings.TrimPrefix(r.URL.Path, "/api/scenarios/"))
	case r.URL.Path == "/api/run":
		if r.Method != http.MethodPost {
			methodNotAllowed(w, http.MethodPost)
			return
		}
		s.handleRun(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (s *webServer) handleIndex(w http.ResponseWriter) {
	page, err := webAssets.ReadFile("web/index.html")
	if err != nil {
		http.Error(w, "web page unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(page)
}

func (s *webServer) handleScenarioList(w http.ResponseWriter) {
	files, err := apitest.DiscoverScenarioFiles(s.scenarioDir)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	names := make([]string, 0, len(files))
	for _, file := range files {
		names = append(names, file.Path)
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"scenarios": names})
}

func (s *webServer) handleScenarioDetail(w http.ResponseWriter, encodedName string) {
	name, err := url.PathUnescape(encodedName)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid scenario name")
		return
	}
	path, err := s.scenarioPath(name)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	scene, err := apitest.LoadScene(path)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	steps := make([]scenarioStep, 0, len(scene.Steps))
	for index, step := range scene.Steps {
		steps = append(steps, scenarioStep{
			Index:         index + 1,
			Name:          step.Name,
			Method:        step.EffectiveMethod(),
			Path:          step.EffectivePath(),
			Query:         step.Query,
			Headers:       step.Headers,
			RemoveHeaders: step.RemoveHeaders,
			Body:          step.Body,
			Save:          step.Save,
			Expect:        step.Expect,
			Status:        step.Status,
			Timeout:       step.Timeout,
		})
	}
	writeJSON(w, http.StatusOK, scenarioDetail{
		Name:    name,
		Base:    scene.Base,
		Vars:    scene.Vars,
		Headers: scene.Headers,
		Steps:   steps,
	})
}

func parseStepIndexes(selector string) ([]int, error) {
	parts := strings.Split(selector, ",")
	indexes := make([]int, 0, len(parts))
	seen := make(map[int]struct{}, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, fmt.Errorf("invalid step list: empty step number")
		}
		for _, char := range part {
			if char < '0' || char > '9' {
				return nil, fmt.Errorf("invalid step list: %q is not a positive integer", part)
			}
		}
		index, err := strconv.Atoi(part)
		if err != nil || index < 1 {
			return nil, fmt.Errorf("invalid step list: %q is not a positive integer", part)
		}
		if _, ok := seen[index]; ok {
			return nil, fmt.Errorf("step %d selected more than once", index)
		}
		seen[index] = struct{}{}
		indexes = append(indexes, index)
	}
	return indexes, nil
}

func (s *webServer) handleRun(w http.ResponseWriter, r *http.Request) {
	var request runRequest
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&request); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	path, err := s.scenarioPath(request.Scene)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	scene, err := apitest.LoadScene(path)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	options := apitest.RunOptions{Base: request.Base, Vars: request.Vars}
	if strings.Contains(request.Step, ",") {
		indexes, err := parseStepIndexes(request.Step)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, err.Error())
			return
		}
		options.StepIndexes = indexes
	} else {
		options.Step = request.Step
	}
	result, err := apitest.Run(scene, options)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *webServer) scenarioPath(name string) (string, error) {
	return apitest.ResolveScenarioPath(s.scenarioDir, name)
}

type scenarioDetail struct {
	Name    string            `json:"name"`
	Base    string            `json:"base"`
	Vars    map[string]string `json:"vars"`
	Headers map[string]string `json:"headers"`
	Steps   []scenarioStep    `json:"steps"`
}

type scenarioStep struct {
	Index         int                    `json:"index"`
	Name          string                 `json:"name"`
	Method        string                 `json:"method"`
	Path          string                 `json:"path"`
	Query         map[string]string      `json:"query"`
	Headers       map[string]string      `json:"headers"`
	RemoveHeaders []string               `json:"remove_headers"`
	Body          interface{}            `json:"body"`
	Save          map[string]string      `json:"save"`
	Expect        map[string]interface{} `json:"expect"`
	Status        int                    `json:"status"`
	Timeout       int                    `json:"timeout"`
}

type runRequest struct {
	Scene string             `json:"scene"`
	Base  string             `json:"base"`
	Vars  *map[string]string `json:"vars"`
	Step  string             `json:"step"`
}

func methodNotAllowed(w http.ResponseWriter, allowed string) {
	w.Header().Set("Allow", allowed)
	writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
}

func writeJSON(w http.ResponseWriter, status int, value interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
