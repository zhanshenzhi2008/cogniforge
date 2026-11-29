# 向量召回：文档 ID 允许列表下推

## 背景

检索已在 Go 侧按生命周期 / 有效期 / 密级算出可召回文档，再对 Python 多取结果做丢弃（`topK*3`）。高密级占比大时，容易凑不满 TopK，且浪费向量扫描。

## 需求

1. Go 在调用 RAG `/api/rag/search` **之前**算好允许的 `document_id` 列表。
2. 列表非空时随请求传给 Python；pgvector SQL 在 `ORDER BY` / `LIMIT` **之前**按 `metadata.document_id` 过滤。
3. 允许列表为空（策略下无可召回文档）→ **不调** RAG，直接空结果。
4. 无需策略过滤时（草稿排查 + 忽略时效 + 未开密级）→ 行为与现网一致，不传列表。
5. Go 侧仍保留薄后置过滤，兜底旧向量缺 `document_id` 等异常。
6. **不做**：把 `security_level` / `expire_at` 写入向量 metadata（改生命周期不必重嵌）。

## 非目标

- Crawl4AI、代码沙箱、下载鉴权、Team SSE
- 库级整体生效窗