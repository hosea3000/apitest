## MODIFIED Requirements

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
