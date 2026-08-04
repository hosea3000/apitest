# web-scene-configuration Specification

## Purpose
TBD - created by archiving change web-apitest-binance-ui. Update Purpose after archive.
## Requirements
### Requirement: Web 模式入口
工具 SHALL 支持通过 `-web` 启动本地 Web 服务；未指定监听地址时 MUST 监听 `127.0.0.1:8080`，且 Web 模式不得要求 `-scene` 或 `-scene-dir` 参数。

- `-scene-dir`：可选的场景根目录；省略时默认使用当前工作目录的 `./scenarios`。
- Web 模式 MUST 使用指定的场景根目录发现、读取和运行场景。
- Web 启动不接受 CLI `-base` 参数；页面仍可通过运行时配置提交 Base URL 覆盖。

#### Scenario: 默认启动 Web 模式
- **WHEN** 用户从包含 `scenarios` 目录的当前工作目录运行 `apitest -web`
- **THEN** 工具在 `127.0.0.1:8080` 提供网页入口，使用 `./scenarios` 作为场景根目录，且不因缺少执行输入退出

#### Scenario: 显式指定场景目录
- **WHEN** 用户运行 `apitest -web -scene-dir ./tests/api/scenarios`
- **THEN** Web 服务使用该目录作为场景根目录，不要求目录位于 `./scenarios`

#### Scenario: 显式开放局域网
- **WHEN** 用户运行 `apitest -web -listen 0.0.0.0:8080`
- **THEN** Web 服务使用指定监听地址提供相同页面和 API，且不要求账号、访问令牌或运行前确认

#### Scenario: Web 通过页面覆盖 Base
- **WHEN** 用户在 Web 页面中将场景 Base 改为 `http://127.0.0.1:9000` 后运行
- **THEN** 本次运行使用新的 Base，且不需要启动参数 `-base`

#### Scenario: 拒绝旧目录参数
- **WHEN** 用户运行 `apitest -web -scenario-dir ./tests/api/scenarios`
- **THEN** 工具将 `-scenario-dir` 报告为未知参数并以退出码 2 退出

### Requirement: 场景目录发现
Web 服务 SHALL 从配置的场景根目录递归读取场景，只发现该目录及其子目录中的 `.yml` 或 `.yaml` 常规文件，不读取目录之外的文件。

- 列表中的场景名称 MUST 是相对于场景根目录的路径，并使用 `/` 作为分隔符。
- 场景列表 MUST 保持稳定的相对路径顺序。
- Web 服务 MUST 与 CLI 使用一致的递归发现和路径边界校验规则。

#### Scenario: 列出根目录和子目录场景
- **WHEN** 场景根目录包含 `sso.yml` 和 `smoke/login.yml`，浏览器请求 `GET /api/scenarios`
- **THEN** 响应包含 `sso.yml` 和 `smoke/login.yml`，并按稳定顺序返回

#### Scenario: 忽略非 YAML 文件
- **WHEN** 场景根目录或子目录包含 `README.md` 和 `config.json`
- **THEN** `GET /api/scenarios` 不返回这些文件

#### Scenario: 读取合法场景详情
- **WHEN** 浏览器请求 `GET /api/scenarios/sso.yml` 且文件可解析
- **THEN** 响应包含场景 `base`、初始 `vars`，以及按 YAML 原顺序排列的步骤序号、名称、有效 method 和 path

#### Scenario: 读取合法嵌套场景详情
- **WHEN** 浏览器请求嵌套场景 `smoke/login.yml` 且文件可解析
- **THEN** 响应包含场景 `base`、初始 `vars`，以及按 YAML 原顺序排列的步骤序号、名称、有效 method 和 path

#### Scenario: 拒绝目录穿越
- **WHEN** 客户端使用绝对路径、`..`、反斜杠或解析后位于场景根目录之外的路径请求场景
- **THEN** 服务返回客户端错误，且不读取场景根目录之外的路径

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
