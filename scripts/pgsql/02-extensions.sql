-- =============================================================================
-- 空机 / 重装：业务库扩展（连到 cogniforge 库执行）
-- =============================================================================
-- 人工：
--   docker exec -i pgsql psql -U postgres -d cogniforge -f - < scripts/02-extensions.sql
-- 前置：已跑完 01-create-database.sql（库已存在）。
-- =============================================================================

CREATE EXTENSION IF NOT EXISTS vector;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
