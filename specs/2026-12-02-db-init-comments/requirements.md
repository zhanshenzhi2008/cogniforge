# 建库脚本 + GORM 表/列注释

## 背景

服务器重装后 PostgreSQL 仅有空实例时，CD 无法自建 `cogniforge` 库；且现网表/列无 COMMENT，运维不便对照。

## 需求

1. 提供 PostgreSQL 纯 SQL（目录 `scripts/pgsql/`）：`01-create-database.sql`、`02-extensions.sql`、`03-verify.sql`；`scripts/README.md` 写清重装顺序。命名/目录标明引擎，避免与其它库脚本混淆。
2. 可选薄封装 `init-db.sh` / `make init-db`：只调用 `pgsql/01`/`02`。
3. 表结构仍由 Go 启动 `AutoMigrate`；空库自动种管理员、默认角色/权限、供应商占位。
4. 列/表 COMMENT：model `gorm:"comment:"` + `ApplyTableComments`。
5. API Key / 业务数据不进脚本，人工在后台配置。

## 非目标

- 导出全量建表 SQL
- 改 Redis / 其它基础设施版本
