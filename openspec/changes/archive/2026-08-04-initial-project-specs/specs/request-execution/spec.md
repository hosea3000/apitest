## ADDED Requirements

### Requirement: 命令行入口
工具以 `apitest` 命令运行，SHALL 提供 `-scene`、`-base`、`-step` 三个参数。

- `-scene`：场景文件路径，必填，缺省时打印 usage 并以退出码 2 退出。
- `-base`：服务地址，覆盖场景文件中的 `base`。
- `-step`：只执行指定步骤，见「步骤选择」需求。

#### Scenario: 未传 -scene
- **WHEN** 运行 `apitest` 且未提供 `-scene`
- **THEN** 打印 usage 到 stderr 并以退出码 2 退出

#### Scenario: -base 覆盖场景 base
- **WHEN** 场景内 `base` 为 A，命令行传 `-base B`
- **THEN** 所有请求发往 B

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

### Requirement: HTTP 请求构建与发送
每个步骤 SHALL 按 `method`、`path`、`query`、`body` 构建并发送请求：

- 完整 URL 为 `base + path`，`query` 非空时以 `?k=v&k2=v2` 拼接，query 值中的空格编码为 `%20`。
- `body` 存在时以 `application/json` 为 Content-Type 发送。
- 请求使用 10 秒超时的 HTTP 客户端。
- 请求构建失败（如非法 URL）或发送失败（网络错误）时该步骤失败并打印错误。

#### Scenario: GET 请求带 query
- **WHEN** 步骤定义 `method: GET`、`path: /sso/checkLogin`、`query: {tokenValue: abc}`
- **THEN** 工具请求 `base/sso/checkLogin?tokenValue=abc`

#### Scenario: POST 请求带 JSON body
- **WHEN** 步骤定义 `method: POST`、`path: /sso/doLogin`、`body: {userName: x, password: y}`
- **THEN** 工具以 `application/json` 头向 `base/sso/doLogin` 发送该 JSON

### Requirement: 模板渲染
`{{var}}` 模板 SHALL 在 body、query、path 中都被替换为对应变量值：

- 变量来源为场景 `vars` 预置值与步骤 `save` 写入值（见 response-validation 能力）。
- 替换作用于字符串值；body 中任意嵌套结构（map/数组）都会递归替换。
- 变量名使用 `{{变量名}}` 形式，未定义的变量保持原样。

#### Scenario: path 中使用变量
- **WHEN** 变量 `id=42` 且 `path: /user/{{id}}`
- **THEN** 请求路径为 `/user/42`

#### Scenario: body 嵌套结构替换
- **WHEN** 变量 `token=abc` 且 body 为 `{data: {t: "{{token}}"}}`
- **THEN** 发送的 body 为 `{"data":{"t":"abc"}}`

### Requirement: 执行进度与退出码
工具 SHALL 按序执行步骤并输出结果：

- 每个步骤打印 `[序号] 步骤名 PASS/FAIL`。
- 全部执行完后打印 `N/N passed`。
- 任一步骤失败则最终退出码为 1，全部通过为 0。

#### Scenario: 全部通过
- **WHEN** 场景 3 个步骤全部通过
- **THEN** 打印 `3/3 passed` 并以退出码 0 退出

#### Scenario: 存在失败步骤
- **WHEN** 场景 3 个步骤中有 1 个失败
- **THEN** 打印 `2/3 passed` 并以退出码 1 退出
