package apitest

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Scene 场景定义：预置变量 + 一组接口调用步骤。
type Scene struct {
	Base    string            `yaml:"base"`
	Vars    map[string]string `yaml:"vars"`
	Headers map[string]string `yaml:"headers"`
	Steps   []Step            `yaml:"steps"`
}

type Step struct {
	Name          string                 `yaml:"name"`
	Method        string                 `yaml:"method"`
	Path          string                 `yaml:"path"`
	Query         map[string]string      `yaml:"query"`
	Headers       map[string]string      `yaml:"headers"`
	RemoveHeaders []string               `yaml:"remove_headers"`
	Body          interface{}            `yaml:"body"`
	Save          map[string]string      `yaml:"save"`
	Expect        map[string]interface{} `yaml:"expect"`
	Status        int                    `yaml:"status"`
	Timeout       int                    `yaml:"timeout"`
}

func (s Step) EffectiveMethod() string {
	if s.Method == "" {
		return http.MethodGet
	}
	return s.Method
}

func (s Step) EffectivePath() string {
	if strings.HasPrefix(s.Path, "/") {
		return s.Path
	}
	return "/" + s.Path
}

// RunOptions 控制一次运行的覆盖配置。Vars 为 nil 时使用场景变量；非 nil 时即使为空也覆盖场景变量。
type RunOptions struct {
	Base        string
	Vars        *map[string]string
	Step        string
	StepIndexes []int
	Client      *http.Client
}

type RunResult struct {
	Total   int          `json:"total"`
	Passed  int          `json:"passed"`
	Failed  int          `json:"failed"`
	Success bool         `json:"success"`
	Steps   []StepResult `json:"steps"`
}

type StepResult struct {
	Index       int             `json:"index"`
	Name        string          `json:"name"`
	Passed      bool            `json:"passed"`
	DurationMS  int64           `json:"duration_ms"`
	Request     RequestResult   `json:"request"`
	Response    *ResponseResult `json:"response,omitempty"`
	Error       string          `json:"error,omitempty"`
	Diagnostics []string        `json:"diagnostics"`
}

type RequestResult struct {
	Method  string      `json:"method"`
	URL     string      `json:"url"`
	Query   string      `json:"query,omitempty"`
	Headers http.Header `json:"headers,omitempty"`
	Body    string      `json:"body,omitempty"`
}

type ResponseResult struct {
	StatusCode int    `json:"status_code"`
	Body       string `json:"body"`
}

func LoadScene(path string) (Scene, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Scene{}, fmt.Errorf("read scene: %w", err)
	}
	return ParseScene(raw)
}

func ParseScene(raw []byte) (Scene, error) {
	var scene Scene
	if err := yaml.Unmarshal(raw, &scene); err != nil {
		return Scene{}, fmt.Errorf("parse scene: %w", err)
	}
	return scene, nil
}

// SelectSteps 按序号(1-based)或名称匹配步骤。
func SelectSteps(steps []Step, selector string) ([]Step, error) {
	if idx, err := strconv.Atoi(selector); err == nil {
		if idx < 1 || idx > len(steps) {
			return nil, fmt.Errorf("step %d out of range (1-%d)", idx, len(steps))
		}
		return []Step{steps[idx-1]}, nil
	}

	selected := make([]Step, 0)
	for _, step := range steps {
		if strings.Contains(step.Name, selector) {
			selected = append(selected, step)
		}
	}
	if len(selected) == 0 {
		return nil, fmt.Errorf("no step matches %q", selector)
	}
	return selected, nil
}

func selectStepsByIndexes(steps []Step, indexes []int) ([]Step, error) {
	if len(indexes) == 0 {
		return steps, nil
	}
	selected := make([]Step, 0, len(indexes))
	seen := make(map[int]struct{}, len(indexes))
	for _, index := range indexes {
		if index < 1 || index > len(steps) {
			return nil, fmt.Errorf("step %d out of range (1-%d)", index, len(steps))
		}
		if _, ok := seen[index]; ok {
			return nil, fmt.Errorf("step %d selected more than once", index)
		}
		seen[index] = struct{}{}
		selected = append(selected, steps[index-1])
	}
	return selected, nil
}

func Run(scene Scene, options RunOptions) (RunResult, error) {
	base := scene.Base
	if options.Base != "" {
		base = options.Base
	}
	if base == "" {
		return RunResult{}, errors.New("base url required (scene.base or runtime base)")
	}

	steps := scene.Steps
	if len(options.StepIndexes) > 0 {
		selected, err := selectStepsByIndexes(scene.Steps, options.StepIndexes)
		if err != nil {
			return RunResult{}, err
		}
		steps = selected
	}
	if options.Step != "" {
		if len(options.StepIndexes) > 0 {
			return RunResult{}, errors.New("step and step indexes cannot be used together")
		}
		selected, err := SelectSteps(scene.Steps, options.Step)
		if err != nil {
			return RunResult{}, err
		}
		steps = selected
	}

	vars := cloneStringMap(scene.Vars)
	if options.Vars != nil {
		vars = cloneStringMap(*options.Vars)
	}
	client := options.Client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}

	result := RunResult{
		Total: len(steps),
		Steps: make([]StepResult, 0, len(steps)),
	}
	for index := range steps {
		stepResult := runStep(client, base, scene.Headers, &steps[index], vars)
		stepResult.Index = index + 1
		result.Steps = append(result.Steps, stepResult)
		if stepResult.Passed {
			result.Passed++
		} else {
			result.Failed++
		}
	}
	result.Success = result.Failed == 0
	return result, nil
}

func runStep(client *http.Client, base string, sceneHeaders map[string]string, step *Step, vars map[string]string) (result StepResult) {
	started := time.Now()
	result.Name = step.Name
	saved := make([]string, 0, len(step.Save))
	passed := false
	defer func() {
		result.DurationMS = time.Since(started).Milliseconds()
		result.Passed = passed
		if !passed {
			for _, name := range saved {
				delete(vars, name)
			}
		}
	}()

	method := step.EffectiveMethod()
	path := step.EffectivePath()
	body, err := renderJSON(step.Body, vars)
	if err != nil {
		result.Error = err.Error()
		result.Diagnostics = append(result.Diagnostics, "render body: "+err.Error())
		return result
	}
	query := renderStrMap(step.Query, vars)
	reqQuery := encodeQuery(query)
	fullURL := base + render(path, vars)
	if reqQuery != "" {
		fullURL += "?" + reqQuery
	}
	result.Request = RequestResult{
		Method: method,
		URL:    fullURL,
		Query:  reqQuery,
		Body:   string(body),
	}

	req, err := http.NewRequest(method, fullURL, bytes.NewReader(body))
	if err != nil {
		result.Error = err.Error()
		result.Diagnostics = append(result.Diagnostics, "build request: "+err.Error())
		return result
	}
	if err := applyHeaders(req.Header, sceneHeaders, step.Headers, step.RemoveHeaders, vars); err != nil {
		result.Error = err.Error()
		result.Diagnostics = append(result.Diagnostics, "build headers: "+err.Error())
		return result
	}
	result.Request.Headers = req.Header.Clone()

	resp, err := client.Do(req)
	if err != nil {
		result.Error = err.Error()
		result.Diagnostics = append(result.Diagnostics, fmt.Sprintf("request %s %s: %v", method, fullURL, err))
		return result
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	result.Response = &ResponseResult{StatusCode: resp.StatusCode, Body: string(respBody)}
	if err != nil {
		result.Error = err.Error()
		result.Diagnostics = append(result.Diagnostics, "read response: "+err.Error())
		return result
	}

	if step.Status > 0 && resp.StatusCode != step.Status {
		result.Diagnostics = append(result.Diagnostics, fmt.Sprintf("status: want %d, got %d", step.Status, resp.StatusCode))
		return result
	}

	var data map[string]interface{}
	if err := json.Unmarshal(respBody, &data); err != nil {
		result.Error = err.Error()
		result.Diagnostics = append(result.Diagnostics, "non-json response: "+string(respBody))
		return result
	}

	expect := step.Expect
	if rendered, ok := renderValue(step.Expect, vars).(map[string]interface{}); ok {
		expect = rendered
	}
	for field, want := range expect {
		got, found := getByPath(data, field)
		if !found {
			result.Diagnostics = append(result.Diagnostics, fmt.Sprintf("expect %s: not found", field))
			continue
		}
		if ok, diagnostic := assert(field, got, want); !ok {
			result.Diagnostics = append(result.Diagnostics, diagnostic)
		}
	}

	for field, variableName := range step.Save {
		value, found := getByPath(data, field)
		if !found {
			result.Diagnostics = append(result.Diagnostics, fmt.Sprintf("save %s: not found in resp", field))
			continue
		}
		vars[variableName] = fmt.Sprintf("%v", value)
		saved = append(saved, variableName)
	}

	passed = len(result.Diagnostics) == 0
	return result
}

func applyHeaders(target http.Header, sceneHeaders, stepHeaders map[string]string, removeHeaders []string, vars map[string]string) error {
	target.Set("Content-Type", "application/json")
	if err := applyHeaderMap(target, sceneHeaders); err != nil {
		return err
	}
	if err := applyHeaderMap(target, stepHeaders); err != nil {
		return err
	}
	for _, name := range removeHeaders {
		target.Del(name)
	}
	for name, values := range target {
		for index, value := range values {
			values[index] = render(value, vars)
		}
		target[name] = values
	}
	return nil
}

func applyHeaderMap(target http.Header, values map[string]string) error {
	seen := make(map[string]string, len(values))
	for name, value := range values {
		key := strings.ToLower(name)
		if previous, ok := seen[key]; ok && previous != name {
			return fmt.Errorf("duplicate header names %q and %q", previous, name)
		}
		seen[key] = name
		target.Set(name, value)
	}
	return nil
}

func getByPath(data map[string]interface{}, path string) (interface{}, bool) {
	var current interface{} = data
	for _, part := range strings.Split(path, ".") {
		object, ok := current.(map[string]interface{})
		if !ok {
			return nil, false
		}
		current, ok = object[part]
		if !ok {
			return nil, false
		}
	}
	return current, true
}

func assert(field string, got, want interface{}) (bool, string) {
	switch expected := want.(type) {
	case map[string]interface{}:
		for operation, argument := range expected {
			if ok, diagnostic := assertOp(field, got, operation, argument); !ok {
				return false, diagnostic
			}
		}
	default:
		if !equalValue(got, expected) {
			return false, fmt.Sprintf("expect %s: want %v, got %v", field, expected, got)
		}
	}
	return true, ""
}

func assertOp(field string, got, operation, argument interface{}) (bool, string) {
	op := fmt.Sprintf("%v", operation)
	fail := func(format string, values ...interface{}) (bool, string) {
		args := append([]interface{}{field}, values...)
		return false, fmt.Sprintf("expect %s: "+format, args...)
	}

	switch op {
	case "not_empty":
		if isEmpty(got) {
			return fail("want not_empty, got %v", got)
		}
	case "type":
		wantType := fmt.Sprintf("%v", argument)
		if wantType == "<nil>" {
			wantType = "null"
		}
		if valueType(got) != wantType {
			return fail("want type %v, got %v (%v)", wantType, valueType(got), got)
		}
	case "contains":
		if !contains(got, argument) {
			return fail("want contains %v, got %v", argument, got)
		}
	case "length":
		wantLength, ok := toFloat(argument)
		if !ok {
			return fail("length arg not a number: %v", argument)
		}
		if float64(lengthOf(got)) != wantLength {
			return fail("want length %v, got %v", argument, lengthOf(got))
		}
	case "eq", "=", "==":
		if !equalValue(got, argument) {
			return fail("want %v, got %v", argument, got)
		}
	case "ne", "!=":
		if equalValue(got, argument) {
			return fail("want not equal %v, got %v", argument, got)
		}
	case "gt", "gte", "lt", "lte":
		gotNumber, gotOK := toFloat(got)
		argumentNumber, argumentOK := toFloat(argument)
		if !gotOK || !argumentOK {
			return fail("want numeric compare %s %v, got %v", op, argument, got)
		}
		pass := false
		switch op {
		case "gt":
			pass = gotNumber > argumentNumber
		case "gte":
			pass = gotNumber >= argumentNumber
		case "lt":
			pass = gotNumber < argumentNumber
		case "lte":
			pass = gotNumber <= argumentNumber
		}
		if !pass {
			return fail("want %s %v, got %v", op, argument, got)
		}
	default:
		return fail("unknown operator %q", op)
	}
	return true, ""
}

func equalValue(a, b interface{}) bool {
	af, aOK := toFloat(a)
	bf, bOK := toFloat(b)
	if aOK && bOK {
		return af == bf
	}
	return fmt.Sprintf("%v", a) == fmt.Sprintf("%v", b)
}

func toFloat(value interface{}) (float64, bool) {
	switch typed := value.(type) {
	case float64:
		return typed, true
	case int:
		return float64(typed), true
	case int64:
		return float64(typed), true
	case string:
		var number float64
		if _, err := fmt.Sscanf(typed, "%f", &number); err == nil {
			return number, true
		}
	}
	return 0, false
}

func isEmpty(value interface{}) bool {
	switch typed := value.(type) {
	case nil:
		return true
	case string:
		return typed == ""
	case float64:
		return typed == 0
	case bool:
		return !typed
	case []interface{}:
		return len(typed) == 0
	case map[string]interface{}:
		return len(typed) == 0
	default:
		return false
	}
}

func valueType(value interface{}) string {
	switch value.(type) {
	case string:
		return "string"
	case float64, int, int64:
		return "number"
	case bool:
		return "bool"
	case []interface{}:
		return "array"
	case map[string]interface{}:
		return "object"
	case nil:
		return "null"
	default:
		return fmt.Sprintf("%T", value)
	}
}

func contains(got, argument interface{}) bool {
	switch typed := got.(type) {
	case string:
		return strings.Contains(typed, fmt.Sprintf("%v", argument))
	case []interface{}:
		for _, item := range typed {
			if equalValue(item, argument) {
				return true
			}
		}
		return false
	default:
		return strings.Contains(fmt.Sprintf("%v", got), fmt.Sprintf("%v", argument))
	}
}

func lengthOf(value interface{}) int {
	switch typed := value.(type) {
	case string:
		return len(typed)
	case []interface{}:
		return len(typed)
	case map[string]interface{}:
		return len(typed)
	default:
		return 0
	}
}

func renderJSON(body interface{}, vars map[string]string) ([]byte, error) {
	if body == nil {
		return nil, nil
	}
	return json.Marshal(renderValue(body, vars))
}

func renderValue(value interface{}, vars map[string]string) interface{} {
	switch typed := value.(type) {
	case string:
		return render(typed, vars)
	case map[string]interface{}:
		copy := make(map[string]interface{}, len(typed))
		for key, nested := range typed {
			copy[key] = renderValue(nested, vars)
		}
		return copy
	case []interface{}:
		copy := make([]interface{}, len(typed))
		for index, nested := range typed {
			copy[index] = renderValue(nested, vars)
		}
		return copy
	default:
		return value
	}
}

func renderStrMap(values map[string]string, vars map[string]string) map[string]string {
	result := make(map[string]string, len(values))
	for key, value := range values {
		result[key] = render(value, vars)
	}
	return result
}

func render(value string, vars map[string]string) string {
	for key, replacement := range vars {
		value = strings.ReplaceAll(value, "{{"+key+"}}", replacement)
	}
	return value
}

func encodeQuery(values map[string]string) string {
	parts := make([]string, 0, len(values))
	for key, value := range values {
		parts = append(parts, key+"="+strings.ReplaceAll(value, " ", "%20"))
	}
	return strings.Join(parts, "&")
}

func cloneStringMap(values map[string]string) map[string]string {
	copy := make(map[string]string, len(values))
	for key, value := range values {
		copy[key] = value
	}
	return copy
}
