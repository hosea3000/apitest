## ADDED Requirements

### Requirement: Web 步骤配置详情

场景详情 API SHALL 为每个场景步骤返回可供 Web 展示的完整只读配置。除现有的原始序号、名称、有效 method 和有效 path 外，步骤详情 MUST 包含 `query`、`headers`、`remove_headers`、`body`、`status`、`timeout`、`expect` 和 `save`；场景级默认 `headers` MUST 在场景详情中可见。页面加载场景后 MUST 默认展示全部步骤，并允许用户逐项展开查看这些配置。

#### Scenario: 返回步骤完整配置
- **WHEN** 浏览器请求一个包含 query、headers、body、status、expect 和 save 的合法场景详情
- **THEN** 响应按 YAML 步骤顺序返回这些字段及步骤序号、名称、有效 method 和有效 path

#### Scenario: 默认展示全部步骤
- **WHEN** 页面成功加载包含多个步骤的场景且用户没有填写步骤选择器
- **THEN** 页面展示全部场景步骤，而不是只展示被选择执行的步骤

#### Scenario: 展开步骤配置
- **WHEN** 用户展开默认步骤列表中的任意步骤
- **THEN** 页面展示该步骤的 method、path、query、headers、remove_headers、body、status、timeout、expect 和 save 配置

#### Scenario: 查看场景级默认 headers
- **WHEN** 场景定义场景级 headers 且步骤定义自己的 headers
- **THEN** 场景详情和页面同时展示场景级 headers 与步骤级 headers，用户能够区分默认配置与步骤配置

#### Scenario: 配置详情安全展示
- **WHEN** 步骤配置值包含 HTML 标签或脚本文本
- **THEN** 页面将其作为普通文本展示，不执行配置内容

## MODIFIED Requirements

### Requirement: 运行时配置编辑

配置页面 SHALL 允许用户选择场景、修改本次运行的 base、变量和步骤选择；提交配置 MUST 不写回场景 YAML。页面 SHALL 保留现有“执行步骤”文本输入框：输入为空时执行全部步骤，输入单个编号或名称时保持既有选择语义，输入逗号分隔的多个编号时按输入顺序执行。步骤预览 SHALL 始终展示场景中的全部步骤，不得因为步骤选择器有值而隐藏未执行步骤。

#### Scenario: 覆盖 base 和变量
- **WHEN** 用户把场景的 base 改为 `http://127.0.0.1:9000` 并修改变量 `email` 后提交
- **THEN** 本次运行使用新的 base 和变量值，原始 YAML 文件内容保持不变

#### Scenario: 省略变量覆盖
- **WHEN** `POST /api/run` 未提供 `vars`
- **THEN** 本次运行使用场景文件中的初始变量

#### Scenario: 使用空变量覆盖
- **WHEN** `POST /api/run` 明确提供空的 `vars` map
- **THEN** 本次运行使用空的初始变量表，而不是隐式恢复场景变量

#### Scenario: 空步骤输入
- **WHEN** 用户清空“执行步骤”输入框并提交运行配置
- **THEN** 页面仍展示全部步骤，且本次运行按 YAML 原始顺序执行全部步骤

#### Scenario: 多编号步骤输入
- **WHEN** 用户在“执行步骤”输入框填写 `3, 1, 2`
- **THEN** 页面仍展示全部场景步骤，且本次运行按第 3、1、2 步的顺序执行

#### Scenario: 不提供手动步骤编排控件
- **WHEN** 用户查看 Web 场景执行配置
- **THEN** 页面提供现有文本输入框，不提供逐个添加、删除、下拉选择或拖拽排序控件

### Requirement: 步骤选择

CLI SHALL 继续支持原有步骤选择器：纯数字按 1-based 序号选择，其他字符串按步骤名称子串匹配，可命中多个步骤并保持场景原始顺序。Web SHALL 使用现有 `step` 字符串字段，并支持以下规则：

- `step` 省略或为空：执行全部步骤。
- `step` 不包含逗号：纯数字按 1-based 序号选择一个步骤，其他字符串按名称子串匹配。
- `step` 包含逗号：按逗号切分并去除每段两侧空白；每段 MUST 是正整数，结果按输入顺序执行，且同一编号不得重复。
- 多编号中的空片段、非数字、重复编号或越界编号 MUST 被视为配置错误。

#### Scenario: CLI 按序号选择
- **WHEN** CLI 提交 `-step 3` 且场景有 5 个步骤
- **THEN** 只执行第 3 个步骤

#### Scenario: CLI 按名称子串选择
- **WHEN** CLI 提交 `-step 登录` 且多个步骤名称包含“登录”
- **THEN** 所有命中的步骤按原顺序被执行，其余步骤跳过

#### Scenario: Web 按单个编号选择
- **WHEN** Web 提交 `step: "3"` 且场景至少有 3 个步骤
- **THEN** 只执行原场景中的第 3 个步骤

#### Scenario: Web 按名称子串选择
- **WHEN** Web 提交 `step: "登录"` 且多个步骤名称包含“登录”
- **THEN** 所有命中的步骤按场景原顺序执行

#### Scenario: Web 按多个编号自定义顺序
- **WHEN** Web 提交 `step: "3, 1, 2"`
- **THEN** 只执行第 3、1、2 步，且目标请求顺序与输入顺序一致

#### Scenario: Web 忽略编号两侧空白
- **WHEN** Web 提交 `step: " 3, 1 ,2 "`
- **THEN** 按第 3、1、2 步的顺序执行

#### Scenario: Web 空输入执行全部
- **WHEN** Web 提交 `step: ""` 或不提交 `step`
- **THEN** 按场景原始顺序执行全部步骤

#### Scenario: Web 多编号包含空片段
- **WHEN** Web 提交 `step: "3,,1"` 或 `step: ",3,1"`
- **THEN** API 返回 4xx 配置错误，且不发送任何目标请求

#### Scenario: Web 多编号包含非数字
- **WHEN** Web 提交 `step: "3,登录"`
- **THEN** API 返回 4xx 配置错误，且不发送任何目标请求

#### Scenario: Web 选择重复步骤
- **WHEN** Web 提交 `step: "2, 2"`
- **THEN** API 返回 4xx 配置错误，且不发送任何目标请求

#### Scenario: Web 选择不存在步骤
- **WHEN** Web 提交超出场景步骤范围的编号
- **THEN** API 返回 4xx 配置错误，且不发送任何目标请求

#### Scenario: CLI 序号越界
- **WHEN** CLI 提交 `-step 9` 但场景只有 5 个步骤
- **THEN** 打印 out of range 错误并以退出码 1 退出

#### Scenario: CLI 名称无命中
- **WHEN** CLI 提交 `-step 不存在` 且无任何步骤名包含该子串
- **THEN** 打印 no step matches 错误并以退出码 1 退出

#### Scenario: 目录模式使用步骤选择
- **WHEN** 同时传入 `-scene-dir tests/api/scenarios` 和 `-step 3`
- **THEN** 工具报告参数配置错误，不发送任何目标请求

### Requirement: 配置前置校验

Web API SHALL 在执行前校验场景、最终 base、步骤选择字符串的格式、步骤编号范围和重复编号；校验失败 MUST 返回 4xx 和可展示的错误信息，且不得发送目标请求。

#### Scenario: 缺少 base
- **WHEN** 场景和请求都没有提供 base
- **THEN** API 返回 4xx 配置错误，并确认没有目标请求被发送

#### Scenario: 场景不存在
- **WHEN** 客户端提交不存在的场景名
- **THEN** API 返回 4xx 配置错误，并不尝试读取场景目录之外的文件

#### Scenario: 多编号格式错误
- **WHEN** 客户端提交包含空片段或非数字片段的 `step`
- **THEN** API 返回 4xx 配置错误，并确认没有目标请求被发送

#### Scenario: 选择序号越界
- **WHEN** 客户端提交不属于场景步骤范围的多编号 `step`
- **THEN** API 返回 4xx 配置错误，并确认没有目标请求被发送

#### Scenario: 选择重复步骤
- **WHEN** 客户端提交包含重复序号的多编号 `step`
- **THEN** API 返回 4xx 配置错误，并确认没有目标请求被发送
