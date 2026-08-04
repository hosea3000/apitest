## Context

项目是黑盒接口测试工具 `apitest`：单文件 `cmd/apitest/main.go` + YAML 场景文件，无测试套件、无服务、无 Makefile。现有行为全部沉淀在一个 main.go（约 490 行）与 README 中，缺少可审计、可演进的行为规格。本改动是纯文档化：把现有可观察行为固化为 OpenSpec 主规格。

## Goals / Non-Goals

**Goals:**
- 把工具的三个能力面（场景定义、请求执行、响应校验）写成可测试、可追溯的规格。
- 每份规格的 requirement/scenario 都能回溯到 main.go 中的对应实现函数。

**Non-Goals:**
- 不修改任何 Go 代码与场景文件。
- 不做接口拆分、不新增依赖、不改运行行为。
- 不编写测试套件（工具本身无测试，规格即验证契约）。

## Decisions

- **按能力拆分三个主规格**：`scene-definition`（场景 YAML 语法与字段）、`request-execution`（CLI、步骤选择、请求构建、模板渲染、进度/退出码）、`response-validation`（断言操作符、save、状态码/JSON 校验、失败输出）。拆分依据：这三块是用户写场景时与运行器交互的独立契约面。
- **规格以中文书写**：项目 README、代码注释均为中文，规格保持同语言，避免术语翻译失真。
- **需求粒度**：一个 requirement 对应一个独立的可验证行为（如"断言操作符"、"save 变量保存"），每个 requirement 至少一个 WHEN/THEN 场景，场景直接对应 main.go 里的一个执行路径。
- **模板渲染独立成需求**：虽然渲染实现只有 `render`/`renderValue`/`renderJSON` 几个函数，但它是场景作者的核心心智模型（`{{var}}`），故在 request-execution 中独立列出。
- **不描述未实现字段**：Step 结构体里声明了 `timeout` 字段但代码未实际使用（HTTP 客户端固定 10 秒），规格不为其写需求，避免文档承诺未实现行为。

## Risks / Trade-offs

- [规格与实际行为可能脱节] → 每份规格的场景都对应具体代码路径；后续改动需走同一 spec-driven 流程同步。
- [`timeout` 字段语义模糊] → 规格明确固定 10 秒超时，不背书未生效的 `timeout` 配置；若未来实现该字段需 MODIFIED 该需求。
- [三个能力边界有轻微重叠（如点路径取值在 expect/save 都出现）] → 接受重叠，点路径在 response-validation 里定义为主，scene-definition 只引用。

## Migration Plan

1. 本 change 的 delta specs 已在 `specs/` 下就位。
2. 用 spec 同步把 delta specs 落到 `openspec/specs/<capability>/spec.md`。
3. 同步后存档本 change，主规格即成为项目唯一行为契约。

## Open Questions

无。
