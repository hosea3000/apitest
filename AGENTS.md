# AGENTS.md

这是 Go 1.25 的黑盒 HTTP 接口场景运行器，不会启动被测服务。CLI/Web 入口在 `cmd/apitest`，请求执行、模板、保存变量、断言和场景目录发现位于 `internal/apitest`，示例场景位于 `scenarios/`。依赖只有 `gopkg.in/yaml.v3`。

## 验证

```bash
go test ./...
go build ./...
go vet ./...
```

- 单包或单测：`go test ./internal/apitest -run TestRunRendersExpectTemplates`，按需替换包路径和测试名。
- 仓库没有 Makefile、CI 或额外任务脚本，不要猜测 `make` 命令。

## 运行

```bash
go run ./cmd/apitest -scene scenarios/sso.yml
go run ./cmd/apitest -scene-dir <scene-root>
go run ./cmd/apitest -web
```

- 普通运行模式下 `-scene` 与 `-scene-dir` 二选一；`-step` 只支持 `-scene`，可传 1-based 序号或名称子串；每个 YAML 必须配置非空 `base`，CLI 不提供服务地址覆盖。
- 目录模式递归读取 `.yml`/`.yaml`，按相对路径排序串行执行；某个场景解析或执行失败不会阻止后续场景，场景之间不共享变量；目录模式不支持 `-step`。
- Web 模式默认读取当前目录的 `./scenarios`，监听 `127.0.0.1:8080`；没有认证，不能暴露到公网或不可信局域网。
- 场景运行的目标服务必须自行可达。成功退出码为 `0`，参数错误通常为 `2`，场景加载、请求或断言失败为 `1`；失败详情写到 stderr。

## 场景注意事项

- YAML 语法、`{{var}}` 模板、`expect` 操作符和 `save` 跨步骤传值只维护在 `README.md`，新增场景照抄现有模式，不要在本文件重复定义。
- `scenarios/sso.yml` 适合只读验证；`sso-login.yml` 会真实注册用户，`sso-account.yml` 会真实注销用户，不能对生产环境运行，也不要把包含它们的目录接入生产门禁。
- `sso-login-ext.yml` 和 `ssp-broadcast.yml` 调用回源 GAC；连接不上 GAC 时场景失败不一定是工具问题。

## 修改位置

- 修改请求执行或断言时看 `internal/apitest/runner.go`，所有断言操作符集中在 `assertOp`；CLI 参数和退出码在 `cmd/apitest/main.go`，Web 路由在 `cmd/apitest/web.go`。
- 回答和新增、修改的文档使用中文。
