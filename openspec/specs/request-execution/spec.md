# request-execution Specification

## Purpose
TBD - created by archiving change initial-project-specs. Update Purpose after archive.
## Requirements
### Requirement: 命令行入口
工具以 `apitest` 命令运行，SHALL 提供 `-scene`、`-scene-dir`、`-step` 三个参数，且 MUST NOT 提供 CLI `-base` 参数。

- `-scene`：单个场景文件路径。
- `-scene-dir`：递归执行场景根目录下的全部 `.yml`/`.yaml` 场景。
- `-step`：只执行指定步骤，见「步骤选择」需求；仅允许与 `-scene` 一起使用。
- 场景服务地址只能从 YAML 的 `base` 字段取得。
- `-scene` 与 `-scene-dir` 同时提供或都未提供时，工具 MUST 打印 usage 到 stderr 并以退出码 2 退出。

#### Scenario: 执行单个场景
- **WHEN** 用户运行 `apitest -scene scene.yml` 且场景包含非空 `base`
- **THEN** 工具使用场景文件中的 `base` 执行该场景，不要求也不接受 CLI `-base`

#### Scenario: 执行场景目录
- **WHEN** 用户运行 `apitest -scene-dir tests/api/scenarios` 且未指定 `-step`
- **THEN** 工具递归执行该目录中的 YAML 场景，并让每个场景使用自身的 `base`

#### Scenario: 未传执行输入
- **WHEN** 用户运行 `apitest` 且未提供 `-scene` 或 `-scene-dir`
- **THEN** 打印 usage 到 stderr 并以退出码 2 退出

#### Scenario: 同时传入两个执行输入
- **WHEN** 用户同时传入 `-scene scene.yml` 和 `-scene-dir tests/api/scenarios`
- **THEN** 打印 usage 到 stderr 并以退出码 2 退出

#### Scenario: 目录入口禁止步骤选择
- **WHEN** 用户同时传入 `-scene-dir tests/api/scenarios` 和 `-step 3`
- **THEN** 工具报告参数错误并以退出码 2 退出，且不发送目标请求

#### Scenario: 拒绝已移除的 base 参数
- **WHEN** 用户运行 `apitest -scene scene.yml -base http://127.0.0.1:8003`
- **THEN** 工具将 `-base` 报告为未知参数并以退出码 2 退出，且不发送目标请求

### Requirement: 场景文件读取与解析
工具读取并解析场景文件，失败时 SHALL 打印错误并以退出码 1 退出。

- 文件读取失败（不存在/不可读）MUST 报错。
- YAML 解析失败 MUST 报错。

#### Scenario: 场景文件不存在
- **WHEN** `-scene` 指向不存在的文件
- **THEN** 打印 read scene 错误并以退出码 1 退出

#### Scenario: YAML 语法错误
- **WHEN** 场景文件内容不是合法 YAML
- **THEN** 打印 parse scene 错误并以退出码 1 退出

### Requirement: 步骤选择
`-step` SHALL 支持两种匹配方式，均可与场景内步骤筛选：

- 纯数字：按序号（1-based）选取，越界时报错退出。
- 其他字符串：按名称子串匹配，可命中多个步骤，命中结果保持场景内原始顺序；无命中时报错退出。
- 未传 `-step` 时执行全部步骤。
- `-scene-dir` 模式 MUST NOT 接受 `-step`；需要调试目录中的单个步骤时，调用方应改用对应的 `-scene` 文件。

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
- **WHEN** 同时传入 `-scene-dir tests/api/scenarios` 和 `-step 3`
- **THEN** 工具报告参数配置错误，不发送任何目标请求

### Requirement: HTTP 请求构建与发送
每个步骤 SHALL 按 `method`、`path`、`query`、`headers`、`remove_headers`、`body` 构建并发送请求：

- 完整 URL 为 `base + path`，`query` 非空时以 `?k=v&k2=v2` 拼接，query 值中的空格编码为 `%20`。
- 有效 header 按内置默认值、场景级 `headers`、步骤级 `headers` 的顺序合并；后者覆盖前者，名称比较大小写不敏感。
- `remove_headers` 在 header 合并后执行，移除对应名称的有效 header。
- Header 值支持 `{{var}}` 模板，并在每个步骤发送前按当前变量渲染。
- `body` 存在时默认以 `application/json` 为 Content-Type 发送；显式配置的场景或步骤 header 可以覆盖该默认值。
- 请求使用 10 秒超时的 HTTP 客户端。
- 请求构建失败（如非法 URL）或发送失败（网络错误）时该步骤失败并打印错误。

#### Scenario: GET 请求带 query
- **WHEN** 步骤定义 `method: GET`、`path: /sso/checkLogin`、`query: {tokenValue: abc}`
- **THEN** 工具请求 `base/sso/checkLogin?tokenValue=abc`

#### Scenario: POST 请求带 JSON body
- **WHEN** 步骤定义 `method: POST`、`path: /sso/doLogin`、`body: {userName: x, password: y}`
- **THEN** 工具以 `application/json` 头向 `base/sso/doLogin` 发送该 JSON

#### Scenario: 请求合并场景和步骤 header
- **WHEN** 场景定义 `headers: {X-Client-ID: apitest, X-Region: default}`，步骤定义 `headers: {X-Region: cn, X-Trace-ID: trace-1}`
- **THEN** 请求包含 `X-Client-ID: apitest`、`X-Region: cn` 和 `X-Trace-ID: trace-1`

#### Scenario: 显式 header 覆盖默认 Content-Type
- **WHEN** body 存在且步骤定义 `headers: {Content-Type: application/custom+json}`
- **THEN** 请求使用 `application/custom+json` 作为 Content-Type

### Requirement: 模板渲染
`{{var}}` 模板 SHALL 在 body、query、headers、path 和 expect 的字符串值中都被替换为对应变量值：

- 变量来源为场景 `vars` 预置值与步骤 `save` 写入值（见 response-validation 能力）。
- 替换作用于字符串值；body、headers 和 expect 中任意嵌套结构（map/数组）都会递归替换。
- 变量名使用 `{{变量名}}` 形式，未定义的变量保持原样。
- 场景级 header 也 SHALL 在每个步骤发送前按该时刻的变量表渲染。

#### Scenario: expect 字符串使用变量
- **WHEN** 变量 `host=https://example.com` 且 `expect: {data.url: {contains: "{{host}}"}}`
- **THEN** 断言使用 `https://example.com` 作为 contains 的期望值

#### Scenario: path 中使用变量
- **WHEN** 变量 `id=42` 且 `path: /user/{{id}}`
- **THEN** 请求路径为 `/user/42`

#### Scenario: body 嵌套结构替换
- **WHEN** 变量 `token=abc` 且 body 为 `{data: {t: "{{token}}"}}`
- **THEN** 发送的 body 为 `{"data":{"t":"abc"}}`

#### Scenario: Header 使用当前变量
- **WHEN** 场景 header 为 `Authorization: "Bearer {{token}}"`，前一步保存 `token=abc`
- **THEN** 后续步骤发送 `Authorization: Bearer abc`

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
