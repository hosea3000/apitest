## Why

项目已经具备完整可用的黑盒接口测试能力（`cmd/apitest/main.go` + YAML 场景文件），但没有正式的行为规格文档。为了让工具的行为契约可审计、可演进，需要按照 spec-driven 工作流为现有能力建立主规格（main specs）。

## What Changes

- 将现有工具的能力沉淀为 OpenSpec 主规格，覆盖以下行为契约：
  - 场景文件（YAML）的字段结构与语义（`base`/`vars`/`steps`，含 `expect`/`save` 语法）
  - 命令行入口与步骤选择（`-scene`/`-base`/`-step`）
  - HTTP 请求的构建与发送（method/path/query/body/status/`{{var}}` 模板）
  - 响应校验与断言操作符（`not_empty`/`type`/`contains`/`length`/`eq`/`ne`/`gt`/`gte`/`lt`/`lte`）
  - 跨步骤变量保存（`save`）与失败输出、退出码约定
- 不修改任何代码与行为，纯文档化现有实现。

## Capabilities

### New Capabilities
- `scene-definition`: 场景文件 YAML 的字段结构、语义与语法（base/vars/steps，step 字段，expect/save 的书写方式）
- `request-execution`: CLI 入口、步骤选择、HTTP 请求构建与发送、`{{var}}` 模板渲染
- `response-validation`: expect 断言操作符语义、save 变量传递、失败诊断输出与退出码

### Modified Capabilities
<!-- 无既有规格 -->

## Impact

- 影响的代码/文件：仅新增 `openspec/specs/` 下的主规格文档，不动 `cmd/apitest/main.go` 与 `scenarios/*.yml`。
- 依赖：无新增（规格文档不改变运行行为）。
- 无 API/接口变更。
