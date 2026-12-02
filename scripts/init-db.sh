#!/usr/bin/env bash
# 薄封装：只把 scripts/pgsql/*.sql 喂给 psql。优先直接人工执行 .sql。
#   docker exec -i pgsql psql -U postgres -d postgres  -f - < scripts/pgsql/01-create-database.sql
#   docker exec -i pgsql psql -U postgres -d cogniforge -f - < scripts/pgsql/02-extensions.sql
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
SQL_DIR="$SCRIPT_DIR/pgsql"
PG_CONTAINER="${PG_CONTAINER:-pgsql}"
PG_USER="${PG_USER:-postgres}"
PG_DB="${PG_DB:-cogniforge}"

if ! docker ps --format '{{.Names}}' | grep -qx "$PG_CONTAINER"; then
  echo "找不到容器 $PG_CONTAINER"
  exit 1
fi

echo ">> pgsql/01-create-database.sql (db=postgres)"
docker exec -i "$PG_CONTAINER" psql -U "$PG_USER" -d postgres -v ON_ERROR_STOP=0 \
  < "$SQL_DIR/01-create-database.sql" || true

echo ">> pgsql/02-extensions.sql (db=$PG_DB)"
docker exec -i "$PG_CONTAINER" psql -U "$PG_USER" -d "$PG_DB" -v ON_ERROR_STOP=1 \
  < "$SQL_DIR/02-extensions.sql"

echo "完成。下一步见 scripts/README.md：拉镜像启动 → pgsql/03-verify.sql → 后台填 Key。"
