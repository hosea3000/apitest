# scene-definition Specification

## Purpose
TBD - created by archiving change initial-project-specs. Update Purpose after archive.
## Requirements
### Requirement: 场景文件顶层结构
场景文件 SHALL 是 YAML 文档，顶层包含 `base`、`vars`、`steps` 三个字段。

- `base`：服务地址，必须是非空值；CLI 不再提供命令行覆盖，最终为空时运行 MUST 失败并报错。
- `vars`：预置变量 map（变量名 → 字符串），供后续步骤以 `{{var}}` 引用。
- `steps`：按序执行的步骤列表。

#### Scenario: 场景同时提供 base 与 vars
- **WHEN** 场景文件定义 `base: http://127.0.0.1:8003` 与 `vars: {email: test@example.com}`
- **THEN** 工具以该 base 为服务地址，email 变量在后续步骤可用

#### Scenario: 场景缺少 base
- **WHEN** 场景文件未定义 `base`
- **THEN** 工具报错退出，不发起任何请求

#### Scenario: 场景 base 为空
- **WHEN** 场景文件的 `base` 为空字符串且 CLI 未提供任何覆盖参数
- **THEN** 工具报错退出，不发起任何请求

### Requirement: 步骤字段
每个步骤 SHALL 包含 `name`、`method`、`path`、`query`、`body`、`status`、`expect`、`save` 字段。

- `name`：步骤名，用于 `-step` 的名称匹配。
- `method`：HTTP 方法，省略时默认 `GET`。
- `path`：请求路径，不以 `/` 开头时自动补上 `/`。
- `query`：GET query 参数 map，支持 `{{var}}` 模板。
- `body`：任意 JSON 结构，支持 `{{var}}` 模板。
- `status`：期望 HTTP 状态码，0 或省略表示不校验。
- `expect`：响应字段断言，见 response-validation 能力。
- `save`：响应字段保存为变量，见 response-validation 能力。

#### Scenario: 省略 method 默认 GET
- **WHEN** 步骤只定义 `path` 未定义 `method`
- **THEN** 工具以 GET 方法发起请求

#### Scenario: path 缺省开头的斜杠
- **WHEN** 步骤定义 `path: sso/checkLogin`
- **THEN** 工具请求 `base + /sso/checkLogin`

### Requirement: expect 字段的两种形式
`expect` SHALL 是响应点路径到期望值的 map，支持两种值形式：

- 标量（字符串/数字/布尔）：精确匹配，数字按数值比较（`1` 与 `"1"` 视为相等）。
- map：一组断言操作符，可叠加多个操作符同时校验。

#### Scenario: 标量精确匹配
- **WHEN** 步骤定义 `expect: {code: 200}` 且响应 `code` 为 200
- **THEN** 该校验通过

#### Scenario: 操作符 map 叠加校验
- **WHEN** 步骤定义 `expect: {data.tokenValue: {not_empty: true, type: string, length: 36}}`
- **THEN** 三个操作符全部满足该校验通过，任一不满足则失败

### Requirement: 响应字段点路径
`expect` 与 `save` 的字段名 SHALL 使用点路径从响应 JSON 中取值，如 `data.userInfo.email`、`code`。路径逐级解析为 map 键，中间某级不是 map 或键不存在视为未找到。

#### Scenario: 嵌套字段取值
- **WHEN** 响应为 `{"data":{"userInfo":{"email":"x@y.com"}}}` 且断言路径为 `data.userInfo.email`
- **THEN** 取到 `x@y.com`

#### Scenario: 路径中的字段不存在
- **WHEN** 断言路径为 `data.tokenValue` 但响应中无该字段
- **THEN** 该校验失败并提示 not found
