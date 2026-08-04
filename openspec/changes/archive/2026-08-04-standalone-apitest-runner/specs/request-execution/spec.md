## MODIFIED Requirements

### Requirement: 命令行入口

非 Web 模式下，工具 SHALL 要求且只接受一个执行输入：`-scene` 或 `-scenario-dir`。工具 SHALL 提供 `-scene`、`-scenario-dir`、`-base` 和 `-step` 参数。

- `-scene`：执行单个场景文件。
- `-scenario-dir`：递归执行场景根目录下的全部 YAML 场景。
- `-base`：服务地址，覆盖场景文件中的 `base`。
- `-step`：仅在 `-scene` 模式下指定步骤，见「步骤选择」需求。
- `-scene` 与 `-scenario-dir` 同时提供或都未提供时，工具 MUST 打印 usage 到 stderr 并以退出码 2 退出。

#### Scenario: 执行单个场景
- **WHEN** 运行 `apitest -scene scene.yml`
- **THEN** 工具读取并执行指定场景文件

#### Scenario: 执行场景目录
- **WHEN** 运行 `apitest -scenario-dir tests/api/scenarios`
- **THEN** 工具递归发现并执行该目录下的全部 YAML 场景

#### Scenario: 未传执行输入
- **WHEN** 运行 `apitest` 且未提供 `-scene` 或 `-scenario-dir`
- **THEN** 打印 usage 到 stderr 并以退出码 2 退出

#### Scenario: 同时传入两个执行输入
- **WHEN** 同时提供 `-scene scene.yml` 和 `-scenario-dir tests/api/scenarios`
- **THEN** 打印 usage 到 stderr 并以退出码 2 退出

#### Scenario: `-base` 覆盖场景 base
- **WHEN** 场景内 `base` 为 A，命令行传 `-base B`
- **THEN** 所有请求发往 B

### Requirement: 步骤选择

`-step` SHALL 在单场景 `-scene` 模式下支持两种匹配方式，均可与场景内步骤筛选：

- 纯数字：按序号（1-based）选取，越界时报错退出。
- 其他字符串：按名称子串匹配，可命中多个步骤，命中结果保持场景内原始顺序；无命中时报错退出。
- 未传 `-step` 时执行全部步骤。
- `-scenario-dir` 模式 MUST NOT 接受 `-step`；需要调试目录中的单个步骤时，调用方应改用对应的 `-scene` 文件。

#### Scenario: 按序号选择
- **WHEN** `-step 3` 且场景有 5 个步骤
- **THEN** 只执行第 3 个步骤

#### Scenario: 按名称子串选择
- **WHEN** `-step 登录` 且场景中名为「登录」「登录校验」的步骤存在
- **THEN** 这两个步骤按原顺序被执行，其余跳过

#### Scenario: 序号越界
- **WHEN** `-step 9` 但场景只有 5 个步骤
- **THEN** 打印 out of range 错误并以退出码 1 退出

#### Scenario: 名称无命中
- **WHEN** `-step 不存在` 且无任何步骤名包含该子串
- **THEN** 打印 no step matches 错误并以退出码 1 退出

#### Scenario: 目录模式使用步骤选择
- **WHEN** 同时传入 `-scenario-dir tests/api/scenarios` 和 `-step 3`
- **THEN** 工具报告参数配置错误，不发送任何目标请求

### Requirement: 执行进度与退出码

工具 SHALL 按序执行步骤并输出结果：

- 单场景模式继续为每个步骤打印 `[序号] 步骤名 PASS/FAIL`，完成后打印 `N/N passed`。
- 目录模式 MUST 在每个场景结果前输出其相对路径，并保留该场景的步骤结果和场景级汇总。
- 目录模式 MUST 在全部场景处理完成后输出套件级场景和步骤汇总。
- 单场景或目录中任一步骤失败时最终退出码为 1；全部通过为 0。
- 目录中的读取、解析或配置错误 MUST 被计入失败并继续处理其他可执行场景。

#### Scenario: 全部通过
- **WHEN** 场景 3 个步骤全部通过
- **THEN** 打印 `3/3 passed` 并以退出码 0 退出

#### Scenario: 单场景存在失败步骤
- **WHEN** 场景 3 个步骤中有 1 个失败
- **THEN** 打印 `2/3 passed` 并以退出码 1 退出

#### Scenario: 目录场景结果带路径
- **WHEN** `smoke/sso.yml` 被目录模式执行
- **THEN** 终端输出明确包含 `smoke/sso.yml`，并能区分该文件与其他场景的同名步骤

#### Scenario: 目录部分失败后完成汇总
- **WHEN** 目录中一个场景失败而其他场景执行完成
- **THEN** 工具继续完成其他场景、输出整体失败汇总并以退出码 1 退出
