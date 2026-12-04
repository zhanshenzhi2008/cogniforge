# Validation — Team 加固

- [x] `go test ./internal/orchestration/team/...` 通过（含 max_steps / 工具注入 / 自动换人）
- [x] `go test ./internal/runtime/chat/...` 通过（含 WriteSSEProgress）
- [x] Supervisor 交接后工人工具列表不含 `delegate_to_agent`（`TestOrchestrationToolsFor`）
- [x] stream chat：`OnProgress` → `cogniforge.progress`（`TestWriteSSEProgress` + handler 接线）
- [ ] Web：预览可见进度行；Pipeline 有口径提示（需人工冒烟）
