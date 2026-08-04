## 1. CLI 参数与运行逻辑

- [x] 1.1 在 `cmd/apitest/main.go` 将 `-scenario-dir` 重命名为 `-scene-dir`，同步 usage、帮助文本和普通/Web 模式的目录传递。
- [x] 1.2 移除 CLI `-base` flag 及其普通模式覆盖逻辑；保留 `internal/apitest.RunOptions.Base` 和 Web API 的 Base 覆盖。
- [x] 1.3 保证单文件和目录模式都从 YAML `base` 取目标地址，缺少或为空时在发起请求前失败；保留 `-scene`/`-scene-dir` 互斥和目录模式禁止 `-step`。
- [x] 1.4 确认传入旧参数 `-scenario-dir` 或已移除参数 `-base` 时返回参数错误，不发起目标请求。

## 2. 自动化测试

- [x] 2.1 更新 `cmd/apitest/main_test.go` 使用 `-scene-dir`，并为测试场景补充 YAML `base`。
- [x] 2.2 增加 CLI 对旧 `-scenario-dir`、`-base` 的拒绝测试，以及缺少 YAML `base` 时不请求目标服务的测试。
- [x] 2.3 保持并验证 `cmd/apitest/web_test.go` 的 Web Base 覆盖、默认场景目录和显式 `-scene-dir` 行为。

## 3. 文档与规格同步

- [x] 3.1 更新 `README.md`、`AGENTS.md` 和内置场景注释中的启动命令，统一为 `-scene-dir` 并移除 CLI `-base` 示例。
- [x] 3.2 搜索并清理实现范围内残留的 `-scenario-dir`、`-base` CLI 描述，保留 YAML `base` 和 Web 请求体 `base` 的说明。
- [x] 3.3 按本变更的 proposal、design 和规格核对参数契约、迁移影响和 Web 保留能力。

## 4. 验证

- [x] 4.1 运行 `go test ./...`。
- [x] 4.2 运行 `go build ./...`。
- [x] 4.3 运行 `go vet ./...`，并确认 OpenSpec 变更状态为可应用。
