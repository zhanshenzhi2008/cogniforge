# Crawl4AI 接线桩（切片 1）

## 背景

网页入库现仅 Jina / Firecrawl / basic。roadmap 规划独立 Crawl4AI 容器，尚未落地。

## 本切片需求

1. Go `webfetch` 支持 `engine=crawl4ai`：读环境变量 `CRAWL4AI_URL`（仅键名；示例 `http://cogniforge-crawl:8087`）。
2. 未配置 URL → 明确错误，不静默回落。
3. 已配置 → `POST {CRAWL4AI_URL}/fetch`，JSON `{url}`，期望 `{markdown|content, title?}`；成功则入库为 md。
4. `cogniforge-ai/crawl/` 提供最小 FastAPI stub（`/health`、`/fetch`），**不**装 Playwright/Crawl4AI 真依赖；返回可读占位 Markdown（便于联调）。
5. Web 引擎下拉增加「Crawl4AI（需服务）」。

## 非目标（本切片）

- `Dockerfile.crawl`、compose 第二服务、生产 Crawl4AI 镜像
- 把 crawl4ai 塞进 `auto` 链
- 新供应商 Key / 模型页条目
