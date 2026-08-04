# scenario-directory-execution Specification

## Purpose
TBD - synchronized from standalone-apitest-runner.

## Requirements
### Requirement: 递归发现场景文件
场景套件执行器 SHALL 从指定场景根目录递归发现所有扩展名为 `.yml` 或 `.yaml` 的常规文件，并将每个文件表示为相对于场景根目录的路径。

- 发现结果 MUST 使用稳定的字典序排列。
- 逻辑路径 MUST 使用 `/` 作为分隔符。
- 非 YAML 文件、目录和目录软链接 MUST NOT 被作为场景执行。

#### Scenario: 发现嵌套目录中的 YAML
- **WHEN** 场景根目录包含 `smoke/sso.yml` 和 `regression/login.yaml`
- **THEN** 发现结果包含 `smoke/sso.yml` 和 `regression/login.yaml`

#### Scenario: 忽略非场景文件
- **WHEN** 场景根目录包含 `README.md`、`config.json` 和 `smoke/sso.yml`
- **THEN** 发现结果只包含 `smoke/sso.yml`

#### Scenario: 发现结果稳定排序
- **WHEN** 文件系统返回顺序与路径字典序不同
- **THEN** 执行器仍按相对路径字典序返回场景列表

### Requirement: 目录套件串行执行
CLI 传入 `-scenario-dir` 时 SHALL 按发现结果顺序逐个加载并执行全部场景文件。每个场景 MUST 使用独立的场景变量表和运行结果；一个场景中的 `save` 变量 MUST NOT 跨文件传递。

#### Scenario: 执行目录下全部场景
- **WHEN** 场景根目录递归发现三个合法 YAML 文件且命令未指定 `-step`
- **THEN** 三个文件均按稳定顺序完整执行

#### Scenario: 场景失败后继续执行
- **WHEN** 第一个场景存在解析错误或步骤失败，后续场景仍然存在
- **THEN** 工具记录第一个场景失败并继续执行后续场景

#### Scenario: 场景之间不共享变量
- **WHEN** 场景 A 通过 `save` 写入变量 `token` 且场景 B 引用 `{{token}}`
- **THEN** 场景 B 不得使用场景 A 的运行时变量，除非该变量在场景 B 自己的 `vars` 中定义

#### Scenario: 目录没有场景文件
- **WHEN** 场景根目录不存在或递归后没有任何 YAML 文件
- **THEN** 工具报告目录配置错误，不发起目标请求并以非零退出码结束

### Requirement: 目录套件结果汇总
目录执行 SHALL 为每个场景输出包含相对路径的执行结果，并在全部场景结束后输出套件级汇总。只要任一场景读取失败、解析失败或步骤失败，套件整体 MUST 失败并以退出码 1 结束；全部场景通过时 MUST 以退出码 0 结束。

#### Scenario: 目录套件全部通过
- **WHEN** 目录下所有场景的所有步骤均通过
- **THEN** 工具输出每个场景结果和整体通过汇总，并以退出码 0 结束

#### Scenario: 目录套件部分失败
- **WHEN** 至少一个场景失败且其他场景已执行完成
- **THEN** 工具输出失败场景的相对路径和诊断信息，并以退出码 1 结束

#### Scenario: 目录套件包含不可解析文件
- **WHEN** 一个 YAML 文件解析失败
- **THEN** 工具报告该文件失败、继续处理其他场景，并在整体汇总中将套件标记为失败
