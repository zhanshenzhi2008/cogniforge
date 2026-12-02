# CogniForge 部署说明

## [变更记录]
| 日期 | 版本 | 变更摘要 | 负责人 |
|------|------|---------|--------|
| 2026-12-02 | v1.59 | 建库 SQL 归入 scripts/pgsql/（标明 PostgreSQL） | orjrs |
| 2026-12-02 | v1.58 | 重装清单 scripts/README + 03-verify；启动补种默认角色 | orjrs |
| 2026-12-02 | v1.57 | 建库改为纯 SQL（01/02）；sh 仅薄封装 | orjrs |
| 2026-12-02 | v1.56 | 重装后先跑 scripts/init-db.sh；表/列 COMMENT 由 GORM 写入 | orjrs |
| 2026-11-29 | v1.55 | cogniforge-crawl 默认内存改为 512m（小机） | orjrs |
| 2026-11-29 | v1.54 | code_execute 钉自定义 seccomp（configs/seccomp/code-execute.json） | orjrs |
| 2026-11-29 | v1.53 | code_execute 沙箱镜像 Dockerfile.sandbox + CD 推 GHCR | orjrs |
| 2026-11-29 | v1.52 | 工作流执行 SSE 经 Redis Pub/Sub 跨副本 | orjrs |
| 2026-11-29 | v1.51 | code_execute docker：cap-drop ALL / no-new-privileges / tmpfs | orjrs |
| 2026-11-29 | v1.50 | code_execute docker 后端支持 go（标准库 / golang 镜像） | orjrs |
| 2026-11-29 | v1.49 | code_execute 可选 CODE_EXECUTE_BACKEND=docker（python/js） | orjrs |
| 2026-11-29 | v1.48 | cogniforge-ai CD 同步推送/部署 cogniforge-crawl | orjrs |
| 2026-11-29 | v1.47 | 容器日志轮转改走整机 daemon.json（不在各 compose 抄 logging） | orjrs |
| 2026-11-29 | v1.46 | Crawl4AI 独立服务 cogniforge-crawl + CRAWL4AI_URL | orjrs |
| 2026-11-27 | v1.45 | 智能体工作室部署冒烟清单（A1–A12） | orjrs |
| 2026-11-27 | v1.44 | 通用版隐藏密级 UI：NUXT_PUBLIC_SHOW_SECURITY_LEVEL | orjrs |
| 2026-11-27 | v1.43 | 补充 KB_ENFORCE_SECURITY_LEVEL 运维开关 | orjrs |
| 2026-11-26 | v1.42 | 工作流部署冒烟清单：执行→等待→审批→完成 | orjrs |
| 2026-11-16 | v1.41 | 前端 Nginx 请求体上限 60MB，避免知识库预览/上传 413 | orjrs |
| 2026-10-18 | v1.40 | CD：关 provenance/sbom；部署去掉 image prune（修 pull 失败） | orjrs |
| 2026-10-17 | v1.39 | Go 监听端口改名 COGNIFORGE_PORT（兼容旧 PORT） | orjrs |
| 2026-10-17 | v1.38 | compose 去掉写死 environment，业务配置一律 .env | orjrs |
| 2026-10-17 | v1.37 | workflow 显示名 Deploy → CD（与 CI 对称） | orjrs |
| 2026-10-17 | v1.36 | CD 改 workflow_run：等 CI 成功再部署（方案 B） | orjrs |
| 2026-10-17 | v1.35 | 容器默认 TZ=Asia/Shanghai，修 Portainer 日志少 8 小时 | orjrs |
| 2026-10-16 | v1.34 | cogniforge-ai Dockerfile：按 pyproject 装依赖，修 pip/hatch 构建失败 | orjrs |
| 2026-10-16 | v1.33 | GHCR 镜像扁平化：与仓名对齐（同 ai-job-hunter） | orjrs |
| 2026-10-16 | v1.32 | CD 登录 GHCR 改用 GITHUB_TOKEN（不再依赖 IMAGE_REGISTRY_TOKEN） | orjrs |
| 2026-10-15 | v1.31 | 补充 code_execute / Tavily 运维开关说明 | orjrs |
| 2026-10-14 | v1.30 | compose 各服务加 mem_limit + cpus（小机防 OOM/CPU 打满） | orjrs |
| 2026-08-16 | v1.29 | 前端 Docker 钉 pnpm@9，避免 ERR_PNPM_IGNORED_BUILDS | orjrs |
| 2026-08-15 | v1.28 | 模型配置走 Redis；cogniforge-ai 增加 REDIS_HOST | orjrs |
| 2026-08-15 | v1.27 | Python LLM 回调 Go；cogniforge-ai 增加 COGNIFORGE_API_URL | orjrs |

## [变更] 空机建库 init-db + 表/列 COMMENT（2026-12-02）

- **原因**：PG 重装后仅有空实例时，Go 连不上 `dbname=cogniforge` 会一直 Restarting；CD 只 pull/up，不建库
- **人工完整清单**：见 [`scripts/README.md`](../../scripts/README.md)
- **SQL（PostgreSQL，目录 `scripts/pgsql/`）**：
  1. [`scripts/pgsql/01-create-database.sql`](../../scripts/pgsql/01-create-database.sql)（连 `postgres`）
  2. [`scripts/pgsql/02-extensions.sql`](../../scripts/pgsql/02-extensions.sql)（连 `cogniforge`）
  3. 启动服务后 [`scripts/pgsql/03-verify.sql`](../../scripts/pgsql/03-verify.sql) 验收
- **启动自动**：建表 + COMMENT、首启管理员、默认角色/权限、供应商占位、配额策略
- **规格**：`specs/2026-12-02-db-init-comments/`

## [变更] 容器日志轮转走 daemon.json（2026-11-29）

- **原因**：同机 Mongo 等容器默认 `json-file` 不限大小，`*-json.log` 可涨到约 10G，拖垮磁盘与 CD
- **做法**：只改服务器 `/etc/docker/daemon.json` 的 `log-opts`（`max-size=50m`、`max-file=3`），**不要**在各业务 compose 抄 `logging`/`x-logging`
- **细则**：vibecoding-tools `deploy` skill §七·六·五；全局规则 `global-coding.mdc` §5.1
- **运维**：已撑爆先 `truncate -s 0` 对应 `*-json.log`（不删数据）；`reload docker` 后对旧容器 `compose up -d --force-recreate` 才吃到新上限


## [变更] 工作流部署冒烟清单（2026-11-26）

- **原因**：P0 待办「执行 → 等待 → 审批 → 完成」需可勾选验收；known-issues §10 已修，部署后需人工确认
- **落地**：见下文「工作流冒烟（W3 审批路径）」

## [变更] 智能体工作室部署冒烟清单（2026-11-27）

- **原因**：工作室优先/中期能力已合入本地 develop，需部署后人工勾选
- **落地**：见下文「智能体工作室冒烟（A1–A12）」；含 `agent_versions` AutoMigrate

## [变更] Crawl 默认内存 512m（2026-11-29）

- **原因**：小机扛不住默认 1g + 1 CPU
- **变更**：`docker-compose-ai.yml` 中 `cogniforge-crawl` 默认 `512m` / `0.5` CPU；可用 `CRAWL_MEM_LIMIT` 等覆盖
- **运维**：CD **不**拷 compose，服务器本地文件需手工改后 `compose up -d cogniforge-crawl`

## [变更] code_execute 自定义 seccomp（2026-11-29）

- **原因**：宿主机 Docker 默认 seccomp 版本可能漂移
- **落地**：`configs/seccomp/code-execute.json`（钉 moby v27.3.1 default）；`docker run --security-opt seccomp=<abs>`
- **运维**：镜像已含 `/app/configs/seccomp/`；`CODE_EXECUTE_SECCOMP_PROFILE=off` 可关；自定义路径可覆盖
- **不要**：设 `seccomp=unconfined`

## [变更] code_execute 沙箱镜像 CD（2026-11-29）

- **原因**：python/node 希望用可控自建镜像，而非每次拉官方 latest
- **包含**：`Dockerfile.sandbox`（python3.12-slim + Node 22）；CD `build-sandbox` → `ghcr.io/<owner>/cogniforge-sandbox`
- **运维**：`.env` 设 `CODE_EXECUTE_SANDBOX_IMAGE=ghcr.io/<owner>/cogniforge-sandbox:latest`（并 `CODE_EXECUTE_BACKEND=docker`）；go 仍用官方 golang 镜像
- **不要**：把 sandbox 写成 compose 常驻服务（按次 `docker run --rm`）

## [变更] 工作流执行 SSE Redis 总线（2026-11-29）

- **原因**：进度 hub 仅同进程；多副本时 SSE 可能连到非执行实例
- **落地**：有 Redis 时 Publish/Subscribe `cogniforge:workflow:exec:events:{execution_id}`；无 Redis 仍本地 hub
- **运维**：与现网公用 Redis db0；无需新 secret

## [变更] code_execute Docker 加固（2026-11-29）

- **原因**：仅断网 + 资源上限仍保留默认 capability
- **落地**：`--cap-drop ALL`、`--security-opt no-new-privileges`、`--tmpfs /tmp:noexec`；go 使用 `GOCACHE`/`GOTMPDIR` 指向 `/tmp`
- **未做**：自定义 seccomp profile、专用沙箱镜像 CD

## [变更] code_execute Docker 支持 Go（2026-11-29）

- **原因**：切片 1 仅 python/js；补 go 官方镜像无网络执行
- **能力**：`golang:1.24-alpine`（可 `CODE_EXECUTE_DOCKER_IMAGE_GO` 覆盖）；`GOPROXY=off` 仅标准库；内存上限 256m
- **不要**：指望容器内 `go get` 第三方包（无网络）

## [变更] code_execute 可选 Docker 后端（2026-11-29）

- **原因**：本地子进程与 API 同机；生产可开无网络容器隔离
- **开关**：`CODE_EXECUTE_BACKEND=docker`（默认 `local`）；仍可用 `CODE_EXECUTE_DISABLED=1` 全关
- **能力**：python / javascript / go；`--network none` + 内存 128m（go 256m）/ CPU 0.5 / pids 64；镜像可用 `CODE_EXECUTE_DOCKER_IMAGE_PYTHON` / `_NODE` / `_GO` 覆盖
- **运维**：宿主机需 `docker` CLI；若 cogniforge API 本身在容器内，需挂载 `/var/run/docker.sock`（自行评估风险）
- **不要**：未评估 socket 权限就对不可信租户默认开 docker

## [变更] Crawl4AI CD 推送 cogniforge-crawl（2026-11-29）

- **原因**：compose 已引用 `ghcr.io/.../cogniforge-crawl:latest`，原先 CD 只推 `cogniforge-ai`
- **包含**：`cogniforge-ai/.github/workflows/cd.yml` 并行 `build-crawl`（`Dockerfile.crawl`）+ deploy 拉起 `cogniforge-ai cogniforge-crawl`
- **运维**：服务器本地 `docker-compose-ai.yml` 须已含 `cogniforge-crawl` 服务（CD **不**拷贝 compose）；Go `.env` 配 `CRAWL4AI_URL=http://cogniforge-crawl:8087`
- **不要**把 crawl4ai 写进 `auto` 抓取链

## [变更] Crawl4AI 独立爬虫服务（2026-11-29）

- **原因**：网页入库可选 `engine=crawl4ai`，与 RAG AI 进程分离
- **包含**：`cogniforge-ai/Dockerfile.crawl`、`docker-compose-ai.yml` 服务 `cogniforge-crawl`、Go `CRAWL4AI_URL`
- **运维**：在 Go `.env` 增加 `CRAWL4AI_URL=http://cogniforge-crawl:8087`（键名；值按部署网络）；镜像由 AI 仓 CD 推送，或临时 `CRAWL4AI_STUB=1`
- **不要**把 crawl4ai 写进 `auto` 抓取链

## 工作流冒烟（W3 审批路径）

**前置**：`cogniforge` + `cogniforge-web` 已 CD 到含 resume/end 修复与审批审计的版本；测试账号已登录；至少配置一个可用 LLM。

**推荐样例图**（画布手搭或已有「客服接待与退款审批」类流程）：

`start` → `wait`（reason=approval）→ `llm`（短提示）→ `end`

| # | 步骤 | 期望 |
|---|------|------|
| 1 | 工作流状态设为 **已发布**；打开调试侧栏，填入参后点调试/执行 | 执行出现；状态进入 `running` 后变 `waiting` |
| 2 | 顶栏/侧栏出现等待审批；画布 wait 节点高亮 | `wait_reason=approval`；时间线有 wait 步骤 |
| 3 | 点 **审批通过** | 继续跑完 llm → end；整次 `completed`/`succeeded`；end 的 node_run **不是**长期 `running` |
| 4 | 打开本试跑时间线 | 有一条 `human_action`：通过 + 操作人/时间（审批审计） |
| 5 | （可选）再跑一次，在 wait 时点 **拒绝** | 执行 `failed`；时间线有拒绝审计行 |

**不通过时**：查 `workflow_executions` / `workflow_node_runs`；对照 `docs/99-dev-plan/03-known-issues.md` §10；确认部署的镜像 commit 含 end 卡住修复。

**清单状态**：⬜ 待线上勾选（文档已备好；勾完后把开发计划 P0「部署冒烟」打勾）

## 智能体工作室冒烟（A1–A12）

**前置**：`cogniforge` + `cogniforge-web` 已部署含工作室近期改动的版本（含 `agents.version` / `agent_versions` AutoMigrate）；测试账号已登录；至少一个可用 LLM；可选：知识库、MCP 工具。

| # | 步骤 | 期望 |
|---|------|------|
| A1 | `/agents/new` 建智能体：模型 + 系统提示，保存 | 跳转编辑页；顶栏显示已保存 / 版本 `v1` |
| A2 | 左侧配开场白 + 2 条预设问题；预览空态 | 看到开场白与芯片；点击芯片可发送 |
| A3 | 清空预设后看预览空态 | 出现「猜你想问」启发式芯片；「填入猜你想问」可写回左侧 |
| A4 | 绑定 1 个知识库；预览提问能命中库内容（有文档时） | 回答含检索相关内容；未绑库时不误报 |
| A5 | 打开附件开关；预览上传小文件再问 | 附件可上传；关闭开关后预览无附件钮 |
| A6 | 系统提示输入 `/` 与 `@` | `/` 插入 `{{var}}`；`@` 勾选技能/工具/知识库并写入标注 |
| A7 | 顶栏「对话日志」 | 侧栏列出该 Agent 会话；点击进 Playground 且带 `agent` |
| A8 | 改提示词后保存 →「版本」→ 回滚到上一版 | 历史有快照；回滚后表单恢复；版本号递增 |
| A9 | 顶栏「发布」 | 可复制网页链接、API curl、iframe；IM/虚拟机显示即将推出 |
| A10 | Playground 选该 Agent 对话 | 走 Agent 对话；空态开场白/预设或猜你想问正常 |
| A11 | 助手消息点朗读；输入栏点麦克风（Chrome） | TTS 可朗读/停止；STT 听写写入输入框（需麦克风权限） |
| A12 | 帮助气泡「了解更多」 | 打开 `/help/agent-studio`；返回正常 |

**清单状态**：⬜ 待线上勾选（勾完后同步开发计划「线上冒烟」相关项）

## [变更] 前端 Nginx 放宽上传体（2026-11-16）

- **变更原因**：知识库「预览分块」把整个文件 POST 到 `/api/`。Nginx 默认 1MB，更大的文件直接 413，请求到不了 Go
- **变更前 vs 变更后**：~~`client_max_body_size` 未设置（默认 1m）~~ → `60m`。业务上限仍是 Go 的 50MB，多出的空间给 multipart 边界
- **包含代码**：`cogniforge-web/nginx.conf`
- **影响范围**：下次前端镜像部署后生效。超过 50MB 的文件仍会被拒绝，页面会写明原因

## [变更] CD 关闭镜像 attestation + 部署时禁 prune（2026-10-18）

- **现象**：`docker compose pull` 失败  
  - `NotFound: content digest sha256:...: not found`  
  - `lease does not exist: not found`  
  - `failed commit ... rename .../ingest/...: no such file or directory`
- **原因**：
  1. Buildx 默认 provenance 推 OCI index，老 Docker 拉 `latest` 易炸  
  2. 更关键：CD 脚本里的 `docker image prune -f` 与**其它仓并行 pull**抢 containerd lease（moby#53321）
- **修复**：三仓 CD `provenance: false` + `sbom: false`；**去掉部署步骤里的 image prune**（旧镜像改服务器定时清理）
- **包含代码**：`cogniforge` / `cogniforge-web` / `cogniforge-ai` 的 `.github/workflows/cd.yml`

## [变更] Go 监听端口 COGNIFORGE_PORT（2026-10-17）

- **变更原因**：三仓共享 `.env` 时通用 `PORT` 易与 AI（8086）混淆
- **包含代码**：`cmd/server/main.go`、`configs/config.yaml`、`.env.example`
- **变更前 vs 变更后**：~~`PORT=8080`~~ → `COGNIFORGE_PORT=8080`；启动仍兼容旧 `PORT`（新变量优先）
- **服务器**：把 `.env` 中 `PORT=` 改成 `COGNIFORGE_PORT=` 后重启 `cogniforge`

## [变更] compose 业务配置一律走 .env（2026-10-17）

- **变更原因**：`COGNIFORGE_API_URL` / `GIN_MODE` / Redis 等写在 compose `environment` 会盖掉 `.env`，且与「单部署目录一份 .env」约定冲突
- **包含代码**：`docker-compose.yml`、`cogniforge-ai/docker-compose-ai.yml`、两侧 `.env.example`
- **变更前 vs 变更后**：
  - ~~Go compose `environment: GIN_MODE` / `AI_SERVICE_URL`~~ → 只 `env_file: .env`
  - ~~AI compose 写死 `HOST`/`PORT`/`COGNIFORGE_API_URL`/`REDIS_*`/`LOG_LEVEL`~~ → 只 `env_file: .env`
- **须写入服务器 `/opt/project/cogniforge/.env`**：
  - `GIN_MODE=release`、`COGNIFORGE_PORT=8080`
  - `RAG_PYTHON_URL=http://cogniforge-ai:8086`（Go→AI；代码不读 `AI_SERVICE_URL`）
  - `COGNIFORGE_API_URL=http://cogniforge:8080`（AI→Go）
  - `REDIS_HOST` / `REDIS_PORT` / `REDIS_PWD`（与公用 Redis 一致）
- **AI 监听**：镜像 Dockerfile `CMD` 仍固定 `0.0.0.0:8086`
- **服务器**：对齐仓库 compose 后 `compose pull && up -d`（或 Portainer 重建）；先改 `.env` 再重启

## [变更] workflow 显示名改为 CD（2026-10-17）

- **变更原因**：与 CI 对称；Actions 页、`gh workflow run CD` 更好认
- **包含代码**：三仓 `.github/workflows/cd.yml` 的 `name: CD`；deploy skill 模板
- **变更前 vs 变更后**：~~`name: Deploy`~~ → `name: CD`（文件仍是 `cd.yml`；job 步骤名「Deploy to remote…」不变）

## [变更] CD 等 CI 成功再部署（2026-10-17）

- **变更原因**：CI 与 CD 原先都 `on.push`，并行跑时测试失败仍可能部署
- **包含代码**：三仓 `.github/workflows/cd.yml`；deploy / github-cicd-template skill 模板
- **变更前 vs 变更后**：~~`on.push` branches main~~ → `on.workflow_run` 监听 `name: CI`，`conclusion == success` 且 `head_branch == main` 才 build/deploy；`checkout` / 镜像 tag 用 `head_sha`
- **手动**：仍可用 Actions → CD → `workflow_dispatch`
- **生效**：合入 main 后先看 CI 绿，再自动出 CD；CI 红则 CD 直接 skip

## [变更] 容器时区 Asia/Shanghai（2026-10-17）

- **变更原因**：Portainer 看 Gin 日志比北京时间少 8 小时（容器默认 UTC）
- **约定**：**Dockerfile** 装 `tzdata` + `ENV TZ=Asia/Shanghai`；compose / `.env` 默认不写（注释保留，仅临时覆盖）
- **包含代码**：三仓 `Dockerfile`；compose 中 `TZ` 行已注释；deploy skill §七·七 同步
- **生效**：须重新 build/push 镜像后再 `compose pull && up -d`

## [变更] cogniforge-ai Docker 构建修 pip install（2026-10-16）

- **变更原因**：`pip install .` 只 COPY 了 `pyproject.toml`，hatchling 报缺 `README.md`，且无 `cogniforge_ai` 包目录
- **包含代码**：`cogniforge-ai/Dockerfile`、`.dockerignore`（`!README.md`）、`pyproject.toml` hatch packages
- **变更前 vs 变更后**：~~`pip install .`（构建 wheel）~~ → 从 pyproject 抽出 dependencies 再 `pip install -r`；源码 `COPY .` 后由 uvicorn 直接加载

## [变更] GHCR 镜像扁平化（2026-10-16）

- **变更原因**：三段路径 `owner/cogniforge/cogniforge` 由 PAT 建包后，`GITHUB_TOKEN` 无法自动绑仓库（`read_package`）；对齐 ai-job-hunter 的两段路径
- **包含代码**：三仓 `.github/workflows/cd.yml` + 各 `docker-compose*.yml`
- **变更前 vs 变更后**：
  - ~~`ghcr.io/<owner>/cogniforge/cogniforge`~~ → `ghcr.io/<owner>/cogniforge`
  - ~~`ghcr.io/<owner>/cogniforge/cogniforge-ai`~~ → `ghcr.io/<owner>/cogniforge-ai`
  - ~~`ghcr.io/<owner>/cogniforge/cogniforge-web`~~ → `ghcr.io/<owner>/cogniforge-web`
- **服务器须人工**（CD 不覆盖 compose）：改 `/opt/project/cogniforge/` 下三个 compose 的 `image:` 行，再等 CD 推新包或手工 `pull` + `up`
- **旧包**：`cogniforge/cogniforge*` 可保留作历史，不再使用；新包首次由 Actions 推送时自动挂仓库

## [变更] CD 镜像仓库认证改用 GITHUB_TOKEN（2026-10-16）

- **变更原因**：`IMAGE_REGISTRY_TOKEN`（PAT）失效/权限不足导致 `ghcr.io` 登录 `denied: denied`；Actions 自带 `GITHUB_TOKEN` 更稳
- **包含代码**：三仓 `.github/workflows/cd.yml`（cogniforge / cogniforge-ai / cogniforge-web）
- **变更前 vs 变更后**：~~`password: secrets.IMAGE_REGISTRY_TOKEN`~~（2026-10-16）→ `password: secrets.GITHUB_TOKEN`；`username: github.actor`；job 声明 `permissions: packages: write`
- **Secret**：可删仓库/Environment `xcy` 里的 `IMAGE_REGISTRY_TOKEN`（不再使用）；`DEPLOY_*` 仍要保留
- **注意**：服务器若需手工 `docker pull`，仍要在机器上用个人 PAT 做过一次 `docker login ghcr.io`（与 CI 无关）

## [变更] MCP 工具运维开关（2026-10-15）

- **code_execute**：默认本地子进程（需 `python3` / `node` / `go`）；可选 `CODE_EXECUTE_BACKEND=docker`（python/js/go 无网络容器；go 仅标准库）；生产若暂不开放设 `CODE_EXECUTE_DISABLED=1`
- **知识密级检索**：金融场景设 `KB_ENFORCE_SECURITY_LEVEL=1`，并在「角色」里配置 `max_security_level`；未开开关时密级字段只存不滤
- **密级 UI**：通用版默认隐藏文档密级 / clearance / 审计 Tab；金融构建前端时加 `NUXT_PUBLIC_SHOW_SECURITY_LEVEL=1`（Docker build-arg 同名）
- **web_search**：读 `TAVILY_API_KEY`（空则 keyless）；见 `.env.example`
- **包含配置**：`.env.example` 注释段；详细设计 `docs/01-requirements/06-mcp-skill-design.md`

## [变更] compose 内存 / CPU 硬顶（2026-10-14）

- **变更原因**：同机多项目（尤其 Java）曾把 4G 小机打满导致登录卡死
- **包含代码**：`docker-compose.yml`（Go 后端）；`cogniforge-web/docker-compose-web.yml`、`cogniforge-ai/docker-compose-ai.yml` 同步
- **约定**：每个服务写 `mem_limit` + `cpus`；Go/Python/Nginx **不需要** Dockerfile 堆参数（仅 Java 用 `JAVA_OPTS` MaxRAMPercentage）
- **默认**：cogniforge `256m`/`0.5`；web `128m`/`0.25`；ai `512m`/`1.0`
- **服务器须人工**（CD 不覆盖 compose）：对齐仓库后 `docker compose up -d --force-recreate`，用 `docker stats` 看 LIMIT

## [变更] 前端 Docker 钉 pnpm@9（2026-08-16）

- **变更原因**：`cogniforge-web` CD 构建镜像时无版本安装 pnpm，拿到 10/11 后拦截依赖构建脚本，安装以 `ERR_PNPM_IGNORED_BUILDS` 退出 1
- **包含代码**：`cogniforge-web/Dockerfile`：`npm install -g pnpm@9 && pnpm install --frozen-lockfile`
- **影响范围**：仅 web 镜像构建阶段；运行层仍是 Nginx 静态托管
- **变更前 vs 变更后**：~~`npm install -g pnpm`（最新）~~（2026-08-16）→ `npm install -g pnpm@9`（与 CI `pnpm/action-setup` version 9 一致）
- **不要**：在 Dockerfile 里再改回无版本 `pnpm`；本机可用 9 或更新，但镜像必须钉 9

## [变更] 模型配置 Redis 缓存（2026-08-15）

- **cogniforge-ai `.env` 需要**：`COGNIFORGE_API_URL`、`PGSQL_*`、`REDIS_HOST`/`REDIS_PORT`/`REDIS_PWD`（与 Go 同一 Redis）
- Redis 连不上时两边都降级：Go 查库，Python 不带默认模型名（仍回调 Go）

## [变更] Python 只回调 Go 拿模型（2026-08-15）

- **变更原因**：模型配置只保留「模型」页一套；Python 不再解密 `ai_providers`
- **包含代码**：`cogniforge-ai/docker-compose-ai.yml`、`.env.example`
- **cogniforge-ai `.env` 需要**：
  - `COGNIFORGE_API_URL=http://cogniforge:8080`（本地开发用 `http://localhost:8080`）
  - `PGSQL_*`（pgvector 仍直连数据库）
- **cogniforge-ai `.env` 请删除**：`ENCRYPTION_KEY`（不再解 LLM Key）、`OPENAI_API_KEY` / `ANTHROPIC_API_KEY` / `OPENROUTER_API_KEY` / `DEFAULT_MODEL`
- **Go `.env` 不要删**：`ENCRYPTION_KEY`（Go 自己解密 `ai_providers`）、`JWT_SECRET`、`PGSQL_*`、`REDIS_*`、`DOMAIN`、`RAG_PYTHON_URL`、`COGNIFORGE_API_URL`

删完后分别重启 `cogniforge` 与 `cogniforge-ai` 容器。GoLand 本地调试需 Restart Debug 才会加载新的 `/embeddings`。

## [变更] 删除 Go 后端 LLM 环境变量（2026-08-15）

- **变更原因**：聊天密钥与默认模型已在「模型」页写入 `ai_providers`，`AI_*` 环境变量已从代码移除
- **包含代码**：`configs/config.yaml`、`.env.example`
- **远程需人工删除**（`/opt/project/cogniforge/.env`，以及 Portainer Stack 环境若有）：
  - `AI_PROVIDER`
  - `AI_BASE_URL`
  - `AI_API_KEY`
  - `AI_DEFAULT_MODEL`
  - `OPENROUTER_HTTP_REFERER`
  - `OPENROUTER_TITLE`
  - 若误写在此文件：`OPENAI_API_KEY` / `ANTHROPIC_API_KEY` / `OPENROUTER_API_KEY`
- **不要删**：`ENCRYPTION_KEY`、`JWT_SECRET`、`PGSQL_*`、`REDIS_*`、`DOMAIN`、`RAG_PYTHON_URL`（Go→AI）、`COGNIFORGE_API_URL`（AI→Go）
- ~~**cogniforge-ai** 同样读 `ai_providers`。需要与 Go 相同的 `ENCRYPTION_KEY`~~（2026-08-15，改为只回调 Go）

删完后重新 `docker compose up -d` 或重启 cogniforge 容器。

## [变更] 修复 cogniforge-web healthcheck 导致 Traefik 过滤路由（2026-08-11）

### 变更原因 / 包含代码 / 影响范围
- 变更原因：Traefik v3 Docker provider 会过滤 `unhealthy`/`starting` 容器，日志为 `Filtering unhealthy or starting container`；`cogniforge-web` 健康检查探测错误端口/路径时长期 unhealthy，公网 Host 路由不注册，表现为 404。
- 包含代码：
  - `cogniforge-web/docker-compose-web.yml`：healthcheck 改为 `http://127.0.0.1:80/health`，与 Nginx 监听端口及 `nginx.conf` 精确 location 对齐。
- 影响范围：前端容器健康状态与 Traefik 自动发现；不改变业务页面逻辑。

### 变更前 vs 变更后
- 变更前：healthcheck 指向错误端口（如 3000）或带尾斜杠的 `/health/`，容器 unhealthy/starting → Traefik 跳过 → 域名 404。
- 变更后：healthcheck 探测 Nginx `80/health`，容器 healthy 后出现 `cogniforge-web@docker` 路由。

### 关键差异（新增 / 移除 / 修改）
- 修改：`cogniforge-web` compose healthcheck 命令与间隔参数。

## [变更] 复盘 cogniforge 404 根因并加固 healthcheck / BusyBox wget（2026-08-11）

### 变更原因 / 包含代码 / 影响范围
- 变更原因：公网 404 叠多层问题（Traefik 版本过旧、web healthcheck 使用 BusyBox 不支持参数导致 unhealthy、后端 DB/configs）。
- 包含代码：
  - `cogniforge-web/docker-compose-web.yml`：BusyBox 兼容 healthcheck（无 `--bind-address`）。
  - `cogniforge/Dockerfile` + `docker-compose.yml`：镜像内置 configs，去掉宿主机 configs 挂载。
  - `agent-insight` 前端 Dockerfile 与 docker-traefik compose：同步 BusyBox 兼容 healthcheck。
- 影响范围：Traefik 自动发现、前端 healthy 状态、域名路由注册。

### 关键差异（新增 / 移除 / 修改）
- 修改：healthcheck 仅使用 BusyBox wget 支持的参数。
- 文档：本文件与 deploy skill 补充 404 复盘要点。

## [变更] CI 测试服务版本对齐 agent-insight 数据库栈（2026-08-11）

### 变更原因 / 包含代码 / 影响范围
- 变更原因：为避免跨仓库环境版本差异导致的测试偏差，CI 中 PostgreSQL 与 Redis 版本需与 `agent-insight/docker-traefik/databases/docker-compose.yml` 保持一致。
- 包含代码：
  - `.github/workflows/ci.yml`：升级 `services.postgres.image` 与 `services.redis.image`。
- 影响范围：仅影响 CI 测试容器版本，不影响生产部署镜像与业务代码。

### 变更前 vs 变更后
- 变更前：
  - `services.postgres.image: postgres:16-alpine`
  - `services.redis.image: redis:7-alpine`
- 变更后：
  - `services.postgres.image: pgvector/pgvector:0.8.6-pg18-bookworm`
  - `services.redis.image: redis:8.8.0-alpine`

### 关键差异（新增 / 移除 / 修改）
- 修改：CI PostgreSQL 版本由 16 升级为 18，并切换到 `pgvector` 一体镜像。
- 修改：CI Redis 版本由 7 升级为 8.8.0。

## [变更] 修复 CI services.image 对 env 引用报错（2026-08-11）

### 变更原因 / 包含代码 / 影响范围
- 变更原因：GitHub Actions 在 `jobs.<job>.services.<name>.image` 位置不识别顶层 `env` 上下文，导致 CI 解析失败并报 `Unrecognized named-value: 'env'`。
- 包含代码：
  - `.github/workflows/ci.yml`：将 `services.postgres.image` 与 `services.redis.image` 从 `${{ env.* }}` 改为直接镜像值。
- 影响范围：仅影响 CI 工作流解析与启动阶段，不影响运行时业务代码逻辑。

### 变更前 vs 变更后
- 变更前：
  - `services.postgres.image: ${{ env.POSTGRES_IMAGE }}`
  - `services.redis.image: ${{ env.REDIS_IMAGE }}`
  - 工作流解析失败，CI 无法启动。
- 变更后：
  - `services.postgres.image: postgres:16-alpine`
  - `services.redis.image: redis:7-alpine`
  - 工作流可正常解析并执行测试任务。

### 关键差异（新增 / 移除 / 修改）
- 移除：顶层 `env` 中 `POSTGRES_IMAGE`、`REDIS_IMAGE` 配置项。
- 修改：`services.image` 改为直接镜像字符串，避免不支持的表达式上下文。

## [变更] 移除后端 configs 宿主机挂载（2026-08-11）

### 变更原因 / 包含代码 / 影响范围
- 变更原因：生产环境出现 `./configs` 目录存在但 `config.yaml` 缺失时，挂载会覆盖容器内配置目录，导致数据库配置读取为空并持续重启。
- 包含代码：
  - `Dockerfile`：运行层新增 `COPY --from=builder /app/configs /app/configs`。
  - `docker-compose.yml`：移除 `./configs:/app/configs:ro` 挂载。
- 影响范围：`cogniforge` 后端容器启动配置加载逻辑；部署流程从“依赖宿主机 configs”切换为“镜像内置配置 + .env 覆盖”。

### 变更前 vs 变更后
- 变更前：
  - 运行时依赖宿主机 `./configs` 目录。
  - 若宿主机目录为空会覆盖容器目录，导致 `/app/configs/config.yaml` 缺失。
- 变更后：
  - 镜像自带 `/app/configs/config.yaml`。
  - 运行时仅通过 `.env` 覆盖配置变量，不再要求挂载 `./configs`。

### 关键差异（新增 / 移除 / 修改）
- 新增：镜像内置 `configs` 目录。
- 移除：`docker-compose.yml` 中 `./configs:/app/configs:ro`。
- 修改：部署约束从“外置配置目录必需”调整为“`.env` 必需，外置 configs 非必需”。

## [变更记录]
| 日期 | 版本 | 变更摘要 | 负责人 |
|------|------|---------|--------|
| 2026-08-11 | v1.4 | 复盘 404 多层根因；BusyBox healthcheck 加固（web + skill + agent-insight） | Codex |
| 2026-08-11 | v1.3 | 修复 web healthcheck，避免 Traefik 因 unhealthy 过滤路由导致 404 | Codex |
| 2026-08-11 | v1.2 | CI 测试服务版本对齐为 PostgreSQL 18（pgvector）与 Redis 8.8.0 | Codex |
| 2026-08-11 | v1.1 | 修复 CI 在 services.image 中引用 env 导致的解析报错 | Codex |
| 2026-08-11 | v1.0 | 后端镜像内置 configs，移除宿主机 configs 挂载，避免空目录覆盖导致启动失败 | Codex |
