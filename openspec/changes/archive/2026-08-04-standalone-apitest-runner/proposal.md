## Why

当前 `apitest` 的执行器、Web 页面和场景文件位于同一个项目中，命令行只能执行单个场景文件，Web 也只能读取当前目录下 `./scenarios` 的第一层文件。业务项目无法只安装一个固定版本的 `apitest` 命令并管理自己的 API 场景目录，也无法直接把递归场景目录作为一次测试套件执行。

将执行器作为独立的可安装 CLI，并把场景目录交给业务项目维护，可以让测试场景跟随被测 API 版本演进，同时保持执行器通用、版本可控，并为 CLI 与 Web 复用一致的目录发现规则。

## What Changes

- 将命令行整理为可通过规范 Go 模块路径和版本安装的独立 `apitest` 工具。
- 保留 `-scene` 单文件执行能力。
- 新增 `-scenario-dir`，递归发现目录下的 `.yml` 和 `.yaml` 文件并按稳定顺序串行执行全部场景。
- 为目录执行提供按场景路径区分的输出、汇总结果和整体退出码。
- 规定目录执行与单场景步骤选择的参数边界，避免 `-step` 在多个场景中的语义歧义。
- 让 Web 通过 `-scenario-dir` 使用业务项目指定的场景根目录。
- 让 Web 递归展示场景，并使用相对场景路径读取详情和执行场景。
- 让 CLI 和 Web 共享递归发现、相对路径规范化和目录边界校验规则。
- 保持现有单文件执行、场景 YAML 语法、步骤断言和 Web 单场景运行语义不变。

## Capabilities

### New Capabilities

- `scenario-directory-execution`: 递归发现并执行场景目录中的完整测试套件。
- `standalone-cli-distribution`: 通过 Go 模块版本安装和使用独立 `apitest` 命令。

### Modified Capabilities

- `request-execution`: 增加 `-scenario-dir` 目录套件执行入口，并明确其与 `-scene`、`-step` 的关系。
- `web-scene-configuration`: 支持显式场景根目录、递归发现和相对路径场景访问。

## Impact

- 影响 `cmd/apitest/main.go`、`cmd/apitest/web.go`、`internal/apitest` 的目录发现与运行编排，以及相关测试和 README。
- 需要调整 Go 模块的可发布路径和命令安装说明，但不引入新的运行时服务或持久化依赖。
- Web API 的场景标识从单层文件名扩展为场景根目录下的相对路径；现有根目录直接文件名保持兼容。
- 业务项目可以独立保存场景 YAML，并通过固定版本的 `apitest` 二进制或 `go install` 使用。
