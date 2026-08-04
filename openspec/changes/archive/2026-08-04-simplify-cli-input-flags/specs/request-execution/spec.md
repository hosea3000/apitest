## MODIFIED Requirements

### Requirement: 命令行入口

工具以 `apitest` 命令运行，SHALL 提供 `-scene`、`-scene-dir`、`-step` 三个参数，且 MUST NOT 提供 CLI `-base` 参数。

- `-scene`：单个场景文件路径。
- `-scene-dir`：递归执行场景根目录下的全部 `.yml`/`.yaml` 场景。
- `-step`：只执行指定步骤，见「步骤选择」需求；仅允许与 `-scene` 一起使用。
- 场景服务地址只能从 YAML 的 `base` 字段取得。
- `-scene` 与 `-scene-dir` 同时提供或都未提供时，工具 MUST 打印 usage 到 stderr 并以退出码 2 退出。

#### Scenario: 使用单文件入口

- **WHEN** 用户运行 `apitest -scene scene.yml` 且场景包含非空 `base`
- **THEN** 工具使用场景文件中的 `base` 执行该场景，不要求也不接受 CLI `-base`

#### Scenario: 使用目录入口

- **WHEN** 用户运行 `apitest -scene-dir tests/api/scenarios` 且未指定 `-step`
- **THEN** 工具递归执行该目录中的 YAML 场景，并让每个场景使用自身的 `base`

#### Scenario: 未提供执行入口

- **WHEN** 用户运行 `apitest` 且未提供 `-scene` 或 `-scene-dir`
- **THEN** 工具打印 usage 到 stderr 并以退出码 2 退出

#### Scenario: 同时提供两个执行入口

- **WHEN** 用户同时传入 `-scene scene.yml` 和 `-scene-dir tests/api/scenarios`
- **THEN** 工具打印 usage 到 stderr 并以退出码 2 退出

#### Scenario: 目录入口禁止步骤选择

- **WHEN** 用户同时传入 `-scene-dir tests/api/scenarios` 和 `-step 3`
- **THEN** 工具报告参数错误并以退出码 2 退出，且不发送目标请求

#### Scenario: 拒绝已移除的 base 参数

- **WHEN** 用户运行 `apitest -scene scene.yml -base http://127.0.0.1:8003`
- **THEN** 工具将 `-base` 报告为未知参数并以退出码 2 退出，且不发送目标请求
