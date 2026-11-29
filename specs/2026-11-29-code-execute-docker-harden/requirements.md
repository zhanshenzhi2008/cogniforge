# Requirements: code_execute Docker 加固（切片 3）

## 背景

docker 后端已有 `--network none` + 内存/CPU/pids；仍保留默认 capability，可再收紧。

## 需求

| ID | 需求 | 优先级 |
|----|------|--------|
| CE-H-1 | docker run 增加 `--cap-drop ALL`、`--security-opt no-new-privileges` | P0 |
| CE-H-2 | 挂 `--tmpfs /tmp`（noexec）；go 设 `GOCACHE`/`GOTMPDIR` 到 `/tmp` | P0 |
| CE-H-3 | 单测断言 argv 含上述参数 | P0 |

## 非目标

- 自建专用镜像 CD、自定义 seccomp profile JSON
- 改 Redis / SSE
