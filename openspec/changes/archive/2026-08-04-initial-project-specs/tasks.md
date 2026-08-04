## 1. 场景定义规格

- [x] 1.1 编写 `specs/scene-definition/spec.md`：顶层结构（base/vars/steps）、步骤字段、expect 两种形式、点路径
- [x] 1.2 验证 delta spec 场景格式正确（WHEN/THEN、#### 四级标题）

## 2. 请求执行规格

- [x] 2.1 编写 `specs/request-execution/spec.md`：CLI 参数、场景读取解析、步骤选择、请求构建、模板渲染、进度/退出码

## 3. 响应校验规格

- [x] 3.1 编写 `specs/response-validation/spec.md`：断言操作符、save 变量、状态码/JSON 校验、失败诊断输出

## 4. 同步与存档

- [x] 4.1 运行 `openspec validate --change initial-project-specs` 通过全部校验
- [ ] 4.2 把 delta specs 同步到主规格 `openspec/specs/<capability>/spec.md`
- [ ] 4.3 存档 change 到 `openspec/changes/archive/`
