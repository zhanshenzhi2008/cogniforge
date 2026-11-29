# Requirements: Crawl4AI 镜像 GHCR CD

## 背景

切片 2 已有 `Dockerfile.crawl` + compose `cogniforge-crawl:latest`，但 CD 只推 `cogniforge-ai`，生产拉不到 crawl 镜像。

## 需求

| ID | 需求 | 优先级 |
|----|------|--------|
| CRAWL-CD-1 | `cogniforge-ai` CD 额外构建并推送 `ghcr.io/<owner>/cogniforge-crawl`（`:sha` + `:latest`） | P0 |
| CRAWL-CD-2 | 使用 `Dockerfile.crawl`；关 provenance/sbom（与现 AI 镜像一致） | P0 |
| CRAWL-CD-3 | 部署阶段 `compose pull`/`up` 覆盖 `cogniforge-ai` **与** `cogniforge-crawl` | P0 |
| CRAWL-CD-4 | 仍走 `workflow_run` 等 CI 成功；不拷贝远程 compose/`.env` | P0 |

## 非目标

- 改 crawl 契约或把 crawl4ai 塞进 `auto` 链
- 单独为 crawl 开第二套 CI（沿用现有 AI CI 门禁即可）
- 本机强制构建 Playwright 全量冒烟（镜像构建在 Actions）
