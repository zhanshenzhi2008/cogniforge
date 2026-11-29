# Team 预览：真·逐字 SSE

## 背景

小队预览 `stream:true` 时，`WriteResponseSSE` 把整段回复一次性灌进 SSE；Web 实际多用 `stream:false` JSON。用户感知不到逐字输出，且 stream 路径丢掉 `conversation_id` / `run_state`。

## 需求

1. Team 预览 chat 在 `stream:true` 时，**最终**助手回合按 token/增量推送（复用现有 Chat 流式能力）。
2. SSE 结束前能带回预览所需元数据：至少 `conversation_id`、`run_state`（若有）。
3. Web 预览默认走 stream，气泡增量渲染；失败可回退提示。
4. **不做**：画布 LLM 的浏览器 EventSource、工具调用中间过程的 token 流。

## 非目标

- Crawl4AI、代码沙箱、库级生效窗
