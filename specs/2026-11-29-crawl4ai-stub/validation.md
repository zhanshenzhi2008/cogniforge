# Validation

- [x] `engine=crawl4ai` 且无 `CRAWL4AI_URL` → 可读错误（单测）
- [x] 有 URL 时 POST `/fetch` 并解析 markdown（httptest 单测）
- [x] stub 提供 `/health` 与 `/fetch`（`cogniforge-ai/crawl/`）
- [x] Web 可选 crawl4ai
