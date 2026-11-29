# Plan

1. [x] Roadmap：本条从 Next 挂入 Now
2. [x] `cogniforge-ai`：`SearchRequest.document_ids` → processor → pgvector `ANY` 过滤；空列表短路
3. [x] `cogniforge`：`SearchRequest.DocumentIDs`；`SearchByUser` 先算 allowlist，再调 RAG；有过滤时按精确 `topK` 取
4. [x] 单测：空 allowlist 不调 RAG；Python 过滤参数；Go JSON / allowlist 助手
5. [x] validation 勾选；roadmap → complete
