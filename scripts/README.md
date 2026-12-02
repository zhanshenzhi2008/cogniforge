# 服务器重装后：人工执行清单

数据没了就按顺序做。表结构 / 管理员 / 角色 / 供应商占位 **不用** SQL 建，靠启动 Go 自动完成。

本仓业务库是 **PostgreSQL（pgvector）**，SQL 放在 `scripts/pgsql/`，文件名/目录标明数据库类型，避免和将来其它引擎脚本混淆。

## 0. 确认基础设施

- Docker 里已有 `pgsql`（含 pgvector 镜像）、`redis`、`traefik`
- `/opt/project/cogniforge/.env` 已填好（`DOMAIN`、`PGSQL_*`、`REDIS_*`、`JWT_SECRET`、`ENCRYPTION_KEY` 等）
- compose 文件在 `/opt/project/cogniforge/`（`docker-compose.yml` / `docker-compose-web.yml` / `docker-compose-ai.yml`）

## 1. 建库 + 扩展（PostgreSQL SQL，必做）

```bash
# ① 连 postgres 库
docker exec -i pgsql psql -U postgres -d postgres -f - < scripts/pgsql/01-create-database.sql

# ② 连 cogniforge 库（① 成功后再跑；库已存在时 ① 报错可忽略）
docker exec -i pgsql psql -U postgres -d cogniforge -f - < scripts/pgsql/02-extensions.sql
```

可选薄封装（只喂上面两个 SQL）：

```bash
PG_CONTAINER=pgsql ./scripts/init-db.sh
# 或：make init-db
```

| 文件 | 引擎 | 连哪个库 | 作用 |
|------|------|----------|------|
| `pgsql/01-create-database.sql` | PostgreSQL | `postgres` | `CREATE DATABASE cogniforge` |
| `pgsql/02-extensions.sql` | PostgreSQL | `cogniforge` | `vector` + `uuid-ossp` |
| `pgsql/03-verify.sql` | PostgreSQL | `cogniforge` | 启动后验收 |

## 2. 拉镜像并启动服务

```bash
cd /opt/project/cogniforge
docker compose -f docker-compose.yml pull cogniforge
docker compose -f docker-compose.yml up -d --force-recreate --no-deps cogniforge
docker compose -f docker-compose-ai.yml pull
docker compose -f docker-compose-ai.yml up -d --force-recreate --no-deps cogniforge-ai cogniforge-crawl
docker compose -f docker-compose-web.yml pull cogniforge-web
docker compose -f docker-compose-web.yml up -d --force-recreate --no-deps cogniforge-web
```

首次启动 Go 会自动：

- AutoMigrate 建表 + 写表/列 COMMENT
- 空库创建管理员：`admin@cogniforge.local` / `admin123`（**立刻改密**）
- 空 roles 表时种默认角色与权限
- 种默认 AI 供应商占位行（**API Key 仍要你在后台填**）
- 默认配额策略

## 3. 验收 SQL（建议跑）

```bash
docker exec -i pgsql psql -U postgres -d cogniforge -f - < scripts/pgsql/03-verify.sql
```

期望：`users`≥1、`roles`/`permissions`/`ai_providers` 有数，`users` 表注释非空。

## 4. 人工业务配置（无法脚本化）

1. 浏览器打开站点，用首启管理员登录并改密码  
2. 模型页给各供应商填真实 API Key 并点测试  
3. 按需重建知识库 / Agent / 工作流（旧业务数据已随重装丢失）

## 非目标

- 不在 SQL 里建业务表（交给 AutoMigrate）
- 不在仓库脚本里写真实密钥 / 域名 / IP
