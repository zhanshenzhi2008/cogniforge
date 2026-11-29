# Crawl4AI 真容器（切片 2）

## 背景

切片 1 已有 stub + Go `CRAWL4AI_URL`。本切片把服务换成可部署的 Crawl4AI 容器，契约不变。

## 需求

1. `cogniforge-ai/Dockerfile.crawl`：安装 crawl4ai + Playwright，暴露 `8087`。
2. `crawl/main.py`：默认用 `AsyncWebCrawler` 抓取并返回 `{title, markdown}`；`CRAWL4AI_STUB=1` 时仍可走桩（本地无浏览器）。
3. `docker-compose-ai.yml` 增加 `cogniforge-crawl` 服务（同 `cogniforge-net`）。
4. Go `.env.example` 增加空键 `CRAWL4AI_URL=http://cogniforge-crawl:8087` 说明。
5. **不**把 crawl4ai 塞进 `auto` 链。

## 非目标

- 改 CD 流水线打镜像（可后续 chore）；本切片以 Dockerfile + compose 定义为主
- 代理/认证爬取、多页深度爬
