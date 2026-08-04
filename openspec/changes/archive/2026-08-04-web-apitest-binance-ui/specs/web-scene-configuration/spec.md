# web-scene-configuration Specification

## ADDED Requirements

### Requirement: Web 模式入口

工具 SHALL 支持通过 `-web` 启动本地 Web 服务；未指定监听地址时 MUST 监听 `127.0.0.1:8080`，且 Web 模式不得要求 `-scene` 参数。

#### Scenario: 默认启动 Web 模式

- **WHEN** 用户从包含 `scenarios` 目录的当前工作目录运行 `apitest -web`
- **THEN** 工具在 `127.0.0.1:8080` 提供网页入口，且不因缺少 `-scene` 退出

#### Scenario: 显式开放局域网

- **WHEN** 用户运行 `apitest -web -listen 0.0.0.0:8080`
- **THEN** Web 服务使用指定监听地址提供相同页面和 API，且不要求账号、访问令牌或运行前确认

### Requirement: 场景目录发现

Web 服务 SHALL 从进程当前工作目录下的 `./scenarios` 读取场景，只发现该目录的直接 YAML 文件，不读取子目录或目录之外的文件。

#### Scenario: 列出场景

- **WHEN** 浏览器请求 `GET /api/scenarios`
- **THEN** 响应只包含 `./scenarios` 下的 `.yml` 或 `.yaml` 文件名，并保持稳定的文件名顺序

#### Scenario: 读取合法场景详情

- **WHEN** 浏览器请求 `GET /api/scenarios/sso.yml` 且文件可解析
- **THEN** 响应包含场景 `base`、初始 `vars`，以及按 YAML 原顺序排列的步骤序号、名称、有效 method 和 path

#### Scenario: 拒绝目录穿越

- **WHEN** 客户端使用 `..`、路径分隔符、子目录或非 YAML 文件名请求场景
- **THEN** 服务返回客户端错误，且不读取 `./scenarios` 之外的路径

### Requirement: 运行时配置编辑

配置页面 SHALL 允许用户选择场景、修改本次运行的 base、变量和步骤选择；提交配置 MUST 不写回场景 YAML。

#### Scenario: 覆盖 base 和变量

- **WHEN** 用户把场景的 base 改为 `http://127.0.0.1:9000` 并修改变量 `email` 后提交
- **THEN** 本次运行使用新的 base 和变量值，原始 YAML 文件内容保持不变

#### Scenario: 省略变量覆盖

- **WHEN** `POST /api/run` 未提供 `vars`
- **THEN** 本次运行使用场景文件中的初始变量

#### Scenario: 使用空变量覆盖

- **WHEN** `POST /api/run` 明确提供空的 `vars` map
- **THEN** 本次运行使用空的初始变量表，而不是隐式恢复场景变量

### Requirement: 步骤选择

网页 SHALL 支持与 CLI 相同的步骤选择器：纯数字按 1-based 序号选择，其他字符串按步骤名称子串匹配，可命中多个步骤并保持原始顺序。

#### Scenario: 按序号选择步骤

- **WHEN** 用户提交 `step: "3"` 且场景至少有 3 个步骤
- **THEN** 只执行原场景中的第 3 个步骤

#### Scenario: 按名称子串选择步骤

- **WHEN** 用户提交 `step: "登录"` 且多个步骤名称包含“登录”
- **THEN** 所有命中的步骤按场景原顺序执行

#### Scenario: 选择器无匹配

- **WHEN** 用户提交没有命中任何步骤的 `step`
- **THEN** API 返回 4xx 配置错误，且不发送任何目标请求

### Requirement: 配置前置校验

Web API SHALL 在执行前校验场景、最终 base 和步骤选择；校验失败 MUST 返回 4xx 和可展示的错误信息，且不得发送目标请求。

#### Scenario: 缺少 base

- **WHEN** 场景和请求都没有提供 base
- **THEN** API 返回 4xx 配置错误，并确认没有目标请求被发送

#### Scenario: 场景不存在

- **WHEN** 客户端提交不存在的场景名
- **THEN** API 返回 4xx 配置错误，并不尝试读取场景目录之外的文件
