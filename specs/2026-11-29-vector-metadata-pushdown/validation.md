# Validation

- [x] 空 allowlist：不发起 RAG HTTP，返回空 results（`TestSearchByUser_EmptyAllowlistSkipsRAG`）
- [x] 传入 `document_ids` 时，processor 把列表交给 vector store（`test_document_ids_passed_to_store`）
- [x] 未开策略过滤时请求体无 `document_ids`（`TestSearchRequest_DocumentIDsJSON` omitempty）
- [x] 后置过滤仍丢弃不在 allowlist 的命中（`SearchByUser` 保留 `allowed` 检查）
- [x] `go test ./internal/capability/knowledge/` + `pytest tests/test_rag_document_ids.py` 通过
