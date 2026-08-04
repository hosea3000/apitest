package apitest

import "fmt"

type DirectoryResult struct {
	Total     int              `json:"total"`
	Passed    int              `json:"passed"`
	Failed    int              `json:"failed"`
	Success   bool             `json:"success"`
	Scenarios []ScenarioResult `json:"scenarios"`
}

type ScenarioResult struct {
	Path   string     `json:"path"`
	Passed bool       `json:"passed"`
	Result *RunResult `json:"result,omitempty"`
	Error  string     `json:"error,omitempty"`
}

// RunDirectory executes every discovered scenario in deterministic order.
func RunDirectory(root string, options RunOptions) (DirectoryResult, error) {
	if options.Step != "" {
		return DirectoryResult{}, fmt.Errorf("step is not supported with scene-dir")
	}
	files, err := DiscoverScenarioFiles(root)
	if err != nil {
		return DirectoryResult{}, err
	}
	if len(files) == 0 {
		return DirectoryResult{}, fmt.Errorf("no scenario files found in %s", root)
	}

	result := DirectoryResult{
		Total:     len(files),
		Scenarios: make([]ScenarioResult, 0, len(files)),
	}
	for _, file := range files {
		scenario := ScenarioResult{Path: file.Path}
		scene, err := LoadScene(file.FullPath)
		if err != nil {
			scenario.Error = err.Error()
			result.Failed++
			result.Scenarios = append(result.Scenarios, scenario)
			continue
		}
		runResult, err := Run(scene, options)
		if err != nil {
			scenario.Error = err.Error()
			result.Failed++
			result.Scenarios = append(result.Scenarios, scenario)
			continue
		}
		scenario.Result = &runResult
		scenario.Passed = runResult.Success
		if scenario.Passed {
			result.Passed++
		} else {
			result.Failed++
		}
		result.Scenarios = append(result.Scenarios, scenario)
	}
	result.Success = result.Failed == 0
	return result, nil
}
