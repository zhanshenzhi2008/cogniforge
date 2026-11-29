# Requirements: code_execute Docker 后端（切片 1）

## 背景

现网 `code_execute` / 代码节点走本地子进程，与 API 同机。生产可选强隔离。

## 需求

| ID | 需求 | 优先级 |
|----|------|--------|
| CE-D-1 | `CODE_EXECUTE_BACKEND=local\|docker`；默认 `local`；行为与现网一致 | P0 |
| CE-D-2 | `docker`：`docker run --rm --network none` + 内存/CPU/pids 上限；挂临时目录跑脚本 | P0 |
| CE-D-3 | 切片 1 语言：`python`、`javascript`；`go` 在 docker 后端返回明确错误 | P0 |
| CE-D-4 | `.env.example` + 运维文档写明需宿主机 Docker CLI（或挂 socket） | P0 |
| CE-D-5 | `CODE_EXECUTE_DISABLED=1` 仍优先于 backend | P0 |

## 非目标

- 完整 seccomp/AppArmor 定制、多租户配额
- 自建专用沙箱镜像 CD（先用官方 slim/alpine）
- 改前端 UI
