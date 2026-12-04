# Team 加固：步数门禁、工人工具、预览协作可见性

## 背景

M1–M4 主干已落地。审计发现：`max_steps` 未按设计计「总 LLM 调用」；Supervisor 模式下交接后的工人仍可能拿到 `delegate_to_agent`；预览 SSE 只有最终 `cogniforge.meta`，委派/换人过程不可见。

## 需求

1. **`max_steps` = 总 LLM 调用次数**：`RunChat` / `runWorker` 每次成功发起 LLM 前检查、成功后 `IncStep`；`handoff` / `delegate` 只受 `max_depth`（与 ping-pong）约束，不再占用 `max_steps`。
2. **编排工具按角色注入**：
   - Supervisor 模式且当前是主管：`delegate_to_agent` + `handoff_to_agent`
   - Supervisor 模式且交接后的活跃工人：仅 `handoff_to_agent`
   - Handoff 模式：活跃角色可用两套编排工具
   - `runWorker` 隔离工人：永不注入编排工具（保持）
3. **预览流式协作进度**：`stream:true` 时，delegate / handoff / 重试 / 自动换人通过 SSE `event: cogniforge.progress` 推送（至少含 `message`）；结束仍发 `cogniforge.meta`（含 `run_state`）。
4. **Web 预览**：展示进度时间线；Pipeline 模式提示「预览≠自动流水线，串行请一键成图」。
5. **测试**：步数与工具注入有单测；自动换人路径有可跑通的联调级单测（假 Chat）。

## 非目标

- GroupChat / A2A / Agent 市场
- 独立 Team Studio 页、Playground 选小队
- 画布 LLM 的浏览器 EventSource
- 改 `max_depth` 语义
