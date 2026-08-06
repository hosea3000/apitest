---
name: generate-scene
description: 生成 scene、接口测试场景或 YAML 场景文件。Use when the user provides an OpenAPI/Swagger/interface description file, asks to inspect the current HTTP API code, or wants endpoint response and boundary analysis before generating apitest scenes.
---

# Generate Scene

根据接口描述文件或当前代码，先确认真实的 HTTP 接口行为，再结合用户指定的范围生成可执行的 `apitest` scene YAML。不要凭接口名称、注释或常见 REST 约定猜测返回值。

## 工作顺序

1. 读取当前仓库的 `AGENTS.md`、`README.md` 和已有 `scenarios/` 示例，确认 scene 语法、项目约定和危险接口。
2. 确定接口来源：
   - 用户给出的 OpenAPI/Swagger JSON 或 YAML：读取 `paths`、参数、`requestBody`、响应 schema/example 和 security。
   - 用户给出的其他接口描述：先识别格式；无法可靠解析的部分标为未知，不要自行补全。
   - 当前代码：搜索路由注册、controller/handler、请求 DTO、校验标签或校验函数、响应 DTO/包装结构、认证 middleware、错误处理和相关测试。
3. 沿调用链核对行为。代码、可执行测试和实际示例优先于注释；接口描述与代码冲突时记录冲突，并以用户明确指定的目标和更接近运行时的证据为准。
4. 建立接口清单后再设计场景，不要边读一个接口边直接写 YAML。
5. 结合用户输入确定覆盖范围、测试数据、环境、认证方式、是否允许写入/删除数据，以及输出文件路径。
6. 生成 scene 文件，随后检查 YAML 结构、模板引用、断言路径和 runner 支持范围。

## 接口清单

内部先整理每个接口的以下事实；在输出中用简表汇报，除非用户只要求文件：

| 项目 | 内容 |
|---|---|
| endpoint | HTTP 方法和路径，含 path 参数 |
| input | query、path、header、JSON body 的字段、类型、必填性、默认值 |
| boundary | min/max、长度、格式、正则、枚举、空值、重复值和业务前置条件 |
| auth | 是否需要认证、认证 header/query、权限或角色 |
| success | 已确认的 HTTP 状态、响应 JSON 结构和稳定字段 |
| failure | 已确认的参数错误、未认证、无权限、资源不存在和业务错误返回 |
| side effect | 是否创建、修改、删除、发送消息或依赖外部服务 |
| evidence | 来源文件和行号；不确定项标为 `unknown` |

当前代码分析至少检查：

- 路由方法和最终路径，不只看 handler 名称。
- 请求绑定和校验失败的实际 HTTP 状态码及响应 JSON。
- 成功和失败响应是否使用统一包装，例如 `code`、`message`、`data`。
- 中间件是否在 handler 之前拒绝请求，以及 token/cookie/header 的真实名称。
- handler 调用的业务服务对空值、边界值、重复资源和不存在资源的处理。
- 测试、示例和 fixture 中可复用的安全数据。不要把生产凭据写入 scene。

## 场景设计

按用户范围选择最小但有意义的覆盖集：

- **smoke**：每个目标接口至少一个成功或安全可达性用例。
- **validation**：每个已确认的必填字段至少覆盖缺失；对已确认的长度、数值、格式和枚举约束覆盖边界值及越界值。
- **auth**：已确认需要认证的接口覆盖缺失、无效或过期凭据；权限差异只有在代码或描述明确时才生成。
- **state flow**：只有在用户允许副作用且有可控测试数据时，才串联创建、读取、更新、删除或登录、登出流程。
- **not found/conflict**：仅当代码或描述能证明返回行为时生成不存在资源、重复资源等用例。

规则：

- 用户明确指定的用例优先；没有指定时默认安全优先，先生成只读和参数校验场景。
- 不为删除、注销、真实注册、支付、发送消息等破坏性操作自动造数据或自动执行。缺少隔离数据时保留为未覆盖项，并在结果中说明需要用户提供 fixture 或明确授权。
- 不猜精确状态码、业务 `code`、错误文案或响应字段。证据不足时省略对应断言，并在汇报中列出未知项；不要用 `ne: 200` 伪装成已知契约。
- 不把不稳定字段（时间、随机 ID、签名、token 本身）写成固定值；使用 `not_empty`、`type`、`length` 或 `save` 做稳定校验。
- 一条 step 只表达一个请求和一组相关断言。需要前一步返回值时，用 `save` 保存并通过 `{{var}}` 引用。
- 失败 step 不会中止场景，且失败 step 的 `save` 不会生效；依赖变量的步骤必须放在成功的前置步骤之后，并避免让负向用例破坏主流程。
- 接口需要 multipart、表单、文件上传、WebSocket、流式响应或非 JSON 响应时，先说明当前 runner 不支持或要求 JSON 响应；不要生成看似可执行但实际无效的 YAML。

## Scene 约束

生成文件必须遵守当前 runner 的格式：

- 顶层至少有非空 `base` 和 `steps`。用户未提供 `base` 时先询问；只有用户明确允许占位时才使用占位地址，并加 YAML 注释。
- 可使用顶层 `vars`、`headers`；变量值按字符串替换，不能写表达式或环境变量语法。
- step 使用 `name`、`method`、`path`、`query`、`headers`、`remove_headers`、`body`、`status`、`expect`、`save`；不要添加 runner 未支持的字段。
- `body` 会序列化为 JSON。包含 `{{var}}` 的 YAML 字符串必须加引号。
- `expect` 的字段路径只支持 JSON 对象点路径，不支持数组下标；数组只能断言 `type`、`length` 或 `contains`。
- 只使用已支持的断言：标量精确匹配，或 `not_empty`、`type`、`contains`、`length`、`eq`/`=`/`==`、`ne`/`!=`、`gt`、`gte`、`lt`、`lte`。
- 响应必须是可解析 JSON，即使只检查 `status` 也不能把纯文本或空响应当作成功场景。
- `status` 只在预期 HTTP 状态有证据时填写；未知状态不要臆造。
- 场景级 header 只放所有步骤都需要的值；认证 header 在登录后通过模板引用，匿名步骤用 `remove_headers` 明确移除。
- 复用已有场景的风格，但不要直接复制其中的环境地址、账号、token 或业务断言作为新接口事实。

## 断言写法速查

`expect` 的 key 使用 JSON 对象点路径，例如 `data.user.email`；不支持数组下标。字段值可以直接写标量，也可以写操作符 map。一个字段配置多个操作符时，所有操作符都必须通过。

```yaml
expect:
  code: 200
  data.name:
    type: string
  data.id:
    type: number
    gt: 0
  data.token:
    not_empty: true
    type: string
    contains: "Bearer"
  data.items:
    type: array
    length: 2
```

- `type`：检查 `string`、`number`、`bool`、`array`、`object` 或 `null`。
- `not_empty: true`：检查非空；`null`、`""`、`0`、`false`、空数组和空对象都视为空。
- `contains`：字符串包含子串，或数组包含指定元素。
- `length`：检查字符串长度、数组元素数或对象字段数。
- `eq`、`=`、`==`：相等；`ne`、`!=`：不相等。
- `gt`、`gte`、`lt`、`lte`：数值大于、大于等于、小于和小于等于。

模板用在断言参数中时必须加引号，例如 `contains: "{{host}}"`。不稳定字段优先使用 `not_empty`、`type`、`length`、`contains` 或数值范围，不要写死随机 token、时间和 ID。响应字段不存在、类型不匹配、包含判断失败或未知操作符都会使 step 失败。

## 文件策略

- 用户指定路径时写入该路径；否则按仓库约定写入 `scenarios/<主题>.yml`。
- 生成前检查目标文件是否存在。存在时不要静默覆盖：询问是否更新，或选择一个新文件名。
- 一个流程有明确前后状态依赖时放在一个文件中；互不依赖的接口按用户范围拆成少量主题文件，不要为每个 step 创建文件。
- YAML 注释只标注环境变量、危险操作、待补数据和已知限制，不重复解释每个字段。

## 完成前检查

逐项检查：

1. 每个 step 的方法、最终路径、参数位置和 body 与来源一致。
2. 每个 `{{var}}` 都在顶层 `vars` 或前序成功 step 的 `save` 中定义，且字符串已加引号。
3. 每个 `save` 的响应路径确实存在且变量名不会覆盖不相关变量。
4. 每个精确断言都有来源；未确认行为没有伪断言。
5. 不存在数组下标、表达式、未支持的字段或非 JSON 响应假设。
6. 没有把真实密钥、生产账号或不可逆副作用写进文件。
7. 文件能按 README 的命令形式运行。只有用户明确要求执行且目标服务可达时，才运行场景；否则只做静态检查，不发真实请求。

## 输出

完成后按以下顺序简洁汇报：

1. 接口来源和发现的接口数量。
2. 生成文件路径及覆盖的成功、边界、认证和状态流用例。
3. 未覆盖项、未知行为、需要用户补充的 `base`/fixture/权限，以及是否存在破坏性操作。

如果关键输入缺失，只询问阻塞生成的问题：接口来源或路径、`base`、测试数据/认证、是否允许副作用、目标文件路径。不要为了追求完整而猜测。
