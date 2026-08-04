## Context

当前 `Scene` 和 `Step` 只描述 URL、query、body 以及响应校验，`runStep` 创建请求后固定设置 `Content-Type: application/json`。CLI 和 Web 都调用同一个 `apitest.Run`，因此 header 能力应放在场景模型和运行器中，避免维护两套请求逻辑。

认证 token、租户标识和客户端标识通常适用于一个场景中的多数步骤，但登录、匿名探测等步骤可能需要排除其中某个 header。设计需要同时覆盖默认继承、局部覆盖和明确移除，并保持现有场景行为不变。

## Goals / Non-Goals

**Goals:**

- 支持场景级默认 `headers`。
- 支持步骤级 `headers` 新增或覆盖默认值。
- 支持步骤级 `remove_headers` 排除继承的 header。
- 按 HTTP 规则对 header 名称大小写不敏感地合并和匹配。
- Header 值沿用现有模板语义，并在每个步骤发送前使用当前变量渲染。
- 让 CLI 与 Web 自动获得一致的 header 行为，不泄露 header 到默认运行结果。

**Non-Goals:**

- 不增加跨场景、进程级或命令行全局 header 配置。
- 不增加 Web 页面运行时编辑 header 的控件或 API 字段。
- 不支持同名 header 的多值列表；单个 header 名使用一个字符串值。
- 不新增依赖，不改变现有未配置 header 的场景请求流程。

## Decisions

### 1. 在 Scene 和 Step 使用相同的 `headers` 字段

`Scene.headers` 表示场景内默认请求头，`Step.headers` 表示该步骤的局部配置。两处使用相同名称，降低 YAML 学习成本；“全局”限定在单个场景文件内，目录执行时场景之间仍不共享状态。

备选方案是使用 `default_headers` 表达场景级字段。它更明确，但会造成全局和局部使用不同词汇，且不符合多数 HTTP 工具在集合和请求层复用 `headers` 的直觉，因此不采用。

### 2. 使用四层合并优先级

每次构建请求时按以下顺序形成有效 header：

```text
内置 Content-Type 默认值
        ↓
Scene.headers
        ↓
Step.headers
        ↓
Step.remove_headers
```

后写入的值覆盖先前同名值；`remove_headers` 在最后执行，因此即使 step 同时在 `headers` 中配置同一个名称，也以移除为准。未配置 `Content-Type` 时保留当前的 `application/json` 行为，显式的场景或步骤配置可以覆盖它。

### 3. Header 名称按大小写不敏感处理

HTTP header 名称大小写不敏感。合并和移除时使用规范化名称，因此场景中的 `Authorization` 与步骤中的 `authorization` 会被视为同一个 key，步骤值覆盖场景值。单个配置 map 内仅大小写不同的重复名称应在加载或请求构建时报告配置错误，而不是依赖 Go map 的随机遍历顺序。

Header 名称本身不渲染模板，只有字符串值支持 `{{var}}`。这样可以复用现有 `renderStrMap` 的值渲染语义，也避免产生动态 header 名称。

### 4. 在发送每个步骤时渲染全局 header

有效 header 的值在 `runStep` 中、发送请求前根据当前变量渲染，而不是在 `ParseScene` 时提前渲染。这样场景级 `Authorization: "Bearer {{token}}"` 可以使用前序步骤 `save` 写入的 token；未定义变量继续按现有规则原样保留。

### 5. 只在请求中使用 header，不默认回显

`RequestResult`、CLI 失败输出和 Web 结果不新增 header 展示。`Authorization`、`Cookie` 等配置可能包含凭证，默认回显会扩大泄露面。Web 场景详情也只继续返回现有的 base、vars 和步骤摘要；实际运行通过共享的 `Run` 使用 YAML 中的 header。

## Risks / Trade-offs

- [全局 header 可能误发到不应携带它的步骤] → 提供显式 `remove_headers`，并在文档中说明匿名步骤的写法。
- [Header 名称大小写不同导致覆盖不一致] → 合并和移除统一按规范化名称处理，并拒绝同一层的大小写冲突。
- [动态 token 在首个步骤尚未存在] → 保持现有未定义变量原样发送的行为；需要匿名请求时使用 `remove_headers`，或不要把该 header 放在场景级。
- [不回显 header 会降低调试可见性] → 继续输出 method、URL、query、body 和 response；如未来需要调试 header，另行设计敏感字段脱敏，而不是直接回显。

## Migration Plan

1. 扩展场景模型和请求构建逻辑，未配置 `headers` 的现有场景无需迁移。
2. 增加运行器测试，覆盖继承、覆盖、移除、大小写不敏感和动态模板值。
3. 更新 README 与 delta specs，提供全局 header、step 覆盖和移除示例。
4. 运行 `go test ./...`、`go build ./...` 和 `go vet ./...` 验证 CLI 与 Web 共享行为。

回滚时删除新增字段支持即可；既有 YAML 不依赖新字段，不需要数据迁移。

## Open Questions

无。跨场景 header 和 Web 运行时 header 编辑明确留在后续变更范围之外。
