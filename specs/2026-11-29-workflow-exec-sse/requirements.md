# Requirements: 工作流执行浏览器 SSE（切片 1）

## 背景

画布调试/执行靠 1s 轮询 `getExecution` 刷 `detail.progress`；LLM 流式钩已写库，但浏览器无真推送。

## 需求

| ID | 需求 | 优先级 |
|----|------|--------|
| WF-SSE-1 | `GET /api/v1/workflows/executions/:executionId/events` 鉴权后推 SSE | P0 |
| WF-SSE-2 | 事件：`progress`（node_id+message）、`status`（含终态/waiting）、心跳注释 | P0 |
| WF-SSE-3 | 引擎 `OnProgress` / 状态变更发布到进程内 hub（同实例） | P0 |
| WF-SSE-4 | Web：执行中优先 SSE 刷进度；连不上则回退 1s 轮询 | P0 |

## 非目标

- 多副本 Redis 广播
- LLM token 级原文进 SSE（仍是进度摘要）
- 改执行语义 / checkpoint
