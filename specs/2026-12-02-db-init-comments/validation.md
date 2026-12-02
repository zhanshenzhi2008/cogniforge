# Validation

- [x] `scripts/pgsql/`：`01`/`02`/`03-verify.sql` + `scripts/README.md`（+ 可选 `init-db.sh`）
- [x] `go test ./internal/model/ -count=1`
- [x] `go build ./cmd/server/`（含启动调用 `InitDefaultRoles`）
- [ ] 空机：README 步骤 1→2→3 → `users/roles/providers` 有数且表注释可见
- [ ] 已有库再跑 `01` 可忽略；`02`/`03` 幂等
