## Why

当前 CLI 同时使用 `-scene` 和 `-scenario-dir`，命名不一致；`-base` 又与 YAML 中的 `base` 形成两套服务地址来源。项目尚未发布，现在统一参数命名并移除 CLI 覆盖入口，可以避免发布后产生兼容负担和配置歧义。

## What Changes

- **BREAKING** 将 CLI 和 Web 的场景目录参数从 `-scenario-dir` 重命名为 `-scene-dir`，不保留旧参数别名。
- **BREAKING** 移除普通 CLI 的 `-base` 参数、帮助文本、示例和相关测试。
- 要求每个被 CLI 执行的 YAML 场景自行配置非空的 `base`；继续保留 YAML 的 `base` 字段。
- 保留 Web 页面中的 Base URL 输入和运行时覆盖能力；它不是 CLI 的 `-base` 参数。
- 同步参数校验、错误提示、README、AGENTS.md 和 OpenSpec 规格。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `request-execution`：目录入口改为 `-scene-dir`，移除 CLI `-base`，保留 `-scene` 与 `-step` 的边界。
- `scene-definition`：CLI 不再提供 base 覆盖，场景必须自行提供非空 `base`。
- `web-scene-configuration`：显式场景根目录参数改为 `-scene-dir`，默认 `./scenarios` 保持不变。

## Impact

- 影响 `cmd/apitest/main.go`、CLI 测试、README.md、AGENTS.md 及相关 OpenSpec 规格。
- `internal/apitest.RunOptions.Base` 仍供 Web 运行请求使用，不因 CLI 参数移除而删除。
- 已有使用 `-scenario-dir` 或 `-base` 的外部脚本需要改写；当前项目未发布，因此不提供兼容别名。
- 不新增依赖，不改变 YAML 请求、模板、保存变量或断言语法。
