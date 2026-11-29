# Requirements: 画布 LLM token 增量 SSE

## 背景

执行 SSE 已有 progress 摘要（`streaming… N chars …尾部`）；用户希望画布上看到更接近逐字的增量。

## 需求

| ID | 需求 | 优先级 |
|----|------|--------|
| WF-D-1 | LLM `stream=true` 时每个 delta 发 SSE `event: delta`（node_id + message=原文片段） | P0 |
| WF-D-2 | 仍保留节流 progress 写库（轮询回退可用） | P0 |
| WF-D-3 | Web：收到 delta 时在节点 `streamProgress` 上**追加**原文 | P0 |

## 非目标

- 改 Team 预览 chat
- 把完整最终回答再 SSE 一遍（终态仍走 status + getExecution）
