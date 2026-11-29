# Requirements: code_execute 自定义 seccomp

## 背景

docker 后端已有 cap-drop / no-new-privileges；seccomp 仍跟宿主机 Docker 默认，版本漂移不可控。

## 需求

| ID | 需求 | 优先级 |
|----|------|--------|
| CE-S-1 | 仓库内固定 `configs/seccomp/code-execute.json`（钉 Docker default 基线） | P0 |
| CE-S-2 | `docker run` 在文件存在时加 `--security-opt seccomp=<abs>` | P0 |
| CE-S-3 | `CODE_EXECUTE_SECCOMP_PROFILE` 可覆盖路径；`=off` 关闭自定义 | P0 |

## 非目标

- 自研全量 syscall 白名单从零写
- 改 AppArmor
