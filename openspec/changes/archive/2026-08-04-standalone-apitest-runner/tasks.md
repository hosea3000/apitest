## 1. Command and Module Contract

- [x] 1.1 Confirm the repository's canonical Go module path and update `go.mod` plus internal imports so `cmd/apitest` can be installed from a versioned module path.
- [x] 1.2 Add the `-scenario-dir` command-line flag and validate that non-Web mode receives exactly one of `-scene` and `-scenario-dir`.
- [x] 1.3 Keep `-step` available for `-scene` mode and reject `-step` when `-scenario-dir` is used without sending target requests.

## 2. Shared Scenario Discovery

- [x] 2.1 Add shared recursive discovery for `.yml` and `.yaml` regular files, excluding directories and directory symlinks.
- [x] 2.2 Normalize discovered paths relative to the scenario root with `/` separators and sort them deterministically.
- [x] 2.3 Add safe relative-path resolution that rejects absolute paths, traversal segments, backslashes, and paths outside the scenario root.

## 3. CLI Directory Execution

- [x] 3.1 Load and execute every discovered scenario sequentially with an independent scene and variable table.
- [x] 3.2 Continue after per-file read, parse, or step failures while recording each scenario as failed.
- [x] 3.3 Print each scenario's relative path, preserve existing step diagnostics, and add a suite-level summary.
- [x] 3.4 Return exit code 0 only when every discovered scenario passes; return a non-zero result for an invalid or empty directory and any suite failure.

## 4. Web Scenario Root and Recursive Access

- [x] 4.1 Thread `-scenario-dir` into Web mode while retaining `./scenarios` as the default when the flag is omitted.
- [x] 4.2 Use shared discovery for `GET /api/scenarios` and return nested relative paths in stable order.
- [x] 4.3 Resolve nested scenario paths safely for detail and run requests without permitting directory traversal.
- [x] 4.4 Update the Web UI to display nested relative paths and run the selected path without writing scenario files.

## 5. Verification and Documentation

- [x] 5.1 Add runner tests for recursive discovery, extension filtering, deterministic order, independent variables, and per-file failure continuation.
- [x] 5.2 Add CLI coverage for mutually exclusive inputs, directory summaries, `-step` rejection, empty directories, and exit codes.
- [x] 5.3 Add Web tests for explicit scenario roots, nested listing and details, relative-path execution, and traversal rejection.
- [x] 5.4 Update README with versioned installation, business-project scenario layout, CLI directory execution, Web directory usage, and destructive-scenario warnings.
- [x] 5.5 Run `go build ./...`, `go vet ./...`, and the repository test suite.
