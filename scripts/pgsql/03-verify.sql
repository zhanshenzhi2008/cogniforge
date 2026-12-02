-- =============================================================================
-- 重装验收：连 cogniforge 库执行（须已启动过一次 Go，表才存在）
-- =============================================================================
--   docker exec -i pgsql psql -U postgres -d cogniforge -f - < scripts/03-verify.sql
-- =============================================================================

SELECT current_database() AS db;

SELECT extname FROM pg_extension ORDER BY 1;

SELECT
  (SELECT count(*) FROM users) AS users,
  (SELECT count(*) FROM roles) AS roles,
  (SELECT count(*) FROM permissions) AS permissions,
  (SELECT count(*) FROM ai_providers) AS ai_providers,
  (SELECT count(*) FROM quota_policies) AS quota_policies;

SELECT id, email, name, role, status FROM users ORDER BY created_at;

SELECT code, name, is_system, is_default FROM roles ORDER BY code;

SELECT obj_description('users'::regclass) AS users_table_comment;

SELECT
  a.attname AS column_name,
  col_description(a.attrelid, a.attnum) AS column_comment
FROM pg_attribute a
WHERE a.attrelid = 'users'::regclass
  AND a.attnum > 0
  AND NOT a.attisdropped
ORDER BY a.attnum
LIMIT 12;
