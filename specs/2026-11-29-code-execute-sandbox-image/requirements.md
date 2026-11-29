# Requirements: code_execute 专用沙箱镜像 CD

## 背景

docker 后端目前默认拉官方 `python` / `node` / `golang` 镜像；希望有可控的自建沙箱镜像（python+node 合一），由 CD 推 GHCR。

## 需求

| ID | 需求 | 优先级 |
|----|------|--------|
| CE-I-1 | `Dockerfile.sandbox`：python3.12-slim + Node 22，无业务代码 | P0 |
| CE-I-2 | CD 并行构建推送 `ghcr.io/<owner>/cogniforge-sandbox`（`:sha` + `:latest`） | P0 |
| CE-I-3 | `CODE_EXECUTE_SANDBOX_IMAGE` 可同时覆盖 python/js 默认镜像 | P0 |
| CE-I-4 | go 仍默认官方 golang（镜像过大，不塞进 sandbox） | P0 |

## 非目标

- 自定义 seccomp JSON profile（仍用 Docker 默认 + 已有 cap-drop）
- 把 sandbox 写成 compose 常驻服务
