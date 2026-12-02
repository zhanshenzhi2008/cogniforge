# Plan

1. [x] `internal/model` 字段补 `gorm comment`；`comments.go` + `ApplyTableComments`
2. [x] `cmd/server/main.go` 与 `router.SetupRoutes` AutoMigrate 后调用 `ApplyTableComments`
3. [x] 纯 SQL 归入 `scripts/pgsql/`（`01`/`02`/`03-verify`）+ README；`init-db.sh` 仅薄封装
4. [x] 删除 scripts 下过期 sh/sql
5. [x] roadmap + 本三件套 + deployment
6. [x] 启动补调 `InitDefaultRoles`（空库角色不再漏种）
