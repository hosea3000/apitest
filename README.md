# apitest

黑盒接口测试工具：不需要起服务、不需要写脚本，给定服务地址和场景文件（YAML），按步骤调用真实接口并断言返回值。 基于yml配置，AI 友好.

![apitest](./image/apitest.png)

## 快速开始

```bash
go run ./cmd/apitest -scene scenarios/sso.yml
```

- `-scene` 场景文件路径，与 `-scene-dir` 二选一
- `-scene-dir` 递归执行目录下全部 `.yml`/`.yaml` 场景，与 `-scene` 二选一
- 每个场景必须在 YAML 中配置非空的 `base`，CLI 不再提供服务地址覆盖参数
- `-step` 只执行单个场景中的指定步骤：`-step 3`（序号 1-based）或 `-step 登录`（名称子串匹配，可选）

## 独立安装

发布版本后，可以在业务项目中直接安装命令，不需要复制本项目或场景文件：

```bash
go install github.com/hosea3000/apitest/cmd/apitest@v0.1.0

# or 永远安装最新的
GOPROXY=direct go install github.com/hosea3000/apitest/cmd/apitest@latest

```

业务项目只维护自己的场景目录：

```text
service-project/
└── tests/api/scenarios/
    ├── smoke/
    │   └── sso.yml
    ├── regression/
    │   └── sso-login.yml
    └── destructive/
        └── sso-account.yml
```

从业务项目根目录执行全部场景：

```bash
apitest -scene-dir ./tests/api/scenarios
```

目录会递归读取 YAML 文件，按相对路径稳定排序后串行执行。单个场景失败或 YAML 解析失败不会阻止后续场景，最后统一返回退出码：全部通过为 `0`，任一失败为 `1`。不同场景文件之间不共享 `save` 变量；需要跨步骤传值时放在同一个 YAML 文件中。

目录模式不支持 `-step`。调试单个步骤时直接指定文件：

```bash
apitest -scene ./tests/api/scenarios/smoke/sso.yml -step 3
```

## Web 页面

默认从当前工作目录的 `./scenarios` 读取场景：

```bash
apitest -web
```

业务项目可以显式指定递归场景根目录：

```bash
apitest -web \
  -scene-dir ./tests/api/scenarios \
  -listen 127.0.0.1:8080
```

默认访问 `http://127.0.0.1:8080`。需要让可信局域网访问时显式指定监听地址：

```bash
go run ./cmd/apitest -web -listen 0.0.0.0:8080
```

Web 页面会递归展示场景根目录下的相对路径，只修改本次运行的服务地址、变量和步骤选择，不写回 YAML，也不保存运行历史。局域网模式不提供登录或访问令牌；任何能访问监听端口的用户都可以执行场景并查看目标接口响应，请勿暴露到公网。

## 场景文件

```yaml
base: http://127.0.0.1:8003          # 服务地址（必填）

vars:                                # 预置变量，后续步骤用 {{email}} 引用
  email: test@example.com

headers:                             # 场景级默认请求 header，所有步骤继承
  X-Client-ID: apitest
  X-Region: global

steps:                               # 一组按序执行的接口调用
  - name: 登录                       # 步骤名（用于 -step 匹配）
    method: POST                     # 默认 GET
    path: /sso/doLogin
    headers:                          # 步骤级 header，可覆盖场景级同名值
      X-Region: cn
    body:                            # JSON 请求体，支持 {{var}} 模板
      userName: "{{email}}"
      password: "{{password}}"
    query:                           # GET query 参数，支持 {{var}} 模板
      tokenValue: "{{token}}"
    status: 200                      # 期望 HTTP 状态码，0/省略不校验
    expect:                          # 响应字段断言（点路径，如 data.userInfo.email）；字符串值支持 {{var}}
      code: 200                      #   标量：精确匹配（数字按数值比）
      data.tokenValue:               #   map：断言操作符，可叠加多个
        not_empty: true              #     非空（nil/""/0/空数组/空map 视为空）
        type: string                 #     类型 string/number/bool/array/object/null
        contains: "{{authUrlHost}}"  #     子串（字符串或数组元素），模板值要加引号
        length: 36                   #     长度（字符串/数组/map）
        eq: 200                      #     相等（同 =、==）；ne 不等（同 !=）
        gt: 100                      #     数字比较，另有 gte/lt/lte
    save:                            # 把响应字段存成变量给后续步骤用
      data.tokenValue: token         #   响应点路径: 变量名
```

`expect` 中的字符串期望值同样支持 `{{var}}` 模板。YAML 中包含花括号的模板值必须写成字符串，例如 `contains: "{{authUrlHost}}"`。

场景级 `headers` 是所有步骤的默认值，步骤级 `headers` 可以新增或覆盖同名值。Header 名称大小写不敏感；需要某个步骤不发送默认 header 时使用 `remove_headers`，例如：

```yaml
headers:
  Authorization: "Bearer {{token}}"

steps:
  - name: 匿名接口
    path: /public
    remove_headers: [Authorization]
```

Header 值支持 `{{var}}` 模板，并在每个步骤发送前按当前变量渲染，因此可以使用前序步骤 `save` 保存的 token。默认的 `Content-Type: application/json` 可由场景或步骤中的同名 header 覆盖。

### save 跨步骤传值示例

```yaml
steps:
  - name: 登录
    method: POST
    path: /sso/doLogin
    body: { userName: "{{email}}", password: "{{password}}" }
    save:
      data.tokenValue: token         # 登录返回的 token 存为变量

  - name: 校验登录态
    method: GET
    path: /sso/checkLogin
    query: { tokenValue: "{{token}}" }
    status: 200
```

## 失败输出

失败时打印该步骤的完整请求信息和响应：

```
  expect data.userInfo.email: not found, resp={...}
  request: GET http://127.0.0.1:8003/sso/getUserByEmail
  query:   email=x@y.com
  resp:    {"code":200,"message":"ok","data":null}
```

退出码：有步骤失败时退出码为 1，全部通过为 0。

## 内置场景

`sso.yml` 适合只读验证。`sso-login.yml` 会注册和注销用户，`sso-account.yml` 会真实注销用户；这些有副作用的场景只能在隔离测试环境执行，不要把包含它们的目录直接接入生产发布门禁。

| 场景文件 | 覆盖接口 | 说明 |
|---|---|---|
| `scenarios/sso.yml` | getSsoAuthUrl / getUserByEmail / checkLogin | 只读接口 + 参数校验，无副作用 |
| `scenarios/sso-login.yml` | register / doLogin / checkLogin / logout | 注册->登录->校验->登出全流程，会真实创建用户 |
| `scenarios/sso-account.yml` | checkEmail / getUserByEmail / deleteUser | 账号查询 + 注销，会真实注销用户 |
| `scenarios/sso-login-ext.yml` | doLoginByTicket / quickLogin / socialLogin / getWebBridgeUrl | 回源 GAC 的扩展登录，覆盖参数校验与错误返回 |
| `scenarios/ssp-broadcast.yml` | ssp/brd/* | GAC 广播监听接口，覆盖四要素校验与防伪造 |
