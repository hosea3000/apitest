# response-validation Specification

## Purpose
TBD - created by archiving change initial-project-specs. Update Purpose after archive.
## Requirements
### Requirement: 断言操作符
`expect` 的操作符 map SHALL 支持以下断言操作符，可叠加多个：

- `not_empty`：值非空（nil、空串、0、false、空数组、空 map 视为空）。
- `type`：值类型，取值 `string`/`number`/`bool`/`array`/`object`/`null`。
- `contains`：字符串包含子串，或数组包含某元素。
- `length`：字符串/数组/map 的长度，参数必须为数字。
- `eq`/`=`/`==`：相等（数字按数值比较）。
- `ne`/`!=`：不等。
- `gt`/`gte`/`lt`/`lte`：数字比较，参数与值都必须可转数字。
- 未知操作符：该断言失败。

#### Scenario: not_empty 校验
- **WHEN** 断言 `data.tokenValue: {not_empty: true}` 且值为空串
- **THEN** 该断言失败

#### Scenario: type 校验
- **WHEN** 断言 `data.tokenValue: {type: string}` 且值为字符串
- **THEN** 该校验通过

#### Scenario: contains 数组元素
- **WHEN** 断言 `data.roles: {contains: admin}` 且数组包含 `admin`
- **THEN** 该校验通过

#### Scenario: 数字比较
- **WHEN** 断言 `data.total: {gte: 100}` 且值为 120
- **THEN** 该校验通过

#### Scenario: 未知操作符
- **WHEN** 断言包含操作符 `foo`
- **THEN** 该断言失败并提示 unknown operator

### Requirement: save 变量保存
`save` SHALL 将响应字段按点路径取值保存为变量，供后续步骤使用：

- 语法为 `响应点路径: 变量名`。
- 字段不存在时该步骤失败。
- 保存的变量为字符串形式。
- 步骤失败时，该步骤 `save` 写入的变量会被撤销（删除），不影响其他步骤写入的变量。

#### Scenario: 保存 token 供后续步骤使用
- **WHEN** 步骤 A 定义 `save: {data.tokenValue: token}` 且响应含该字段，步骤 B 的 query 引用 `{{token}}`
- **THEN** 步骤 B 请求中使用步骤 A 保存的 token 值

#### Scenario: save 字段不存在
- **WHEN** 步骤定义 `save: {data.tokenValue: token}` 但响应无该字段
- **THEN** 该步骤失败并提示 save not found

### Requirement: 响应解析与状态码校验
步骤对响应 SHALL 进行如下校验：

- 期望 `status` 大于 0 时，响应 HTTP 状态码必须等于该值，否则步骤失败。
- 响应体必须为合法 JSON，否则步骤失败。
- 状态码校验失败时不继续做字段断言。

#### Scenario: 状态码不匹配
- **WHEN** 步骤期望 `status: 200` 但服务返回 500
- **THEN** 步骤失败，并输出请求信息与响应体

#### Scenario: 非 JSON 响应
- **WHEN** 服务返回非 JSON 文本
- **THEN** 步骤失败并提示 non-json response

### Requirement: 失败诊断输出
步骤失败时 SHALL 向 stderr 输出诊断信息，便于定位问题：

- 每条断言失败输出 `expect 字段: 原因`。
- 步骤失败时输出完整请求（method + URL + query + body）与响应体。

#### Scenario: 断言失败输出
- **WHEN** 断言 `data.userInfo.email` 未找到
- **THEN** stderr 输出 `expect data.userInfo.email: not found` 及完整响应体

#### Scenario: 失败步骤输出请求信息
- **WHEN** 步骤失败
- **THEN** stderr 输出 `request: GET base/path`、query、body 与 `resp:` 响应体

