# Plan: Crawl4AI 镜像 GHCR CD

- [x] 1. `cogniforge-ai/.github/workflows/cd.yml`：并行 `build-crawl`（Dockerfile.crawl → cogniforge-crawl）
- [x] 2. deploy：`COMPOSE_SERVICES` 含 `cogniforge-ai cogniforge-crawl`；SSH 拉两镜像
- [x] 3. 运维文档补「CD 会推 crawl」；roadmap Next→complete
- [x] 4. validation 勾选
