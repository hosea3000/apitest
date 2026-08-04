## Why

当前场景只能在请求体、query 和 URL 中配置参数，无法为接口请求声明 HTTP header。认证、租户标识、客户端标识和链路追踪等 header 往往在同一场景的多个步骤中重复出现，逐步配置既冗余，也容易遗漏。需要提供场景级默认 header，并允许具体步骤覆盖或移除默认值。

## What Changes

- 在场景顶层增加 `headers`，作为该场景所有步骤的默认请求 header。
- 在步骤中增加 `headers`，用于新增或覆盖场景级 header。
- 在步骤中增加 `remove_headers`，用于明确移除某个步骤继承的场景级 header。
- Header 名称按 HTTP 规则大小写不敏感；同名时步骤配置优先于场景配置。
- Header 值支持现有 `{{var}}` 模板，并在每个步骤发送请求前按当前变量渲染。
- 保持现有 `Content-Type: application/json` 默认行为；显式配置的全局或步骤 header 可以覆盖该默认值。
- 补充 README、场景定义和请求执行规范，以及覆盖继承、覆盖、移除和模板渲染的测试。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `scene-definition`: 增加场景级和步骤级 header 配置字段及其继承、覆盖、移除语义。
- `request-execution`: 请求构建时合并并发送全局与步骤 header，支持 header 值模板和默认 header 优先级。

## Impact

- 主要影响 `internal/apitest/runner.go` 的 `Scene`、`Step` 和 HTTP 请求构建流程。
- 需要扩展运行器测试，并更新 `README.md` 与对应 OpenSpec delta specs。
- CLI 和 Web 继续复用同一个场景加载与运行器；不新增 Web 页面运行时 header 编辑功能。
- 不新增依赖，不改变现有未配置 header 的场景行为。
