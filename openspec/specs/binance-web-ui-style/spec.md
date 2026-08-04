# binance-web-ui-style Specification

## Purpose
TBD - created by archiving change web-apitest-binance-ui. Update Purpose after archive.
## Requirements
### Requirement: 深色数据面板视觉语言
Web 页面 SHALL 遵循 `DESIGN-binance.md` 的深色数据面板风格，不使用营销型 Hero、币种图标或交易专属装饰。

#### Scenario: 默认页面视觉
- **WHEN** 用户打开 Web 页面
- **THEN** 页面使用近黑色画布 `#0b0e11`、深色卡片表面 `#1e2329`、低对比度分隔线和白色/灰色文字

#### Scenario: 页面层级
- **WHEN** 页面显示配置区、变量表或结果详情
- **THEN** 内容通过卡片色块、嵌套表面和 1px hairline 分层，不依赖重阴影、玻璃拟态或大面积渐变

### Requirement: Binance 黄色主操作
页面 SHALL 使用 `#fcd535` 作为主要运行操作和当前焦点操作的品牌色，主按钮文字 SHALL 使用深色以保持对比度。

#### Scenario: 运行按钮
- **WHEN** 页面处于可运行状态
- **THEN** “运行场景”按钮使用黄色主按钮样式、深色文字和 6px 左右圆角

#### Scenario: 运行中按钮
- **WHEN** 场景正在执行
- **THEN** 运行按钮显示禁用状态，不允许重复提交，并使用深黄色/低对比度状态

### Requirement: 紧凑配置与结果布局
桌面页面 SHALL 使用配置区与结果区的双栏数据布局；配置项、变量和步骤 SHALL 使用紧凑表格行或卡片行呈现。

#### Scenario: 桌面布局
- **WHEN** 浏览器视口宽度至少为 1024px
- **THEN** 配置区和结果区并排显示，内容容器最大宽度约 1440px，结果区拥有主要可视空间

#### Scenario: 步骤结果行
- **WHEN** 页面展示多个步骤结果
- **THEN** 每行至少显示状态、步骤名称、HTTP 状态码或错误和耗时，详情通过展开行查看

### Requirement: 结果状态可识别
页面 SHALL 同时使用文本、图标和颜色表达运行中、通过和失败状态，颜色不得成为唯一的信息来源；绿色和红色只用于结果状态，不用于主操作按钮或装饰背景。

#### Scenario: 通过与失败
- **WHEN** 运行结果包含通过和失败步骤
- **THEN** 页面使用明确的 `PASS`/`FAIL` 文本、对应图标和绿色/红色状态色区分两者

#### Scenario: 键盘焦点
- **WHEN** 用户通过键盘操作输入框、按钮或可展开步骤
- **THEN** 当前控件显示可见的蓝色焦点环，并保持可操作顺序

### Requirement: 响应式与长内容处理
页面 SHALL 在窄屏设备上保持配置控件和结果详情可用，长 URL、JSON、请求体和响应体不得撑破页面布局。

#### Scenario: 窄屏布局
- **WHEN** 浏览器视口宽度小于 768px
- **THEN** 配置区和结果区从双栏折叠为单列，控件仍可点击和输入

#### Scenario: 长响应内容
- **WHEN** 步骤响应包含很长的 URL、JSON 或文本
- **THEN** 内容在可滚动或可折叠区域内显示，不改变页面整体宽度

### Requirement: 安全展示响应内容
页面 SHALL 将请求、响应和诊断作为文本或安全 JSON 渲染，不得把目标接口返回内容当作 HTML 插入文档。

#### Scenario: 响应包含 HTML 片段
- **WHEN** 目标响应体包含 `<script>` 或 HTML 标签文本
- **THEN** 页面将其按普通文本显示，不执行其中的脚本或标签
