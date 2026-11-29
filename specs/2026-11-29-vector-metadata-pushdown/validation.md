# Validation

- [ ] 空 allowlist：不发起 RAG HTTP，返回空 results
- [ ] 传入 `document_ids` 时，SQL / mock 仅返回列表内文档的 chunk
- [ ] 未开策略过滤时请求体无 `document_ids`（或等价省略），TopK 行为不变
- [ ] 后置过滤仍丢弃不在 allowlist 的命中（兜底）
- [ ] `go test` / AI 相关单测通过