# Plan

1. [ ] Roadmap：本条从 Next 挂入 Now
2. [ ] `cogniforge-ai`：`SearchRequest.document_ids` → processor → pgvector `ANY` 过滤；空列表短路
3. [ ] `cogniforge`：`SearchRequest.DocumentIDs`；`SearchByUser` 先算 allowlist，再调 RAG；有过滤时按精确 `topK` 取
4. [ ] 单测：空 allowlist 不调 RAG；Python 过滤参数；Go 后置兜底仍在
5. [ ] validation 勾选；roadmap → complete