# Validation

- [x] CD yaml 含 `build-crawl`（`file: ./Dockerfile.crawl`，`IMAGE`/`tags` 为 `cogniforge-crawl`）
- [x] deploy 拉 `cogniforge-ai` 与 `cogniforge-crawl` 的 `:latest`，`up` 两服务
- [x] `docs/06-devops/01-deployment.md` 写明 CD 推送 crawl
- [x] `specs/roadmap.md` Crawl4AI 镜像 CD 标 complete
