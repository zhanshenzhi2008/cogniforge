# Roadmap

来源：当前代码能力 + README 过时承诺的校正 + 旧 `docs/99-dev-plan` / 需求草案中的**未勾选项**。  
旧 `docs/` 只作归档参考；活优先级以本文件为准。

## Now（最多 3 条）

1. **线上冒烟勾选：工作流审批路径（W3）+ 智能体工作室（A1–A12）**  
   - **状态**：blocked  
   - **原因**：清单与修复已就绪（见 `docs/06-devops/01-deployment.md`），需在已部署环境由人工逐项勾选；非代码缺口  
   - **阻塞（2026-12-02 重装后核验）**：四容器 healthy、uploads 已挂载；但 `ai_providers` **12 条密钥全空且均未启用**，无可用 LLM → W3/A1–A12 无法开跑；业务表 `agents/workflows/knowledge_bases` 均为 0（需重搭样例）  
   - **完成定义**：运维文档两处清单从「待线上勾选」改为通过，并回写本条 complete

2. **生产验收：Playground / Agent PDF 附件问答**  
   - **状态**：blocked（部分依赖运维）  
   - **原因**：依赖线上向量默认供应商、uploads 挂载与 RAG 健康；开发计划仍留「人工验收」未勾  
   - **阻塞（2026-12-02 核验）**：uploads 挂载 OK；AI `/health` 报 `"rag":false`；无向量默认（`is_default_embedding` 全 false）且密钥全空 → PDF 入库/问答尚不可验  
   - **完成定义**：固定样例 PDF 可问可答；失败原因记入 known-issues 或本 roadmap，而不是静默挂起

3. ~~**Crawl4AI 真容器（切片 2）**~~  
   - **状态**：complete（2026-11-29）  
   - **规格**：[`specs/2026-11-29-crawl4ai-container/`](./2026-11-29-crawl4ai-container/)

## Next

- **Agent 会话沙箱（虚拟机第一档）**  
  - **状态**：specced  
  - **规格**：[`specs/2026-12-03-agent-session-sandbox/`](./2026-12-03-agent-session-sandbox/)  
  - **做法**：复用现有 `code_execute` Docker（无外网 / 128m / 0.5 CPU）；会话级挂载工作区 + Agent 开关；**不新购机器**  
  - **完成定义**：工作室可开关；同会话多次执行可读写同一目录；并发上限与 `CODE_EXECUTE_DISABLED` 可用

## Later

- 知识库真·部门 / 组织成员 ACL（本轮 `org` 仅为全站登录用户可读）
- ~~工作室虚拟机运行时（笼统占位）~~ → 第一档见 Next「会话沙箱」；完整桌面 / Firecracker / 按套餐云机仍属 Later
- 云端 TTS / ASR（浏览器 TTS/STT 已做）
- 发布渠道：公开免登、IM 真接入（现为文案/占位）
- GroupChat、A2A、跨租户 Agent 市场
- Milvus 等独立向量库（可选；现网 pgvector）
- 微调训练、插件市场（README 曾宣传，代码未交付）
- 启用 Java `services/*` 微服务路径（当前明确不走）
- Kafka / ClickHouse 分析栈
- `_TBD_`：多区域 / 多租户计费产品化（配额已在 Go；充值不做）

## Recently complete（便于对照，不占 Now 名额）

- Team 加固：`max_steps` 计 LLM、交接后工人无 delegate、预览 `cogniforge.progress` + 时间线（2026-12-03）— [`specs/2026-12-03-team-hardening/`](./2026-12-03-team-hardening/)
- 模型页：对话/向量默认下拉 + 工具分区 + 连通性（2026-12-02）— [`specs/2026-12-02-models-default-affordance/`](./2026-12-02-models-default-affordance/)
- 全站默认：私有供应商自动改公开；种子显式 public（2026-12-02）— [`specs/2026-12-02-site-default-public/`](./2026-12-02-site-default-public/)
- 空库供应商种子去掉 Jina/Firecrawl/Rerank 模板（需用手动添加）（2026-12-02）— [`specs/2026-12-02-trim-provider-seeds/`](./2026-12-02-trim-provider-seeds/)
- 空机建库纯 SQL + GORM 表/列 COMMENT（`scripts/pgsql/*.sql` + model comment）（2026-12-02）— [`specs/2026-12-02-db-init-comments/`](./2026-12-02-db-init-comments/)
- code_execute 自定义 seccomp（钉 moby default 基线）（2026-11-29）
- code_execute 沙箱镜像 CD（`cogniforge-sandbox` GHCR）（2026-11-29）
- 画布 LLM token 增量 SSE（delta 事件 + 前端追加）（2026-11-29）
- 工作流执行 SSE Redis 总线（多副本 Pub/Sub）（2026-11-29）
- code_execute Docker 加固（cap-drop / no-new-privileges / tmpfs）（2026-11-29）
- code_execute Docker 支持 go（标准库 / golang 镜像）（2026-11-29）
- 工作流执行浏览器 SSE 切片 1（`/events` + 前端优先推送）（2026-11-29）
- code_execute Docker 后端切片 1（`CODE_EXECUTE_BACKEND=docker`；python/js）（2026-11-29）
- 工作流编辑顶栏图标化（小屏单行）（2026-11-29）
- Crawl4AI 镜像 CD（GHCR `cogniforge-crawl` + compose 双服务部署）（2026-11-29）
- Crawl4AI 真容器（Dockerfile.crawl + compose）（2026-11-29）
- Crawl4AI 接线桩（`CRAWL4AI_URL` + crawl stub）（2026-11-29）
- 库级整体生效窗（与文档窗 AND）（2026-11-29）
- Team 预览真·逐字 SSE（meta 带回 run_state）（2026-11-29）
- 知识库文档下载 + 密级闸门与审计（2026-11-29）
- 向量召回 `document_id` 允许列表下推（Go→AI→pgvector）（2026-11-29）
- 工作流画布撤回 / 恢复（顶栏图标 + Ctrl/⌘+Z）（2026-11-29）
- Team 工人失败「自动换人」（备用名单；默认关）（2026-11-29）
- 知识库 `visibility=org` 本站共享（可读；仅所有者可写）（2026-11-28）
- 工作流节点大量配置支持 `{{变量}}`、下游 `last_*` 写出（2026-11-27～28）
- 知识库组织共享（`visibility`：private → org）（2026-11-28）
- 工作流调试 UX、绑定校验、条件句柄分支、同层并行、子流程 MVP
- Team M1–M4 主干：CRUD、chat、run、画布节点、一键成图、并行扇出
- 知识生命周期 / 有效期过滤；密级 + clearance + 审计（开关控制）
- Chat 短期窗口 + 长期记忆；Playground 配额；MCP 内置工具热路径

## 归档说明

- `docs/99-dev-plan/01-development-plan.md` 变更流水极长，**不再**当作活 backlog；未完成项已筛入上表  
- `docs/99-dev-plan/03-known-issues.md` 可继续作排障笔记；修生产缺陷时优先挂本 roadmap 或开 feature 目录  
- 行为开发请开 `specs/YYYY-MM-DD-<slug>/`，不要往旧 PRD 树里「同步规格」
