# apitest

黑盒 HTTP 接口场景运行器：不启动被测服务、不需要写测试脚本，只用 YAML 描述请求、变量和断言，然后按步骤调用真实接口。

![apitest](./image/apitest.png)

## 1. 准备

- Go 1.25 或更高版本。
- 被测服务已经启动，并且从运行 `apitest` 的机器可以访问。
- 每个场景文件配置服务根地址 `base`。命令行模式不提供 `-base` 参数覆盖地址，Web 页面可以临时覆盖。

工具只负责发请求和检查响应，不会启动、停止或 mock 被测服务。

## 2. 安装和第一次运行

### 在本仓库中运行

在仓库根目录执行：

```bash
go run ./cmd/apitest -scene scenarios/sso.yml
```

这条命令会读取 `scenarios/sso.yml`，按 `steps` 顺序执行。先把 YAML 中的 `base` 改成实际服务地址，再运行自己的场景。

### 安装命令

发布版本后，可以在业务项目中直接安装命令，不需要复制本仓库或场景文件：

```bash
go install github.com/hosea3000/apitest/cmd/apitest@latest

# or 永远安装最新的
GOPROXY=direct go install github.com/hosea3000/apitest/cmd/apitest@latest

```

安装后的命令不会自带场景。业务项目只维护自己的 YAML，例如：

```text
service-project/
└── tests/api/scenarios/
    ├── smoke/
    │   └── health.yml
    ├── regression/
    │   └── sso.yml
    └── destructive/
        └── account-delete.yml
```

从业务项目根目录执行：

```bash
apitest -scene-dir ./tests/api/scenarios
```

路径相对于当前工作目录，不是相对于 `apitest` 可执行文件所在目录。

### 使用 `generate-scene` skill

仓库提供了 [`skills/generate-scene/SKILL.md`](skills/generate-scene/SKILL.md)，用于让支持项目级 skill 的 AI 编程工具生成接口测试场景。它是开发辅助文档，不会被 `apitest` 命令自动执行，也不会替代场景运行器。

在仓库根目录打开支持 skill 的 AI 编程工具后，直接说明接口来源、`base`、测试范围和输出文件。例如：

```text
请使用 generate-scene skill，根据 openapi.yaml 生成用户接口的 smoke 和 validation 场景。
base 为 http://127.0.0.1:8003，只生成只读和参数校验用例，不执行真实请求，写入 scenarios/user.yml。
```

也可以要求它检查当前项目代码中的路由、请求校验和响应结构后再生成场景。skill 会先读取本仓库的 `AGENTS.md`、`README.md` 和已有场景，核对实际接口行为，再检查 YAML 的模板、断言和变量引用；缺少 `base`、认证信息或测试数据时会先询问。默认不会生成删除、注销、真实注册等破坏性操作，也不会在未明确要求时发送真实请求。

如果 AI 工具不会自动发现项目 skill，可在提示中明确引用 `skills/generate-scene/SKILL.md`。

## 3. 最小场景

下面是一个可以直接改造的场景。假设 `/health` 返回 `{"code":200}`：

```yaml
base: http://127.0.0.1:8003

steps:
  - name: 健康检查
    method: GET
    path: /health
    status: 200
    expect:
      code: 200
```

保存为 `health.yml` 后运行：

```bash
apitest -scene health.yml
```

成功时会看到类似输出：

```text
[01] 健康检查                                  PASS

1/1 passed
```

`path` 不以 `/` 开头时，运行器会自动补上。`base` 建议填写带协议的服务根地址，并且不要以 `/` 结尾，例如 `http://127.0.0.1:8003`。

## 4. 命令行用法

```text
apitest (-scene <file.yml> | -scene-dir <dir>) [-step <number-or-name>]
apitest -web [-scene-dir <dir>] [-listen <address>]
```

查看参数：

```bash
apitest -h
```

### 参数

| 参数 | 说明 |
|---|---|
| `-scene <file>` | 执行一个 YAML 场景文件，不能和 `-scene-dir` 同时使用。 |
| `-scene-dir <dir>` | 递归查找并执行目录下全部 `.yml`/`.yaml` 文件，不能和 `-scene` 同时使用。 |
| `-step <selector>` | 只执行单个场景中匹配的步骤，仅支持 `-scene` 模式。可以是 1-based 序号，也可以是名称子串。 |
| `-web` | 启动 Web 页面。Web 模式下由页面选择场景和步骤。 |
| `-listen <address>` | Web 监听地址，默认 `127.0.0.1:8080`。 |

### 执行单个场景

```bash
apitest -scene ./tests/api/scenarios/smoke/health.yml
```

### 调试指定步骤

按 1-based 序号执行：

```bash
apitest -scene ./tests/api/scenarios/sso.yml -step 3
```

按名称子串执行：

```bash
apitest -scene ./tests/api/scenarios/sso.yml -step 登录
```

名称匹配会执行所有命中的步骤，不是只执行第一个。指定步骤模式不会自动执行前面的步骤，因此依赖前序 `save` 变量的步骤不适合直接单独调试。

### 执行场景目录

```bash
apitest -scene-dir ./tests/api/scenarios
```

目录模式的规则：

- 递归读取普通 `.yml` 和 `.yaml` 文件，按相对路径排序后串行执行。
- 某个场景解析失败、请求失败或断言失败，不会阻止后续场景执行。
- 不同场景文件之间不共享变量；需要跨步骤传值时，步骤必须放在同一个 YAML 文件中。
- 目录为空或找不到场景文件会直接失败。
- 目录模式不支持 `-step`。

## 5. Web 页面

从当前工作目录的 `./scenarios` 读取场景并启动页面：

```bash
apitest -web
```

业务项目指定场景根目录：

```bash
apitest -web \
  -scene-dir ./tests/api/scenarios \
  -listen 127.0.0.1:8080
```

然后访问 <http://127.0.0.1:8080>，按以下步骤操作：

1. 在“场景”下拉框中选择 YAML 文件，页面会递归列出场景目录中的相对路径。
2. 检查或修改 `Base URL`。默认值来自场景的 `base`，修改只对本次运行有效，不会写回文件。
3. 检查或编辑变量。页面会先加载场景的 `vars`；页面提交的变量集合会覆盖本次运行的场景变量。
4. 在“执行步骤”输入框中填写单个编号、名称子串，或用英文逗号填写多个编号，例如 `3,1,2`；多个编号按输入顺序执行，不能重复。
5. 输入框留空表示按场景原始顺序执行全部步骤。页面默认展示全部步骤，展开任一步骤可以查看 method、path、query、headers、body、status、expect、save 等完整配置。
6. 点击“运行场景”，在右侧查看每一步的实际请求、响应和断言诊断。

Web 页面不修改 YAML，也不保存运行历史。默认只监听 `127.0.0.1`。如果显式监听 `0.0.0.0` 或其他局域网地址，请确认网络可信：当前 Web 模式没有登录、访问令牌或权限控制，能访问端口的人都可以执行场景并查看响应，不能暴露到公网。

Web 模式使用 `-scene-dir` 作为场景根目录，不使用命令行的 `-scene` 和 `-step`；步骤选择和执行顺序在页面中完成。

## 6. 场景文件格式

### 完整示例

```yaml
base: http://127.0.0.1:8003          # 服务地址（必填）

vars:                                # 预置变量，后续步骤用 {{email}} 引用
  email: test@example.com
  password: test-password

headers:                             # 场景级默认请求 header，所有步骤继承
  X-Client-ID: apitest
  Authorization: "Bearer {{token}}"

steps:                               # 一组按序执行的接口调用
  - name: 登录                        # 步骤名（用于 -step 匹配）
    method: POST                     # 默认 GET
    path: /sso/doLogin
    body:                            # JSON 请求体，支持 {{var}} 模板
      userName: "{{email}}"
      password: "{{password}}"
    status: 200                       # 期望 HTTP 状态码，0/省略不校验
    expect:                            # 响应字段断言（点路径，如 data.userInfo.email）；字符串值支持 {{var}}
      code: 200                        #   标量：精确匹配（数字按数值比）
      data.tokenValue:                 #   map：断言操作符，可叠加多个
        not_empty: true                 #     非空（nil/""/0/空数组/空map 视为空）
        type: string                     #     类型 string/number/bool/array/object/null
    save:                                # 把响应字段存成变量给后续步骤用
      data.tokenValue: token              #   响应点路径: 变量名

  - name: 查询当前用户
    path: /sso/me
    query:
      email: "{{email}}"
    expect:
      code: 200
      data.email: "{{email}}"

  - name: 匿名接口
    path: /public
    remove_headers:
      - Authorization
    status: 200
```

### 顶层字段

| 字段 | 类型 | 说明 |
|---|---|---|
| `base` | 字符串 | 服务根地址。命令行模式必填；Web 模式可在页面中用本次运行地址覆盖。 |
| `vars` | `map[string]string` | 预置变量，在请求和断言中用 `{{变量名}}` 引用。 |
| `headers` | `map[string]string` | 场景级默认请求 Header，所有步骤继承。 |
| `steps` | 数组 | 按 YAML 中的顺序执行的步骤。 |

### 步骤字段

| 字段 | 默认值 | 说明 |
|---|---|---|
| `name` | 空 | 步骤名称，建议填写；也用于 `-step` 或 Web 页面的名称匹配。 |
| `method` | `GET` | HTTP 方法。 |
| `path` | `/` | 接口路径，缺少开头的 `/` 时会自动补上，支持模板。 |
| `query` | 空 | 查询参数，值为字符串，支持模板。 |
| `headers` | 空 | 步骤级 Header；与场景级同名 Header 合并，步骤级值覆盖场景级值。 |
| `remove_headers` | 空 | 本步骤不发送的 Header 名称，名称大小写不敏感。 |
| `body` | 空 | YAML 值会序列化为 JSON 请求体，支持对象、数组和标量。 |
| `status` | 不检查 | 大于 0 时要求 HTTP 状态码精确相等；省略或写 `0` 时不检查状态码。 |
| `expect` | 空 | 对 JSON 响应字段做断言，支持点路径。 |
| `save` | 空 | 将 JSON 响应字段保存为变量，供后续步骤使用。 |

默认会发送 `Content-Type: application/json`。场景级或步骤级的同名 Header 可以覆盖它。Header 值在每一步发送前渲染，所以可以引用前一步保存的 token。

当前运行器没有生效的 YAML 超时配置；未传入自定义 HTTP 客户端时，单次 HTTP 客户端超时为 10 秒。

### 请求字段写法

一个步骤可以同时配置查询参数、请求 Header、请求体、状态码校验、响应断言和变量保存：

```yaml
steps:
  - name: 创建用户
    method: POST
    path: /users/{{userId}}
    query:
      source: api-test
      dryRun: "true"
    headers:
      X-Trace-ID: "{{traceId}}"
      Content-Type: application/json
    remove_headers:
      - Authorization
    body:
      name: test-user
      roles:
        - reader
        - tester
    status: 201
    expect:
      id:
        type: number
        gt: 0
    save:
      id: userId
```

- `method` 省略时为 `GET`；`path` 会自动补充开头的 `/`。
- `query` 是字符串 map；值支持模板，空格按 `%20` 编码。
- `headers` 可写在场景顶层或步骤内；步骤级 Header 覆盖同名场景级 Header。
- `remove_headers` 在 Header 合并后执行，名称不区分大小写。
- `body` 支持对象、数组、字符串、数字、布尔值和 `null`，最终序列化为 JSON。
- `status` 大于 `0` 时精确检查 HTTP 状态码；省略或写 `0` 时不检查状态码。
- `save` 左侧写响应字段路径，右侧写变量名，成功后供后续步骤引用。

## 7. 变量和模板

模板只有字符串替换，不支持表达式：

```yaml
vars:
  token: abc

steps:
  - name: 使用变量
    path: /users/{{userId}}
    query:
      token: "{{token}}"
    headers:
      Authorization: "Bearer {{token}}"
    body:
      token: "{{token}}"
    expect:
      message: "hello {{userName}}"
```

模板可出现在 `path`、`query` 值、Header 值、`body` 字符串和 `expect` 字符串中。包含 `{{...}}` 的 YAML 值要加引号，尤其是 `contains: "{{host}}"` 这类断言参数。

未定义的变量不会报模板错误，会原样保留为 `{{变量名}}`，通常会导致请求或断言失败。变量值全部按字符串替换。

### `save` 跨步骤传值

`save` 的左侧是响应 JSON 的点路径，右侧是变量名：

```yaml
steps:
  - name: 登录
    path: /login
    save:
      data.token: token

  - name: 查询用户
    path: /me
    headers:
      Authorization: "Bearer {{token}}"
```

只有步骤成功时，该步骤保存的变量才会保留。步骤失败不会中止整个场景，但该步骤新保存的变量不会提供给后续步骤。单独用 `-step` 或 Web 选择某一步时，前面的 `save` 步骤不会执行。

## 8. 断言

`expect` 的 key 是响应 JSON 的点路径，例如 `data.user.email`。当前只按 JSON 对象字段查找，不支持数组下标，例如 `items[0].id` 不会被解析。

每个断言字段有两种写法：直接写值表示精确匹配；写成操作符 map 表示按操作符检查。一个步骤中的所有字段、一个字段中的所有操作符都必须通过。

### 标量精确匹配

```yaml
expect:
  code: 200
  message: ok
  enabled: true
  data.email: "{{email}}"
  data.deletedAt: null
```

数字按数值比较，不要求响应和 YAML 使用完全相同的数字表示；例如响应中的 `200` 可以匹配 YAML 中的 `"200"`。

### 判断类型 `type`

`type` 用于检查响应值类型，参数只能是 `string`、`number`、`bool`、`array`、`object` 或 `null`：

```yaml
expect:
  data.name:
    type: string
  data.id:
    type: number
  data.enabled:
    type: bool
  data.items:
    type: array
  data.profile:
    type: object
  data.deletedAt:
    type: null
```

### 判断非空 `not_empty`

`not_empty: true` 要求值不是空值。以下值都会被视为空：`null`、空字符串、数字 `0`、布尔值 `false`、空数组和空对象。

```yaml
expect:
  data.token:
    not_empty: true
  data.items:
    not_empty: true
```

### 判断包含 `contains`

- 如果响应值是字符串，判断是否包含指定子串。
- 如果响应值是数组，判断数组中是否存在与参数相等的元素。

```yaml
expect:
  message:
    contains: success
  data.tags:
    contains: smoke
  data.token:
    contains: "Bearer"
```

模板作为 `contains` 参数时必须加引号：

```yaml
expect:
  data.url:
    contains: "{{host}}"
```

### 判断长度 `length`

`length` 检查字符串长度、数组元素数量或对象字段数量：

```yaml
expect:
  message:
    length: 5
  data.items:
    length: 2
  data.user:
    length: 3
```

### 相等和不相等

`eq`、`=`、`==` 都表示相等；`ne`、`!=` 表示不相等。数字比较按数值进行。

```yaml
expect:
  code:
    eq: 200
  message:
    ne: error
  data.kind:
    "==": normal
```

### 数值比较

`gt`、`gte`、`lt`、`lte` 分别表示大于、大于等于、小于、小于等于。响应值和参数都必须能转换为数字：

```yaml
expect:
  code:
    gte: 200
    lt: 300
  data.score:
    gt: 0
  data.retryCount:
    lte: 3
```

### 组合多个操作符

同一个响应字段可以同时检查类型、非空、包含和长度：

```yaml
expect:
  data.token:
    not_empty: true
    type: string
    contains: "Bearer"
    length: 36
  data.items:
    type: array
    not_empty: true
    length: 2
```

未知操作符会使步骤失败；断言路径不存在、类型不匹配、包含内容不存在或数值比较失败时，结果中会记录具体诊断。

请求完成后，如果响应不是可解析的 JSON，步骤会失败。也就是说，即使只配置了 `status`，当前运行器仍要求响应体能按 JSON 读取；空响应体或纯文本响应不能作为成功结果处理。

## 9. 输出和退出码

单场景模式将步骤结果写到标准输出，失败诊断写到标准错误。失败时会打印请求方法、完整 URL、查询参数、请求体和响应体，例如：

```text
  expect data.userInfo.email: not found
  request: GET http://127.0.0.1:8003/sso/getUserByEmail
  query:   email=x@y.com
  resp:    {"code":200,"message":"ok","data":null}
```

退出码：

| 退出码 | 含义 |
|---|---|
| `0` | 全部步骤或全部场景通过。 |
| `1` | 场景加载、请求、响应解析、断言或 Web 启动失败。目录模式下任一场景失败也返回 `1`。 |
| `2` | 命令行参数错误，例如同时指定 `-scene` 和 `-scene-dir`，或在目录模式使用 `-step`。 |

## 10. 常见问题

### `base url required`

在 YAML 顶层填写非空 `base`。命令行模式没有服务地址覆盖参数；Web 模式可在页面的 `Base URL` 中填写本次运行地址。

### `no scenario files found`

确认 `-scene-dir` 指向的是当前命令执行目录下的真实目录，并且目录中有 `.yml` 或 `.yaml` 文件。Web 默认查找当前工作目录的 `./scenarios`。

### `step ... out of range` 或 `no step matches`

数字从 `1` 开始；名称选择使用步骤名称子串匹配。依赖前序 `save` 的步骤要运行完整场景，不能只选择当前步骤。

### 请求连接失败或超时

检查被测服务是否启动、`base` 是否包含协议和正确端口，以及运行 `apitest` 的机器是否能访问目标地址。默认 HTTP 客户端超时为 10 秒。

### `non-json response`

确认接口响应体是 JSON，并且断言路径对应实际 JSON 对象字段。当前运行器不是纯状态码检查器，空响应或纯文本响应会失败。

## 11. 内置场景

内置场景中的地址和测试数据需要按环境修改。`sso-login.yml` 会真实注册用户并登录，`sso-account.yml` 会真实注销用户；有副作用的场景只能在隔离测试环境执行，不要把包含它们的目录直接接入生产发布门禁。

| 场景文件 | 覆盖接口 | 说明 |
|---|---|---|
| `scenarios/sso.yml` | `getSsoAuthUrl` / `getUserByEmail` / `checkLogin` | 只读接口和参数校验，无副作用。 |
| `scenarios/sso-login.yml` | `register` / `doLogin` / `checkLogin` / `logout` | 注册、登录、校验、登出流程，会真实创建用户。 |
| `scenarios/sso-account.yml` | `checkEmail` / `getUserByEmail` / `deleteUser` | 账号查询和注销，会真实注销用户。 |
| `scenarios/sso-login-ext.yml` | `doLoginByTicket` / `quickLogin` / `socialLogin` / `getWebBridgeUrl` | 回源 GAC 的扩展登录，覆盖参数校验和错误返回。 |
| `scenarios/ssp-broadcast.yml` | `ssp/brd/*` | GAC 广播监听接口，覆盖四要素校验和防伪造。 |

## 12. 开发验证

修改代码后在仓库根目录执行：

```bash
go test ./...
go build ./...
go vet ./...
```
