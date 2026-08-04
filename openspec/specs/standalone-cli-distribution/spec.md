# standalone-cli-distribution Specification

## Purpose
TBD - synchronized from standalone-apitest-runner.

## Requirements
### Requirement: 版本化 Go 模块命令
项目 SHALL 使用规范的 Go 模块路径发布 `cmd/apitest` 命令，使用户能够通过 `go install <module>/cmd/apitest@<version>` 安装名为 `apitest` 的可执行命令。

#### Scenario: 安装固定版本命令
- **WHEN** 用户执行带明确版本号的 `go install <module>/cmd/apitest@vX.Y.Z`
- **THEN** Go 工具链成功构建并安装 `apitest` 命令，且命令版本可重复获取

#### Scenario: 命令独立于业务场景安装
- **WHEN** 用户只安装 `apitest` 命令而未安装任何业务项目
- **THEN** 命令可以启动并接受外部传入的 `-scene` 或 `-scenario-dir`，不要求业务场景被编译进工具模块

### Requirement: 外部场景运行边界
独立安装的 `apitest` SHALL 在运行时从调用方传入的场景文件或场景目录读取 YAML，不得依赖工具安装目录中的固定 `scenarios` 内容。

#### Scenario: 从业务项目目录执行场景
- **WHEN** 用户在业务项目工作目录下传入 `tests/api/scenarios` 作为 `-scenario-dir`
- **THEN** 工具读取该业务项目目录中的场景并执行，不要求将场景复制到 `apitest` 安装目录

#### Scenario: 使用固定版本运行
- **WHEN** 业务项目脚本指定一个明确的 `apitest` 版本
- **THEN** 该脚本使用指定版本的执行语义，而不是隐式获取最新版本
