-- =============================================================================
-- 空机 / 重装：创建业务库（连到 postgres 库执行，不要连 cogniforge）
-- =============================================================================
-- 人工：
--   docker exec -i pgsql psql -U postgres -d postgres -f - < scripts/01-create-database.sql
-- 或 Portainer / 任意客户端：先选中 postgres 库再跑本文件。
--
-- 若库已存在，CREATE DATABASE 会报错，可忽略后继续跑 02-extensions.sql。
-- 表结构仍由 Go 启动 AutoMigrate 创建；注释由 model gorm comment 写入。
-- =============================================================================

CREATE DATABASE cogniforge
  WITH ENCODING = 'UTF8'
       TEMPLATE = template0;
