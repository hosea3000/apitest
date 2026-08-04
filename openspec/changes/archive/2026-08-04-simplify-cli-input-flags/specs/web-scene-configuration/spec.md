## MODIFIED Requirements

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
