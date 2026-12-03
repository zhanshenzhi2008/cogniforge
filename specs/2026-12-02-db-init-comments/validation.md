# Validation

- [x] `scripts/pgsql/`：`01`/`02`/`03-verify.sql` + `scripts/README.md`（+ 可选 `init-db.sh`）
- [x] `go test ./internal/model/ -count=1`
- [x] `go build ./cmd/server/`（含启动调用 `InitDefaultRoles`）
- [x] 空机：README 步骤 1→2→3 → `users/roles/providers` 有数且表注释可见（2026-12-02 线上：users=1 roles=2 permissions=20 ai_providers=12；users 表/列 COMMENT 已写入；cogniforge healthy）
- [x] 已有库再跑 `01` 可忽略；`02`/`03` 幂等（人工已执行；库已存在场景通过）
