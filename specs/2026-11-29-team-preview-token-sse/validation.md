# Validation

- [x] `stream:true`：无工具走 `ChatCollectStream` 真增量；有工具整段后按块写出
- [x] 结束后 `event: cogniforge.meta` 带回 `conversation_id` / `run_state`
- [x] Web 预览 `streamChat` 增量改气泡
- [x] `stream:false` JSON 路径仍走原 `RunChat`（无 onDelta）
- [x] `go test` chat/team 通过
