## 1. 场景模型与请求合并

- [x] 1.1 在 `Scene` 和 `Step` 中增加 `headers` 字段，并在 `Step` 中增加 `remove_headers` 字段及 YAML 映射。
- [x] 1.2 实现按 HTTP header 名称大小写不敏感的规范化、场景级与步骤级 header 合并，以及同一配置层大小写冲突的校验。
- [x] 1.3 在请求发送前按“内置默认值 → 场景 headers → 步骤 headers → remove_headers”顺序构建有效 header，并确保步骤配置可以覆盖默认 `Content-Type`。
- [x] 1.4 使用当前步骤变量渲染全局和步骤 header 值，保持前序 `save` 变量可用于后续请求。

## 2. 运行器验证

- [x] 2.1 增加测试覆盖场景 header 继承、步骤 header 新增和同名覆盖。
- [x] 2.2 增加测试覆盖大小写不敏感合并、`remove_headers` 移除和显式 `Content-Type` 覆盖。
- [x] 2.3 增加测试覆盖 header 模板在前序步骤保存变量后按当前值渲染，并确认现有 CLI/Web 运行器行为未回归。

## 3. 文档与验证

- [x] 3.1 更新 `README.md` 的场景 YAML 示例，说明场景级默认 header、步骤覆盖和移除写法。
- [x] 3.2 运行 `go test ./...`、`go build ./...` 和 `go vet ./...`，修复发现的问题。
