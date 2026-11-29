# Requirements: 工作流执行 SSE Redis 总线（切片 2）

## 背景

切片 1 的进度 hub 仅同进程；多副本时 SSE 连到非执行实例会收不到推送。

## 需求

| ID | 需求 | 优先级 |
|----|------|--------|
| WF-SSE-R1 | 有 Redis 时，进度/状态 Publish 到 `cogniforge:workflow:exec:events:{execution_id}` | P0 |
| WF-SSE-R2 | Subscribe 同时听本地 hub + Redis Pub/Sub；无 Redis 行为与切片 1 相同 | P0 |
| WF-SSE-R3 | 键名前缀 `cogniforge:`；失败降级本地（不拖垮执行） | P0 |

## 非目标

- token 级原文 SSE
- 跨机房多 Redis
