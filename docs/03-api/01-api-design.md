# CogniForge API 接口设计文档

## [变更记录]

| 日期 | 版本 | 变更摘要 | 负责人 |
|------|------|----------|--------|
| 2026-11-28 | v1.109 | 画布 Team 节点 goal → last_team_goal | orjrs |
| 2026-11-28 | v1.108 | Team：worker_auto_handoff + fallback 名单（默认关） | orjrs |
| 2026-11-28 | v1.107 | 知识库 visibility=org：本站可读、仅所有者可写 | orjrs |
| 2026-11-27 | v1.106 | debug 可选 seed_execution_id 灌入上游输出 | orjrs |
| 2026-11-27 | v1.105 | 未选条件分支写入 node_runs status=skipped | orjrs |
| 2026-11-27 | v1.104 | 条件节点按 source_handle 独占分支（引擎 18.5） | orjrs |
| 2026-11-27 | v1.103 | definition.edges 持久化 source_handle / target_handle | orjrs |
| 2026-11-27 | v1.102 | 工作流 webhook_url 校验须为 http(s) | orjrs |
| 2026-11-27 | v1.101 | 提示词版本归档 / 回滚发版（17.17） | orjrs |
| 2026-11-27 | v1.100 | team 节点 delegate/handoff 写入 OnProgress 子步骤 | orjrs |
| 2026-11-27 | v1.99 | Agent 配置版本列表与回滚 | orjrs |
| 2026-11-27 | v1.98 | GET /conversations 支持 agent_id 过滤 | orjrs |
| 2026-11-27 | v1.98 | GET /conversations 支持 agent_id 过滤 | orjrs |
| 2026-11-27 | v1.97 | Agent 增 allow_attachments（附件上传开关） | orjrs |
| 2026-11-27 | v1.96 | Agent 增 rag_kb_ids；对话自动合并 RAG | orjrs |
| 2026-11-27 | v1.95 | Agent 增 opening_message / suggested_prompts | orjrs |
| 2026-11-27 | v1.94 | KB_ENFORCE 开启时检索写入密级审计 | orjrs |
| 2026-11-27 | v1.93 | 正式 execute 亦写 node_runs.detail.progress | orjrs |
| 2026-11-27 | v1.92 | 角色/用户 clearance 变更写入 security_audit_logs | orjrs |
| 2026-11-27 | v1.91 | expand-pipeline 支持 layout=parallel 扇出图 | orjrs |
| 2026-11-27 | v1.90 | 密级审计：改文档密级落库；GET /admin/security-audits | orjrs |
| 2026-11-27 | v1.89 | debug 流式进度写入 node_runs.detail.progress | orjrs |
| 2026-11-27 | v1.88 | 抬密鉴权：机密/绝密需 clearance 或 admin | orjrs |
| 2026-11-27 | v1.87 | LLM 节点可选 stream；ChatCollectStream | orjrs |
| 2026-11-27 | v1.86 | 用户创建/更新可设 max_security_level 覆盖 | orjrs |
| 2026-11-27 | v1.85 | 角色 max_security_level；可选检索密级强制 | orjrs |
| 2026-11-27 | v1.84 | 文档 security_level；lifecycle API 可改密级 | orjrs |
| 2026-11-27 | v1.83 | 代码节点 python/js 走沙箱（MCP 同源） | orjrs |
| 2026-11-27 | v1.82 | 工作流节点类型 `subflow`（嵌套同步执行） | orjrs |
| 2026-11-27 | v1.81 | 调度 pause / resume / run-now | orjrs |
| 2026-11-27 | v1.80 | 文档 lifecycle + 检索按发布/有效期过滤 | orjrs |
| 2026-11-27 | v1.79 | 工作流 Cron 调度 + 完成回调 webhook_url | orjrs |
| 2026-11-26 | v1.78 | 工作流版本列表与回滚 API | orjrs |
| 2026-11-26 | v1.77 | `POST /workflows/:id/clone` 复制工作流 | orjrs |
| 2026-11-26 | v1.76 | debug 支持 start_from_node 从节点起跑 | orjrs |
| 2026-11-26 | v1.75 | 审批/拒绝写入 node_runs 人工动作审计 | orjrs |
| 2026-11-24 | v1.74 | 工作流 start 节点 `variables` 入参契约 | orjrs |
| 2026-11-24 | v1.73 | search 节点可覆盖 search_mode / rerank / hybrid_weight | orjrs |
| 2026-11-24 | v1.72 | 工作流节点类型 `search`（知识库检索） | orjrs |
| 2026-11-24 | v1.71 | `POST /teams/:id/expand-pipeline` 一键成图 | orjrs |
| 2026-11-23 | v1.70 | `POST /teams/:id/run`；工作流节点类型 `team` | orjrs |
| 2026-11-23 | v1.69 | team chat 落库 `conversation_id`；软失败；`GET conversations?team_id=` | orjrs |
| 2026-11-23 | v1.68 | team chat 可回传 `run_state`，handoff 后换人设续聊 | orjrs |
| 2026-11-23 | v1.67 | `POST /teams/:id/chat`：主管对话 + delegate/handoff | orjrs |
| 2026-11-23 | v1.66 | 多 Agent 小队 CRUD：`/api/v1/teams` | orjrs |
| 2026-11-19 | v1.65 | providers 支持 rerank 能力/模型；KB 可绑分模式 rerank_provider_* | orjrs |
| 2026-11-19 | v1.64 | PUT/POST 知识库分模式 TopK/min_score + hybrid_semantic_weight；search 可传权重 | orjrs |
| 2026-11-16 | v1.63 | 网页入库支持 engine（jina/firecrawl/basic）；模型能力加 web_fetch | orjrs |
| 2026-11-16 | v1.62 | POST documents/text、documents/url：自定义文本与网页入库 | orjrs |
| 2026-11-16 | v1.61 | POST search 可传 search_mode / rerank（引擎后续接） | orjrs |
| 2026-11-16 | v1.60 | PUT 知识库可更新 search_mode 与分模式 rerank_* | orjrs |
| 2026-11-16 | v1.59 | 知识库文件目录改用库名（storage_dir），检索 ID 不变 | orjrs |
| 2026-11-15 | v1.58 | providers：scope/owner 可见性；个人默认；按用户解析生效配置 | orjrs |
| 2026-11-15 | v1.57 | 预览分块：路径规范化；空 PDF/缺文件可读错误 | orjrs |
| 2026-11-15 | v1.55 | PUT 文档 content：在线改 md/txt/html，默认触发 reparse | orjrs |
| 2026-11-15 | v1.54 | 知识库设置：默认分段/检索/可见性占位（仅 private） | orjrs |
| 2026-11-15 | v1.53 | 检索缺省 Top-K/min_score 回落到知识库默认 | orjrs |
| 2026-11-15 | v1.52 | 上传分段参数 + POST documents/preview；AI /api/rag/preview | orjrs |
| 2026-11-15 | v1.51 | 知识库目录 GET/POST /knowledge/folders；KB 支持 folder_id | orjrs |
| 2026-11-15 | v1.50 | GET 知识库文档详情（含文本预览 content） | orjrs |
| 2026-11-14 | v1.49 | 修 AgentChat 匿名 struct 推错表，对话「查询 Agent 失败」 | orjrs |
| 2026-11-13 | v1.48 | 修 execute panic：执行 ID 改 UUID；LLM 无 user prompt 时用上下文兜底 | orjrs |
| 2026-11-08 | v1.47 | provider 是厂商键；误标 openai 按地址改正 | orjrs |
| 2026-11-08 | v1.46 | PUT providers 可改 provider（快捷模板） | orjrs |
| 2026-11-08 | v1.45 | 智谱 zhipu 供应商；OpenAI 兼容路径支持 /v4 | orjrs |
| 2026-11-07 | v1.44 | Agent 对话可选 variables（17.14） | orjrs |
| 2026-11-06 | v1.43 | 提示词导入支持 skill_id（17.11） | orjrs |
| 2026-10-26 | v1.42 | W3：approve/reject/callback；详情 wait_until；resume 防重入 | orjrs |
| 2026-10-26 | v1.41 | W2 落地：resume/checkpoints/wait；详情 wait_reason + latest_checkpoint_seq | orjrs |
| 2026-10-26 | v1.40 | W1：执行详情返回 node_runs；GET .../executions/:id/nodes | orjrs |
| 2026-10-26 | v1.39 | 工作流执行：resume/cancel/checkpoints；详情含 node_runs（阶段十八） | orjrs |
| 2026-10-18 | v1.38 | MCP 列表带 tool_count；POST .../tools/refresh | orjrs |
| 2026-10-18 | v1.37 | MCP Streamable HTTP：tools/list 发现 + tools/call | orjrs |
| 2026-10-18 | v1.36 | MCP：创建禁 built-in；Create 支持 enabled；列表内置在前 | orjrs |
| 2026-10-17 | v1.35 | 用户名格式：2–20 字、无空格、字母数字_-/中文 | orjrs |
| 2026-10-17 | v1.34 | 注册/建用户：name 与 email 均全局唯一；冲突返回 400 | orjrs |
| 2026-10-17 | v1.33 | 提示词工业闭环：publish/render/import/usages；Agent prompt_id；评估 variables | orjrs |
| 2026-10-17 | v1.32 | 提示词：DELETE version、PUT current-version | orjrs |
| 2026-10-15 | v1.31 | 评估 llm_judge：裁判模型 0–1 分，失败降级 skip | orjrs |
| 2026-10-15 | v1.30 | 提示词 /api/v1/prompts/*；评估 Run 支持 prompt + system_prompt | orjrs |
| 2026-10-15 | v1.29 | 评估体系 /api/v1/evals/*（suites/cases/runs） | orjrs |
| 2026-10-15 | v1.28 | chat/stream 可选 mcp_servers[]：注入内置工具并跑工具循环后 SSE 返回 | orjrs |
| 2026-10-12 | v1.27 | conversations.message_queue 支持 attachments | orjrs |
| 2026-10-12 | v1.26 | Agent 对话 POST /agents/:id/chat 支持 attachments / rag_kb_ids / rag_top_k / rag_min_score | orjrs |
| 2026-10-11 | v1.25 | 阶段十三 13.5：chat/stream 支持 rag_top_k / rag_min_score（覆盖服务端 RAG_* 默认） | orjrs |
| 2026-10-11 | v1.24 | 阶段十三 13.2：chat/stream 按 rag_kb_ids/会话/附件所属 KB 做 Top-K 检索注入 system（失败降级） | orjrs |
| 2026-10-11 | v1.23 | 阶段十三 13.1：ChatRequest.attachments / rag_kb_ids；conversations.rag_knowledge_base_ids；messages[].attachments | orjrs |
| 2026-09-05 | v1.22 | 新增 SKILL 外部导入接口（Markdown/ZIP），支持 ZIP 批量导入多个 Skill；参考 Claude Skills SKILL.md 格式；内置 URL 安全校验 | orjrs |
| 2026-09-02 | v1.21 | 14.5 长期记忆 CRUD：Go POST/GET/DELETE /api/v1/memories；chat_memories 表 + ChatMemory model | orjrs |
| 2026-09-02 | v1.16 | 新增 LLM 临时凭证接口（阶段十四 14.0）：GET /token/llm、POST /token/validate | orjrs |
| 2026-08-25 | v1.15 | embeddings 改走向量默认供应商，不再与聊天共用 default_model | orjrs |
| 2026-08-21 | v1.14 | conversations 增加 message_queue / queue_len | orjrs |
| 2026-08-21 | v1.13 | 聊天 content 支持多模态 parts；历史 messages.images | orjrs |
| 2026-08-21 | v1.12 | 聊天历史支持 pinned 置顶（PUT conversations） | orjrs |
| 2026-08-20 | v1.11 | 忘记密码默认 QQ SMTP；Resend 仍可选 | orjrs |
| 2026-08-20 | v1.10 | Resend 发信 + 忘记密码邮件重置（token 存 Redis） | orjrs |
| 2026-08-20 | v1.9 | 管理员重置密码 POST /admin/users/:id/reset-password；登录页忘记密码入口 | orjrs |
| 2026-08-19 | v1.8 | 改密码请求字段与实现对齐：old_password / new_password；须带 JWT | orjrs |
| 2026-08-18 | v1.7 | 配额接口 /quota/*；聊天须登录；新增业务码 5016 | orjrs |
| 2026-08-16 | v1.6 | 未配置默认模型时对话返回 4010，不再 mock | orjrs |
| 2026-08-16 | v1.5 | DeepSeek 下拉增加 V4，同时保留 deepseek-chat / reasoner | orjrs |
| 2026-08-16 | v1.4 | 新增登录用户聊天历史 CRUD：/api/v1/conversations | orjrs |
| 2026-08-15 | v1.3 | 新增 POST /api/v1/embeddings；Python RAG 回调 Go，不自己拿 Key | orjrs |
| 2026-08-15 | v1.2 | GET /v1/models 改为返回已启用供应商的 default_model（不再写死 GPT 列表） | orjrs |
| 2026-04-09 | v1.1 | 新增文档上传接口、语义检索接口实现说明 | orjrs |
| 2026-03-16 | v1.0 | 初始版本 | orjrs |

## [变更] 未选条件分支写入 node_runs skipped（2026-11-27）

- **行为**：独占路由跳过的节点写入 `workflow_node_runs`，`status=skipped`，`output.reason=untaken_condition_branch`
- **用途**：执行详情 / 调试轮询驱动画布 `run-skipped` 淡显
- **含代码**：`skipArrival` → `persistNodeRun`

## [变更] 条件节点按 source_handle 独占分支（2026-11-27）

- **行为**：`condition` 节点完成后，仅释放与结果匹配的出边（真→`s-top`/`true`，假→`s-bottom`/`false`/`default`）；未选边目标及下游标 `skipped`
- **兼容**：出边无 `source_handle` 时仍双开（旧图）
- **解析**：definition 同时接受 `sourceHandle`（camel）与 `source_handle`
- **含代码**：`condition_route.go`；Engine 18.5

## [变更] definition.edges 持久化句柄（2026-11-27）

- **字段**：`source_handle` / `target_handle`（可选；条件节点真=`s-top`、假=`s-bottom`）
- **原因**：前端曾只存 source/target，重载后条件分支串线
- **含代码**：Web `toDefinitionEdge`；Go `EdgeDefinition` 已有字段

## [变更] 会话列表按 agent_id 过滤（2026-11-27）

- **接口**：`GET /api/v1/conversations?agent_id=`（可与 `team_id` 同用）
- **用途**：工作室「对话日志」只列该智能体历史
- **含代码**：`ConversationService.List`；跨仓工作室侧栏

## [变更] Agent 配置版本与回滚（2026-11-27）

- **字段**：`agents.version`（int，默认 1）
- **接口**：
  - `GET /api/v1/agents/:id/versions`
  - `POST /api/v1/agents/:id/versions/:version/rollback`
- **行为**：保存配置变更前写入 `agent_versions`；回滚先快照当前再恢复目标并 bump `version`
- **含代码**：`AgentVersion`、`List/Rollback`；跨仓工作室「版本」侧栏
- **DB**：v1.43

## [变更] Agent allow_attachments（2026-11-27）

- **字段**：`allow_attachments`（bool，默认 false）
- **接口**：`POST/PUT /agents` 可读写
- **前端**：开则工作室预览可上传；Playground 选该 Agent 时显示附件钮
- **DB**：v1.42

## [变更] Agent 绑定知识库 rag_kb_ids（2026-11-27）

- **字段**：`rag_kb_ids`（string[]，最多 8）
- **接口**：`POST/PUT /agents` 可读写
- **对话**：`POST /agents/:id/chat` 将 Agent 绑定库与请求 `rag_kb_ids`、附件所属库合并后检索注入
- **含代码**：`runtime/agent`；`AgentHandler.AgentChat`；跨仓工作室勾选
- **DB**：v1.41

## [变更] Agent 开场白 / 预设问题（2026-11-27）

- **字段**：`opening_message`（string）、`suggested_prompts`（string[]，最多 6）
- **接口**：`POST/PUT /agents` 可读写；列表/详情原样返回
- **语义**：仅 UI 展示（工作室预览、Playground 空态）；不进入 `/agents/:id/chat` 上下文
- **含代码**：`runtime/agent` DTO/service；跨仓工作室 + Playground
- **DB**：v1.40

## [变更] 文档抬密鉴权（2026-11-27）

- **规则**：将密级**抬高到** `confidential` / `secret` 时，要求人侧 clearance ≥ 目标级，或 `role=admin`；改公开/内部、或未抬高敏感档不拦
- **接口**：`PUT .../lifecycle` 的 `security_level`；失败返回可读错误
- **含代码**：`authorizeSecurityLevelChange`

## [变更] LLM 节点流式（2026-11-27）

- **节点 config**：`stream: true` 时走 `ChatCollectStream`（边收边汇总，非画布 SSE）
- **进度**：`ExecutionContext.OnProgress`（调试写日志）；仍等节点收完再往下跑
- **含代码**：`chat.ChatCollectStream`、`nodes/llm.go`；跨仓开关

## [变更] 用户密级覆盖（2026-11-27）

- **接口**：`POST/PUT /admin/users` 可传 `max_security_level`（空=跟随角色；更新传 `""` 可清除）
- **优先级**：用户覆盖 > 角色上限 > 默认 secret
- **含代码**：user DTO/service；跨仓用户管理页

## [变更] 角色 clearance + 检索密级开关（2026-11-27）

- **字段**：`roles.max_security_level`、`users.max_security_level`（覆盖）
- **接口**：创建/更新角色可带 `max_security_level`；系统角色仅允许改此项
- **检索**：环境变量 `KB_ENFORCE_SECURITY_LEVEL=1|true` 时按「人 clearance ≥ 文档密级」过滤；未配置 clearance 视为 `secret`
- **含代码**：rbac DTO/service；`KnowledgeService.resolveUserClearance`

## [变更] 文档密级 security_level（2026-11-27）

- **字段**：`documents.security_level`（默认 `internal`）
- **接口**：`PUT .../documents/:docId/lifecycle` 可传 `security_level`
- **含代码**：model + lifecycle service；跨仓预览下拉

## [变更] 代码节点沙箱（2026-11-27）

- **节点**：`code`；`language`：`expression` | `python` | `javascript`（及 js/node 别名）
- **沙箱**：与 MCP `code_execute_*` 同源本地子进程；可选 `timeout`；脚本内可用 `variables` / `input`
- **开关**：`CODE_EXECUTE_DISABLED=1` 时节点失败并提示已禁用
- **含代码**：`mcp.ExecuteSandboxedCode`、`nodes/code.go`

## [变更] 子流程节点 subflow（2026-11-27）

- **节点类型**：`subflow`
- **config**：`workflow_id`（必填）；可选 `input`（字符串值支持 `{{var}}`；缺省传父流程 Variables+Input）
- **行为**：同步嵌套执行并写独立 execution；深度 ≤ 3；禁止调用自己；子流程进入 `waiting` 时失败（首版不支持嵌套审批）
- **含代码**：`nodes/subflow.go`、`WorkflowEngine.RunNested`；跨仓调色板 + 配置

## [变更] 调度暂停 / 恢复 / 立刻跑（2026-11-27）

- **接口**：
  - `POST /workflows/:id/schedules/:scheduleId/pause`
  - `POST /workflows/:id/schedules/:scheduleId/resume`
  - `POST /workflows/:id/schedules/:scheduleId/run` → `{ execution_id }`
- **鉴权**：须归属当前用户该工作流；立刻跑用调度的 `default_input`
- **含代码**：`handler` + `WorkflowService`；跨仓定时列表按钮

## [变更] 文档生命周期与检索过滤（2026-11-27）

- **字段**：`documents.lifecycle_status`（draft/review/published/abolished）、`effective_at`、`expire_at`
- **接口**：`PUT /knowledge/:id/documents/:docId/lifecycle`
- **检索**：默认只召回 **published** 且在有效期内；`include_drafts` / `ignore_validity` 可选排查
- **影响**：对话 RAG、工作流 search、检索测试共用 `SearchByUser`

## [变更] webhook_url 格式校验（2026-11-27）

- **变更原因**：空值可清空；非空须为可解析的 http/https，避免脏回调地址入库
- **行为**：`PUT` 更新 `webhook_url` 时校验；非法返回错误「webhook_url 须为 http(s) 地址」
- **包含代码**：`internal/orchestration/workflow/service.go`

## [变更] Cron 调度与完成回调（2026-11-27）

- **调度**：`GET/POST /workflows/:id/schedules`、`DELETE .../schedules/:scheduleId`；cron 须 **6 段**（含秒）
- **回调**：工作流字段 `webhook_url`；执行 `completed|failed|cancelled` 时异步 POST JSON
- **启动**：进程内 `Scheduler.Start` 加载 `is_active` 调度
- **含代码**：`infra/scheduler`、`fireWorkflowWebhook`；跨仓「定时」弹窗 + 基本信息 webhook

## [变更] team 节点子步骤进度（2026-11-27）

- **行为**：画布 `team` 节点执行时，`delegate_to_agent` / `handoff_to_agent` 经 `ChatDeps.OnProgress` → `ExecutionContext.OnProgress` → `node_runs.detail.progress`
- **文案**：开始/委派/重试/失败/完成/交接；与 LLM stream 共用进度通道
- **含代码**：`orchestration/team/chat.go`、`engine/nodes/team.go`

## [变更] 密级强制检索审计（2026-11-27）

- **条件**：`KB_ENFORCE_SECURITY_LEVEL=1` 时每次知识检索写 `kb_secured_search`
- **detail**：`clearance` / kept / dropped / 查询摘要
- **含代码**：`KnowledgeService.Search` → `writeSecurityAudit`

## [变更] 正式执行流式进度（2026-11-27）

- **行为**：`POST .../execute`（`ExecuteAsync`）同样挂 `OnProgress` → `PatchNodeRunProgress`
- **效果**：运行态轮询详情时画布/侧栏可刷 LLM 流式预览（与 debug 一致）
- **含代码**：`engine/core.PatchNodeRunProgress`、`ExecuteAsyncWithTraceID`

## [变更] 角色/用户 clearance 审计（2026-11-27）

- **写入**：创建/更新用户 `max_security_level`、创建/更新角色 `max_security_level` → `security_audit_logs`
- **动作**：`user_clearance_*` / `role_clearance_*`；列表仍 `GET /admin/security-audits`
- **含代码**：`shared/secaudit`；user/rbac service

## [变更] 小队并行扇出成图（2026-11-27）

- **接口**：`POST /api/v1/teams/:id/expand-pipeline` body 可选 `{ "layout": "parallel" | "linear" | "team" }`
- **parallel**：start→各工人 Agent→end；最多 8；成员中剔除主管
- **含代码**：`BuildParallelFanoutDefinition`、`ExpandOptions`；跨仓「生成并行图」

## [变更] 密级变更审计（2026-11-27）

- **写入**：`PUT .../documents/:docId/lifecycle` 改 `security_level` 时写入 `security_audit_logs`（success / denied）
- **查询**：`GET /api/v1/admin/security-audits?limit=50`（管理员）
- **含代码**：`model.SecurityAuditLog`、`writeSecurityAudit`、`ListSecurityAudits`
- **DB**：v1.39

## [变更] debug 流式进度刷 UI（2026-11-27）

- **原因**：LLM `stream` 仅写内存日志，调试侧栏/画布看不到边生成边刷
- **行为**：`OnProgress` → `node_runs.detail.progress`（jsonb 合并）；`GET .../executions/:id` 原样带回
- **前端**：时间线 note + 侧栏「流式进度」+ 画布节点 hint
- **含代码**：`patchNodeRunProgress`；跨仓 `WorkflowFlowNode` / 调试面板

## [变更] 工作流版本回滚（2026-11-26）

- **接口**：
  - `GET /api/v1/workflows/:id/versions`
  - `POST /api/v1/workflows/:id/versions/:version/rollback`
- **行为**：保存定义前写入 `workflow_versions`；回滚先快照当前再恢复目标定义并 bump `version`
- **含代码**：`WorkflowVersion`、`List/Rollback`；跨仓编辑器「版本」弹窗

## [变更] 工作流复制（2026-11-26）

- **接口**：`POST /api/v1/workflows/:id/clone`
- **行为**：复制定义；名称加「 (副本)」；状态 `draft`、版本 `1`；不复制执行历史
- **含代码**：`CloneWorkflow`；跨仓列表复制按钮

## [变更] debug 灌入上游输出（2026-11-27）

- **接口**：`POST /api/v1/workflows/:id/debug` 可选 `seed_execution_id`（与 `start_from_node` 同用）
- **行为**：对跳过的祖先，从种子执行的 node_runs 取 output 写入上下文；skipped 记录可带 `detail.seeded_from`
- **权限**：种子执行须同用户、同工作流
- **含代码**：`pickSeedOutputs`、`DebugWorkflowRequest.SeedExecutionID`

## [变更] debug 从节点起跑（2026-11-26）

- **原因**：复杂图希望跳过已验证前置，从某节点往后试
- **接口**：`POST /api/v1/workflows/:id/debug` 可选 `start_from_node`
- **行为**：祖先节点标 `skipped`（`start` 类型仍执行以补入参）；写入 skipped node_runs；从该节点继续
- **含代码**：`ApplyStartFrom`、`DebugWorkflowRequest.StartFromNode`

## [变更] 审批人工动作审计（2026-11-26）

- **原因**：approve/reject 只改执行状态，时间线看不到谁、何时、对哪个 wait
- **行为**：`POST .../approve|reject`（及 callback）额外写入一条 `workflow_node_runs`：`node_type=human_action`，`status=approved|rejected`；`detail` 含 `actor_user_id` / `action` / `wait_node_id` / `wait_reason` / `at` / `note`
- **详情**：`GET .../executions/:id` 的 `node_runs` 原样带回，前端时间线展示
- **含代码**：`workflow/service.go` `recordHumanAction`

## [变更] start 节点入参变量（2026-11-24）

- **原因**：execute/debug 入参无结构约定
- **落地**：`start` 节点 config.`variables[]`：`name` / `type` / `required` / `default` / `description`；缺省写入 input，必填缺失则失败
- **影响**：调试与 API 调用可对齐同一契约

## [变更] search 节点检索覆盖（2026-11-24）

- **原因**：仅 Top-K 不够；需与知识库检索测试对齐的覆盖项
- **落地**：config 增 `search_mode` / `min_score` / `rerank` / `rerank_provider_id` / `hybrid_semantic_weight`；空则跟库默认
- **影响**：工作流 search 与 `POST /knowledge/:id/search` 覆盖语义一致

## [变更] 工作流 search 知识库检索节点（2026-11-24）

- **原因**：画布缺知识库检索节点；流程里无法先检索再交给 LLM/Agent
- **落地**：节点类型 `search`；config：`knowledge_base_id` / `query` / `top_k`；引擎调用 `KnowledgeService.SearchByUser`；变量 `last_search_context`
- **影响**：工作流 execute/debug 支持 search；前端面板需选知识库

## [变更] 小队一键展开流水线（2026-11-24）

- **变更原因**：Pipeline 产品化：从小队成员生成线性工作流
- **接口**：`POST /api/v1/teams/:id/expand-pipeline` → `{ team, workflow }`；回写 `team.workflow_id`
- **行为**：`pipeline` 模式生成 Agent 链；其它模式生成单个 `team` 节点图；已绑定则更新 definition
- **代码**：`orchestration/team/{pipeline,service}.go`、`app/team/handler.go`

## [变更] 小队任务 /run + 画布 team 节点（2026-11-23）

- **变更原因**：正式任务入口与可选画布绑定（设计 §6.1 / §8.2）
- **接口**：`POST /api/v1/teams/:id/run`（`task`/`goal`/`run_state`；不落 chat）
- **工作流**：节点类型 `team`（config：`team_id`、`task`/`prompt`、`goal`）；输出含 `content`、`run_state`
- **代码**：`app/team/handler.go`、`orchestration/team/run.go`、`engine/nodes/team.go`

## [变更] 画布 Team 节点 goal / last_team_goal（2026-11-28）

- **变更原因**：节点 config 已有 `goal`，未写出结果变量；Web 抽屉此前未配
- **行为**：`goal` 支持 `{{变量}}`；非空时写执行变量 `last_team_goal`；输出含 `goal`
- **代码**：`engine/nodes/team.go`；跨仓工作流抽屉

## [变更] 工人失败自动换人（2026-11-28）

- **变更原因**：§12.4 自动换人默认关；产品可开 fallback
- **行为**：`config.worker_auto_handoff=true` 时，同人重试仍失败后按 `worker_fallback_agent_ids` 依次换人（须为小队成员）；都失败再软回传主管
- **接口**：无新路径；Team CRUD `config` JSON 读写上述键
- **代码**：`orchestration/team/chat.go`、`model/team.go`

## [变更] 小队预览落库与软失败（2026-11-23）

- **变更原因**：设计 §12 跟拍：预览历史、续聊 run_state、工人失败回主管
- **接口**：
  - `POST /api/v1/teams/:id/chat`：可选 `conversation_id`；响应增 `conversation_id`；无 body `run_state` 时按会话从 Redis 加载
  - `GET /api/v1/conversations?team_id=`：按小队过滤预览会话
- **行为**：工人失败以工具结果字符串回传（软失败）；`config.worker_retry_once` 可选同人再试 1 次
- **代码**：`app/team/handler.go`、`orchestration/team/{chat,store}.go`、`app/chat/conversation_handler.go`

## [变更] 知识库文件目录用库名（2026-11-16）

- **变更原因**：磁盘路径用知识库 UUID，看不出是哪个库
- **行为**：新建库写入 `storage_dir`（库名净化后）；文件在 `uploads/documents/{用户名}/{storage_dir}/`。改库名或改用户名都会搬走对应目录并改文档路径。检索集合仍是知识库 ID
- **包含代码**：`internal/model/kb.go`、`internal/knowledge/service.go`

## [变更] 模型供应商 Scope + 权限（一期，2026-11-15）

- **变更原因**：管理员发布公开模型供新用户免配 Key；普通用户可建私有；写操作按所有者/管理员
- **认证**：`/api/v1/providers*` 仍需登录；**不**整组改 admin-only
- **响应字段**：`owner_user_id`、`scope`（`private`|`public`）、`can_write`、`is_preferred_chat`、`is_preferred_embedding`；Key 一律打码
- **列表 / 详情**：可见 = 自己的 private + 全部 public
- **创建**：默认 `scope=private`；`scope=public` 仅 admin
- **更新 / 删除 / 测连**：owner（且 private）或 admin；公开仅 admin 可改
- **设默认** `POST /api/v1/providers/:id/default`：`purpose` + 可选 `personal`；admin 非 personal → 全站默认；否则写个人偏好
- **生效配置 / 聊天热路径**：用户偏好 → 全站 public 默认 → 可见启用项；`GetActiveForChat(userID)`
- **包含代码**：`internal/provider/*`、`internal/model/provider.go`、`internal/model/user.go`；Chat/Agent 传入 userID

## [变更] 预览分块路径与错误（2026-11-15）

- **变更原因**：PDF 点「预览分块」失败信息含糊；跨容器路径不一致
- **行为**：Go 调 AI 前规范为 `uploads/...`；AI 缺文件/空文字 PDF 返回明确中文错误
- **接口**：`POST .../documents/preview`；AI `POST /api/rag/preview`

## [变更] 文档正文在线编辑（2026-11-15）

- **变更原因**：知识库抽屉预览只能看，无法改 Markdown
- **接口**：`PUT /api/v1/knowledge/{kb_id}/documents/{doc_id}/content`
- **请求**：`{ "content": "...", "reparse": true }`（`reparse` 默认 true）
- **限制**：仅 `md` / `txt` / `html`；覆盖磁盘文件并更新 `file_size`；默认触发重新解析
- **GET 详情**：增加 `editable`；HTML 返回原文（不再剥标签）

## [变更] 网页抓取 Jina / Firecrawl（2026-11-16）

- **变更原因**：简易 GET 不够用；Key 要进「模型」页统一管理
- **模型能力**：`capabilities` 增加 `web_fetch`；厂商键 `jina`、`firecrawl`（不进对话 modelcfg）
- **接口**：`POST .../documents/url` 增加可选 `engine`：`auto`|`jina`|`firecrawl`|`basic`；auto 顺序 Firecrawl→Jina→简易 GET
- **测连**：Jina 试读 example.com；Firecrawl 查 credit-usage
- **包含代码**：`internal/webfetch`、`internal/model/capability.go`、`provider.go`、`provider/service.go`、`knowledge/service.go`
- **后续 TODO（约一周后，目标 2026-11-23）**：Crawl4AI 独立服务（同仓 `crawl/` + 第二容器）；本期不做

## [变更] 自定义文本 / 网页入库（2026-11-16）

- **变更原因**：上传向导支持三种数据源：本地文件、网页 URL、自定义 Markdown/纯文本
- **接口**：
  - `POST /api/v1/knowledge/{kb_id}/documents/text`：`name` + `content` + 可选 `file_type`（`md`|`txt`）与分段参数；写成文件后异步解析
  - `POST /api/v1/knowledge/{kb_id}/documents/url`：`url` + 可选 `name` 与分段参数；服务端抓取 HTML 后入库
- **前端**：知识库详情「添加内容」三步向导第三步确认后按项调用 upload / text / url
- **包含代码**：`internal/knowledge/dto.go`、`service.go`、`handler.go`、`router.go`

## [变更] Rerank 模型选择（2026-11-19）

- **变更原因**：开启 Rerank 须选用模型管理里已配置且 `capabilities` 含 `rerank` 的供应商
- **接口**：
  - `POST` / `PUT /api/v1/providers`：可选 `rerank_model`；`capabilities` 可含 `rerank`
  - `PUT /api/v1/knowledge/{id}`：可选 `rerank_provider_semantic` / `rerank_provider_keyword` / `rerank_provider_hybrid`；开启对应 `rerank_*` 时必填且须校验通过
  - `POST /api/v1/knowledge/{id}/search`：可选 `rerank_provider_id`（测试覆盖）
- **说明**：Rerank 执行引擎后续接入；配置与校验先落地
- **包含代码**：`internal/capability/provider/*`、`knowledge/*`；Web `pages/models.vue`、`pages/knowledge/[id].vue`

## [变更] 分模式 TopK / 最低分与混合权重（2026-11-19）

- **变更原因**：三种检索各自要有 Top-K、score 阈值；混合检索要有语义/关键词权重
- **接口**：
  - `POST` / `PUT /api/v1/knowledge`：可选 `rag_top_k_semantic` / `rag_min_score_semantic`、`rag_top_k_keyword` / `rag_min_score_keyword`、`rag_top_k_hybrid` / `rag_min_score_hybrid`、`hybrid_semantic_weight`（0～1，关键词权重 = 1 − 本值）
  - `POST /api/v1/knowledge/{id}/search`：可选 `hybrid_semantic_weight`；未传 `top_k` / `min_score` 时按请求或库的 `search_mode` 取对应模式默认
- **兼容**：仍可只传 `rag_top_k` / `rag_min_score`（会同步到三种模式）；保存后兼容字段与当前 `search_mode` 对齐
- **说明**：关键字/混合引擎与权重融合后续接入；配置先持久化
- **包含代码**：`internal/capability/knowledge/dto.go`、`service.go`；Web `pages/knowledge/[id].vue`

## [变更] 检索请求可带 search_mode（2026-11-16）

- **变更原因**：检索测试要临时覆盖库配置
- **接口**：`POST /api/v1/knowledge/{id}/search` 可选 `search_mode`、`rerank`；当前仍走向量检索，字段先透传落日志/后续接引擎
- **前端**：检索测试右侧栏保存后带上这些参数

## [变更] 知识库检索方式配置（2026-11-16）

- **变更原因**：设置页改为检索方式（语义 / 关键字 / 混合）+ 各方式 Rerank 开关
- **接口**：`PUT /api/v1/knowledge/{id}` 增加可选 `search_mode`、`rerank_semantic`、`rerank_keyword`、`rerank_hybrid`；仍可更新 `rag_top_k` / `rag_min_score`
- **说明**：关键字/混合引擎与 Rerank 执行后续接入；配置先持久化
- **前端**：知识库详情第三标签「设置」

## [变更] 知识库 visibility=org（2026-11-28）

- **变更原因**：~~创建/更新强制 `private`~~，组织内共享无法用
- **接口**：`POST/PUT /api/v1/knowledge` 持久化 `visibility=private|org`；List 含「我的 + org」；读路径所有者或 org；写路径仅所有者
- **前端**：设置可切换；非所有者只读

## [变更] 知识库设置默认值与权限占位（2026-11-15）

- **变更原因**：库级默认分段/检索需可配置；ACL 先占位
- **接口**：`PUT /api/v1/knowledge/{id}` 可更新 `chunk_*` / `split_*` / `rag_top_k` / `rag_min_score` / `visibility`（~~当前强制 `private`~~ → 2026-11-28 已支持 `org`）
- **前端**：~~抽屉「设置」页编辑并保存~~（2026-11-16：设置标签改为检索方式）

## [变更] 检索默认 Top-K / 最低分（2026-11-15）

- **变更原因**：检索测试与未传参时使用知识库级默认，而不是写死 5 / 0.3
- **行为**：`POST .../search` 中 `top_k<=0` 或 `min_score<=0` 时取 KB 的 `rag_top_k` / `rag_min_score`
- **前端**：检索测试面板可改 Top-K、最低相似度（打开 KB 时用库默认填充）

## [变更] 上传分段配置与分块预览（2026-11-15）

- **变更原因**：上传前可调分段方式并预览块，避免盲传
- **Go**：`POST /api/v1/knowledge/{kb_id}/documents/upload` 增加可选 form：`chunk_size` / `chunk_overlap` / `split_mode` / `split_separator`；新增 `POST .../documents/preview`（不入库）
- **AI**：`POST /api/rag/process` 透传分段参数；新增 `POST /api/rag/preview`（只解析+分块）
- **KB 字段**：创建/更新可带默认分段；写入文档 `metadata` 供异步解析使用

## [变更] 知识库目录（2026-11-15）

- **接口**：`GET/POST /api/v1/knowledge/folders`（须在 `/:id` 之前注册）
- **KB**：创建/更新可选 `folder_id`；列表按目录分组展示
- **前端**：创建表单 = 目录下拉 +「+」新建目录

## [变更] 知识库文档预览接口（2026-11-15）

- **变更原因**：文档列表只能看文件名，无法点开正文
- **接口**：`GET /api/v1/knowledge/{kb_id}/documents/{doc_id}`（`/knowledge-bases` 同路径）
- **响应要点**：元数据 + `content` / `previewable` / `preview_note` / `truncated`；md/txt/html 可读，pdf/docx 暂不在线预览
- **前端**：知识库抽屉改为列表 + 右侧预览

## [变更] Agent 对话查询失败（2026-11-14）

- **接口**：`POST /api/v1/agents/:id/chat`
- **现象**：返回「查询 Agent 失败」；`GET /agents/:id` 正常
- **修复**：改用 `model.Agent` 查询（带 `TableName`），不再用匿名 struct

## [变更] 工作流 execute 空 500 与 LLM 兜底（2026-11-13）

- **变更原因**：`POST /workflows/:id/execute` 返回 HTTP 500 且 body 为空；同路径 `/debug` 正常
- **根因**：引擎 `generateID` 用 `UnixNano*31` 伪随机，`int64` 溢出后取模为负，`letters[负下标]` panic；`gin.Recovery` 只 `AbortWithStatus(500)` 无 JSON
- **变更后**：执行 / checkpoint / node_run ID 改 `uuid`；`JSONRecovery` 返回业务 JSON；LLM 仅配 `system_prompt` 时用 input + 上游输出拼 user 消息
- **包含代码**：`internal/engine/core/workflow_engine.go`、`internal/engine/nodes/llm.go`、`internal/middleware/middleware.go`、`cmd/server/main.go`

## [变更] 提示词从 Skill 导入（2026-11-06）

- **路径**：`POST /api/v1/prompts/import`
- **请求**：`{ "skill_id": "..." }` 或原 `{ "agent_id": "..." }`，可选 `name`
- **行为**：Skill 用 `BuildSystemPrompt` 作为版本正文；同一 skill 再导入发新 published 版本

## [变更] W3 审批 / 回调 / 超时（2026-10-26）

- **新增**（`/api/v1/workflows/executions/:executionId`）：
  - `POST .../approve` — `{ comment? }` → resume，写入变量 `approval_decision=approved`
  - `POST .../reject` — `{ reason? }` → `failed`
  - `POST .../callback` — `{ action: approve|reject, ... }` 外部回调入口（需登录）
- **详情**：增加 `wait_until`；wait 节点 `timeout_sec` 驱动超时扫描
- **锁**：resume/approve 使用 `cogniforge:workflow:exec:lock:{execution_id}`（无 Redis 时进程内互斥）

## [变更] W2 resume / checkpoints 落地（2026-10-26）

- **路径**（均在 `/api/v1/workflows` 下）：
  - `GET /executions/:executionId` — 含 `wait_reason`、`node_runs`、`latest_checkpoint_seq`
  - `GET /executions/:executionId/checkpoints`
  - `POST /executions/:executionId/resume` — body 可选 `{ "seq": n }`；仅 `waiting`
  - `POST /executions/:executionId/cancel` — 支持 `waiting`
- **节点**：`wait` 类型；引擎识别 `__wait__` 后写 checkpoint 并 `status=waiting`

## [变更] W1 执行详情 node_runs（2026-10-26）

- **落地**：`GET /workflows/executions/:executionId` 含 `node_runs`、`current_node`；`GET .../nodes` 列表
- **表**：`workflow_node_runs`（AutoMigrate）

## [变更] 工作流执行 resume / checkpoint（2026-10-26）

- **变更原因**：阶段十八；可恢复编排
- **设计**：`docs/01-requirements/10-workflow-checkpoint-design.md`
- **新增**：`POST /executions/:id/resume`、`POST /executions/:id/cancel`、`GET .../nodes`、`GET .../checkpoints`；详情增强 node_runs / current_node / waiting

## [变更] MCP 列表 tool_count + 刷新（2026-10-18）

- **新增**：`GET /mcp/servers` 每项附带 `tool_count`；`POST /mcp/servers/:id/tools/refresh` 强制 `tools/list`；`GET .../tools?refresh=1` 同效
- **用途**：前端卡片展示「N 个工具」与一键刷新

## [变更] MCP Streamable HTTP（2026-10-18）

- **变更原因**：自定义 Server 需对接标准 MCP（含飞书 HTTP 网关）
- **行为**：
  - 创建/更新后 Registry 对 HTTP URL 执行 `tools/list`；`GET .../tools` 若为空会再试一次
  - 对话注入工具前按 user + server IDs 确保已发现
  - 调用优先 JSON-RPC `tools/call`，失败回退旧 ` /tools/{name}/call` 网关
- **配置**：`url` = Streamable HTTP 单端点；`auth_header` = Token（可省略 `Bearer ` 前缀）

## [变更] MCP 创建约束与列表顺序（2026-10-18）

- **变更原因**：前端要配置飞书等 HTTP MCP；禁止误创 `built-in`；列表需先看清内置能力
- **行为**：
  - `POST /api/v1/mcp/servers`：`type` 不可为 `built-in`；`url` 必填；可选 `enabled`、`metadata.description`
  - `GET /api/v1/mcp/servers`：内置（fetch / web_search / code_execute）排在自定义之前
  - `GET /api/v1/mcp/servers/:id/tools`：内置返回 Registry 工具 schema（名、说明、参数）

## [变更] 用户名格式规范（2026-10-17）

- **变更原因**：用户名可含空格，格式不统一、不便登录
- **规则**：2–20 字符；禁止空格；仅字母、数字、下划线、连字符或中文
- **接口**：`POST /auth/register`、管理员创建/改名、`PUT /me` 校验；非法返回 400

## [变更] 注册用户名唯一（2026-10-17）

- **变更原因**：同名 `admin` 多账号导致同站数据隔离混乱
- **行为**：`POST /auth/register`、管理员创建/改名：`email` 与 `name` 均全局唯一；冲突 400
- **说明**：密码存哈希，不校验「密码不能与别人相同」

## [变更] Agent 对话 variables（2026-11-07）

- **变更原因**：17.14：绑定 Prompt 的 Agent 对话需覆盖 `{{var}}` 默认值
- **接口**：`POST /api/v1/agents/:id/chat` 可选 `variables: { "name": "value" }`
- **行为**：有 `prompt_id` 时用请求 variables 渲染已发布正文；必填缺失返回 400
- **详细设计**：`docs/01-requirements/09-prompt-engineering-design.md` v2.6

## [变更] provider 表示厂商，不表示接口格式（2026-11-08）

- **字段**：`ai_providers.provider` 是厂商键（`zhipu`、`deepseek`、`custom`…）。卡片小字由它映射，例如 `zhipu` → 智谱 BigModel
- **调用**：聊天仍走 OpenAI 兼容的 `/chat/completions`（或地址里已有的 `/v4`）。接口格式不写在这字段上
- **纠正**：`GET /api/v1/providers` 时，若 `provider=openai` 且 `base_url` 属于已知其它厂商（如 `open.bigmodel.cn`），改成对应键。已经写成 `zhipu` / `custom` 的不动
- **包含代码**：`internal/model/provider.go` `VendorFromBaseURL`；`internal/provider/repository.go` `RepairOpenAIVendorLabels`

## [变更] 智谱 BigModel 供应商（2026-11-08）

- **变更原因**：模型广场接入智谱；免费 Flash 优先，资源包模型可选
- **供应商**：`provider=zhipu`；默认 `base_url=https://open.bigmodel.cn/api/paas/v4`；默认对话 `glm-4.7-flash`；向量 `embedding-3`
- **CatalogModels**：免费 Flash 在前，其后 `glm-4.5-air` / `glm-4.6` 等
- **路径**：`aiOpenAIPath` 识别 `/v4` 后缀，避免拼成 `/v4/v1/...`

## [变更] 供应商 Update 可改 provider（2026-11-08）

- **接口**：`PUT /api/v1/providers/:id` 可选 `provider`
- **原因**：前端快捷模板在编辑时也可切换，不再锁死类型

## [变更] 提示词版本归档 / 回滚发版（2026-11-27）

- **变更原因**：17.17 运维废弃旧版与按正文回滚
- **新增**：
  - `POST /api/v1/prompts/versions/:id/archive`（仅非当前 published → `archived`）
  - `POST /api/v1/prompts/versions/:id/rollback`（按该版正文发新 published 并设当前）
- **约束**：publish 仅 draft；设当前仅 published；归档版不可设当前
- **详细设计**：`docs/01-requirements/09-prompt-engineering-design.md` v2.9

## [变更] 提示词工业闭环（2026-10-17）

- **变更原因**：生产需要发布门禁、变量契约、Agent 绑定
- **新增**：
  - `POST /prompts/versions/:id/publish`；创建版本 `publish` 字段
  - `POST /prompts/:id/render`；`POST /prompts/import`；`GET /prompts/:id/usages`
  - Agent `prompt_id`；评估 Run `variables`
- **详细设计**：`docs/01-requirements/09-prompt-engineering-design.md` v2.0

## [变更] 提示词版本删除 / 设当前（2026-10-17）

- **变更原因**：单版不可删、当前版不可切换
- **新增**：
  - `DELETE /api/v1/prompts/versions/:id`（至少保留一版；删当前则切到剩余最高版）
  - `PUT /api/v1/prompts/:id/current-version` body `{ "version_id": "..." }`
- **详细设计**：`docs/01-requirements/09-prompt-engineering-design.md`

## [变更] 评估 llm_judge（2026-10-15）

- **变更原因**：16.5 开放式打分
- **行为**：用例 `judge_type=llm_judge` 时，答题后另调裁判模型；期望字段作评分标准；`judge_config.model` / `threshold`（默认 0.6）可选
- **降级**：裁判调用或解析失败 → 该题 `skip`，不失败整卷
- **详细设计**：`docs/01-requirements/08-eval-system-design.md`

## [变更] 提示词工程 API + 评估联动（2026-10-15）

- **变更原因**：阶段十七；评估要能考不同 system prompt 版本
- **接口组**：`/api/v1/prompts`（JWT）
  - `GET/POST /prompts`；`GET/PUT/DELETE /prompts/:id`
  - `GET/POST /prompts/:id/versions`；`GET /prompts/versions/:id`
  - ~~（2026-10-17 起另见）~~ `DELETE /prompts/versions/:id`；`PUT /prompts/:id/current-version`
- **评估扩展**：`POST /evals/suites/:id/runs` 增加 `target_type=prompt`（`target_id`=version_id，必填 `model`）与可选 `system_prompt` 覆盖
- **详细设计**：`docs/01-requirements/09-prompt-engineering-design.md`

## [变更] 评估体系 API（2026-10-15）

- **变更原因**：阶段十六；FT-020 模型评估
- **接口组**：`/api/v1/evals`（JWT）
  - `GET/POST /suites`；`GET/PUT/DELETE /suites/:id`
  - `GET/POST /suites/:id/cases`；`PUT/DELETE /cases/:id`
  - `POST /suites/:id/runs`（同步跑完返回 run+results）；`GET /runs`、`GET /runs/:id`
- **打分**：`contains` / `exact`；`llm_judge` 一期 skip
- **详细设计**：`docs/01-requirements/08-eval-system-design.md`

## [变更] chat/stream 可选 mcp_servers（2026-10-15）

- **变更原因**：无 Agent 的 Playground 也需要实时搜索（天气等）
- **接口**：`POST /api/v1/chat/stream` 可选 `mcp_servers: ["web_search"]`（内置还可 `fetch` / `code_execute`）
- **行为**：有工具时服务端跑 `ChatWithTools`，再以 SSE 推送最终 assistant 文本；无工具则保持原流式
- **注意**：须登录；工具次数上限 MaxToolCalls=5

## [变更] 聊天排队 message_queue（2026-08-21）

- **变更原因**：流式中入队与刷新后恢复；插入截断需一并清空队列
- **包含代码**：`internal/chat/conversation.go`；需求见 `docs/01-requirements/03-chat-queue-insert.md`
- **变更后**：
  - 列表项增加 `queue_len`
  - 详情 / 创建 / 更新可读可写 `message_queue`（整份覆盖，最多 5 条）
  - `status`：`queued` | `sending`
- **错误**：超过 5 条返回 400「排队最多 5 条」

## [变更] 服务端滑动窗口（2026-09-02）

- **变更原因**：阶段十四 14.1：Playground / Agent 对话按 `memory_turns` 服务端裁剪，控制 Token 上传量
- **包含代码**：`internal/memory/`（window.go、window_test.go）；`internal/chat/dto.go`（新增字段）；`internal/chat/handler.go`、`internal/agent/handler.go`
- **变更前 vs 变更后**：~~前端发多少带多少~~（2026-09-02）→ 服务端按轮数裁剪，本轮 user 永不删除

### 请求字段

`POST /chat/stream`、`/chat/completions`、`/agents/:id/chat` 请求体新增：

```json
{
  "messages": [...],
  "memory_turns": 10,      // 窗口轮数，默认 10，范围 1–40，0=默认
  "max_input_tokens": 0     // Token 上限，0=不限
}
```

### 裁剪规则

1. 过滤空内容消息
2. 从尾部取最多 `memory_turns × 2` 条（user/assistant 成对，落单 user 保留）
3. Token 超 `max_input_tokens` → 从最旧一条删，直到进入预算
4. **本轮 user 消息永不删除**

### Agent 字段生效

`memory_type = off` 时不裁剪；其余按 `memory_turns`（默认 10）裁剪。

## [变更] LLM 临时凭证（2026-09-02）

- **变更原因**：阶段十四 14.0：Python 直调上游 LLM（抽取/摘要），Key 在 Go，凭证授信
- **包含代码**：`internal/token/`（service.go、handler.go、service_test.go）
- **存储**：Redis db0，键前缀 `cogniforge:llm_token:`，TTL 5 分钟（幂等缓存）；JWT exp 也为 5 分钟
- **HMAC key**：复用 `JWT_SECRET`（Go/Python 共用 `.env`）
- **变更前 vs 变更后**：~~Python 无凭证直调~~（2026-09-02）→ JWT 临时凭证 + Redis 幂等

### GET /api/v1/token/llm

获取 LLM 临时凭证（供 Python 直调上游用）。

**需要认证**（JWT Bearer）。

**响应 200：**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expires_in": 300,
  "scope": "llm_call"
}
```

**Redis 幂等**：同一 user_id 5 分钟内多次调用返回相同 token。

### POST /api/v1/token/validate

验证 LLM token（Go 回调 Python 时，Go 侧验证 JWT 签名）。

**请求：**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**响应 200：**
```json
{
  "valid": true,
  "user_id": "user-xxx",
  "scope": "llm_call"
}
```

**响应 401：** token 无效 / 过期 / scope 错误

## [变更] message_queue 支持 attachments（2026-10-12）

- **变更原因**：流式入队消息需携带已上传文件引用
- **包含代码**：`ConversationQueueItem.attachments`；Web 排队 UI
- **接口**：`GET/PUT /api/v1/conversations` 的 `message_queue[]` 可选 `attachments`（结构同 messages）
- **变更前 vs 变更后**：~~排队仅文字/图片~~（2026-10-12）→ 可带文件附件

## [变更] Agent 对话 RAG 字段（2026-10-12）

- **变更原因**：选 Agent 时前端仍发 attachments，后端需同样检索注入
- **包含代码**：`internal/agent/handler.go`；`chat.InjectRAGSystemIfNeeded`
- **接口**：`POST /api/v1/agents/:id/chat` 可选 `attachments`、`rag_kb_ids`、`rag_top_k`、`rag_min_score`（行为同 chat/stream）
- **变更前 vs 变更后**：~~忽略附件字段~~（2026-10-12）→ Agent system 后注入知识库参考

## [变更] 阶段十三 13.5：RAG Top-K / min_score（2026-10-11）

- **变更原因**：检索深度需可配；服务端默认 + 单次请求覆盖
- **包含代码**：`RAG_TOP_K` / `RAG_MIN_SCORE` / `RAG_MAX_TOKENS`；`ChatRequest.rag_top_k` / `rag_min_score`
- **接口**：`POST /api/v1/chat/stream` 可选 `rag_top_k`（1–20）、`rag_min_score`（0–1）；不传用环境默认
- **变更前 vs 变更后**：~~写死 3 / 0.5~~（2026-10-11）→ 可配置；片段总长受 `RAG_MAX_TOKENS` 粗估截断

## [变更] 阶段十三 13.2：chat/stream RAG 注入（2026-10-11）

- **变更原因**：对话时召回知识库片段，避免把整份文件塞进模型
- **包含代码**：`internal/chat/rag.go`、`internal/chat/handler.go`、`knowledge.SearchByUser`
- **接口**：`POST /api/v1/chat/stream`
  - KB 来源：`rag_kb_ids` ∪ 会话 `rag_knowledge_base_ids` ∪ `attachments[].id` 所属知识库
  - 用最新 user 消息作 query；默认 `top_k=3`、`min_score=0.5`；命中片段以 system「知识库参考」注入
  - 单库检索失败仅告警跳过，对话不中断
- **变更前 vs 变更后**：~~仅接收字段、不检索~~（2026-10-11）→ 流式对话前检索并注入

## [变更] 阶段十三 13.1：聊天附件与 RAG KB 字段（2026-10-11）

- **变更原因**：文件走知识库检索注入，请求体与会话需携带附件引用和绑定知识库
- **包含代码**：`internal/chat/dto.go`；`internal/model/conversation.go`；`internal/chat/conversation.go`
- **接口**：
  - `POST /api/v1/chat/stream|completions` 可选 `attachments[]`、`rag_kb_ids[]`（检索注入见 13.2）
  - `POST/PUT /api/v1/conversations` 可选 `rag_knowledge_base_ids[]`；`messages[].attachments`
- **变更前 vs 变更后**：~~仅多模态 images~~（2026-10-11）→ 增加文件附件引用与会话级 KB 绑定字段（尚未执行检索）

## [变更] 聊天多模态图片（2026-08-21）

- **变更原因**：Playground 要上传图片给 vision 模型
- **包含代码**：`internal/chat/dto.go`（`Content any` 透传）；`internal/agent/handler.go`；Web `toVisionContent`
- **接口**：`POST /api/v1/chat/stream`、`/chat/completions`、`/agents/:id/chat` 的 `messages[].content` 可为 string，或
  `[{ "type":"text","text":"..." }, { "type":"image_url","image_url":{ "url":"data:image/...|https://..." } }]`
- **历史**：`chat_conversations.messages[].images` 存附图 data URL，供回显；不改表结构（JSONB 内字段）
- **变更前 vs 变更后**：~~content 仅 string~~（2026-08-21）→ OpenAI 兼容多模态

## [变更] 聊天历史置顶（2026-08-21）

- **变更原因**：常用对话需要固定在历史列表顶部
- **包含代码**：`internal/model/conversation.go`、`internal/chat/conversation.go`；Web `PlaygroundHistoryPanel` / `useConversations`
- **影响范围**：`GET/PUT /api/v1/conversations` 增加 `pinned`；列表排序 `pinned DESC, updated_at DESC`
- **变更前 vs 变更后**：~~仅按 updated_at 倒序~~（2026-08-21）→ 置顶优先

## [变更] QQ SMTP 发信（2026-08-20）

- **变更原因**：用户无自有域名，改用 QQ 邮箱 SMTP（授权码），不依赖 Resend 域名验证
- **包含代码**：`internal/mail/smtp.go`；`MAIL_PROVIDER=smtp`；`.env.example`
- **配置**：`SMTP_HOST=smtp.qq.com`、`SMTP_PORT=465`、`SMTP_USER`、`SMTP_PASSWORD`（授权码）、`MAIL_FROM`
- **变更前 vs 变更后**：~~默认仅 Resend~~（2026-08-20）→ 默认 SMTP（QQ）；Resend 仍可选

## [变更] Resend 邮件重置密码（2026-08-20）

- **变更原因**：要真正「邮箱自己重置」，选用 Resend API
- **包含代码**：`internal/mail`；`auth` Forgot/Reset；Web `/forgot-password`、`/reset-password`
- **配置**：`RESEND_API_KEY`、`MAIL_FROM`（见 `.env.example`）  
  ~~仅 Resend~~（2026-08-20）→ 也可 `MAIL_PROVIDER=smtp` + QQ `SMTP_*`（见 `.env.example`）
- **接口**：
  - `GET /api/v1/auth/password-reset-options` → `{ email_enabled, admin_reset }`
  - `POST /api/v1/auth/forgot-password` `{ email }`
  - `POST /api/v1/auth/reset-password` `{ token, new_password }`
- **Redis**：`cogniforge:pwdreset:*`，令牌 30 分钟；同邮箱 15 分钟最多 3 次
- **变更前 vs 变更后**：~~仅管理员临时密码~~（2026-08-20）→ 配好 Resend 后可邮件自助；未配置时仍走管理员重置

## [变更] 忘记密码（管理员重置临时密码）（2026-08-20）

- **变更原因**：登录页没有忘记密码；尚未接邮件服务，完整「邮箱链接重置」暂不可用
- **包含代码**：Go `AdminResetPassword`；Web `/forgot-password`、登录入口、用户管理「重置密码」
- **接口**：`POST /api/v1/admin/users/:id/reset-password`（须管理员 JWT）
- **变更前 vs 变更后**：~~只能登录后改密码，忘了只能找人改库~~（2026-08-20）→ 管理员一键生成临时密码（响应里只返回一次）；用户登录后到设置改密
- **后续**：配好发信后再做邮箱自助重置

## [变更] 改密码走 JWT 且字段对齐实现（2026-08-19）

- **变更原因**：前端用裸 `$fetch` 打 `/api/v1/settings/password`，不带 Bearer，本地还会打到 Nuxt 而不是 Go，修改密码必然失败；文档字段 `current_password` 与代码 `old_password` 也不一致
- **包含代码**：`cogniforge-web/components/SecuritySection.vue`；Go `internal/user` ChangePassword；测试 `internal/user/password_test.go`、`e2e/password.spec.ts`
- **变更前 vs 变更后**：~~`$fetch` 无 Token；文档 `current_password` + `confirm_password`~~（2026-08-19）→ `useApi().post` 带 JWT；请求体 `old_password` / `new_password`；确认密码只在前端校验
- **错误码**：旧密码错 → HTTP 401 / 业务码 5011；强度不够或新旧相同 → HTTP 400

## [变更] 配额与聊天须登录（2026-08-18）

- **变更原因**：`/chat/stream` 目前公开，Playground 可无限刷共用 Key
- **详细设计**：`docs/01-requirements/02-quota-design.md`
- **接口**：`GET /api/v1/quota/me`、`GET /api/v1/quota/usage`、`GET/PUT /api/v1/admin/quota/policy`、`PUT /api/v1/admin/quota/users/:id`
- **行为变更**：浏览器调用 `/chat/stream`、`/chat/completions`、`/agents/:id/chat` 必须 JWT，超限返回 HTTP 429 / `code=5016`
- **不改**：`/embeddings` 仍供内网 Python 回调，不算用户额度
- **变更前 vs 变更后**：~~匿名可打对话~~（2026-08-18）→ 未登录 401；额度用尽 5016；上游供应商没钱仍是 4008

## [变更] 未配置默认模型时返回 4010（2026-08-16）

- **变更原因**：缺 Key / 缺默认模型时接口假装在流式输出 mock 文本
- **包含代码**：`internal/chat/handler.go`、`internal/chat/service.go`、`internal/response/response.go`
- **接口**：`POST /api/v1/chat/stream`、`POST /api/v1/chat/completions`、`POST /api/v1/agents/:id/chat`、`POST /api/v1/embeddings`
- **变更后**：HTTP 503，`code=4010`（`CodeNoActiveProvider`），`message` 为「请先到「模型」页填写 API Key，并设置一个默认模型后再对话」
- **不再**：把 mock 句子写进 SSE `choices[].delta.content`

## [变更] DeepSeek 下拉增加 V4（2026-08-16）

- **变更原因**：对话里要能选 V4，但日常仍用更便宜的 `deepseek-chat`
- **包含代码**：`internal/model/provider.go`、`internal/provider/service.go`；Web 模型页下拉
- **变更后**：列表为 `deepseek-chat`、`deepseek-reasoner`、`deepseek-v4-flash`、`deepseek-v4-pro`；**不**自动改掉库里的默认模型

~~先前写过「启动时把 chat 迁成 flash」——已撤销，不删旧选项。~~（2026-08-16）

## [变更] Playground 对话历史接口（2026-08-16）

- **变更原因**：对话页需要历史列表；参数不再占左侧。消息按用户落库，刷新后还能打开
- **包含代码**：`internal/model/conversation.go`、`internal/chat/conversation.go`、`internal/chat/conversation_handler.go`
- **影响范围**：`GET/POST /api/v1/conversations`、`GET/PUT/DELETE /api/v1/conversations/:id`（需 JWT）

### 变更前 vs 变更后

- **变更前**：只有 `/chat/stream`，消息只在浏览器内存里
- **变更后**：登录用户可增删改查自己的对话；列表不带 messages，详情才带全文

## [变更] 新增 Embeddings 内部接口（2026-08-15）

- **变更原因**：Python RAG 不应自己持有供应商 Key；与聊天共用 `ai_providers`
- **包含代码**：`internal/chat/handler.go`、`internal/chat/service.go`
- **影响范围**：`POST /api/v1/embeddings`（公开、无登录，供内网 Python 调用）

### 变更前 vs 变更后

- **变更前**：文档写了 `/v1/embeddings` 但 Go 未实现
- **变更后**：Go 用当前启用供应商转发上游 `/v1/embeddings`，响应包在统一 `{code,data}` 里

## [变更] 模型列表改为数据库配置（2026-08-15）

- **变更原因**：Playground/Agent 下拉仍写死 GPT，且 `AI_*` 环境变量与「模型」页重复
- **包含代码**：`internal/chat/service.go`、`internal/agent/handler.go`、`configs/config.yaml`
- **影响范围**：`GET /api/v1/models`、Agent 缺省模型；密钥只走 `ai_providers`

### 变更前 vs 变更后

- **变更前**：`ListModels` 内置一串 gpt-3.5；Agent 缺省读 `AI_DEFAULT_MODEL`
- **变更后**：只返回已启用供应商的 `default_model`；无环境变量兜底

## [变更] 文档上传与检索接口实现（2026-04-09）

变更原因：补充文档上传和语义检索接口的实现细节
包含代码：`internal/handler/knowledge.go`
影响范围：API 设计文档

### 变更前

- 文档上传接口仅有占位说明
- 检索接口未实现

### 变更后

- 文档上传：支持 multipart/form-data，支持 PDF/TXT/MD/DOCX/HTML
- 检索接口：基于关键词的文本检索，支持相似度评分

### 关键差异

- **文档上传**：`POST /api/v1/knowledge/:id/documents`
- **检索**：`POST /api/v1/knowledge/:id/search`

## 1. API 设计规范

### 1.1 设计原则

| 原则 | 描述 |
|-----|------|
| **RESTful** | 资源导向的URL设计 |
| **版本控制** | URL路径包含版本号 (v1) |
| **标准化错误** | 统一的错误响应格式 |
| **OpenAPI 3.0** | 使用OpenAPI规范文档化 |
| **OpenAI兼容** | 核心接口兼容OpenAI API |

### 1.2 认证方式

```yaml
认证方式:
  - API密钥: Header "Authorization: Bearer {api_key}"
  - JWT Token: Header "Authorization: Bearer {jwt_token}"
  
速率限制:
  - 免费版: 60请求/分钟
  - 专业版: 600请求/分钟
  - 企业版: 自定义
```

### 1.3 错误响应格式

```json
{
  "error": {
    "message": "错误描述",
    "type": "invalid_request_error",
    "code": "400",
    "param": "具体参数名"
  }
}
```

---

## 2. 认证接口

### 2.1 用户认证

```yaml
接口组: /v1/auth

POST /v1/auth/register
描述: 用户注册
约束:
  - email、name 均全局唯一（密码不要求唯一）；冲突 400
  - name：2–20 字，无空格，仅字母/数字/_/-/中文；非法 400（「用户名不能包含空格」等）
请求体:
  {
    "email": "user@example.com",
    "password": "password123",
    "name": "张三"
  }
响应:
  {
    "id": "user_xxx",
    "email": "user@example.com",
    "name": "张三",
    "created_at": "2026-03-16T10:00:00Z"
  }

---

POST /v1/auth/login
描述: 用户登录
请求体:
  {
    "email": "user@example.com",
    "password": "password123"
  }
响应:
  {
    "access_token": "eyJxxx",
    "token_type": "Bearer",
    "expires_in": 86400
  }

---

POST /v1/auth/logout
描述: 用户登出
认证: 需要JWT
响应: 204 No Content
```

### 2.2 API密钥管理

```yaml
接口组: /v1/api-keys

GET /v1/api-keys
描述: 获取API密钥列表
认证: 需要JWT
响应:
  {
    "data": [
      {
        "id": "key_xxx",
        "name": "我的密钥",
        "prefix": "sk-cf-xxxx",
        "created_at": "2026-03-16T10:00:00Z",
        "last_used_at": "2026-03-16T12:00:00Z"
      }
    ]
  }

---

POST /v1/api-keys
描述: 创建API密钥
认证: 需要JWT
请求体:
  {
    "name": "生产环境密钥",
    "expires_in": 7776000  # 90天，单位秒
  }
响应:
  {
    "id": "key_xxx",
    "name": "生产环境密钥",
    "secret": "sk-cf-xxxxxx",  # 仅返回一次
    "created_at": "2026-03-16T10:00:00Z"
  }

---

DELETE /v1/api-keys/{key_id}
描述: 撤销API密钥
认证: 需要JWT
响应: 204 No Content
```

---

## 3. 模型网关接口

### 3.1 聊天补全

```yaml
接口组: /v1/chat

POST /v1/chat/completions
描述: 聊天补全（OpenAI兼容）
认证: JWT（2026-08-18 起浏览器必须登录；匿名调用返回 401）
配额: 计入用户额度；用尽 HTTP 429 / code=5016；每分钟过快 code=5014
注意: Python 内部回调走单独约定，不算 Playground 用户额度，见配额设计文档
请求体:
  {
    "model": "gpt-4o",
    "messages": [
      {"role": "system", "content": "你是一个有帮助的助手"},
      {"role": "user", "content": "你好"}
    ],
    "temperature": 0.7,
    "max_tokens": 1000,
    "top_p": 1.0,
    "frequency_penalty": 0.0,
    "presence_penalty": 0.0,
    "stream": false,
    "stop": null,
    "tools": null,
    "tool_choice": null
  }
响应:
  {
    "id": "chatcmpl-xxx",
    "object": "chat.completion",
    "created": 1234567890,
    "model": "gpt-4o",
    "choices": [
      {
        "index": 0,
        "message": {
          "role": "assistant",
          "content": "你好！有什么可以帮助你的吗？"
        },
        "finish_reason": "stop"
      }
    ],
    "usage": {
      "prompt_tokens": 20,
      "completion_tokens": 50,
      "total_tokens": 70
    }
  }

---

POST /v1/chat/completions (流式)
描述: 流式聊天补全
请求体:
  {"model": "gpt-4o", "messages": [...], "stream": true}
响应: Server-Sent Events (SSE)
  data: {"id":"chatcmpl-xxx","choices":[{"index":0,"delta":{"role":"assistant","content":"你"},"finish_reason":null}]}
  data: {"id":"chatcmpl-xxx","choices":[{"index":0,"delta":{"content":"好"},"finish_reason":null}]}
  data: {"id":"chatcmpl-xxx","choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}
  data: [DONE]
```

### 3.2 Embeddings

```yaml
接口组: /api/v1/embeddings

POST /api/v1/embeddings
描述: 生成文本向量。用「向量默认」供应商调上游 /v1/embeddings（不使用对话默认模型）
认证: 无（内网 Python RAG 回调；勿对公网暴露 Go 8080）
请求体:
  {
    "model": "可忽略；服务端改用该供应商 embedding_model",
    "input": "要向量化的文本，或字符串数组"
  }
响应（统一信封）:
  {
    "code": 2000,
    "data": {
      "object": "list",
      "data": [
        {
          "object": "embedding",
          "embedding": [0.123, -0.456],
          "index": 0
        }
      ],
      "model": "text-embedding-3-small",
      "usage": {
        "prompt_tokens": 10,
        "total_tokens": 10
      }
    }
  }
```

~~原规划的独立 OpenAI 风格 `/v1/embeddings`（需 API 密钥认证）尚未作为对外网关实现。~~（2026-08-15）

### 3.3 模型列表

```yaml
接口组: /v1/models

GET /v1/models
描述: 获取可用模型列表（来自已启用的 ai_providers.default_model）
认证: 无
响应:
  {
    "code": 2000,
    "data": {
      "models": [
        {"id": "deepseek-chat", "name": "deepseek-chat"},
        {"id": "deepseek-reasoner", "name": "deepseek-reasoner"},
        {"id": "deepseek-v4-flash", "name": "deepseek-v4-flash"},
        {"id": "deepseek-v4-pro", "name": "deepseek-v4-pro"}
      ]
    }
  }

---

GET /v1/models/{model_id}
描述: 获取模型详情
响应:
  {
    "id": "gpt-4o",
    "object": "model",
    "created": 1234567890,
    "owned_by": "openai",
    "name": "GPT-4o",
    "description": "最新一代GPT-4模型",
    "context_window": 128000,
    "max_output_tokens": 16384,
    "pricing": {
      "input": 0.005,
      "output": 0.015
    }
  }
```

### 3.4 聊天历史（Playground）

```yaml
接口组: /api/v1/conversations
认证: JWT（只看得到当前登录用户自己的对话）

GET /api/v1/conversations
描述: 对话列表（不含 messages / message_queue 正文；置顶优先，再按 updated_at 倒序，最多 100 条）
查询参数:
  - team_id（可选）：只返回该小队的预览会话
响应:
  {
    "code": 2000,
    "data": [
      {
        "id": "uuid",
        "title": "今天天气怎么样",
        "agent_id": "",
        "team_id": "",
        "model": "deepseek-chat",
        "pinned": true,
        "queue_len": 2,
        "created_at": "2026-08-16T00:00:00Z",
        "updated_at": "2026-08-16T00:00:00Z"
      }
    ]
  }

POST /api/v1/conversations
描述: 新建对话。title 为空时用第一条用户消息前 40 字；pinned 默认 false；message_queue 默认 []
请求体:
  {
    "title": "可选",
    "agent_id": "可选，空表示通用对话",
    "model": "deepseek-chat",
    "messages": [
      {
        "id": "uuid",
        "role": "user",
        "content": "你好",
        "time": "ISO8601",
        "attachments": [
          {"id": "doc-id", "name": "manual.pdf", "file_type": "pdf", "status": "completed", "chunk_count": 12}
        ]
      }
    ],
    "message_queue": [
      {"id": "uuid", "content": "下一条", "status": "queued", "sort": 0}
    ],
    "rag_knowledge_base_ids": ["kb-uuid"]
  }

GET /api/v1/conversations/{id}
描述: 对话详情（含 messages、message_queue、pinned、rag_knowledge_base_ids）
响应: { "code": 2000, "data": { "id": "...", "pinned": false, "rag_knowledge_base_ids": [], "messages": [...], "message_queue": [...], "...": "..." } }

PUT /api/v1/conversations/{id}
描述: 更新标题 / 模型 / Agent / 置顶 / 消息全文 / 排队 / 绑定知识库
请求体: 字段均可选；messages / message_queue / rag_knowledge_base_ids 均为整份覆盖；只改置顶时传 `{ "pinned": true|false }`；只改排队时传 `{ "message_queue": [...] }`（最多 5 条）

DELETE /api/v1/conversations/{id}
描述: 软删除
```

~~规划中的 `cf_agent_conversations`（必须挂 Agent）未作为 Playground 历史表落地。~~（2026-08-16）

---

## 4. SKILL 管理与导入

### 4.1 SKILL 列表与 CRUD

> 基础 CRUD 接口见 `docs/01-requirements/06-mcp-skill-design.md` §15.3。

```yaml
接口组: /api/v1/skills
认证: JWT

GET /api/v1/skills
描述: 获取 SKILL 列表（内置 + 当前用户创建的）
响应:
  {
    "code": 2000,
    "data": [Skill, ...]
  }

POST /api/v1/skills
描述: 创建自定义 SKILL
请求体: CreateSkillRequest（见 internal/skill/service.go）

GET /api/v1/skills/:id
描述: 获取 SKILL 详情

PUT /api/v1/skills/:id
描述: 更新 SKILL（内置不可改）

DELETE /api/v1/skills/:id
描述: 删除 SKILL（内置不可删）
```

### 4.2 SKILL 外部导入（Markdown / ZIP）

> 阶段十五 15.3 扩展：支持导入 Claude Skills 格式的 SKILL.md。
> 导入后作为用户自定义 SKILL 入库，内置不可修改。

#### 4.2.1 Markdown 文本导入

```yaml
POST /api/v1/import/skills/markdown
描述: 导入单个 SKILL.md 文本
认证: JWT
Content-Type: application/json
请求体:
  {
    "content": "---\nname: my-skill\ndescription: ...\n---\n\n## Instructions\n..."
  }

成功响应 201:
  {
    "code": 2001,
    "data": {
      "skill": { ... },           # 新创建的 Skill
      "warnings": []                # 非致命警告（如 description 过长）
    }
  }

失败响应 400:
  {
    "code": 1400,
    "message": "校验错误描述"
  }
```

#### 4.2.2 文件上传导入

```yaml
POST /api/v1/import/skills/file
描述: 上传 .md 或 .zip 导入 SKILL
认证: JWT
Content-Type: multipart/form-data
表单字段:
  - file: SKILL.md 或 skill-name.zip（必填）

ZIP 包结构（支持批量，每个子目录一个 Skill）：
  skill-pack.zip
  ├── SKILL.md          # 根目录 → 单个 Skill
  ├── skill-a/          # 子目录 → 单独一个 Skill
  │   ├── SKILL.md
  │   └── references/
  │       └── doc.md
  └── skill-b/
      ├── SKILL.md
      └── scripts/
          └── run.sh

批量导入响应（ZIP）：
  {
    "code": 2001,
    "data": {
      "total": 3,
      "success": 2,
      "failed": 1,
      "results": [
        { "skill": {...}, "warnings": [] },
        { "skill": {...}, "warnings": ["description 超过 1536 字符"] },
        { "errors": ["解析失败: ..."] }
      ]
    }
  }
```

### 4.3 Claude SKILL.md 格式说明

> 参考 [Claude Skills 开放标准](https://code.claude.com/docs/en/skills.md)，被 Claude Code、Cursor、Codex CLI 等多 agent 支持。

**文件格式：** Markdown + YAML frontmatter

```markdown
---
name: skill-name                    # 必需，显示名称
description: 技能描述（用于 AI 路由） # 必需
when_to_use: 触发场景描述            # 可选
allowed-tools:                      # 可选：预批准工具
  - Bash(gh pr list *)
  - Read
  - Write
arguments: branch message           # 可选：命名参数
context: fork                      # 可选：fork=隔离子代理
model: claude-opus-4-5             # 可选：指定模型
effort: high                        # 可选：思考预算
version: "1.0.0"                    # 可选
user-invocable: true               # 可选：是否可手动触发
disable-model-invocation: false     # 可选：禁止模型自动调用
paths: "**/*.py"                    # 可选：路径过滤
---
## Instructions

你的 AI 技能指令内容...
支持 Markdown 格式。
```

**字段映射到 CogniForge Skill：**

| SKILL.md 字段 | → | CogniForge Skill 字段 |
|---|---|---|
| `name` | → | `name` |
| `description` + `when_to_use` | → | `description` |
| body (Markdown) | → | `instructions` |
| `allowed-tools` | → | `constraints`（"允许使用: ..."） |
| `model` | → | `model` |
| `version` | → | `version` |
| `context: fork` | → | ⚠️ 警告（子代理未完整实现） |

### 4.4 导入安全校验

| 校验项 | 规则 | 处理 |
|---|---|---|
| 协议白名单 | 仅 `https://`；信任域名可 `http://` | 拒绝 |
| 内网 IP 阻断 | `127.0.0.1`/`localhost`/`10.x`/`192.168.x` 等 | 拒绝 |
| DNS 反查 | 域名解析到内网 IP → 拒绝 | 拒绝 |
| 危险协议 | `javascript:`/`data:`/`file:`/`vbscript:` | 拒绝 |
| 文件大小 | 默认 ≤ 10 MB（`import.max_size_mb` 可配） | 拒绝 |
| 引用数量 | 正文引用 > 50 个 URL → 警告 | 警告 |
| ZIP 安全 | 路径穿越（`../`）检测；仅允许 `references/`/`scripts/`/`assets/` 子目录 | 拒绝 |
| `context: fork` | ⚠️ 提示功能未完整实现 | 警告 |
| 描述长度 | `description` > 1536 字符 → 警告 | 警告 |

---

## [变更] 多 Agent 小队 CRUD（2026-11-23）

- **路径**：`/api/v1/teams`（JWT）
- **方法**：`GET` 列表、`POST` 创建、`GET/PUT/DELETE /:id`
- **体字段**：`name`、`mode`（pipeline|supervisor|handoff）、`supervisor_agent_id`、`member_agent_ids`、`workflow_id`、`config`
- **约束**：supervisor 模式必须有主管；成员/主管须属当前用户
- **已做 chat**：`POST /api/v1/teams/:id/chat`（主管工具循环；`delegate_to_agent` / `handoff_to_agent`；返回 `response` + `run_state` + `conversation_id`）
- **已做续聊**：请求可带 `run_state` / `conversation_id`；Redis 存预览 run；工人失败软回传；`GET /conversations?team_id=`
- **已做 run / 画布**：`POST /teams/:id/run`；工作流节点类型 `team`；`POST /teams/:id/expand-pipeline`
- **未做**：并行工人
- **代码**：`app/team`、`orchestration/team`、`engine/nodes/team.go`、`model.AgentTeam`

## 5. Agent接口

### 4.0 小队管理（多 Agent）

```yaml
接口组: /api/v1/teams
认证: JWT

GET /api/v1/teams
描述: 小队列表

POST /api/v1/teams
描述: 创建小队
请求体:
  {
    "name": "调研写作队",
    "mode": "supervisor",
    "supervisor_agent_id": "agent_xxx",
    "member_agent_ids": ["agent_yyy", "agent_zzz"],
    "config": { "max_depth": 8, "max_steps": 40 }
  }

GET /api/v1/teams/{id}
PUT /api/v1/teams/{id}
DELETE /api/v1/teams/{id}

POST /api/v1/teams/{id}/chat
描述: 小队预览对话（入口多为主管；可委派/交接）
请求体:
  {
    "messages": [{"role":"user","content":"写一份竞品摘要"}],
    "stream": false,
    "goal": "可选总目标",
    "run_state": null,
    "conversation_id": ""
  }
说明:
  - 上一轮 `run_state` 原样回传 → 按 active_agent_id 换人设续聊（handoff 后生效）
  - 不传 `run_state` 但带 `conversation_id` → 服务端从 Redis 加载预览 run_state
  - 成功后写入 `chat_conversations`（标 team_id）并回 `conversation_id`
  - 工人失败：工具结果字符串回传主管（软失败）；`config.worker_retry_once=true` 时可同人再试 1 次；`worker_auto_handoff=true` 时可按 `worker_fallback_agent_ids` 换人
响应 data:
  {
    "response": { "...": "ChatResponse" },
    "run_state": { "active_agent_id": "...", "delegate_history": [], "handoff_history": [] },
    "conversation_id": "uuid"
  }

POST /api/v1/teams/{id}/run
描述: 任务型小队执行（不落 chat_conversations；可恢复任务请走工作流 team 节点）
请求体:
  {
    "task": "写一份竞品摘要",
    "goal": "可选总目标（空则用 task）",
    "run_state": null
  }
响应 data:
  {
    "response": { "...": "ChatResponse" },
    "run_state": { "active_agent_id": "...", "delegate_history": [], "handoff_history": [] }
  }

POST /api/v1/teams/{id}/expand-pipeline
描述: 一键生成工作流并绑定 workflow_id（pipeline=成员线性 Agent 链；其它模式=team 节点）
请求体: {}
响应 data:
  {
    "team": { "id": "...", "workflow_id": "wf_xxx", "...": "..." },
    "workflow": { "id": "wf_xxx", "name": "...", "definition": "{...}" }
  }
```

### 4.1 Agent管理

```yaml
接口组: /v1/agents

GET /v1/agents
描述: 获取Agent列表
认证: JWT
响应:
  {
    "data": [
      {
        "id": "agent_xxx",
        "name": "客服助手",
        "description": "处理客户咨询",
        "model": "gpt-4o",
        "status": "active",
        "created_at": "2026-03-16T10:00:00Z",
        "updated_at": "2026-03-16T10:00:00Z"
      }
    ]
  }

---

POST /v1/agents
描述: 创建Agent
认证: JWT
请求体:
  {
    "name": "客服助手",
    "description": "处理客户咨询",
    "model": "gpt-4o",
    "system_prompt": "你是一个专业的客服助手...",
    "tools": ["search_kb", "create_ticket"],
    "memory": {
      "type": "short_term",
      "max_turns": 10
    },
    "guardrails": {
      "input_filter": true,
      "output_filter": true
    }
  }
响应:
  {
    "id": "agent_xxx",
    "name": "客服助手",
    "description": "处理客户咨询",
    "model": "gpt-4o",
    "status": "active",
    "created_at": "2026-03-16T10:00:00Z"
  }

---

GET /v1/agents/{agent_id}
描述: 获取Agent详情
认证: JWT

---

PUT /v1/agents/{agent_id}
描述: 更新Agent
认证: JWT

---

DELETE /v1/agents/{agent_id}
描述: 删除Agent
认证: JWT
```

### 4.2 Agent对话

```yaml
接口组: /v1/agents/{agent_id}

POST /v1/agents/{agent_id}/chat
描述: 与Agent对话
认证: JWT / API密钥
请求体:
  {
    "messages": [
      {"role": "user", "content": "你好"}
    ],
    "stream": false,
    "variables": {"brand": "CogniForge"}
  }
说明: variables 可选；Agent 绑定 prompt_id 时覆盖提示词 {{var}}（缺省用定义 default）
响应:
  {
    "id": "agent_chat_xxx",
    "agent_id": "agent_xxx",
    "message": {
      "role": "assistant",
      "content": "你好！有什么可以帮助你的？"
    },
    "usage": {
      "total_tokens": 100
    }
  }

---

POST /v1/agents/{agent_id}/chat (流式)
描述: 流式与Agent对话
请求体: {"messages": [...], "stream": true}
响应: SSE流
```

---

## 5. 工作流接口

### 5.1 工作流管理

```yaml
接口组: /v1/workflows

GET /v1/workflows
描述: 获取工作流列表
认证: JWT

---

POST /v1/workflows
描述: 创建工作流
认证: JWT
请求体:
  {
    "name": "客服工作流",
    "description": "智能客服流程",
    "nodes": [
      {
        "id": "node_1",
        "type": "start",
        "position": {"x": 0, "y": 0}
      },
      {
        "id": "node_2",
        "type": "llm",
        "model": "gpt-4o",
        "prompt": "你是客服助手...",
        "position": {"x": 100, "y": 0}
      },
      {
        "id": "node_3",
        "type": "end",
        "position": {"x": 200, "y": 0}
      }
    ],
    "edges": [
      {"id": "e1", "source": "node_1", "target": "node_2"},
      {"id": "e2", "source": "node_2", "target": "node_3"},
      {"id": "e_true", "source": "cond", "target": "yes", "source_handle": "s-top"},
      {"id": "e_false", "source": "cond", "target": "no", "source_handle": "s-bottom"}
    ]
  }
响应:
  {
    "id": "workflow_xxx",
    "name": "客服工作流",
    "version": 1,
    "status": "draft",
    "created_at": "2026-03-16T10:00:00Z"
  }

---

GET /v1/workflows/{workflow_id}
描述: 获取工作流详情

---

PUT /v1/workflows/{workflow_id}
描述: 更新工作流
认证: JWT

---

DELETE /v1/workflows/{workflow_id}
描述: 删除工作流
认证: JWT
```

### 5.2 工作流执行

```yaml
接口组: /v1/workflows/{workflow_id}

POST /v1/workflows/{workflow_id}/execute
描述: 执行工作流
认证: API密钥
请求体:
  {
    "input": {"query": "你好"},
    "sync": true
  }
响应:
  {
    "execution_id": "exec_xxx",
    "status": "completed",
    "output": {"result": "你好，我是..."},
    "tokens_used": 500,
    "duration_ms": 2000
  }

---

POST /v1/workflows/{workflow_id}/execute (异步)
请求体:
  {
    "input": {"query": "你好"},
    "sync": false,
    "webhook_url": "https://example.com/callback"
  }
响应:
  {
    "execution_id": "exec_xxx",
    "status": "running"
  }

---

GET /v1/workflows/{workflow_id}/executions
描述: 获取执行历史
认证: JWT

---

GET /v1/executions/{execution_id}
描述: 获取执行详情
认证: JWT
响应:
  {
    "id": "exec_xxx",
    "workflow_id": "workflow_xxx",
    "status": "completed",
    "input": {"query": "你好"},
    "output": {"result": "你好，我是..."},
    "node_executions": [
      {
        "node_id": "node_1",
        "status": "completed",
        "input": {},
        "output": {},
        "duration_ms": 10
      },
      {
        "node_id": "node_2",
        "status": "completed",
        "input": {"query": "你好"},
        "output": {"result": "你好，我是..."},
        "duration_ms": 1990
      }
    ],
    "tokens_used": 500,
    "duration_ms": 2000,
    "created_at": "2026-03-16T10:00:00Z",
    "completed_at": "2026-03-16T10:00:02Z"
  }

---

# 阶段十八增量（设计见 docs/01-requirements/10-workflow-checkpoint-design.md）

GET /v1/executions/{execution_id}
描述: 详情增强 — 含 current_node、wait_reason、node_runs[]、latest_checkpoint_seq
status: pending|running|waiting|succeeded|failed|cancelled（兼容读 completed）

GET /v1/executions/{execution_id}/nodes
描述: 节点尝试列表（workflow_node_runs）

GET /v1/executions/{execution_id}/checkpoints
描述: 检查点列表（排障）

POST /v1/executions/{execution_id}/resume
描述: 从最新（或 body.seq）checkpoint 继续；仅 waiting（一期）
请求体: { "seq": 3 }  # 可选
响应: { "execution_id", "status": "running" }

POST /v1/executions/{execution_id}/cancel
描述: 取消执行 → cancelled
```

---

## 6. 知识库接口

### 6.1 知识库管理

```yaml
接口组: /api/v1/knowledge

GET /api/v1/knowledge
描述: 获取知识库列表
认证: JWT
响应:
  {
    "code": 2000,
    "data": [
      {
        "id": "kb_xxx",
        "name": "产品文档",
        "description": "产品帮助文档",
        "vector_db": "chroma",
        "embedding_model": "text-embedding-ada-002",
        "doc_count": 5,
        "status": "active",
        "created_at": "2026-03-16T10:00:00Z"
      }
    ]
  }

---

POST /api/v1/knowledge
描述: 创建知识库
认证: JWT
请求体:
  {
    "name": "产品文档",
    "description": "产品帮助文档",
    "vector_db": "chroma",
    "embedding_model": "text-embedding-ada-002"
  }
响应:
  {
    "code": 2001,
    "data": {
      "id": "kb_xxx",
      "name": "产品文档",
      "description": "产品帮助文档",
      "doc_count": 0,
      "status": "active",
      "created_at": "2026-03-16T10:00:00Z"
    }
  }

---

GET /api/v1/knowledge/{kb_id}
描述: 获取知识库详情
认证: JWT

---

PUT /api/v1/knowledge/{kb_id}
描述: 更新知识库
认证: JWT

---

DELETE /api/v1/knowledge/{kb_id}
描述: 删除知识库（软删除）
认证: JWT
```

### 6.2 文档管理

```yaml
接口组: /api/v1/knowledge/{kb_id}

POST /api/v1/knowledge/{kb_id}/documents/upload
描述: 上传文档（异步解析+向量化）
认证: JWT
请求: multipart/form-data
  - file: PDF/TXT/MD/DOCX/HTML 文件（必填）
  - chunk_size: 可选，默认取知识库配置（64–4000）
  - chunk_overlap: 可选
  - split_mode: 可选 recursive | fixed | separator
  - split_separator: 可选，separator 模式分隔符
响应:
  {
    "code": 2001,
    "data": {
      "id": "doc_xxx",
      "knowledge_base_id": "kb_xxx",
      "name": "产品手册.pdf",
      "file_name": "产品手册.pdf",
      "file_size": 1024000,
      "file_type": "pdf",
      "file_path": "uploads/documents/xxx/kb_xxx/doc_xxx.pdf",
      "status": "pending",
      "chunk_count": 0,
      "vector_count": 0,
      "created_at": "2026-04-09T10:00:00Z"
    }
  }

---

POST /api/v1/knowledge/{kb_id}/documents/preview
描述: 上传前预览分块（临时文件，不入库、不向量化）
认证: JWT
请求: multipart/form-data（字段同 upload）
响应:
  {
    "code": 2000,
    "data": {
      "total_chunks": 12,
      "preview_count": 12,
      "char_count": 8400,
      "chunks": [
        { "index": 0, "content": "...", "char_count": 480 }
      ]
    }
  }

---

POST /api/v1/knowledge/{kb_id}/documents/text
描述: 自定义文本入库（写成 md/txt 后异步解析）
认证: JWT
请求 JSON:
  {
    "name": "会议纪要.md",
    "content": "# 标题\n正文…",
    "file_type": "md",
    "chunk_size": 512,
    "chunk_overlap": 50,
    "split_mode": "recursive",
    "split_separator": "\n\n"
  }
说明: `file_type` 仅 `md`|`txt`，默认 `md`；名称无后缀时自动补上；分段字段同 upload
响应: 同 upload（文档对象，status=pending）

---

POST /api/v1/knowledge/{kb_id}/documents/url
描述: 抓取网页正文后入库（Jina/Firecrawl 出 md；basic 出 html；异步解析）
认证: JWT
请求 JSON:
  {
    "url": "https://example.com/article",
    "name": "可选显示名",
    "engine": "auto",
    "chunk_size": 512,
    "chunk_overlap": 50,
    "split_mode": "recursive",
    "split_separator": "\n\n"
  }
说明:
  - 仅允许 http/https；单页内容受文件大小上限约束；未填 name 时用 host 或路径末段
  - `engine`：`auto`（默认，Firecrawl→Jina→basic）| `jina` | `firecrawl` | `basic`
  - Jina/Firecrawl 的 API Key 在「模型」页配置（capabilities 含 `web_fetch`）
响应: 同 upload（文档对象，status=pending；metadata 含 engine）

---

GET /api/v1/knowledge/{kb_id}/documents
描述: 获取文档列表
认证: JWT
响应:
  {
    "code": 2000,
    "data": [
      {
        "id": "doc_xxx",
        "name": "产品手册.pdf",
        "status": "completed",
        "chunk_count": 10,
        "file_size": 1024000,
        "created_at": "2026-04-09T10:00:00Z"
      }
    ]
  }

---

GET /api/v1/knowledge/{kb_id}/documents/{doc_id}
描述: 文档详情；文本类附带正文预览
认证: JWT
响应:
  {
    "code": 2000,
    "data": {
      "id": "doc_xxx",
      "name": "01-退换货政策.md",
      "file_type": "md",
      "status": "completed",
      "chunk_count": 1,
      "previewable": true,
      "editable": true,
      "truncated": false,
      "content": "# 退换货政策…",
      "preview_note": ""
    }
  }
说明: md/txt/html 返回原文 content；过长则 truncated 且 editable=false；pdf/docx 的 previewable=false

---

PUT /api/v1/knowledge/{kb_id}/documents/{doc_id}/content
描述: 更新文本类文档正文（md/txt/html），默认保存后重新解析
认证: JWT
请求:
  {
    "content": "# 更新后的 Markdown…",
    "reparse": true
  }
响应: 同 GET 文档详情（含 content / editable）
说明: reparse 省略时按 true；非文本格式返回 400

---

DELETE /api/v1/knowledge/{kb_id}/documents/{doc_id}
描述: 删除文档（软删除，同时删除向量）
认证: JWT

---

### 6.3 文档处理状态

```yaml
GET /api/v1/knowledge/{kb_id}/documents/{doc_id}/status
描述: 查询文档处理状态（pending/processing/completed/failed）
认证: JWT
响应:
  {
    "code": 2000,
    "data": {
      "id": "doc_xxx",
      "status": "completed",  // pending, processing, completed, failed
      "chunk_count": 15,
      "vector_count": 15,
      "error_message": null,  // 失败时包含错误信息
      "updated_at": "2026-04-11T10:30:00Z"
    }
  }
```

---

### 6.4 检索

```yaml
POST /api/v1/knowledge/{kb_id}/search
描述: 语义检索（基于关键词）
认证: JWT
请求体:
  {
    "query": "如何重置密码",
    "top_k": 5,
    "min_score": 0.3
  }
响应:
  {
    "code": 2000,
    "data": {
      "results": [
        {
          "document_id": "doc_xxx",
          "document_name": "产品手册.pdf",
          "chunk_id": "doc_xxx_chunk_0",
          "content": "重置密码步骤：...",
          "score": 0.85
        }
      ],
      "total": 1,
      "query": "如何重置密码",
      "duration_ms": 125
    }
  }
```

---

## 7. 微调训练接口

### 7.1 数据集管理

```yaml
接口组: /v1/datasets

GET /v1/datasets
描述: 获取数据集列表
认证: JWT

---

POST /v1/datasets
描述: 上传数据集
认证: JWT
请求: multipart/form-data
  - file: JSONL文件
  - name: 数据集名称
响应:
  {
    "id": "dataset_xxx",
    "name": "客服对话数据",
    "status": "validating",
    "sample_count": 1000,
    "created_at": "2026-03-16T10:00:00Z"
  }

---

GET /v1/datasets/{dataset_id}
描述: 获取数据集详情
响应:
  {
    "id": "dataset_xxx",
    "name": "客服对话数据",
    "status": "ready",
    "sample_count": 1000,
    "validation_result": {
      "valid": true,
      "errors": []
    },
    "preview": [
      {"messages": [...]}
    ]
  }
```

### 7.2 训练任务

```yaml
接口组: /v1/fine-tunes

POST /v1/fine-tunes
描述: 创建训练任务
认证: JWT
请求体:
  {
    "model": "gpt-4o-mini",
    "dataset_id": "dataset_xxx",
    "name": "客服模型v1",
    "hyperparameters": {
      "epochs": 3,
      "batch_size": "auto",
      "learning_rate_multiplier": 1.0
    }
  }
响应:
  {
    "id": "fine_tune_xxx",
    "model": "gpt-4o-mini",
    "dataset_id": "dataset_xxx",
    "status": "queued",
    "created_at": "2026-03-16T10:00:00Z"
  }

---

GET /v1/fine-tunes
描述: 获取训练任务列表

---

GET /v1/fine-tunes/{fine_tune_id}
描述: 获取训练任务详情
响应:
  {
    "id": "fine_tune_xxx",
    "model": "gpt-4o-mini",
    "status": "completed",
    "result": {
      "training_loss": 0.5,
      "eval_loss": 0.3
    },
    "fine_tuned_model": "gpt-4o-mini:ft-xxx",
    "created_at": "2026-03-16T10:00:00Z",
    "completed_at": "2026-03-16T12:00:00Z"
  }

---

POST /v1/fine-tunes/{fine_tune_id}/cancel
描述: 取消训练任务
```

---

## 8. 监控接口

### 8.1 用量统计

```yaml
接口组: /v1/usage

GET /v1/usage
描述: 获取用量统计
认证: JWT
参数:
  - start_date: 2026-01-01
  - end_date: 2026-01-31
  - granularity: daily|monthly
响应:
  {
    "data": [
      {
        "date": "2026-01-01",
        "requests": 1000,
        "input_tokens": 500000,
        "output_tokens": 300000,
        "cost": 15.00
      }
    ],
    "summary": {
      "total_requests": 30000,
      "total_input_tokens": 15000000,
      "total_output_tokens": 9000000,
      "total_cost": 450.00
    }
  }
```

### 8.2 请求日志

```yaml
接口组: /v1/logs

GET /v1/logs
描述: 获取请求日志
认证: JWT
参数:
  - start_time: 2026-01-01T00:00:00Z
  - end_time: 2026-01-01T23:59:59Z
  - model: gpt-4o
  - status: success|error
  - limit: 100
  - offset: 0
响应:
  {
    "data": [
      {
        "id": "req_xxx",
        "model": "gpt-4o",
        "prompt_tokens": 100,
        "completion_tokens": 200,
        "status": "success",
        "latency_ms": 1500,
        "cost": 0.005,
        "created_at": "2026-01-01T10:00:00Z"
      }
    ],
    "total": 1000,
    "limit": 100,
    "offset": 0
  }

---

GET /v1/logs/{log_id}
描述: 获取日志详情
响应:
  {
    "id": "req_xxx",
    "model": "gpt-4o",
    "messages": [...],
    "response": {...},
    "usage": {...},
    "status": "success",
    "latency_ms": 1500,
    "created_at": "2026-01-01T10:00:00Z"
  }
```

### 8.3 配额与用量（2026-08-18 设计，待落地）

详细规则见 `docs/01-requirements/02-quota-design.md`。统一包在 `{ code, message, trace_id, data }`。

```yaml
GET /api/v1/quota/me
描述: 当前用户剩余额度（Playground / Dashboard 轮询）
认证: JWT
响应 data:
  {
    "unlimited": false,
    "day": {
      "requests_used": 12,
      "requests_limit": 30,
      "tokens_used": 32000,
      "tokens_limit": 100000,
      "resets_at": "2026-08-19T00:00:00+08:00"
    },
    "month": {
      "tokens_used": 120000,
      "tokens_limit": 1000000,
      "resets_at": "2026-09-01T00:00:00+08:00"
    },
    "warn": false
  }

---

GET /api/v1/quota/usage
描述: 用量序列，供柱状图 / 饼图
认证: JWT
参数:
  - range: 7d | 30d
  - metric: requests | tokens
  - user_id: 仅 admin，看指定用户
  - scope: self | all（all 仅 admin）
响应 data:
  {
    "points": [{ "date": "2026-08-18", "requests": 12, "tokens": 32000 }],
    "by_model": [{ "model": "deepseek-chat", "tokens": 24000 }],
    "top_users": [{ "user_id": "...", "name": "...", "tokens": 180000 }]
  }

---

GET /api/v1/admin/quota/policy
PUT /api/v1/admin/quota/policy
描述: 读/改全站默认限额
认证: JWT + role=admin
请求体:
  {
    "daily_requests": 30,
    "daily_tokens": 100000,
    "monthly_tokens": 1000000,
    "rpm": 8,
    "admin_unlimited": true
  }

---

PUT /api/v1/admin/quota/users/:id
描述: 覆盖某用户限额；字段传 null 表示取消覆盖、回到默认
认证: JWT + role=admin
```

超限时对话接口：

| HTTP | code | 含义 |
|------|------|------|
| 401 | 5005 | 未登录 |
| 429 | 5014 | 每分钟过快（不扣每日次数） |
| 429 | 5016 | 日/月额度用尽（新增 `CodeUserQuotaExceeded`） |
| 502/503 | 4008 | 上游供应商自己没额度（不是本平台限额） |

---

## 9. 用户与组织接口

### 9.1 用户管理

```yaml
接口组: /v1/users

GET /v1/users
描述: 获取用户列表（仅管理员）
认证: JWT

---

GET /v1/users/me
描述: 获取当前用户信息
认证: JWT

---

PUT /v1/users/me
描述: 更新当前用户信息
认证: JWT

---

POST /v1/users
描述: 创建用户（仅管理员）
认证: JWT
```

### 9.1.1 管理员重置密码

```yaml
POST /api/v1/admin/users/:id/reset-password
描述: 管理员为用户生成临时密码（旧密码立即失效）
认证: JWT + 管理员
请求体: 无
响应:
  {
    "code": 2000,
    "message": "密码已重置，请将临时密码告知用户，并提醒其登录后立即修改",
    "data": {
      "temporary_password": "一次性明文临时密码"
    }
  }
```

**说明**：
- 临时密码满足强度规则（≥8，大小写+数字+特殊字符）
- 明文只在本次响应返回；前端展示后由管理员口头/安全渠道转交用户
- 用户登录后应到「设置 → 安全」用旧（临时）密码改成自己的

### 9.1.2 邮件忘记密码（Resend）

```yaml
GET /api/v1/auth/password-reset-options
描述: 是否已开通邮件重置（未登录可访问）
响应:
  { "email_enabled": true, "admin_reset": true }

POST /api/v1/auth/forgot-password
描述: 向注册邮箱发送重置链接（30 分钟有效）
请求体: { "email": "user@example.com" }
成功提示: 如果该邮箱已注册，你将收到一封重置邮件（请同时检查垃圾箱）
说明: 邮箱不存在时也返回成功（防枚举）；未配置 Resend 返回 503

POST /api/v1/auth/reset-password
请求体:
  {
    "token": "邮件链接中的 token",
    "new_password": "新密码（强度同改密规则）"
  }
```

### 9.2 组织管理

```yaml
接口组: /v1/organizations

GET /v1/organizations
描述: 获取组织列表
认证: JWT

---

POST /v1/organizations
描述: 创建组织
认证: JWT

---

GET /v1/organizations/{org_id}
描述: 获取组织详情

---

PUT /v1/organizations/{org_id}
描述: 更新组织信息

---

POST /v1/organizations/{org_id}/members
描述: 邀请成员
请求体:
  {
    "email": "user@example.com",
    "role": "developer"
  }
```

### 9.3 角色权限

```yaml
接口组: /v1/roles

GET /v1/roles
描述: 获取角色列表

---

GET /v1/roles/{role_id}
描述: 获取角色详情

---

POST /v1/roles
描述: 创建自定义角色
认证: JWT (仅管理员)
```

---

## 10. 个人设置接口

### 10.1 个人资料

```yaml
接口组: /api/v1/settings

GET /api/v1/settings/profile
描述: 获取当前用户个人资料
认证: JWT
响应:
  {
    "code": 2000,
    "data": {
      "id": "user-uuid",
      "email": "user@example.com",
      "name": "张三",
      "avatar_url": "https://cdn.example.com/avatars/user.png",
      "phone": "+86 13800138000",
      "timezone": "Asia/Shanghai",
      "locale": "zh-CN",
      "theme": "light",
      "email_verified": true,
      "created_at": "2026-03-16T10:00:00Z"
    }
  }

---

PUT /api/v1/settings/profile
描述: 更新个人资料
认证: JWT
请求体:
  {
    "name": "李四",
    "phone": "+86 13800138001",
    "timezone": "Asia/Shanghai",
    "locale": "zh-CN",
    "theme": "dark"
  }
响应:
  {
    "code": 2000,
    "data": {
      "updated": true
    }
  }
```

### 10.2 头像上传

```yaml
POST /api/v1/settings/avatar
描述: 上传头像
认证: JWT
请求: multipart/form-data
  - file: 图片文件（JPG/PNG/GIF，最大 2MB）
响应:
  {
    "code": 2000,
    "data": {
      "avatar_url": "https://cdn.example.com/avatars/user-abc123.png"
    }
  }
```

**处理逻辑**：
1. 验证文件大小（≤ 2MB）
2. 验证文件类型（仅图片）
3. 图片解码并裁剪为 200×200 正方形
4. 保存到对象存储（MinIO/S3）
5. 更新用户 `avatar_url` 字段

### 10.3 密码修改

```yaml
POST /api/v1/settings/password
描述: 修改密码
认证: JWT（Authorization: Bearer）
请求体:
  {
    "old_password": "旧密码（必填）",
    "new_password": "新密码（至少8位，含大小写字母、数字、特殊字符）"
  }
响应:
  {
    "code": 2000,
    "message": "密码修改成功"
  }
```

**验证规则**：
- 必须带 JWT；无 Token 返回 401
- 旧密码正确（bcrypt 比对）；错误返回 HTTP 401、业务码 `5011`
- 新密码长度 ≥ 8，且含大写、小写、数字、特殊字符；否则 HTTP 400
- 新旧不能相同；确认密码只在前端校验，不进请求体
- 前端成功后清本地 Token 并跳转登录；服务端当前不主动作废已签发 JWT

### 10.4 会话管理

```yaml
GET /api/v1/settings/sessions
描述: 获取当前用户的登录会话列表
认证: JWT
响应:
  {
    "code": 2000,
    "data": {
      "sessions": [
        {
          "id": "session-uuid",
          "ip_address": "192.168.1.100",
          "user_agent": "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)...",
          "device_info": {
            "os": "macOS",
            "browser": "Chrome 120",
            "device_type": "desktop"
          },
          "location": "上海, 中国",
          "last_active_at": "2026-04-11T10:30:00Z",
          "is_current": true,
          "created_at": "2026-04-10T08:00:00Z"
        }
      ]
    }
  }

---

DELETE /api/v1/settings/sessions/{session_id}
描述: 远程登出指定会话（设备）
认证: JWT
路径参数:
  - session_id: 会话 ID（从列表页获取）
响应:
  {
    "code": 2000,
    "message": "会话已登出"
  }
```

**会话创建时机**：
- 用户登录成功后，生成 JWT Token 的同时在 `cf_user_sessions` 表插入一条记录
- `session_id` 使用 JWT 的 `jti` 声明（JWT ID）
- 每次请求更新 `last_active_at`

---

## 11. 错误码定义

HTTP 层（兼容旧表）：

| 错误码 | 类型 | 描述 |
|-------|------|------|
| 400 | invalid_request_error | 请求参数错误 |
| 401 | authentication_error | 认证失败 |
| 403 | permission_error | 权限不足 |
| 404 | not_found_error | 资源不存在 |
| 429 | rate_limit_error | 请求频率超限 **或** 平台额度用尽 |
| 500 | server_error | 服务器内部错误 |
| 503 | service_unavailable | 服务不可用 |

业务码（以 `internal/response` 为准）：

| code | 常量 | 描述 |
|------|------|------|
| 4008 | CodeAIQuotaExhausted | 上游 AI 供应商额度用尽 |
| 4010 | CodeNoActiveProvider | 未配置默认模型或 Key |
| 5005 | CodeUnauthorized | 未登录 |
| 5014 | CodeRateLimitExceeded | 每分钟请求过快 |
| 5016 | CodeUserQuotaExceeded | 本平台用户日/月额度用尽（2026-08-18 新增） |

---

**文档版本**: v1.22
**最后更新**: 2026-09-05
**维护团队**: CogniForge API 团队
