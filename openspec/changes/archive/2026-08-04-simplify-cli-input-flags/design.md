## Context

当前参数定义集中在 `cmd/apitest/main.go`：单文件模式使用 `-scene`，目录模式和 Web 模式使用 `-scenario-dir`，`-base` 用于覆盖 YAML 中的 `base`。`internal/apitest.RunOptions.Base` 同时被 CLI 和 Web API 使用；Web 页面有独立的 Base URL 输入框。项目尚未发布，因此可以接受 CLI 参数的破坏性调整。

## Goals / Non-Goals

**Goals:**

- 统一使用 `-scene` / `-scene-dir` 表示单文件和目录场景输入。
- 删除 CLI 的 `-base` 参数，使 YAML 场景成为 CLI 服务地址的唯一来源。
- 保留 Web 页面通过请求体覆盖 Base URL 的能力。
- 让帮助文本、校验、测试、文档和 OpenSpec 规格描述同一套参数契约。

**Non-Goals:**

- 不保留 `-scenario-dir` 兼容别名；项目尚未发布，不增加兼容代码。
- 不删除 YAML 顶层 `base` 字段，也不改变场景请求、模板、变量和断言语义。
- 不删除 `RunOptions.Base` 或 Web API 的 `base` 字段。
- 不改变目录递归发现、排序、串行执行和失败后继续的既有行为。

## Decisions

### 1. 将 `-scene-dir` 作为唯一目录参数

CLI 和 Web 启动均接受 `-scene-dir`，省略时 Web 继续使用当前目录的 `./scenarios`。`-scenario-dir` 不注册为别名，传入时由 Go flag 解析器按未知参数处理并返回参数错误。

选择直接重命名而不是双参数兼容，是因为项目尚未发布；这样可以避免帮助文本、冲突校验和长期文档同时维护两个名称。

### 2. 删除 CLI `-base`，保留 Web 运行时 Base

普通 CLI 不再声明或读取 `-base`。单文件执行直接使用场景的 `base`；目录执行让每个文件使用自己的 `base`。缺少非空 `base` 的场景仍在发起请求前失败。

Web 启动同样不接受 `-base`，但页面提交的 `/api/run` 请求仍可通过 JSON `base` 覆盖当前场景地址。这样删除的是启动参数，不会破坏已有的 Web 调试能力。

相比删除所有 Base 覆盖能力，这个范围保留了 Web 页面已有的交互，同时消除了 CLI 中 YAML 与命令行两套地址来源。

### 3. 以测试和文档同步作为迁移边界

更新 CLI usage、参数定义、错误提示、CLI 测试、README、AGENTS.md 和相关规格。测试应覆盖新参数可用、旧参数被拒绝、CLI 不再接受 `-base`、YAML 缺少 `base` 时不发起请求，以及 Web 的 Base 覆盖仍然可用。

## Risks / Trade-offs

- **已有脚本继续传 `-scenario-dir` 或 `-base`** → 项目尚未发布，不提供兼容别名；在文档中明确新的两条 CLI 形式。
- **目录中不同 YAML 指向不同服务** → 这是移除全局覆盖后的显式行为；目录使用者必须在各文件中配置正确的 `base`，测试保留逐场景失败和继续执行语义。
- **只更新部分参数引用** → 实现后搜索仓库中的 `scenario-dir` 和 CLI `-base` 引用，并运行完整 Go 测试、构建和 vet。
- **误删 Web Base 能力** → 保留 `RunOptions.Base`、Web 请求体 `base` 和页面输入的测试覆盖。

## Migration Plan

1. 修改 CLI 参数和校验，并更新 CLI 测试。
2. 将仓库文档、场景示例和 OpenSpec 规格统一为 `-scene-dir`，移除 CLI `-base` 示例。
3. 确认所有内置场景包含非空 `base`，验证 Web 页面仍能覆盖 Base。
4. 运行 `go test ./...`、`go build ./...` 和 `go vet ./...`。

回滚时恢复旧参数定义和文档即可；不涉及数据迁移或持久化格式。

## Open Questions

无。Web 页面 Base 覆盖与 YAML `base` 字段均保留，CLI 只移除 `-base` 启动参数。
