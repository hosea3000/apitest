## MODIFIED Requirements

### Requirement: 场景文件顶层结构

场景文件 SHALL 是 YAML 文档，顶层包含 `base`、`vars`、`steps` 三个字段。

- `base`：服务地址，必须是非空值；CLI 不再提供命令行覆盖，最终为空时运行 MUST 失败并报错。
- `vars`：预置变量 map（变量名 → 字符串），供后续步骤以 `{{var}}` 引用。
- `steps`：按序执行的步骤列表。

#### Scenario: 场景同时提供 base 与 vars

- **WHEN** 场景文件定义 `base: http://127.0.0.1:8003` 与 `vars: {email: test@example.com}`
- **THEN** 工具以该 base 为服务地址，email 变量在后续步骤可用

#### Scenario: 场景缺少 base

- **WHEN** 场景文件未定义 `base`
- **THEN** 工具报错退出，不发起任何请求

#### Scenario: 场景 base 为空

- **WHEN** 场景文件的 `base` 为空字符串且 CLI 未提供任何覆盖参数
- **THEN** 工具报错退出，不发起任何请求
