# web-run-results Specification

## Purpose
TBD - created by archiving change web-apitest-binance-ui. Update Purpose after archive.
## Requirements
### Requirement: Web 场景执行接口
Web 服务 SHALL 提供 `POST /api/run`，并使用与 CLI 相同的 YAML 解析、模板替换、HTTP 请求、状态码校验、JSON 解析、expect、save 和步骤选择语义。

#### Scenario: 执行完整场景
- **WHEN** 客户端提交合法的 `{scene, base, vars}` 且没有提供 `step`
- **THEN** API 按场景顺序执行全部步骤并返回本次运行的 JSON 结果

#### Scenario: 复用跨步骤变量
- **WHEN** 前一步通过 `save` 保存变量且后一步在 body、query 或 path 中引用该变量
- **THEN** 后一步请求使用前一步保存的值

#### Scenario: 保持失败后继续
- **WHEN** 场景中的一个步骤失败
- **THEN** 执行器记录该步骤失败并继续处理后续步骤，除非发生服务级配置错误

### Requirement: 结构化运行结果
运行结果 SHALL 包含 `total`、`passed`、`failed` 三个数量字段、`success` 整体布尔状态和逐步结果；每个步骤结果至少包含步骤序号、名称、通过状态、耗时、请求信息、响应状态或错误、响应内容和诊断信息。

#### Scenario: 全部步骤通过
- **WHEN** 一个包含 3 个步骤的场景全部通过
- **THEN** 响应包含 `total: 3`、`passed: 3`、`failed: 0`、`success: true`

#### Scenario: 断言失败诊断
- **WHEN** `data.userInfo.email` 断言未找到
- **THEN** 对应步骤包含失败字段、诊断原因、请求 method/URL 和响应体

#### Scenario: 状态码失败
- **WHEN** 步骤期望 HTTP 200 但目标服务返回 500
- **THEN** 对应步骤标记失败，包含实际状态码、请求信息和响应体，并不继续该步骤的字段断言

### Requirement: 网络和响应错误处理
网络错误、请求构建错误和非 JSON 响应 SHALL 只影响对应步骤结果，不得导致 Web 服务进程崩溃。

#### Scenario: 目标服务不可连接
- **WHEN** 目标服务无法建立连接
- **THEN** 对应步骤标记失败并包含请求地址和网络错误，Web 服务仍可接收后续请求

#### Scenario: 非 JSON 响应
- **WHEN** 目标服务返回无法解析为 JSON 的响应体
- **THEN** 对应步骤标记失败并包含非 JSON 诊断和响应内容

#### Scenario: 业务步骤失败的 HTTP 响应
- **WHEN** 场景执行已开始但一个或多个步骤失败
- **THEN** `POST /api/run` 本身返回 HTTP 200，失败通过 JSON 结果中的 `success: false` 表达

### Requirement: 结果页面展示
网页 SHALL 将运行结果展示为总览和可展开的逐步详情，使用户无需阅读终端日志即可区分通过、失败和失败原因。

#### Scenario: 展示运行总览
- **WHEN** 浏览器收到一次运行结果
- **THEN** 页面展示整体状态、总步骤数、通过数、失败数和运行中的步骤统计

#### Scenario: 展开步骤详情
- **WHEN** 用户展开一个步骤结果
- **THEN** 页面展示步骤名称、状态、耗时、请求、响应和诊断信息，长内容可在滚动区域查看

#### Scenario: 运行中阻止重复提交
- **WHEN** 场景正在执行
- **THEN** 页面显示运行中状态并禁用重复运行操作，执行结束后恢复操作

### Requirement: 运行结果不持久化
Web 执行 SHALL 只使用当前请求和当前浏览器页面状态，不写入数据库、不修改 YAML、不要求登录，也不自动恢复上次结果。

#### Scenario: 重载页面
- **WHEN** 用户重载 Web 页面
- **THEN** 上一次运行结果不被恢复，场景文件内容保持不变

#### Scenario: 并发运行隔离
- **WHEN** 两个浏览器同时提交同一或不同场景
- **THEN** 两次运行的变量表、步骤结果和响应互不覆盖
