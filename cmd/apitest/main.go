package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/hosea3000/apitest/internal/apitest"
)

func main() {
	os.Exit(runCLI(os.Args[1:], os.Stdout, os.Stderr))
}

func runCLI(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("apitest", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		fmt.Fprintln(stderr, "usage: apitest (-scene <file.yml> | -scene-dir <dir>) [-step <number-or-name>]")
	}

	var (
		sceneFile = flags.String("scene", "", "场景文件路径, 如 scenarios/sso.yml")
		sceneDir  = flags.String("scene-dir", "", "递归执行场景目录, 如 tests/api/scenarios")
		step      = flags.String("step", "", "只执行指定步骤, 序号(1-based)或名称, 如 -step 3 或 -step \"登录\"")
		webMode   = flags.Bool("web", false, "启动本地 Web 页面")
		listen    = flags.String("listen", "127.0.0.1:8080", "Web 监听地址")
	)
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}

	if *webMode {
		if err := serveWeb(*listen, *sceneDir); err != nil {
			fmt.Fprintln(stderr, "web:", err)
			return 1
		}
		return 0
	}

	if (*sceneFile == "") == (*sceneDir == "") {
		flags.Usage()
		return 2
	}
	if *sceneDir != "" {
		if *step != "" {
			fmt.Fprintln(stderr, "step: -step is only supported with -scene")
			return 2
		}
		result, err := apitest.RunDirectory(*sceneDir, apitest.RunOptions{})
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		printDirectoryResult(result, stdout, stderr)
		if !result.Success {
			return 1
		}
		return 0
	}

	scene, err := apitest.LoadScene(*sceneFile)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if scene.Base == "" {
		fmt.Fprintln(stderr, "base url required (scene.base)")
		return 1
	}
	if *step != "" {
		if _, err := apitest.SelectSteps(scene.Steps, *step); err != nil {
			fmt.Fprintln(stderr, "step:", err)
			return 1
		}
	}

	result, err := apitest.Run(scene, apitest.RunOptions{Step: *step})
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	printRunResult(result, stdout, stderr)
	if !result.Success {
		return 1
	}
	return 0
}

func printRunResult(result apitest.RunResult, stdout, stderr io.Writer) {
	for index, stepResult := range result.Steps {
		if !stepResult.Passed {
			printStepFailure(stderr, stepResult)
		}
		status := "FAIL"
		if stepResult.Passed {
			status = "PASS"
		}
		fmt.Fprintf(stdout, "[%02d] %-40s %s\n", index+1, stepResult.Name, status)
	}

	fmt.Fprintf(stdout, "\n%d/%d passed\n", result.Passed, result.Total)
}

func printDirectoryResult(result apitest.DirectoryResult, stdout, stderr io.Writer) {
	totalSteps := 0
	passedSteps := 0
	for _, scenario := range result.Scenarios {
		fmt.Fprintf(stdout, "\n==> %s\n", scenario.Path)
		if scenario.Result == nil {
			fmt.Fprintf(stderr, "  %s: %s\n", scenario.Path, scenario.Error)
			fmt.Fprintln(stdout, "SCENE FAIL")
			continue
		}
		totalSteps += scenario.Result.Total
		passedSteps += scenario.Result.Passed
		printRunResult(*scenario.Result, stdout, stderr)
	}
	fmt.Fprintf(stdout, "\nSuite: %d scenes, %d passed, %d failed\n", result.Total, result.Passed, result.Failed)
	fmt.Fprintf(stdout, "Steps: %d/%d passed\n", passedSteps, totalSteps)
}

func printStepFailure(stderr io.Writer, result apitest.StepResult) {
	for _, diagnostic := range result.Diagnostics {
		fmt.Fprintln(stderr, "  "+diagnostic)
	}
	if result.Error != "" && len(result.Diagnostics) == 0 {
		fmt.Fprintln(stderr, "  "+result.Error)
	}
	if result.Request.URL != "" {
		fmt.Fprintf(stderr, "  request: %s %s\n", result.Request.Method, result.Request.URL)
		if result.Request.Query != "" {
			fmt.Fprintf(stderr, "  query:   %s\n", result.Request.Query)
		}
		if result.Request.Body != "" {
			fmt.Fprintf(stderr, "  body:    %s\n", result.Request.Body)
		}
	}
	if result.Response != nil {
		fmt.Fprintf(stderr, "  resp:    %s\n", result.Response.Body)
	}
}
