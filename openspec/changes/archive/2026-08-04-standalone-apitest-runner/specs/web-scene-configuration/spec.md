## MODIFIED Requirements

### Requirement: Web 模式入口

工具 SHALL 支持通过 `-web` 启动本地 Web 服务；未指定监听地址时 MUST 监听 `127.0.0.1:8080`，且 Web 模式不得要求 `-scene` 或 `-scenario-dir` 参数。

- `-scenario-dir`：可选的场景根目录；省略时默认使用当前工作目录的 `./scenarios`。
- Web 模式 MUST 使用指定的场景根目录发现、读取和运行场景。

#### Scenario: 默认启动 Web 模式
- **WHEN** 用户从包含 `scenarios` 目录的当前工作目录运行 `apitest -web`
- **THEN** 工具在 `127.0.0.1:8080` 提供网页入口，使用 `./scenarios` 作为场景根目录，且不因缺少执行输入退出

#### Scenario: 显式指定场景目录
- **WHEN** 用户运行 `apitest -web -scenario-dir ./tests/api/scenarios`
- **THEN** Web 服务使用该目录作为场景根目录，不要求目录位于 `./scenarios`

#### Scenario: 显式开放局域网
- **WHEN** 用户运行 `apitest -web -listen 0.0.0.0:8080`
- **THEN** Web 服务使用指定监听地址提供相同页面和 API，且不要求账号、访问令牌或运行前确认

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

#### Scenario: 读取合法嵌套场景详情
- **WHEN** 浏览器请求嵌套场景 `smoke/login.yml` 且文件可解析
- **THEN** 响应包含场景 `base`、初始 `vars`，以及按 YAML 原顺序排列的步骤序号、名称、有效 method 和 path

#### Scenario: 拒绝目录穿越
- **WHEN** 客户端使用绝对路径、`..`、反斜杠或解析后位于场景根目录之外的路径请求场景
- **THEN** 服务返回客户端错误，且不读取场景根目录之外的路径
