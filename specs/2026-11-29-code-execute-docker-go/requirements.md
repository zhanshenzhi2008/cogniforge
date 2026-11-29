# Requirements: code_execute Docker 支持 Go（切片 2）

## 背景

切片 1 的 docker 后端仅 python/js；go 会报明确错误。

## 需求

| ID | 需求 | 优先级 |
|----|------|--------|
| CE-G-1 | `CODE_EXECUTE_BACKEND=docker` 时 go 用官方 `golang` 镜像无网络执行 | P0 |
| CE-G-2 | 仅标准库（`GOPROXY=off`）；自动补 `package main` / 写 `go.mod` | P0 |
| CE-G-3 | 可用 `CODE_EXECUTE_DOCKER_IMAGE_GO` 覆盖镜像 | P0 |

## 非目标

- 拉第三方模块、seccomp 定制、专用镜像 CD
