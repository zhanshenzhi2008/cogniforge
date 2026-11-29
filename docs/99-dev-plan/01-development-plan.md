# CogniForge 开发计划

## [变更记录]

| 日期 | 版本 | 变更摘要 | 负责人 |
|------|------|----------|--------|
| 2026-11-29 | v1.390 | 跨仓：工作流列表搜索与状态筛选 | orjrs |
| 2026-11-29 | v1.389 | 跨仓：画布 Delete/Backspace 删除选中节点 | orjrs |
| 2026-11-29 | v1.388 | 跨仓：小队页按协作模式筛选 | orjrs |
| 2026-11-29 | v1.387 | 跨仓：画布撤销/重做 | orjrs |
| 2026-11-29 | v1.386 | 跨仓：画布线头热区与拖线手势 | orjrs |
| 2026-11-29 | v1.385 | 跨仓：保存/试跑拦截停用小队绑定 | orjrs |
| 2026-11-29 | v1.384 | 跨仓：画布绑定停用小队时警告 | orjrs |
| 2026-11-29 | v1.383 | 跨仓：小队页搜索与启用状态筛选 | orjrs |
| 2026-11-29 | v1.382 | 跨仓：停用小队禁用预览/生成流水线 | orjrs |
| 2026-11-29 | v1.381 | 跨仓：小队页可启用/停用；清理过期「仍待」文案 | orjrs |
| 2026-11-29 | v1.380 | 跨仓：小队页可复制；编辑清理备用名单 | orjrs |
| 2026-11-29 | v1.379 | 跨仓：小队页可编辑名称/模式/成员 | orjrs |
| 2026-11-28 | v1.378 | 跨仓：画布 Team 总目标 + last_team_goal | orjrs |
| 2026-11-28 | v1.377 | 跨仓：小队预览总目标与步数/深度用量 | orjrs |
| 2026-11-28 | v1.376 | 跨仓：小队预览展示自动换人成功提示 | orjrs |
| 2026-11-28 | v1.375 | 跨仓：小队备用工人改为成员多选 | orjrs |
| 2026-11-28 | v1.374 | 跨仓：小队工人失败自动换人（默认关 + fallback） | orjrs |
| 2026-11-28 | v1.373 | 知识库 visibility=org：本站可读、仅所有者可写 | orjrs |
| 2026-11-28 | v1.372 | 条件运算符支持 {{变量}}；写 last_condition_operator | orjrs |
| 2026-11-28 | v1.371 | 跨仓：节点抽屉 last_* 一键复制 {{变量}} | orjrs |
| 2026-11-28 | v1.370 | 跨仓：节点抽屉折叠展示本节点 last_* | orjrs |
| 2026-11-28 | v1.369 | 附录 §11.1：工作流 last_* 结果变量速查 | orjrs |
| 2026-11-28 | v1.368 | 检索 search_mode 支持 {{变量}}；写 last_search_mode | orjrs |
| 2026-11-28 | v1.367 | HTTP 写入 last_http_ok（status&lt;400） | orjrs |
| 2026-11-28 | v1.366 | 代码语言支持 {{变量}}；写 last_code_language | orjrs |
| 2026-11-28 | v1.365 | 延时单位支持 {{变量}} | orjrs |
| 2026-11-28 | v1.364 | 循环 for_each 元素/下标变量名支持 {{变量}} | orjrs |
| 2026-11-28 | v1.363 | 检索 Rerank 模型 ID 支持 {{变量}}；写 last_search_rerank_provider_id | orjrs |
| 2026-11-28 | v1.362 | HTTP method 支持 {{变量}}；写 last_http_method | orjrs |
| 2026-11-28 | v1.361 | 子流程 workflow ID 支持 {{变量}}；写 last_subflow_workflow_id | orjrs |
| 2026-11-28 | v1.360 | 跨仓：修 Web prompts 回滚 E2E toast 严格模式 | orjrs |
| 2026-11-28 | v1.359 | 检索知识库 ID 支持 {{变量}}；写 last_search_kb_id | orjrs |
| 2026-11-28 | v1.358 | Team ID 支持 {{变量}}；写 last_team_id | orjrs |
| 2026-11-28 | v1.357 | Agent ID 支持 {{变量}}；写 last_agent_id | orjrs |
| 2026-11-28 | v1.356 | LLM 写入 last_llm_model/tokens/latency | orjrs |
| 2026-11-28 | v1.355 | LLM 模型名支持 {{变量}} | orjrs |
| 2026-11-28 | v1.354 | 循环 for_each 数组变量名支持 {{变量}} | orjrs |
| 2026-11-28 | v1.353 | 条件比较字段支持 {{变量}} | orjrs |
| 2026-11-28 | v1.352 | 检索混合语义权重支持 {{变量}} | orjrs |
| 2026-11-28 | v1.351 | 跨仓：CfButton tip 不再覆盖可见按钮名 | orjrs |
| 2026-11-28 | v1.350 | LLM 温度/max_tokens 支持 {{变量}} | orjrs |
| 2026-11-28 | v1.349 | 跨仓：修 Web 工作流页重复导入致 E2E 失败 | orjrs |
| 2026-11-28 | v1.348 | 检索最低分 min_score 支持 {{变量}} | orjrs |
| 2026-11-28 | v1.347 | 检索 Top-K 支持 {{变量}} | orjrs |
| 2026-11-28 | v1.346 | 继续/审批写入 last_wait_decision | orjrs |
| 2026-11-28 | v1.345 | 代码沙箱超时支持 {{变量}} | orjrs |
| 2026-11-28 | v1.344 | HTTP 超时支持 {{变量}} | orjrs |
| 2026-11-28 | v1.343 | 循环次数/最大迭代支持 {{变量}} | orjrs |
| 2026-11-28 | v1.342 | 等待超时 timeout_sec 支持 {{变量}} | orjrs |
| 2026-11-28 | v1.341 | 延时时长支持 {{变量}} | orjrs |
| 2026-11-28 | v1.340 | 跨仓：LLM/Agent/Team 标明写出 last_agent_content | orjrs |
| 2026-11-28 | v1.339 | 等待节点写入 last_wait_* 供下游引用 | orjrs |
| 2026-11-28 | v1.338 | 延时节点写入 last_delay_* 供下游引用 | orjrs |
| 2026-11-28 | v1.337 | 循环节点写入 last_loop_* 供下游引用 | orjrs |
| 2026-11-28 | v1.336 | 条件节点写入 last_condition_* 供下游引用 | orjrs |
| 2026-11-28 | v1.335 | 子流程写入 last_subflow_output；等待原因模板提示 | orjrs |
| 2026-11-28 | v1.334 | 代码节点写入 last_code_output 供下游引用 | orjrs |
| 2026-11-28 | v1.333 | 跨仓：检索抽屉标明 last_search_* 结果变量 | orjrs |
| 2026-11-27 | v1.332 | HTTP 写入 last_http_status/body 供下游引用 | orjrs |
| 2026-11-27 | v1.331 | Team 节点写入/接 last_agent_content | orjrs |
| 2026-11-27 | v1.330 | LLM 成功写入 last_agent_content 串联下游 | orjrs |
| 2026-11-27 | v1.329 | HTTP 节点可配非 2xx 失败（fail_on_error） | orjrs |
| 2026-11-27 | v1.328 | 跨仓：LLM 抽屉可配温度与 max tokens | orjrs |
| 2026-11-27 | v1.327 | 跨仓：LLM/智能体/小队提示词标明 {{变量}} | orjrs |
| 2026-11-27 | v1.326 | 循环 while 条件支持 {{变量}} | orjrs |
| 2026-11-27 | v1.325 | 跨仓：代码节点抽屉可配沙箱超时 | orjrs |
| 2026-11-27 | v1.324 | 跨仓：子流程抽屉可配入参映射 | orjrs |
| 2026-11-27 | v1.323 | 等待提示与条件比较值支持 {{变量}} | orjrs |
| 2026-11-27 | v1.322 | HTTP 节点 URL/头/体支持 {{变量}} | orjrs |
| 2026-11-27 | v1.321 | 跨仓：HTTP 节点请求头 headers | orjrs |
| 2026-11-27 | v1.320 | 跨仓：工作流节点设置总表附录 | orjrs |
| 2026-11-27 | v1.319 | 跨仓：调试输出可复制与总耗时 | orjrs |
| 2026-11-27 | v1.318 | 跨仓：子流程禁止指向自身并拦截保存 | orjrs |
| 2026-11-27 | v1.317 | 跨仓：历史试跑输入回填再跑 | orjrs |
| 2026-11-27 | v1.316 | 跨仓：时间线标注已灌入上游输出 | orjrs |
| 2026-11-27 | v1.315 | 跨仓：一键取消全部卡住试跑 | orjrs |
| 2026-11-27 | v1.314 | 从此调试可灌入上次上游输出（seed_execution_id） | orjrs |
| 2026-11-27 | v1.313 | 跨仓：新开调试/取消时清画布运行高亮 | orjrs |
| 2026-11-27 | v1.312 | 跨仓：调试时淡显指向 skipped 的连线 | orjrs |
| 2026-11-27 | v1.311 | 跨仓：画布选中节点同步时间线摘要 | orjrs |
| 2026-11-27 | v1.310 | 跨仓：调试时间线点开步骤摘要 | orjrs |
| 2026-11-27 | v1.309 | 跨仓：更早试跑可取消卡住执行 | orjrs |
| 2026-11-27 | v1.308 | 跨仓：条件真/假出口常显与连线标签 | orjrs |
| 2026-11-27 | v1.307 | 未选条件分支落 node_runs skipped（画布可淡显） | orjrs |
| 2026-11-27 | v1.306 | 引擎按条件句柄独占真/假分支（Engine 18.5） | orjrs |
| 2026-11-27 | v1.305 | 跨仓：边保存/加载保留 sourceHandle | orjrs |
| 2026-11-27 | v1.304 | 跨仓：画布未保存离开提示 | orjrs |
| 2026-11-27 | v1.303 | 跨仓：问题摘要菜单空白/Esc关闭 | orjrs |
| 2026-11-27 | v1.302 | 跨仓：小队打开流水线直达与覆盖确认 | orjrs |
| 2026-11-27 | v1.301 | 跨仓：顶栏校验芯片收成问题摘要 | orjrs |
| 2026-11-27 | v1.300 | 跨仓：画布条件分支不全醒目标记 | orjrs |
| 2026-11-27 | v1.299 | 跨仓：画布死胡同节点醒目标记 | orjrs |
| 2026-11-27 | v1.298 | 跨仓：非结束节点缺出边（死胡同）校验 | orjrs |
| 2026-11-27 | v1.297 | 跨仓：条件节点缺真/假出边校验 | orjrs |
| 2026-11-27 | v1.296 | 跨仓：开始/输入节点禁止入边 | orjrs |
| 2026-11-27 | v1.295 | 跨仓：结束/输出节点禁止出边 | orjrs |
| 2026-11-27 | v1.294 | 跨仓：多开始节点拦截与顶栏芯片 | orjrs |
| 2026-11-27 | v1.293 | 跨仓：画布不可达节点醒目标记 | orjrs |
| 2026-11-27 | v1.292 | 跨仓：顶栏未连通芯片 | orjrs |
| 2026-11-27 | v1.291 | 跨仓：孤立节点可达性校验 | orjrs |
| 2026-11-27 | v1.290 | 跨仓：缺开始节点拦截保存/试跑 | orjrs |
| 2026-11-27 | v1.289 | 跨仓：结束节点副文案与必填校验 | orjrs |
| 2026-11-27 | v1.288 | 跨仓：input/output 未设变量校验 | orjrs |
| 2026-11-27 | v1.287 | 跨仓：画布 input/output 变量副文案 | orjrs |
| 2026-11-27 | v1.286 | 跨仓：提示词变量试跑 e2e（17.18 收尾） | orjrs |
| 2026-11-27 | v1.285 | 跨仓：提示词绑定 usages e2e（17.18） | orjrs |
| 2026-11-27 | v1.284 | 跨仓：提示词从 Agent 导入 e2e（17.18） | orjrs |
| 2026-11-27 | v1.283 | 跨仓：提示词草稿发布 e2e（17.18） | orjrs |
| 2026-11-27 | v1.282 | 跨仓：Playground 插入发送确认框 | orjrs |
| 2026-11-27 | v1.281 | 跨仓：知识库弃编辑确认框 | orjrs |
| 2026-11-27 | v1.280 | 跨仓：工作室版本回滚确认框 | orjrs |
| 2026-11-27 | v1.279 | 跨仓：Playground 删对话确认框 | orjrs |
| 2026-11-27 | v1.278 | 跨仓：评估页删除改用 CfConfirmModal | orjrs |
| 2026-11-27 | v1.277 | 跨仓：Cron 六段校验与确认框 | orjrs |
| 2026-11-27 | v1.276 | 跨仓：Webhook 校验与 HTTP 超时副文案 | orjrs |
| 2026-11-27 | v1.275 | 跨仓：Playwright 默认不复用端口 | orjrs |
| 2026-11-27 | v1.274 | 跨仓：画布副文案补充流式/topK/超时 | orjrs |
| 2026-11-27 | v1.273 | 跨仓：循环节点 for_each 配置 | orjrs |
| 2026-11-27 | v1.272 | 跨仓：提示词归档/回滚 e2e（17.18 切片） | orjrs |
| 2026-11-27 | v1.271 | 跨仓：提示词版本归档/回滚发版（17.17） | orjrs |
| 2026-11-27 | v1.270 | 跨仓：开始节点画布副文案 | orjrs |
| 2026-11-27 | v1.269 | 跨仓：循环节点画布副文案 | orjrs |
| 2026-11-27 | v1.268 | 跨仓：延时/等待节点画布副文案 | orjrs |
| 2026-11-27 | v1.267 | 跨仓：节点必填绑定单测 | orjrs |
| 2026-11-27 | v1.266 | 跨仓：LLM 节点模型空态提示 | orjrs |
| 2026-11-27 | v1.265 | 跨仓：条件节点未填字段醒目标记 | orjrs |
| 2026-11-27 | v1.264 | 跨仓：代码节点未填代码醒目标记 | orjrs |
| 2026-11-27 | v1.263 | 跨仓：HTTP 节点未填 URL 醒目标记 | orjrs |
| 2026-11-27 | v1.262 | 跨仓：LLM 节点未选模型醒目标记 | orjrs |
| 2026-11-27 | v1.261 | 跨仓：提示词版本行级 diff（17.15） | orjrs |
| 2026-11-27 | v1.260 | 跨仓：提示词 Tags 编辑与筛选（17.16） | orjrs |
| 2026-11-27 | v1.259 | 跨仓：角色管理列表卡片视图 | orjrs |
| 2026-11-27 | v1.258 | 跨仓：用户管理列表卡片视图 | orjrs |
| 2026-11-27 | v1.257 | 跨仓：评估列表 CfResourceCard + 视图切换 | orjrs |
| 2026-11-27 | v1.256 | 跨仓：画布已绑定节点显示资源名 | orjrs |
| 2026-11-27 | v1.255 | 跨仓：画布顶栏未绑定数量芯片 | orjrs |
| 2026-11-27 | v1.254 | 跨仓：画布未绑定节点醒目标记 | orjrs |
| 2026-11-27 | v1.253 | 跨仓：执行/调试校验节点绑定 | orjrs |
| 2026-11-27 | v1.252 | 跨仓：保存工作流校验节点绑定 | orjrs |
| 2026-11-27 | v1.251 | 跨仓：画布检索节点知识库空态 | orjrs |
| 2026-11-27 | v1.250 | 跨仓：画布子流程节点空态 | orjrs |
| 2026-11-27 | v1.249 | 跨仓：画布 Agent 节点空态 | orjrs |
| 2026-11-27 | v1.248 | 跨仓：MCP 列表 CfResourceCard | orjrs |
| 2026-11-27 | v1.247 | 跨仓：画布多智能体节点空态与文案 | orjrs |
| 2026-11-27 | v1.246 | 跨仓：小队 max_depth/max_steps 可配 | orjrs |
| 2026-11-27 | v1.245 | 跨仓：小队 worker_retry_once 可配 | orjrs |
| 2026-11-27 | v1.244 | 跨仓：API Key 列表 CfResourceCard + 视图切换 | orjrs |
| 2026-11-27 | v1.243 | 跨仓：提示词列表 CfResourceCard + 视图切换 | orjrs |
| 2026-11-27 | v1.242 | 跨仓：工作流列表 CfResourceCard + 视图切换 | orjrs |
| 2026-11-27 | v1.241 | 跨仓：小队列表 CfResourceCard + 视图切换 | orjrs |
| 2026-11-27 | v1.240 | team 节点 delegate/handoff OnProgress 子步骤 | orjrs |
| 2026-11-27 | v1.239 | 部署文档补工作室冒烟清单 A1–A12 | orjrs |
| 2026-11-27 | v1.238 | 跨仓：工作室虚拟机/IM UI 占位 | orjrs |
| 2026-11-27 | v1.237 | 跨仓：MCP 列表 CfViewModeToggle | orjrs |
| 2026-11-27 | v1.236 | 跨仓：对话浏览器语音听写 STT | orjrs |
| 2026-11-27 | v1.235 | 跨仓：对话浏览器 TTS 朗读 | orjrs |
| 2026-11-27 | v1.234 | 跨仓：知识库列表 CfViewModeToggle | orjrs |
| 2026-11-27 | v1.233 | 跨仓：CfResourceCard 共用卡片壳 | orjrs |
| 2026-11-27 | v1.232 | 跨仓：猜你想问空态推荐 | orjrs |
| 2026-11-27 | v1.231 | 跨仓：工作室发布渠道（Web/API/嵌入） | orjrs |
| 2026-11-27 | v1.230 | Agent 配置版本历史与回滚；工作室版本侧栏 | orjrs |
| 2026-11-27 | v1.229 | 跨仓：工作室提示词 / @ 插入菜单 | orjrs |
| 2026-11-27 | v1.228 | 跨仓：工作室「了解更多」链到说明页 | orjrs |
| 2026-11-27 | v1.227 | 会话列表 agent_id 过滤；工作室对话日志入口 | orjrs |
| 2026-11-27 | v1.226 | Agent allow_attachments；工作室预览可上传附件 | orjrs |
| 2026-11-27 | v1.225 | Agent rag_kb_ids；工作室绑定知识库；对话自动 RAG | orjrs |
| 2026-11-27 | v1.224 | Agent 开场白/预设问题；跨仓工作室与 Playground | orjrs |
| 2026-11-27 | v1.223 | 跨仓：Playground 改走 useAgentChat / useChatStream | orjrs |
| 2026-11-27 | v1.222 | 跨仓：CfFieldHelp 表单帮助图标 | orjrs |
| 2026-11-27 | v1.221 | 跨仓：CfEmptyState / CfLoadingState 列表空态与加载 | orjrs |
| 2026-11-27 | v1.220 | 跨仓：列表删除确认抽成 CfConfirmModal | orjrs |
| 2026-11-27 | v1.219 | 密级强制检索写入 security_audit_logs | orjrs |
| 2026-11-27 | v1.218 | 正式 execute 路径接流式进度写入 | orjrs |
| 2026-11-27 | v1.217 | 角色/用户 clearance 变更审计 | orjrs |
| 2026-11-27 | v1.216 | 通用版隐藏密级 UI（SHOW_SECURITY_LEVEL 开关） | orjrs |
| 2026-11-27 | v1.215 | Team 并行扇出成图 layout=parallel | orjrs |
| 2026-11-27 | v1.214 | 跨仓：监控页密级审计 Tab | orjrs |
| 2026-11-27 | v1.213 | 密级变更审计表 + 管理端列表 API | orjrs |
| 2026-11-27 | v1.212 | 调试流式进度：detail.progress + 画布/侧栏 UI | orjrs |
| 2026-11-27 | v1.211 | 引擎同层并行：就绪波次 + 安全节点类型 | orjrs |
| 2026-11-27 | v1.210 | 抬密鉴权：机密/绝密需 clearance 或 admin | orjrs |
| 2026-11-27 | v1.209 | LLM 节点可选流式收集（ChatCollectStream） | orjrs |
| 2026-11-27 | v1.208 | 用户管理可覆盖 max_security_level | orjrs |
| 2026-11-27 | v1.207 | 角色 max_security_level + 检索密级开关 | orjrs |
| 2026-11-27 | v1.206 | 文档 security_level 字段 + lifecycle 可改 | orjrs |
| 2026-11-27 | v1.205 | 代码节点接 MCP 同源沙箱（python/js） | orjrs |
| 2026-11-27 | v1.204 | P3 子流程节点 MVP（subflow 同步嵌套） | orjrs |
| 2026-11-27 | v1.203 | 调度 pause/resume/run-now API + Web 按钮 | orjrs |
| 2026-11-27 | v1.202 | 检索测试 UI 接 include_drafts / ignore_validity（跨仓） | orjrs |
| 2026-11-27 | v1.201 | 知识库有效期 UI + 列表展示业务状态 | orjrs |
| 2026-11-27 | v1.200 | 文档生命周期 + 检索按发布/有效期过滤 | orjrs |
| 2026-11-27 | v1.199 | Cron 调度 API + 完成回调 webhook_url | orjrs |
| 2026-11-26 | v1.198 | 工作流简单版本回滚（workflow_versions） | orjrs |
| 2026-11-26 | v1.197 | 部署说明补工作流 W3 冒烟清单 | orjrs |
| 2026-11-26 | v1.196 | 工作流复制 API + 列表入口 | orjrs |
| 2026-11-26 | v1.195 | debug 支持从指定节点起跑（跳过祖先） | orjrs |
| 2026-11-26 | v1.194 | 审批/拒绝写入 node_runs 人工动作审计 | orjrs |
| 2026-11-26 | v1.193 | 条件/HTTP/延时/循环/代码：vueDataToConfig 对齐画布字段 | orjrs |
| 2026-11-26 | v1.192 | 修复 resume 后 end 卡住 running；跳过节点不改写历史 | orjrs |
| 2026-11-26 | v1.191 | 工作流优先级待办；画布线头拖拽连线（ProcessOn 风格）P0 | orjrs |
| 2026-11-25 | v1.190 | 代办补金融扩展：知识密级 + 角色/人员最高可访问密级 | orjrs |
| 2026-11-25 | v1.189 | 知识状态约定：草稿 / 审核 / 发布 / 废止 | orjrs |
| 2026-11-25 | v1.188 | 代办：知识文档生效/失效时间 + 检索按状态与有效期过滤 | orjrs |
| 2026-11-24 | v1.187 | 开始节点支持入参变量定义；缺省补默认、必填校验 | orjrs |
| 2026-11-24 | v1.186 | search 节点支持覆盖检索方式/Rerank/混合权重；库默认可只读展示 | orjrs |
| 2026-11-24 | v1.185 | 工作流调试 UX 设计：试跑层级 / 默认最近一次 / backlog | orjrs |
| 2026-11-24 | v1.184 | 工作流 search 节点：知识库检索执行器 | orjrs |
| 2026-11-24 | v1.183 | Pipeline 一键成图 expand-pipeline；跨仓小队页入口 | orjrs |
| 2026-11-23 | v1.182 | POST /teams/:id/run + 工作流 team 节点；跨仓画布绑定 | orjrs |
| 2026-11-23 | v1.181 | §12 跟拍：软失败/team_id 落库/Redis run_state；跨仓 Web 续聊 | orjrs |
| 2026-11-23 | v1.180 | 阶段十九 M2：/teams/:id/chat + delegate/handoff | orjrs |
| 2026-11-23 | v1.179 | 阶段十九 M1 起步：agent_teams + /teams CRUD + RunState | orjrs |
| 2026-11-23 | v1.178 | 多 Agent 框架设计草案（阶段十九 M0，仅文档） | orjrs |
| 2026-11-23 | v1.177 | Web：工作室构建对话固化提示词+工具（跨仓） | orjrs |
| 2026-11-20 | v1.176 | Web：共用 CfChatPanel + 重复代码 backlog（跨仓） | orjrs |
| 2026-11-20 | v1.175 | 智能体工作室未做能力列入后续 TODO（跨仓） | orjrs |
| 2026-11-20 | v1.174 | Web：智能体工作室 + 卡片列表切换（跨仓） | orjrs |
| 2026-11-20 | v1.173 | Web：新建智能体改为 `/agents/new` 页面（跨仓） | orjrs |
| 2026-11-18 | v1.172 | workflow→app；prompt→capability；gateway RBAC 委托 governance | orjrs |
| 2026-11-18 | v1.171 | governance/token HTTP 迁入 app，策略实现留原层 | orjrs |
| 2026-11-18 | v1.170 | e2e 路径对齐分层；Go 全测 + Web Playwright 12 通过；准备合 main | orjrs |
| 2026-11-18 | v1.169 | capability CRUD HTTP 迁入 app；单测全绿 | orjrs |
| 2026-11-18 | v1.168 | chat/agent HTTP 迁入 app；执行核留 runtime | orjrs |
| 2026-11-18 | v1.167 | 锁定 provider/memory 留 capability；context 由 runtime 组装 | orjrs |
| 2026-11-17 | v1.166 | develop：gateway 层（JWT/CORS/RBAC 门禁/HTTP 限流）；配额实现仍在 governance | orjrs |
| 2026-11-17 | v1.165 | develop：runtime/app 迁入；infra 收 middleware/config 等 | orjrs |
| 2026-11-17 | v1.164 | develop：governance（含 eval）+ orchestration + shared | orjrs |
| 2026-11-17 | v1.163 | develop：capability 包迁入（provider/memory/mcp/knowledge…） | orjrs |
| 2026-11-19 | v1.164 | Rerank 可选已配置 rerank 模型（跨仓 Web） | orjrs |
| 2026-11-19 | v1.163 | 知识库：分模式 TopK/阈值 + 混合权重（跨仓 Web） | orjrs |
| 2026-11-17 | v1.162 | develop 启动单体分层：infra 物理迁入；release-20261117 备份 | orjrs |
| 2026-11-16 | v1.161 | 网页抓取接 Jina/Firecrawl；Key 进模型页 web_fetch（跨仓） | orjrs |
| 2026-11-16 | v1.160 | 知识库上传三步：text/url 入库 + Web 数据源向导（跨仓） | orjrs |
| 2026-11-16 | v1.159 | Web：上传弹窗操作进页脚分层（跨仓） | orjrs |
| 2026-11-16 | v1.157 | Web：检索测试可切换检索方式（跨仓） | orjrs |
| 2026-11-16 | v1.156 | 知识库设置改为检索方式 + Rerank；Web 第三标签（跨仓） | orjrs |
| 2026-11-16 | v1.155 | Web：知识库文档改独立页，上传进大弹窗（跨仓） | orjrs |
| 2026-11-16 | v1.154 | Web：「设置默认」挪到标签栏右侧（跨仓） | orjrs |
| 2026-11-16 | v1.153 | Web：上传改成可点步骤条（跨仓） | orjrs |
| 2026-11-16 | v1.152 | Web：上传第二步「返回」靠左（跨仓） | orjrs |
| 2026-11-16 | v1.151 | Web：预览分块超限在步骤内说明；Nginx 上传体改为 60MB（跨仓） | orjrs |
| 2026-11-16 | v1.150 | Web：文档抽屉上传区常驻，标题栏收矮（跨仓） | orjrs |
| 2026-11-16 | v1.149 | Web：文档列表分页，上传改分步面板，默认设置改弹窗（跨仓） | orjrs |
| 2026-11-16 | v1.148 | 知识库文件目录改用用户名；新建用户名保持全局唯一 | orjrs |
| 2026-11-16 | v1.147 | Web：知识库列表关键字搜索（跨仓） | orjrs |
| 2026-11-16 | v1.146 | 知识库文件目录改用库名，检索 ID 不变 | orjrs |
| 2026-11-16 | v1.145 | Web：知识库去掉目录分组，只按库名展示（跨仓） | orjrs |
| 2026-11-16 | v1.144 | Web：向量模型创建后锁定；目录新建项分层（跨仓） | orjrs |
| 2026-11-15 | v1.143 | Web：知识库文档预览工具栏加最大化（跨仓） | orjrs |
| 2026-11-15 | v1.142 | Web：知识库检索测试改多行问句框（跨仓） | orjrs |
| 2026-11-15 | v1.141 | Web：知识库分段/检索字段帮助图标悬浮说明（跨仓） | orjrs |
| 2026-11-15 | v1.140 | 模型供应商 Scope + 权限一期（跨仓 Web） | orjrs |
| 2026-11-15 | v1.139 | 弹窗 Select 可下拉；PDF 预览路径/空文提示（跨仓） | orjrs |
| 2026-11-15 | v1.138 | Web：知识库弹窗取消去 X 图标（跨仓） | orjrs |
| 2026-11-15 | v1.136 | Web：卡片操作悬停显示；删除须确认（跨仓） | orjrs |
| 2026-11-15 | v1.135 | Web：知识库卡片改为图标操作按钮（跨仓） | orjrs |
| 2026-11-15 | v1.134 | Web：CfModal 内 Select 下拉抬层（跨仓） | orjrs |
| 2026-11-15 | v1.133 | 知识库文档预览/编辑双模式 + PUT content（跨仓 Web） | orjrs |
| 2026-11-15 | v1.132 | 阶段3：知识库设置页默认分段/检索 + 权限占位（跨仓 Web） | orjrs |
| 2026-11-15 | v1.131 | 阶段2：检索 Top-K/最低分用库默认 + 检索测试可调（跨仓 Web） | orjrs |
| 2026-11-15 | v1.130 | 阶段1：上传分段配置 + 分块预览（跨仓 AI/Go/Web） | orjrs |
| 2026-11-15 | v1.129 | Web：CfModal 叠在知识库抽屉上可点击上传（跨仓） | orjrs |
| 2026-11-15 | v1.128 | 知识库目录：下拉选择 +「+」新建（跨仓 Web） | orjrs |
| 2026-11-15 | v1.127 | 知识库：点文档预览 + 抽屉列表/预览分栏（跨仓 Web） | orjrs |
| 2026-11-15 | v1.126 | 客服场景验收：KB 解析、ORD 对话、退款工作流、评估 6/6（跨仓） | orjrs |
| 2026-11-15 | v1.125 | AI：pgvector 回滚/维度重建；生产启用智谱向量默认（跨仓） | orjrs |
| 2026-11-15 | v1.124 | AI：上传路径对齐 + local embedder 缺包回退 Go（跨仓） | orjrs |
| 2026-11-15 | v1.123 | 客服政策知识库已建；AI pgvector 密码特殊字符连库失败（跨仓） | orjrs |
| 2026-11-14 | v1.122 | 修 Agent 对话「查询 Agent 失败」：匿名 struct 推错表名 | orjrs |
| 2026-11-13 | v1.121 | 修工作流执行空 500：generateID 溢出 panic；LLM 仅 system 时兜底 user | orjrs |
| 2026-11-11 | v1.120 | 前端 SSE 共用读取与断线提示（跨仓 Web） | orjrs |
| 2026-11-09 | v1.119 | 评估页聊天模型改为下拉（跨仓 Web） | orjrs |
| 2026-11-08 | v1.118 | 卡片小字跟厂商；误标 OpenAI 按地址改正 | orjrs |
| 2026-11-08 | v1.117 | 模型页：快捷模板不锁死；Update 可改 provider | orjrs |
| 2026-11-08 | v1.116 | 模型广场：智谱 BigModel（免费 Flash 优先） | orjrs |
| 2026-11-07 | v1.115 | 17.14：Agent 对话可传 variables（跨仓） | orjrs |
| 2026-11-07 | v1.114 | Web Agent：构成一览 + 新建三段分组（跨仓） | orjrs |
| 2026-11-06 | v1.113 | 17.11：从 Skill 导入提示词 | orjrs |
| 2026-10-26 | v1.112 | 阶段十八 W3：审批/超时扫描/resume 锁/幂等键 | orjrs |
| 2026-10-26 | v1.111 | 阶段十八 W2：wait + checkpoint + resume/cancel | orjrs |
| 2026-10-26 | v1.110 | 阶段十八 W1：node_runs + current_node + 画布高亮 | orjrs |
| 2026-10-26 | v1.109 | 阶段十八 W0：工作流 LLM/Agent 节点接真实 Chat | orjrs |
| 2026-10-26 | v1.108 | 阶段十八立项：工作流真实 AI 节点 + Checkpoint（W0–W3） | orjrs |
| 2026-10-24 | v1.107 | P1：提示词试跑 / 评估变量表单 / 顶栏邮箱 | orjrs |
| 2026-10-18 | v1.106 | Web：共用 CfModal（拖动/缩放/最大化） | orjrs |
| 2026-10-18 | v1.105 | CD：关 provenance/sbom + 部署禁 prune（修并行 pull 失败） | orjrs |
| 2026-10-18 | v1.104 | MCP UI：卡片/筛选/开关/刷新工具（业界对标） | orjrs |
| 2026-10-18 | v1.103 | MCP Streamable HTTP（tools/list + tools/call） | orjrs |
| 2026-10-18 | v1.102 | MCP：内置工具明细 UI；飞书配置路径说明 | orjrs |
| 2026-10-17 | v1.101 | 评估模块对照公开业务标准审计 | orjrs |
| 2026-10-17 | v1.100 | 提示词来源字段；同 Agent 再导入发新版 | orjrs |
| 2026-10-17 | v1.99 | 提示词：无编码、同用户 name 唯一 | orjrs |
| 2026-10-17 | v1.98 | 用户名格式：无空格，2–20，字母数字_-/中文 | orjrs |
| 2026-10-17 | v1.97 | 补 scripts/purge-seed-admin.sh 清理种子账号 | orjrs |
| 2026-10-17 | v1.96 | 用户名全局唯一；停种/清掉 admin@cogniforge.local | orjrs |
| 2026-10-17 | v1.95 | 阶段十七任务表对齐：已完成工业项 + 剩余 backlog | orjrs |
| 2026-10-17 | v1.94 | 提示词工业闭环：发布态/变量/Agent 绑定/导入/评估代入 | orjrs |
| 2026-10-17 | v1.93 | 提示词：删版本/设当前/双版对比/{{var}} 预览 | orjrs |
| 2026-10-17 | v1.92 | Go 监听端口改名 COGNIFORGE_PORT（兼容旧 PORT） | orjrs |
| 2026-10-17 | v1.91 | compose 去掉写死 environment；COGNIFORGE_API_URL / RAG_PYTHON_URL 走 .env | orjrs |
| 2026-10-17 | v1.90 | 修 web_search：Tavily keyless 非 200 返回 (nil,nil) 导致对话 500 | orjrs |
| 2026-10-17 | v1.89 | 架构：LLM 传输层 Completions/Responses 可切换设计 | orjrs |
| 2026-10-17 | v1.88 | CD 改 workflow_run：等 CI 成功再部署（方案 B） | orjrs |
| 2026-10-16 | v1.87 | 修 cogniforge-ai Docker：按 pyproject 装依赖（hatch/README） | orjrs |
| 2026-10-16 | v1.86 | GHCR 镜像扁平化（与仓名对齐，同 ai-job-hunter） | orjrs |
| 2026-10-16 | v1.85 | CD 登录 GHCR 改用 GITHUB_TOKEN（修 denied） | orjrs |
| 2026-10-15 | v1.84 | 16.5：llm_judge 裁判 0–1 分 + 失败降级 skip | orjrs |
| 2026-10-15 | v1.83 | 16.4.2：评估 target=agent 注入 MCP 并 ChatWithTools | orjrs |
| 2026-10-15 | v1.82 | 阶段十七：提示词工程 CRUD + /prompts；评估 target=prompt / system_prompt | orjrs |
| 2026-10-15 | v1.81 | 评估模块单测+e2e 全绿；JSONB Valuer；Run 支持选 agent | orjrs |
| 2026-10-15 | v1.80 | 阶段十六立项并落地骨架：设计评估体系（Suite/Case/Run + 前端 /evals） | orjrs |
| 2026-10-15 | v1.79 | code_execute/web_search 文档纠偏 + 部署开关说明 | orjrs |
| 2026-10-15 | v1.78 | InjectMCPTools 单测 + 技术架构文档补 MCP 注入说明 | orjrs |
| 2026-10-15 | v1.77 | Playground 可选 mcp_servers + 注入 MCP Registry（修复从未 SetMCPRegistry） | orjrs |
| 2026-10-15 | v1.76 | 修复 Agent 流式跳过 MCP 工具循环（查天气等实时问答失效） | orjrs |
| 2026-10-12 | v1.75 | 排队消息支持 attachments（入队/出队/编辑/持久化） | orjrs |
| 2026-10-12 | v1.74 | Agent 对话接入 RAG 注入（与 Playground stream 共用 InjectRAGSystemIfNeeded） | orjrs |
| 2026-10-11 | v1.73 | 阶段十三收官：13.6 端到端链路单测（附件→检索→注入 + 降级） | orjrs |
| 2026-10-11 | v1.72 | 阶段十五 15.5：code_execute 本地子进程沙箱（python/node/go，超时截断） | orjrs |
| 2026-10-11 | v1.71 | 阶段十三 13.5：RAG_TOP_K / MIN_SCORE 配置 + 请求体/前端参数覆盖 | orjrs |
| 2026-10-11 | v1.70 | 阶段十三 13.3：Playground 发送框文件上传（KB upload + attachments[]） | orjrs |
| 2026-10-11 | v1.69 | 阶段十三 13.2：ChatStream RAG Top-K 检索 + System Prompt 注入（失败降级） | orjrs |
| 2026-10-11 | v1.68 | 阶段十三 13.1 完成：Attachments DTO + 会话 rag_knowledge_base_ids | orjrs |
| 2026-09-05 | v1.67 | 阶段十三立项：RAG 文件注入详细设计 + 开工门槛验收 | orjrs |
| 2026-09-04 | v1.64 | 阶段十五立项：MCP + SKILL（设计文档 + 排期） | orjrs |
| 2026-09-04 | v1.63 | 文档同步：阶段一～八代码已落地，补全进度（认证/监控/工作流等） | orjrs |
| 2026-09-02 | v1.62 | 阶段十四全部代码完成：14.2 memory_turns前端+请求体；14.3 滚动摘要（Python+Go）；14.4 长期记忆检索注入；14.5 记忆CRUD API | orjrs |
| 2026-08-27 | v1.57 | 阶段十四立项：Chat 短期/长期记忆（方案先行） | orjrs |
| 2026-08-25 | v1.56 | 模型页：对话/向量用途分开，知识库走向量默认 | orjrs |
| 2026-08-22 | v1.55 | 修复 RAG 分块 overlap 死循环（613 字被切成 10 万块） | orjrs |
| 2026-08-22 | v1.54 | 顶栏：控制台 对话 智能体 工作流 知识库 配置；用量/监控进头像 | orjrs |
| 2026-08-22 | v1.53 | 阶段十三排期：Playground 通用文件，等 RAG 稳后再做 | orjrs |
| 2026-08-22 | v1.52 | 发送框支持访达复制图片粘贴 | orjrs |
| 2026-08-22 | v1.51 | 排队编辑改到发送框；行上「编辑中 ×」取消 | orjrs |
| 2026-08-21 | v1.50 | Playground 排队 + 插入硬截断（方案 A） | orjrs |
| 2026-08-21 | v1.49 | Playground 历史对话按标题搜索 | orjrs |
| 2026-08-21 | v1.48 | Playground 上传/粘贴发图（多模态 vision） | orjrs |
| 2026-08-21 | v1.47 | Playground 聊天支持图片展示（Markdown / 链接） | orjrs |
| 2026-08-21 | v1.46 | Playground 历史对话置顶（pinned） | orjrs |
| 2026-08-20 | v1.45 | 忘记密码改默认 QQ SMTP（无需自有域名） | orjrs |
| 2026-08-20 | v1.44 | Resend 邮件重置密码（forgot/reset API + 前端页） | orjrs |
| 2026-08-20 | v1.43 | 忘记密码：登录入口 + 管理员重置临时密码 | orjrs |
| 2026-08-19 | v1.42 | 全屏径向渐变背景，内容居中，卡片融入氛围 | orjrs |
| 2026-08-19 | v1.41 | ~~控制台铺满窗口~~（同日改为渐变居中） | orjrs |
| 2026-08-19 | v1.40 | Usage 空数据进度条不再滚动 | orjrs |
| 2026-08-19 | v1.39 | 会话页改走 useApi，避免加载卡死；细权限码/自定义角色后期再排 | orjrs |
| 2026-08-19 | v1.38 | 修复改密码未带 JWT；补 password 单测与 e2e | orjrs |
| 2026-08-19 | v1.37 | 按钮实心色 + Playwright e2e（登录/发送/额度用尽） | orjrs |
| 2026-08-18 | v1.36 | 阶段十二落地：Playground 配额闸门 + 用量页 | orjrs |
| 2026-08-18 | v1.35 | 阶段十二：Playground 配额 + 用量图表（设计先行） | orjrs |
| 2026-08-16 | v1.34 | 未配置默认模型/Key 时对话返回友好提示，不再 mock | orjrs |
| 2026-08-16 | v1.33 | 前端 Docker 钉 pnpm@9，避免 ERR_PNPM_IGNORED_BUILDS | orjrs |
| 2026-08-16 | v1.32 | CORS 测试对齐 X-Trace-ID 暴露头 | orjrs |
| 2026-08-16 | v1.31 | 前端 Node 基线改为 22（CI / Dockerfile） | orjrs |
| 2026-08-16 | v1.30 | DeepSeek 下拉增加 V4，保留 chat/reasoner；不删旧选项 | orjrs |
| 2026-08-16 | v1.29 | Playground 历史对话（chat_conversations）+ 参数改到右上角滑层 | orjrs |
| 2026-08-15 | v1.28 | 模型配置本地+Redis 两级缓存（rev 校验） | orjrs |
| 2026-08-15 | v1.27 | Python LLM/embedding 回调 Go，模型配置只保留 ai_providers 一套 | orjrs |
| 2026-08-15 | v1.26 | ~~cogniforge-ai 与 Go 共用 ai_providers 调模型~~（同日改为回调 Go） | orjrs |
| 2026-08-15 | v1.25 | 模型列表/默认模型改读 ai_providers；移除 AI_* 环境变量 | orjrs |
| 2026-08-15 | v1.24 | P7：各模块统一 editorial 页面壳（cf-page / 标题英文 / 面板表格） | orjrs |
| 2026-08-15 | v1.23 | Dashboard 命名 + 导航英文短标签；登录/Play 向示意稿靠拢 | orjrs |
| 2026-08-13 | v1.22 | P6：手机导航/Playground 参数滑层/工作流桌面提示；阶段十一主路径完成 | orjrs |
| 2026-08-13 | v1.21 | P4 Workflows 壳层 Nuxt UI + P5 移除 naive-ui/element-plus；loop 可停 | orjrs |
| 2026-08-12 | v1.20 | P3 完成：Playground UChat + Settings 四主题切换已提交；loop 续推 P4 Workflows→P5 卸 naive | orjrs |
| 2026-08-12 | v1.19 | P3：Playground 迁 Nuxt UI UChat*（助手左/用户右）+ mapToUIMessage 适配层；API 不变 | orjrs |
| 2026-08-12 | v1.18 | P2：Agents/Keys 换皮完成；loop 续推 Models→其余页→最终移除 Naive | orjrs |
| 2026-08-12 | v1.18 | P2 列表页全部迁完并分阶段 git commit；loop 续推 P3 Playground/Settings，最终卸 naive-ui | orjrs |
| 2026-08-12 | v1.17 | P2 控制台首页换皮完成；loop 续推 Agents/Models/Keys | orjrs |
| 2026-08-12 | v1.16 | P1 完成：登录/注册 Nuxt UI 换皮；动态 loop 推进 P2 控制台 | orjrs |
| 2026-08-12 | v1.15 | P0 完成：Nuxt4 + Nuxt UI4 + 四主题 + Header 壳；下一步 P1 登录换皮 | orjrs |
| 2026-08-12 | v1.14 | 阶段十一排期细化（P0–P6）；启动 P0：Nuxt UI + 四主题 + Header 壳 | orjrs |
| 2026-08-12 | v1.13 | 确认四套 UI 主题全部采纳，默认 Aurora；可进入 Phase 0 基建 | orjrs |
| 2026-08-12 | v1.12 | 视觉主题可切换：Aurora（默认）/ Ink Night / Citrus / Glass，背景更绚丽 | orjrs |
| 2026-08-12 | v1.11 | 导航 IA 冻结：现网 8 个主模块 + 用户菜单/权限全部保留，仅换 Nuxt UI 壳 | orjrs |
| 2026-08-12 | v1.10 | Playground Chat：助手左/用户右；锁定 Nuxt UI AI Chat 组件（设计文档 v1.5） | orjrs |
| 2026-08-12 | v1.9 | UI 组件混用：Nuxt UI（Chat/Table/Upload等）+ shadcn（品牌壳/基础件）；见设计文档 v1.3 | orjrs |
| 2026-08-12 | v1.8 | UI 重设计补充响应式：Web 桌面优先验收，手机兼容不阻塞主路径 | orjrs |
| 2026-08-12 | v1.7 | 前端 UI 重设计立项：Nuxt3 + Tailwind4 + shadcn-vue；保留 Vue Flow；接口/CI 不变（见 `docs/05-frontend/03-ui-redesign-shadcn.md`） | orjrs |
| 2026-08-12 | v1.6 | 控制台首页栅格对齐：内容宽与顶栏一致、24 栅格等分统计卡 | orjrs |
| 2026-08-12 | v1.5 | 修复前端 API 基址写死 localhost，生产改为同源 /api/v1 | orjrs |
| 2026-08-12 | v1.4 | 控制台首页布局优化（欢迎语、等宽统计卡、快速开始列表、空状态引导） | orjrs |
| 2026-04-11 | v1.2 | 阶段八监控中心完成（请求日志中间件、日志列表 API、用量统计 API、监控仪表板页面） | orjrs |
| 2026-04-17 | v1.3 | 阶段九用户管理与个人设置完成（用户CRUD、个人设置、会话管理、RBAC权限系统） | orjrs |
> 注：任务状态变更直接在下方任务表格中更新即可，无需额外记录。

## [变更] 密级强制检索审计（2026-11-27）

- **原因**：金融扩展；敏感检索要可追溯
- **落地**：`KB_ENFORCE_SECURITY_LEVEL` 开启时写 `kb_secured_search`（kept/dropped/clearance）
- **API**：v1.94

## [变更] 正式 execute 流式进度（2026-11-27）

- **原因**：仅 debug 有 OnProgress，正式运行画布刷不到
- **落地**：`ExecuteAsync` 挂 OnProgress/OnNodeStart；共用 `PatchNodeRunProgress`
- **API**：v1.93

## [变更] 角色/用户 clearance 审计（2026-11-27）

- **原因**：金融扩展；人侧 clearance 变更也要可追溯
- **落地**：`shared/secaudit`；用户/角色改 `max_security_level` 写审计；监控表展示动作类型
- **API**：v1.92

## [变更] 跨仓 CfConfirmModal（2026-11-27）

- **原因**：列表删除确认重复；前端组件去重 backlog
- **落地**：Web `CfConfirmModal`；主仓前端设计 v1.99 记组件；待办勾选完成
- **Web**：开发计划 v1.130

## [变更] 跨仓 CfEmptyState / CfLoadingState（2026-11-27）

- **原因**：列表空态/加载态重复；前端组件去重 backlog
- **落地**：Web 两组件接主要列表；主仓前端设计 v1.100；待办勾选
- **Web**：开发计划 v1.131

## [变更] 跨仓 CfFieldHelp（2026-11-27）

- **原因**：表单旁帮助图标重复；前端组件去重 backlog
- **落地**：Web `CfFieldHelp`；知识库详情检索/分段标签旁；主仓前端设计 v1.101
- **Web**：开发计划 v1.132

## [变更] 跨仓 Playground 共用聊天 composable（2026-11-27）

- **原因**：Playground 内联 Agent/模型 SSE；去重 backlog
- **落地**：有 Agent → `useAgentChat`；无 Agent → `useChatStream`；主仓前端设计 v1.102
- **Web**：开发计划 v1.133

## [变更] Agent 开场白与预设问题（2026-11-27）

- **原因**：工作室 backlog；首屏欢迎与一点即发
- **落地**：`agents.opening_message` / `suggested_prompts`；工作室可配；预览/Playground 空态展示
- **API / DB**：v1.95 / v1.40；Web 开发计划 v1.134

## [变更] Agent 绑定知识库（2026-11-27）

- **原因**：工作室 backlog；对话自动检索绑定库
- **落地**：`agents.rag_kb_ids`；工作室多选；`/agents/:id/chat` 合并 RAG
- **API / DB**：v1.96 / v1.41；Web 开发计划 v1.135

## [变更] Agent 预览附件上传（2026-11-27）

- **原因**：工作室 backlog；对齐 Playground 附件
- **落地**：`allow_attachments`；预览上传；Playground 按开关显示文件钮
- **API / DB**：v1.97 / v1.42；Web 开发计划 v1.136

## [变更] 工作室对话日志（2026-11-27）

- **原因**：工作室 backlog；只读查看该 Agent 对话历史
- **落地**：`GET /conversations?agent_id=`；顶栏侧栏；跳转 Playground
- **API**：v1.98；Web 开发计划 v1.137

## [变更] 工作室「了解更多」说明页（2026-11-27）

- **原因**：构建/预览 tip「了解更多」无跳转
- **落地**：跨仓 `/help/agent-studio`；构建与预览均链到该页
- **Web**：开发计划 v1.138；前端设计 v1.107

## [变更] 工作室提示词 / @ 插入（2026-11-27）

- **原因**：工作室 backlog；系统提示编辑增强
- **落地**：跨仓 `/`→`{{var}}`；`@`→绑定技能/工具/知识库并插入可读标注
- **Web**：开发计划 v1.139；前端设计 v1.108

## [变更] Agent 配置版本历史（2026-11-27）

- **原因**：工作室 backlog；对齐工作流简单回滚
- **落地**：`agent_versions`；保存变更前快照；`GET/POST .../versions`；工作室顶栏版本侧栏
- **API / DB**：v1.99 / v1.43；Web 开发计划 v1.140；前端设计 v1.109

## [变更] 工作室发布渠道（2026-11-27）

- **原因**：中期 backlog；先给可复制接入，不做公开免登/IM
- **落地**：跨仓顶栏「发布」：网页链接、API curl、iframe；IM 仍待
- **Web**：开发计划 v1.141；前端设计 v1.110

## [变更] 猜你想问（2026-11-27）

- **原因**：中期 backlog；与预设合并
- **落地**：跨仓启发式推荐；空态展示；工作室可一键写入 `suggested_prompts`
- **Web**：开发计划 v1.142；前端设计 v1.111

## [变更] CfResourceCard 共用卡片壳（2026-11-27）

- **原因**：跨模块去重
- **落地**：跨仓 `CfResourceCard`；agents/knowledge 列表接入
- **Web**：开发计划 v1.143；前端设计 v1.112

## [变更] 知识库列表视图切换（2026-11-27）

- **原因**：跨模块去重
- **落地**：跨仓知识库页 `CfViewModeToggle` 卡片/表格
- **Web**：开发计划 v1.144；前端设计 v1.113

## [变更] 浏览器朗读助手回复（2026-11-27）

- **原因**：远期 backlog；先浏览器 TTS
- **落地**：跨仓 `CfChatPanel` 助手消息朗读；`speechSynthesis`
- **Web**：开发计划 v1.145；前端设计 v1.114

## [变更] 浏览器语音听写（2026-11-27）

- **原因**：远期 backlog；先浏览器 SpeechRecognition
- **落地**：跨仓输入栏麦克风听写；需权限；Chrome 等支持较好
- **Web**：开发计划 v1.146；前端设计 v1.115

## [变更] MCP 列表视图切换（2026-11-27）

- **原因**：跨模块去重
- **落地**：跨仓 MCP 页 `CfViewModeToggle` 卡片/表格
- **Web**：开发计划 v1.147；前端设计 v1.116

## [变更] 工作室虚拟机/IM 占位（2026-11-27）

- **原因**：远期能力未落地，先给可见占位避免误解
- **落地**：跨仓发布侧栏 + 左侧虚拟机禁用开关
- **Web**：开发计划 v1.148；前端设计 v1.117

## [变更] 工作室部署冒烟清单（2026-11-27）

- **原因**：工作室能力已合入，待 CD 后人工验收
- **落地**：`docs/06-devops/01-deployment.md` A1–A12；工作流 W3 清单仍保留
- **状态**：⬜ 待线上勾选
- **Web**：开发计划 v1.149

## [变更] 工作流列表搜索与状态筛选（2026-11-29）

- **原因**：列表变长后难找；对齐小队页工具栏
- **落地**：跨仓搜索名称/描述 + 草稿/已发布/归档筛选
- **Web**：开发计划 v1.299；前端设计 v1.259

## [变更] 画布 Delete/Backspace 删除选中节点（2026-11-29）

- **原因**：快捷键只删得掉边，删不掉节点（变更处理器漏了 remove）
- **落地**：跨仓应用节点 remove + 清连线；进撤销栈
- **Web**：开发计划 v1.298；前端设计 v1.258

## [变更] 小队页按协作模式筛选（2026-11-29）

- **原因**：仅有启用状态筛选，三种协作模式仍混排
- **落地**：跨仓工具栏模式筛选（主管/流水线/交接棒）
- **Web**：开发计划 v1.297；前端设计 v1.257

## [变更] 画布撤销/重做（2026-11-29）

- **原因**：误操作无法回退
- **落地**：跨仓顶栏 + 快捷键；历史栈 composable
- **Web**：开发计划 v1.296；前端设计 v1.256

## [变更] 画布线头热区与拖线手势（2026-11-29）

- **原因**：线头难抓；点击连线抢开抽屉
- **落地**：跨仓扩大热区/吸附；关掉 connect-on-click
- **Web**：开发计划 v1.295；前端设计 v1.255

## [变更] 保存/试跑拦截停用小队（2026-11-29）

- **原因**：仅抽屉警告不够
- **落地**：跨仓顶栏芯片 + 保存/试跑拦截
- **Web**：开发计划 v1.294；前端设计 v1.254

## [变更] 画布绑定停用小队警告（2026-11-29）

- **原因**：旧图可绑停用小队，运行才失败
- **落地**：跨仓抽屉黄字警告 + 去启用链接
- **Web**：开发计划 v1.293；前端设计 v1.253

## [变更] 小队页搜索与状态筛选（2026-11-29）

- **原因**：小队增多后难找；启用/停用混排
- **落地**：跨仓搜索名称/描述 + 全部/仅启用/仅停用
- **Web**：开发计划 v1.292；前端设计 v1.252

## [变更] 停用小队禁用预览/成图（2026-11-29）

- **原因**：停用后前端仍可点预览/成图
- **落地**：跨仓禁用预览/生成/重生成（已绑定可打开）；toast 兜底
- **Web**：开发计划 v1.291；前端设计 v1.251

## [变更] 小队页启用/停用（2026-11-29）

- **原因**：后端已拒跑非 active；列表无开关；设计文档残留「画布仍待」
- **落地**：跨仓启用/停用；多 Agent 设计清理过期「仍待」
- **Web**：开发计划 v1.290；前端设计 v1.250

## [变更] 小队页复制 + 编辑清理备用名单（2026-11-29）

- **原因**：对齐工作流复制；改工人后 fallback 可能残留
- **落地**：跨仓复制小队（不绑原流水线）；编辑时过滤备用工人
- **Web**：开发计划 v1.289；前端设计 v1.249

## [变更] 小队页编辑基本信息（2026-11-29）

- **原因**：创建后只能改限额
- **落地**：跨仓「编辑」弹窗改名称/模式/主管/工人/描述
- **Web**：开发计划 v1.288；前端设计 v1.248

## [变更] 画布 Team 总目标 / last_team_goal（2026-11-28）

- **原因**：引擎已读 `goal`，抽屉未配；下游缺结果变量
- **落地**：跨仓抽屉可填；有值写 `last_team_goal`；§11.1
- **含代码**：`engine/nodes/team.go`；Web `workflows/[id].vue`；前端设计 v1.247
- **Web**：开发计划 v1.287

## [变更] 小队预览总目标与用量（2026-11-28）

- **原因**：预览未传 goal；限额用量不可见
- **落地**：跨仓预览可填总目标；展示步数/深度
- **Web**：开发计划 v1.286；前端设计 v1.246

## [变更] 小队预览自动换人成功提示（2026-11-28）

- **原因**：换人成功对用户不可见
- **落地**：跨仓预览蓝字 + toast；解析 run_state 换人标记；角色显示名称
- **Web**：开发计划 v1.285；前端设计 v1.245

## [变更] 小队备用工人成员多选（2026-11-28）

- **原因**：手填 ID 易错；备用须为工人成员
- **落地**：跨仓开启自动换人后从成员多选；保存过滤非成员
- **Web**：开发计划 v1.284；前端设计 v1.244

## [变更] 小队工人失败自动换人（2026-11-28）

- **原因**：§12.4 自动换人此前未落地；仅有同人重试
- **落地**：`worker_auto_handoff` + `worker_fallback_agent_ids`；重试后按名单换人；Web 新建/限额可配；徽章
- **含代码**：`team/chat.go`、`model/team.go`；跨仓 `pages/teams`；API v1.108；设计 v0.16；DB v1.45
- **Web**：开发计划 v1.283；前端设计 v1.243

## [变更] team 节点子步骤进度（2026-11-27）

- **原因**：画布 team 执行中间委派/交接对用户不可见
- **落地**：`ChatDeps.OnProgress` → `node_runs.detail.progress`；开始/委派/重试/失败/交接/完成
- **未做**：~~自动换人（设计默认关）~~（2026-11-28 已做）
- **含代码**：`team/chat.go`、`nodes/team.go`；API v1.100；多 Agent 设计 v0.11

## [变更] 小队列表卡片壳（2026-11-27）

- **原因**：前端去重；小队页对齐 agents/knowledge
- **落地**：跨仓 `CfResourceCard` + `CfViewModeToggle`
- **Web**：开发计划 v1.150；前端设计 v1.118

## [变更] 工作流列表卡片壳（2026-11-27）

- **原因**：前端去重；工作流页原先仅表格
- **落地**：跨仓默认卡片 + `cf-workflows-view` 切换
- **Web**：开发计划 v1.151；前端设计 v1.119

## [变更] 提示词列表卡片壳（2026-11-27）

- **原因**：前端去重；提示词页原先仅表格
- **落地**：跨仓默认卡片 + `cf-prompts-view` 切换
- **Web**：开发计划 v1.152；前端设计 v1.120

## [变更] API Key 列表卡片壳（2026-11-27）

- **原因**：前端去重；Keys 页原先仅表格
- **落地**：跨仓默认卡片 + `cf-keys-view` 切换
- **Web**：开发计划 v1.153；前端设计 v1.121

## [变更] 小队工人失败重试开关（2026-11-27）

- **原因**：§12.4 可选重试仅后端；产品无开关
- **落地**：跨仓新建勾选 + 列表切换 `config.worker_retry_once`
- **Web**：开发计划 v1.154；前端设计 v1.122；多 Agent 设计 v0.12

## [变更] 小队深度/步数限额（2026-11-27）

- **原因**：门禁默认仅后端；产品侧改不了
- **落地**：跨仓新建 +「限额」弹窗写 `max_depth`/`max_steps`/`worker_retry_once`
- **Web**：开发计划 v1.155；前端设计 v1.123；多 Agent 设计 v0.13

## [变更] 画布多智能体节点空态（2026-11-27）

- **原因**：绑定下拉空且无引导；命名偏内部
- **落地**：跨仓空态 + 刷新列表；节点文案改「多智能体」
- **Web**：开发计划 v1.156；前端设计 v1.124

## [变更] MCP 列表 CfResourceCard（2026-11-27）

- **原因**：前端去重
- **落地**：跨仓 MCP 卡片改用共用壳
- **Web**：开发计划 v1.157；前端设计 v1.125

## [变更] 画布 Agent 节点空态（2026-11-27）

- **原因**：与多智能体节点空态对齐
- **落地**：跨仓空态 + 刷新
- **Web**：开发计划 v1.158；前端设计 v1.126

## [变更] 画布子流程节点空态（2026-11-27）

- **原因**：无可嵌套工作流时无引导
- **落地**：跨仓空态 + 刷新
- **Web**：开发计划 v1.159；前端设计 v1.127

## [变更] 画布检索节点知识库空态（2026-11-27）

- **原因**：无知识库时无引导
- **落地**：跨仓空态 + 刷新
- **Web**：开发计划 v1.160；前端设计 v1.128

## [变更] 保存校验节点绑定（2026-11-27）

- **原因**：未绑定可保存、运行才失败
- **落地**：跨仓保存前拦截 team/agent/search/subflow
- **Web**：开发计划 v1.161；前端设计 v1.129

## [变更] 知识库 visibility=org（2026-11-28）

- **原因**：库级可见性长期强制 private，「组织内」只是文案占位
- **落地**：`access.go` 读/写分路径；List 含 org；Web 设置切换 + 非所有者只读；API v1.107；库设计 v1.44
- **Web**：开发计划 v1.282；spec `specs/2026-11-28-kb-org-visibility/`

## [变更] 条件运算符 {{变量}} / last_condition_operator（2026-11-28）

- **原因**：运算符只能写死
- **落地**：`operator` 支持模板；写 `last_condition_operator`；前端设计 v1.242
- **Web**：开发计划 v1.281

## [变更] 跨仓：节点抽屉 last_* 一键复制（2026-11-28）

- **原因**：列表只能看，粘贴下游仍要手打
- **落地**：点击复制 `{{last_xxx}}`；前端设计 v1.241
- **Web**：开发计划 v1.280

## [变更] 跨仓：节点抽屉展示本节点 last_*（2026-11-28）

- **原因**：速查只在文档，编辑时仍要翻
- **落地**：抽屉折叠列表；前端设计 v1.240
- **Web**：开发计划 v1.279

## [变更] 附录 §11.1 last_* 结果变量速查（2026-11-28）

- **原因**：`last_*` 散落在各节点 hint，难一次查齐
- **落地**：前端设计 §11.1；Web `WORKFLOW_LAST_RESULT_VARS`；前端设计 v1.239
- **Web**：开发计划 v1.278

## [变更] 检索 search_mode {{变量}} / last_search_mode（2026-11-28）

- **原因**：检索方式只能写死
- **落地**：`search_mode` 支持模板；写 `last_search_mode`；前端设计 v1.238
- **Web**：开发计划 v1.277

## [变更] HTTP last_http_ok（2026-11-28）

- **原因**：下游条件判断 HTTP 成败只能比 status 数字
- **落地**：写 `last_http_ok`（status&lt;400）；前端设计 v1.237
- **Web**：开发计划 v1.276

## [变更] 代码语言 {{变量}} / last_code_language（2026-11-28）

- **原因**：代码语言只能写死
- **落地**：`language` 支持模板；写 `last_code_language`；前端设计 v1.236
- **Web**：开发计划 v1.275

## [变更] 延时单位 {{变量}}（2026-11-28）

- **原因**：延时单位只能写死
- **落地**：`unit` 支持模板并归一；前端设计 v1.235
- **Web**：开发计划 v1.274

## [变更] 循环 for_each 元素/下标变量名 {{变量}}（2026-11-28）

- **原因**：`item_var` / `key_var` 只能写死
- **落地**：支持模板展开；写 `last_loop_item_var` / `last_loop_key_var`；前端设计 v1.234
- **Web**：开发计划 v1.273

## [变更] 检索 Rerank 模型 ID {{变量}} / last_search_rerank_provider_id（2026-11-28）

- **原因**：开启重排后模型只能写死 ID
- **落地**：`rerank_provider_id` 支持模板；写 `last_search_rerank_provider_id`；前端设计 v1.233
- **Web**：开发计划 v1.272

## [变更] HTTP method {{变量}} / last_http_method（2026-11-28）

- **原因**：HTTP 方法只能写死，无法按入参切换 GET/POST
- **落地**：`method` 支持模板并转大写；写 `last_http_method`；前端设计 v1.232
- **Web**：开发计划 v1.271

## [变更] 子流程 workflow ID {{变量}} / last_subflow_workflow_id（2026-11-28）

- **原因**：嵌套工作流只能写死 ID
- **落地**：`workflow_id` 支持模板；写 `last_subflow_workflow_id`；前端设计 v1.231
- **Web**：开发计划 v1.270

## [变更] 跨仓：修 Web prompts 回滚 E2E toast 严格模式（2026-11-28）

- **原因**：Web E2E 回滚断言命中 toast + aria-live 两处文案
- **落地**：`getByText(..., { exact: true })`；开发计划 v1.269
- **Web**：开发计划 v1.269

## [变更] 检索知识库 ID {{变量}} / last_search_kb_id（2026-11-28）

- **原因**：知识库只能写死 ID
- **落地**：`knowledge_base_id` 支持模板；写 `last_search_kb_id`；前端设计 v1.230
- **Web**：开发计划 v1.268

## [变更] Team ID {{变量}} / last_team_id（2026-11-28）

- **原因**：小队只能写死 ID
- **落地**：`team_id` 支持模板；写 `last_team_id`；前端设计 v1.229
- **Web**：开发计划 v1.267

## [变更] Agent ID {{变量}} / last_agent_id（2026-11-28）

- **原因**：智能体只能写死 ID
- **落地**：`agent_id` 支持模板；写 `last_agent_id`；前端设计 v1.228
- **Web**：开发计划 v1.266

## [变更] LLM last_llm_* 结果变量（2026-11-28）

- **原因**：下游拿不到模型与用量
- **落地**：写 `last_llm_model`/`tokens`/`latency_ms`；前端设计 v1.227
- **Web**：开发计划 v1.265

## [变更] LLM 模型名 {{变量}}（2026-11-28）

- **原因**：模型只能写死 ID
- **落地**：`model` 支持模板；前端设计 v1.226
- **Web**：开发计划 v1.264

## [变更] 循环 for_each 数组变量名 {{变量}}（2026-11-28）

- **原因**：`array_var` 只能写死变量名
- **落地**：展开后再取数组；前端设计 v1.225
- **Web**：开发计划 v1.263

## [变更] 条件比较字段 {{变量}}（2026-11-28）

- **原因**：字段名只能写死；占位曾暗示模板
- **落地**：`field` 支持模板再取值；前端设计 v1.224
- **Web**：开发计划 v1.262

## [变更] 检索混合语义权重 {{变量}}（2026-11-28）

- **原因**：混合语义权重只能写死数字
- **落地**：`hybrid_semantic_weight` 支持模板；前端设计 v1.223
- **Web**：开发计划 v1.261

## [变更] 跨仓：CfButton tip 不再覆盖可见按钮名（2026-11-28）

- **原因**：Web「回滚发版」aria-label 被 tip 覆盖，CI E2E 点不到
- **落地**：CfButton 有可见文案时不设 aria-label；开发计划 v1.260
- **Web**：开发计划 v1.260

## [变更] LLM 温度/max_tokens {{变量}}（2026-11-28）

- **原因**：温度与最大生成长度只能写死数字
- **落地**：`temperature`/`max_tokens` 支持模板；前端设计 v1.222
- **Web**：开发计划 v1.259

## [变更] 跨仓：修 Web 工作流页重复导入（2026-11-28）

- **原因**：Web `[id].vue` 重复 import `getWorkflowNodeMeta`，dev server 500，CI E2E 大面积超时
- **落地**：Web 去掉重复 import；开发计划 v1.258
- **Web**：开发计划 v1.258

## [变更] 检索最低分 {{变量}}（2026-11-28）

- **原因**：min_score 只能写死数字
- **落地**：`min_score` 支持模板；前端设计 v1.221
- **Web**：开发计划 v1.257

## [变更] 检索 Top-K {{变量}}（2026-11-28）

- **原因**：Top-K 只能写死数字
- **落地**：`top_k` 支持模板；前端设计 v1.220
- **Web**：开发计划 v1.256

## [变更] last_wait_decision（2026-11-28）

- **原因**：审批决策变量与 `last_wait_*` 命名不一致；普通继续无决策变量
- **落地**：`approved` / `resumed` + 可选 `last_wait_comment`；前端设计 v1.219
- **Web**：开发计划 v1.255

## [变更] 代码沙箱超时 {{变量}}（2026-11-28）

- **原因**：沙箱超时只能写死秒数
- **落地**：`timeout` 支持模板；前端设计 v1.218
- **Web**：开发计划 v1.254

## [变更] HTTP 超时 {{变量}}（2026-11-28）

- **原因**：HTTP 超时只能写死秒数
- **落地**：`timeout` 支持模板；前端设计 v1.217
- **Web**：开发计划 v1.253

## [变更] 循环次数/上限 {{变量}}（2026-11-28）

- **原因**：固定次数与 max_iter 只能写死数字
- **落地**：`count` / `max_iter` 支持模板；前端设计 v1.216
- **Web**：开发计划 v1.252

## [变更] 等待超时 {{变量}}（2026-11-28）

- **原因**：等待超时只能写死秒数
- **落地**：`timeout_sec` 支持模板；前端设计 v1.215
- **Web**：开发计划 v1.251

## [变更] 延时时长 {{变量}}（2026-11-28）

- **原因**：延时只能写死数字
- **落地**：`duration` 支持模板；前端设计 v1.214
- **Web**：开发计划 v1.250

## [变更] 跨仓：LLM/Agent/Team 写出 last_agent_content 说明（2026-11-28）

- **原因**：抽屉缺「成功写出」说明；Agent 文案与引擎不一致
- **落地**：结果变量 hint；系统提示 hint 纠偏；前端设计 v1.213
- **Web**：开发计划 v1.249

## [变更] 等待 last_wait_*（2026-11-28）

- **原因**：挂起原因/文案难在恢复后下游模板引用
- **落地**：`last_wait_reason` / `message` / `timeout_sec`；前端设计 v1.212
- **Web**：开发计划 v1.248

## [变更] 延时 last_delay_*（2026-11-28）

- **原因**：延时实际毫秒/配置时长难在下游模板引用
- **落地**：`last_delay_ms` / `duration` / `unit`；前端设计 v1.211
- **Web**：开发计划 v1.247

## [变更] 循环 last_loop_*（2026-11-28）

- **原因**：循环结束后次数/末次下标难在下游模板引用
- **落地**：`last_loop_total` / `index` / `type`；前端设计 v1.210
- **Web**：开发计划 v1.246

## [变更] 条件 last_condition_*（2026-11-28）

- **原因**：分支判定结果难在下游模板引用
- **落地**：`last_condition_result` / `branch` / `field`；前端设计 v1.209
- **Web**：开发计划 v1.245

## [变更] 子流程 last_subflow_output（2026-11-28）

- **原因**：嵌套输出难在模板引用
- **落地**：`last_subflow_output` + content→`last_agent_content`；等待原因 hint；前端设计 v1.208
- **Web**：开发计划 v1.244

## [变更] 代码 last_code_output（2026-11-28）

- **原因**：下游模板难直接引用代码结果
- **落地**：`last_code_output`；前端设计 v1.207
- **Web**：开发计划 v1.243

## [变更] 跨仓：检索 last_search_* 说明（2026-11-28）

- **原因**：引擎已写结果变量，抽屉未写明
- **落地**：Web hint；前端设计 v1.206（引擎原有 `search.go`）
- **Web**：开发计划 v1.242

## [变更] HTTP last_http_* 变量（2026-11-27）

- **原因**：下游模板难直接引用 HTTP 响应
- **落地**：`last_http_status` / `last_http_body`；前端设计 v1.205
- **Web**：开发计划 v1.241

## [变更] Team 写入/接 last_agent_content（2026-11-27）

- **原因**：与 LLM/Agent 流水线变量对齐
- **落地**：`team.go` 成功写入；空 task 接上游；前端设计 v1.204
- **Web**：开发计划 v1.240

## [变更] LLM 写入 last_agent_content（2026-11-27）

- **原因**：Agent 注释约定接 LLM 输出，但 LLM 未写入该变量
- **落地**：`llm.go` 成功后 SetVariable；空 prompt 优先接上游；前端设计 v1.203
- **Web**：开发计划 v1.239

## [变更] HTTP 非 2xx 失败（2026-11-27）

- **原因**：业务常需 4xx/5xx 直接失败，原先只记 status
- **落地**：`fail_on_error`；Web 开关；前端设计 v1.202
- **Web**：开发计划 v1.238

## [变更] 跨仓：LLM 温度与 max tokens（2026-11-27）

- **原因**：引擎已有字段，抽屉无入口
- **落地**：Web 温度/maxTokens；`vueDataToConfig` 兼容别名；前端设计 v1.201
- **Web**：开发计划 v1.237

## [变更] 跨仓：LLM/智能体/小队提示词 {{变量}}（2026-11-27）

- **原因**：引擎已替换模板，抽屉未写明
- **落地**：Web hint + placeholder；前端设计 v1.200
- **Web**：开发计划 v1.236

## [变更] 循环 while {{变量}}（2026-11-27）

- **原因**：while 条件比较值原先不替换模板
- **落地**：`loop.evaluateCondition` 先 `resolveTemplate`；抽屉 hint；前端设计 v1.199
- **Web**：开发计划 v1.235

## [变更] 跨仓：代码节点沙箱超时（2026-11-27）

- **原因**：沙箱已有 timeout，抽屉无入口
- **落地**：Web 超时字段 + 副文案；`vueDataToConfig` 原有 `codeTimeout`；前端设计 v1.198
- **Web**：开发计划 v1.234

## [变更] 跨仓：子流程入参映射（2026-11-27）

- **原因**：引擎已支持 input，抽屉无入口
- **落地**：Web JSON 入参；前端设计 v1.197
- **Web**：开发计划 v1.233

## [变更] 等待/条件 {{变量}}（2026-11-27）

- **原因**：审批提示与条件期望值常要带入参
- **落地**：wait/condition 模板替换；前端设计 v1.196
- **Web**：开发计划 v1.232

## [变更] HTTP 节点 {{变量}} 替换（2026-11-27）

- **原因**：HTTP URL/头/体原先不替换模板，超时配置也未生效
- **落地**：`resolveTemplate` / `resolveAnyTemplates`；超时按配置；前端设计 v1.195
- **Web**：开发计划 v1.231

## [变更] 跨仓：HTTP 节点请求头（2026-11-27）

- **原因**：引擎已有 headers，抽屉无入口
- **落地**：Web JSON 请求头 + Go `vueDataToConfig`；前端设计 v1.194
- **Web**：开发计划 v1.230

## [变更] 跨仓：工作流节点设置总表（2026-11-27）

- **原因**：调试 UX §8；抽屉字段散落难对照
- **落地**：前端设计 §11；Web `workflowNodeSettings`；调试 UX v1.15
- **Web**：开发计划 v1.229

## [变更] 跨仓：调试输出可复制与总耗时（2026-11-27）

- **原因**：摘要截断难带走；完成试跑看不出总耗时
- **落地**：Web 复制按钮 + 总耗时；调试 UX v1.14；前端设计 v1.192
- **Web**：开发计划 v1.228

## [变更] 跨仓：子流程禁止指向自身（2026-11-27）

- **原因**：旧图可能嵌套自身；引擎已拒但画布无提示
- **落地**：Web 未绑定校验 + 拦截；前端设计 v1.191
- **Web**：开发计划 v1.227

## [变更] 跨仓：历史试跑输入回填再跑（2026-11-27）

- **原因**：改一点再跑要手抄上次输入
- **落地**：Web「填入上方再跑」；调试 UX v1.13；前端设计 v1.190
- **Web**：开发计划 v1.226

## [变更] 跨仓：时间线标注已灌入上游输出（2026-11-27）

- **原因**：从此调试跳过步骤看不出是否带了上次输出
- **落地**：Web 时间线文案；调试 UX v1.12；前端设计 v1.189
- **Web**：开发计划 v1.225

## [变更] 跨仓：一键取消全部卡住试跑（2026-11-27）

- **原因**：多条卡住 running 逐条取消费事
- **落地**：Web ≥2 条超 10 分钟活跃时一键取消；调试 UX v1.11；前端设计 v1.188
- **Web**：开发计划 v1.224

## [变更] 从此调试可灌入上次上游输出（2026-11-27）

- **原因**：跳过祖先后下游缺输出
- **落地**：`seed_execution_id`；API v1.106；调试 UX v1.10；前端设计 v1.187
- **Web**：开发计划 v1.223

## [变更] 跨仓：新开调试/取消时清画布运行高亮（2026-11-27）

- **原因**：上次试跑高亮残留
- **落地**：Web `clearCanvasRunDecorations`；调试 UX v1.9；前端设计 v1.186
- **Web**：开发计划 v1.222

## [变更] 跨仓：调试时淡显指向 skipped 的连线（2026-11-27）

- **原因**：未选条件分支连线仍醒目
- **落地**：Web `decorateEdgesForSkippedTargets`；调试 UX v1.8；前端设计 v1.185
- **Web**：开发计划 v1.221

## [变更] 跨仓：画布选中节点同步时间线摘要（2026-11-27）

- **原因**：调试 UX §5 选中节点一侧
- **落地**：Web 点画布对齐摘要；调试 UX v1.7；前端设计 v1.184
- **Web**：开发计划 v1.220

## [变更] 跨仓：调试时间线点开步骤摘要（2026-11-27）

- **原因**：调试 UX §5 可选增强
- **落地**：Web 点步骤看状态/耗时/错误/输出截断；调试 UX v1.6；前端设计 v1.183
- **Web**：开发计划 v1.219

## [变更] 跨仓：更早试跑可取消卡住执行（2026-11-27）

- **原因**：卡住的 running 历史体验差
- **落地**：Web 历史项取消按钮；调试 UX v1.5；前端设计 v1.182
- **Web**：开发计划 v1.218

## [变更] 跨仓：条件真/假出口常显与连线标签（2026-11-27）

- **原因**：条件分支绑定半成品，口标只悬停、连线无真假区分
- **落地**：Web 常显口标 + 绿/红边标签；抽屉说明；调试 UX 文档 v1.4
- **Web**：开发计划 v1.217；前端设计 v1.181

## [变更] 未选条件分支落 node_runs skipped（2026-11-27）

- **原因**：独占分支后仅内存标 skipped，轮询拿不到 node_runs，画布不淡显
- **落地**：`skipArrival` → `persistNodeRun(..., skipped)`；`reason=untaken_condition_branch`
- **Web**：已有 `run-skipped`；开发计划 v1.216

## [变更] 引擎按条件句柄独占真/假分支（2026-11-27）

- **原因**：画布已有 `s-top`/`s-bottom`，引擎仍释放全部后继，真假两支一起跑
- **落地**：`condition_route.go`；未选边级联 `skipped`；`EdgeDefinition` 兼容 camelCase；Engine 18.5
- **API / 架构**：api v1.104；架构 v4.19
- **Web**：开发计划 v1.215（跨仓同步）

## [变更] 边保存/加载保留 sourceHandle（2026-11-27）

- **原因**：条件真/假边保存后重载丢失句柄
- **落地**：跨仓 `workflowEdge` 往返；前端设计 v1.178
- **Web**：开发计划 v1.214

## [变更] 画布未保存离开提示（2026-11-27）

- **原因**：改完画布直接返回会丢修改
- **落地**：跨仓未保存徽章 + 离开确认；前端设计 v1.177
- **Web**：开发计划 v1.213

## [变更] 问题摘要菜单空白/Esc关闭（2026-11-27）

- **原因**：摘要菜单只能点项关闭
- **落地**：跨仓点空白 / Esc / 画布空白关闭；前端设计 v1.176
- **Web**：开发计划 v1.212

## [变更] 小队打开流水线直达与覆盖确认（2026-11-27）

- **原因**：「打开/更新」误触会覆盖画布
- **落地**：跨仓直达 + 覆盖确认；前端设计 v1.175
- **Web**：开发计划 v1.211

## [变更] 顶栏校验芯片收成问题摘要（2026-11-27）

- **原因**：图校验芯片增至 7 类，顶栏易挤爆
- **落地**：跨仓 ≥3 类收成摘要菜单；前端设计 v1.174
- **Web**：开发计划 v1.210

## [变更] 画布条件分支不全醒目标记（2026-11-27）

- **原因**：顶栏之外画布也要一眼看出缺真/假出边
- **落地**：跨仓琥珀虚线 + ≠；前端设计 v1.173
- **Web**：开发计划 v1.209

## [变更] 画布死胡同节点醒目标记（2026-11-27）

- **原因**：顶栏之外画布也要一眼看出无出边中间节点
- **落地**：跨仓紫虚线 + ×；前端设计 v1.172
- **Web**：开发计划 v1.208

## [变更] 非结束节点缺出边（死胡同）校验（2026-11-27）

- **原因**：中间节点无出边流程会卡死，却仍可保存
- **落地**：跨仓拦截 + 顶栏芯片；前端设计 v1.171
- **Web**：开发计划 v1.207

## [变更] 条件节点缺真/假出边校验（2026-11-27）

- **原因**：条件只连一条出边时另一分支静默不通
- **落地**：跨仓拦截 + 顶栏芯片；前端设计 v1.170
- **Web**：开发计划 v1.206

## [变更] 开始/输入节点禁止入边（2026-11-27）

- **原因**：开始类节点无入口，旧图/导入可能残留入边
- **落地**：跨仓拦截 + 顶栏芯片；前端设计 v1.169
- **Web**：开发计划 v1.205

## [变更] 结束/输出节点禁止出边（2026-11-27）

- **原因**：结束类节点无出口，旧图/导入可能残留出边
- **落地**：跨仓拦截 + 顶栏芯片 + 连线守卫；前端设计 v1.168
- **Web**：开发计划 v1.204

## [变更] 多开始节点拦截与顶栏芯片（2026-11-27）

- **原因**：BFS 只认第一个 start；多开始半图静默不跑
- **落地**：跨仓拦截 + 顶栏芯片 + 调色板守卫；前端设计 v1.167
- **Web**：开发计划 v1.203

## [变更] 画布不可达节点醒目标记（2026-11-27）

- **原因**：顶栏之外画布也要一眼看出孤立节点
- **落地**：跨仓灰虚线 + ?；前端设计 v1.166
- **Web**：开发计划 v1.202

## [变更] 顶栏未连通芯片（2026-11-27）

- **原因**：孤立节点编辑中不易发现
- **落地**：跨仓顶栏芯片；前端设计 v1.165
- **Web**：开发计划 v1.201

## [变更] 孤立节点可达性校验（2026-11-27）

- **原因**：未连边节点运行时不会执行
- **落地**：跨仓 BFS 校验；前端设计 v1.164
- **Web**：开发计划 v1.200

## [变更] 缺开始节点拦截（2026-11-27）

- **原因**：与 end 对称；缺 start 仍可保存/试跑
- **落地**：跨仓 `ensureHasTerminalNodes`；前端设计 v1.163
- **Web**：开发计划 v1.199

## [变更] 结束节点副文案与必填校验（2026-11-27）

- **原因**：结束节点无提示；缺 end 仍可保存/试跑
- **落地**：跨仓副文案 + 拦截；前端设计 v1.162
- **Web**：开发计划 v1.198

## [变更] input/output 未设变量校验（2026-11-27）

- **原因**：空变量节点保存/执行应拦截
- **落地**：跨仓纳入未绑定校验；前端设计 v1.161
- **Web**：开发计划 v1.197

## [变更] 画布 input/output 变量副文案（2026-11-27）

- **原因**：输入/输出节点变量在画布不可见；顺带消重复导入告警
- **落地**：跨仓副文案；前端设计 v1.160
- **Web**：开发计划 v1.196

## [变更] 提示词变量试跑 e2e（2026-11-27）

- **原因**：17.18 收尾；覆盖必填变量与试跑
- **落地**：跨仓 Playwright；需求 v2.14；17.18 标完成
- **Web**：开发计划 v1.195

## [变更] 提示词绑定 usages e2e（2026-11-27）

- **原因**：17.18 切片；覆盖「被哪些 Agent 使用」
- **落地**：跨仓 Playwright；需求 v2.13
- **Web**：开发计划 v1.194

## [变更] 提示词从 Agent 导入 e2e（2026-11-27）

- **原因**：17.18 切片；覆盖导入入口
- **落地**：跨仓 Playwright；需求 v2.12
- **Web**：开发计划 v1.193

## [变更] 提示词草稿发布 e2e（2026-11-27）

- **原因**：17.18 切片；覆盖草稿 → 发布设当前
- **落地**：跨仓 Playwright；顺带修标签筛选空串 500
- **Web**：开发计划 v1.192；前端设计 v1.159；需求 v2.11

## [变更] Playground 插入发送确认框（2026-11-27）

- **原因**：中间插入会删后续消息时仍用浏览器 confirm
- **落地**：跨仓改用 CfConfirmModal
- **Web**：开发计划 v1.191；前端设计 v1.158

## [变更] 知识库弃编辑确认框（2026-11-27）

- **原因**：未保存文档编辑离开时仍用浏览器 confirm
- **落地**：跨仓改用 CfConfirmModal（切 Tab / 换文档 / 关闭预览）
- **Web**：开发计划 v1.190；前端设计 v1.157

## [变更] 工作室版本回滚确认框（2026-11-27）

- **原因**：配置版本回滚仍用浏览器 confirm
- **落地**：跨仓改用 CfConfirmModal
- **Web**：开发计划 v1.189；前端设计 v1.156

## [变更] Playground 删对话确认框（2026-11-27）

- **原因**：删对话仍用浏览器 confirm
- **落地**：跨仓改用 CfConfirmModal
- **Web**：开发计划 v1.188；前端设计 v1.155

## [变更] 评估页删除改用 CfConfirmModal（2026-11-27）

- **原因**：评估套件仍用浏览器 confirm；用例无确认
- **落地**：跨仓套件/用例删除确认框
- **Web**：开发计划 v1.187；前端设计 v1.154

## [变更] Cron 六段校验与确认框（2026-11-27）

- **原因**：非法 Cron 过晚才报错；原生 confirm 体验不一致
- **落地**：跨仓前端 6 段校验；调度删除/回滚用 CfConfirmModal
- **Web**：开发计划 v1.186；前端设计 v1.153

## [变更] Webhook 校验与 HTTP 超时副文案（2026-11-27）

- **原因**：脏回调地址可入库；HTTP 超时看不出
- **落地**：跨仓前后端 http(s) 校验；HTTP 副文案非默认超时
- **Web**：开发计划 v1.185；前端设计 v1.152；API v1.102

## [变更] Playwright 默认不复用端口（2026-11-27）

- **原因**：本地误复用其它服务导致 e2e `/prompts` 404
- **落地**：跨仓记录；Web `playwright.config.ts` 默认自起 + `/login` 探活
- **Web**：开发计划 v1.184

## [变更] 画布副文案补充流式/topK/超时（2026-11-27）

- **原因**：绑定后仍看不出流式、检索条数、等待超时
- **落地**：跨仓 LLM/search/wait 副文案增强
- **Web**：开发计划 v1.183；前端设计 v1.150

## [变更] 循环节点 for_each 配置（2026-11-27）

- **原因**：引擎已有 for_each，画布未开放
- **落地**：跨仓表单 + vueDataToConfig + 未绑定校验/副文案
- **Web**：开发计划 v1.182；前端设计 v1.149

## [变更] 提示词归档/回滚 e2e（2026-11-27）

- **原因**：17.18 切片；覆盖刚落地的 17.17
- **落地**：跨仓 Playwright archive→rollback
- **Web**：开发计划 v1.181；需求 v2.10

## [变更] 提示词版本归档/回滚发版（2026-11-27）

- **原因**：P3 17.17 运维废弃与按正文回滚
- **落地**：跨仓 archive/rollback API + Web 按钮
- **Web**：开发计划 v1.180；需求 v2.9；API v1.101

## [变更] 开始节点画布副文案（2026-11-27）

- **原因**：画布上看不出入参变量
- **落地**：跨仓开始节点入参副文案
- **Web**：开发计划 v1.179；前端设计 v1.147

## [变更] 循环节点画布副文案（2026-11-27）

- **原因**：画布上看不出循环次数或条件
- **落地**：跨仓循环副文案 + 新建默认 times×3
- **Web**：开发计划 v1.178；前端设计 v1.146

## [变更] 延时/等待节点画布副文案（2026-11-27）

- **原因**：画布上看不出时长与等待原因
- **落地**：跨仓延时/等待副文案 + 新建默认值
- **Web**：开发计划 v1.177；前端设计 v1.145

## [变更] 节点必填绑定单测（2026-11-27）

- **原因**：多种未绑定拦截缺回归保护
- **落地**：跨仓 `workflowBind` 单测
- **Web**：开发计划 v1.176；前端设计 v1.144

## [变更] LLM 节点模型空态提示（2026-11-27）

- **原因**：无模型时下拉空且无引导
- **落地**：跨仓空态 + 点开刷新
- **Web**：开发计划 v1.175；前端设计 v1.143

## [变更] 条件节点未填字段醒目标记（2026-11-27）

- **原因**：无判断字段仍可保存/跑
- **落地**：跨仓条件节点未填字段拦截 + 画布标记
- **Web**：开发计划 v1.174；前端设计 v1.142

## [变更] 代码节点未填代码醒目标记（2026-11-27）

- **原因**：空源码仍可保存/跑
- **落地**：跨仓代码节点空源码拦截 + 画布标记
- **Web**：开发计划 v1.173；前端设计 v1.141

## [变更] HTTP 节点未填 URL 醒目标记（2026-11-27）

- **原因**：空地址仍可保存/跑
- **落地**：跨仓 HTTP 未填 URL 拦截 + 画布标记
- **Web**：开发计划 v1.172；前端设计 v1.140

## [变更] LLM 节点未选模型醒目标记（2026-11-27）

- **原因**：与其它必填绑定节点对齐
- **落地**：跨仓 LLM 未选模型拦截 + 画布标记
- **Web**：开发计划 v1.171；前端设计 v1.139

## [变更] 提示词版本行级 diff（2026-11-27）

- **原因**：P2 17.15
- **落地**：跨仓对比弹窗行级差异 + 并排切换
- **Web**：开发计划 v1.170；前端设计 v1.138；需求 09 v2.8

## [变更] 提示词 Tags 编辑与筛选（2026-11-27）

- **原因**：P2 17.16
- **落地**：跨仓新建/详情标签 + 列表筛选
- **Web**：开发计划 v1.169；前端设计 v1.137；需求 09 v2.7

## [变更] 角色管理列表卡片视图（2026-11-27）

- **原因**：跨模块列表去重
- **落地**：跨仓角色管理卡片 + 视图切换
- **Web**：开发计划 v1.168；前端设计 v1.136

## [变更] 用户管理列表卡片视图（2026-11-27）

- **原因**：跨模块列表去重
- **落地**：跨仓用户管理卡片 + 视图切换
- **Web**：开发计划 v1.167；前端设计 v1.135

## [变更] 评估列表卡片视图（2026-11-27）

- **原因**：跨模块列表去重
- **落地**：跨仓评估套件列表卡片 + 视图切换
- **Web**：开发计划 v1.166；前端设计 v1.134

## [变更] 画布已绑定节点显示资源名（2026-11-27）

- **原因**：绑好后画布看不出绑的是谁
- **落地**：跨仓 `bindCaption` 副文案；保存/选项刷新同步
- **Web**：开发计划 v1.165；前端设计 v1.133

## [变更] 画布顶栏未绑定数量芯片（2026-11-27）

- **原因**：节点多时难扫全图
- **落地**：跨仓顶栏「N 个未绑定」可点开首个
- **Web**：开发计划 v1.164；前端设计 v1.132

## [变更] 画布未绑定节点醒目标记（2026-11-27）

- **原因**：拦截前画布上看不出缺绑定
- **落地**：跨仓虚线框 + `!` 角标；共用 `isWorkflowBindUnbound`；补 subflow 模板
- **Web**：开发计划 v1.163；前端设计 v1.131

## [变更] 执行/调试校验节点绑定（2026-11-27）

- **原因**：保存拦截不够，运行路径仍可能空绑定
- **落地**：跨仓执行/调试共用 `ensureBindConfigured`
- **Web**：开发计划 v1.162；前端设计 v1.130

## [变更] 通用版隐藏密级 UI（2026-11-27）

- **原因**：金融扩展字段对通用用户造成干扰
- **落地**：`NUXT_PUBLIC_SHOW_SECURITY_LEVEL`；默认关；开后才显示文档密级 / clearance / 审计 Tab
- **运维**：部署文档 v1.44；金融构建加 build-arg

## [变更] Team 并行扇出成图（2026-11-27）

- **原因**：M4；引擎已并行，缺一键扇出图
- **落地**：`layout=parallel`；小队卡「生成并行图」；最多 8 工人
- **API**：v1.91

## [变更] 密级变更审计（2026-11-27）

- **原因**：金融扩展；抬密成败要可追溯
- **落地**：`security_audit_logs`；lifecycle 改密级写 success/denied；`GET /admin/security-audits`
- **未做**：~~管理端列表页 UI~~（2026-11-27 监控 Tab）；~~角色/用户 clearance 变更审计~~（2026-11-27）；~~Team 扇出~~（2026-11-27 已做）
- **API / DB**：v1.90 / v1.39

## [变更] 调试流式进度 UI（2026-11-27）

- **原因**：P3；LLM stream 进度要能在画布/侧栏看见
- **落地**：`detail.progress`；调试轮询刷节点 hint + 侧栏「流式进度」
- **未做**：SSE 真·逐字；~~正式 execute 路径同钩~~（2026-11-27）；~~密级审计~~（2026-11-27 已做）；Team 扇出 UI
- **API**：v1.89

## [变更] 引擎同层并行（2026-11-27）

- **原因**：P3/M4；无依赖节点不必串行干等
- **落地**：就绪波次调度；`http/delay/code/search/llm/agent/tool` 同波 goroutine 并行；`ForNode` + Output 加锁
- **未做**：Team 扇出工人 UI；~~画布流式逐字~~（2026-11-27 轮询预览已做）；~~密级审计日志~~（2026-11-27 已做）
- **含代码**：`workflow_engine.go` Execute；`parallel_wave_test.go`
- **引擎**：18.4

## [变更] 抬密鉴权（2026-11-27）

- **原因**：金融扩展；不是人人能标机密/绝密
- **落地**：抬高到 confidential/secret 需 clearance≥目标或 admin
- **含代码**：`authorizeSecurityLevelChange`
- **API**：v1.88

## [变更] LLM 节点流式（2026-11-27）

- **原因**：P3；工作流 LLM 原先只能整包等
- **落地**：`stream` 配置；`ChatCollectStream`；调试 OnProgress 日志
- **未做**：画布/调试侧栏逐字刷 UI；~~并行工人~~（2026-11-27 引擎侧已做）
- **API**：v1.87

## [变更] 用户密级覆盖 UI（2026-11-27）

- **原因**：人员特例覆盖角色 clearance
- **落地**：用户创建/编辑可设 `max_security_level`；列表展示
- **含代码**：user API；跨仓 `admin/users`
- **API**：v1.86

## [变更] 角色 clearance（2026-11-27）

- **原因**：金融扩展；人侧最高可访问密级与知识密级成对
- **落地**：`roles`/`users.max_security_level`；角色管理可配；`KB_ENFORCE_SECURITY_LEVEL` 打开后检索过滤
- **未做**：抬密鉴权；审计日志；通用版隐藏密级 UI
- **API / DB**：v1.85 / v1.38

## [变更] 文档密级字段预备（2026-11-27）

- **原因**：金融扩展；先落知识侧密级，人侧 clearance 后续
- **落地**：`documents.security_level` 默认 internal；lifecycle API/预览可改；`AccessibleByClearance` 助手
- **未做**：抬密鉴权
- **API / DB**：v1.84 / v1.37

## [变更] 代码节点真沙箱（2026-11-27）

- **原因**：P3；代码节点原先 JS 为假实现
- **落地**：`python` / `javascript` 走 `mcp.ExecuteSandboxedCode`；注入 `variables`/`input`；尊重 `CODE_EXECUTE_DISABLED`
- **含代码**：`nodes/code.go`、`mcp.ExecuteSandboxedCode`；跨仓语言选项
- **未做**：容器强隔离、LLM 流式、并行工人

## [变更] 子流程节点 MVP（2026-11-27）

- **原因**：P3；复用已有工作流做嵌套编排
- **落地**：节点 `subflow` + `RunNested`（深度 3、禁自调用、禁嵌套 waiting）
- **含代码**：`nodes/subflow.go`、引擎注册；跨仓调色板
- **未做**：子流程内审批、LLM 流式、并行工人
- **API**：v1.82

## [变更] 调度暂停 / 恢复 / 立刻跑（2026-11-27）

- **原因**：P2 收尾；定时列表原先只能增删
- **落地**：`POST .../pause|resume|run`；归属校验；Web 定时弹窗按钮
- **含代码**：handler/service/scheduler；跨仓 `useWorkflows` + 编辑器
- **API**：v1.81

## [变更] 检索测试排查开关 UI（2026-11-27）

- **原因**：管理页需临时放宽生命周期/有效期过滤做核对
- **落地**：Web 检索设置接 `include_drafts` / `ignore_validity`（API 已有）
- **跨仓**：`cogniforge-web` 知识库检索测试侧栏

## [变更] 有效期 UI 与列表业务状态（2026-11-27）

- **原因**：补齐生命周期管理页能力
- **落地**：列表展示业务状态；预览可编辑生效/失效时间
- **跨仓**：Web 知识库文档页

## [变更] 知识生命周期检索过滤（2026-11-27）

- **原因**：P2；search 只应召回发布且有效期内的知识
- **落地**：文档 lifecycle 字段；检索后过滤；`PUT .../lifecycle`；预览可改状态
- **含代码**：`model.Document`、`SearchByUser`；跨仓预览下拉
- **未做**：密级/clearance、向量侧下推过滤

## [变更] Cron / 完成回调产品化（2026-11-27）

- **原因**：P2；定时跑 + 外部通知
- **落地**：schedules CRUD；进程内 Scheduler；`webhook_url` 终态 POST
- **含代码**：`infra/scheduler`、`fireWorkflowWebhook`；跨仓定时弹窗

## [变更] 工作流简单版本回滚（2026-11-26）

- **原因**：P2；改坏画布可回到上一版
- **落地**：`workflow_versions`；改定义前快照；`GET .../versions` + `POST .../rollback`
- **含代码**：model/service/handler；跨仓「版本」弹窗

## [变更] 工作流部署冒烟清单（2026-11-26）

- **原因**：P0 冒烟需可执行验收步骤；线上勾选前先固化清单
- **落地**：`docs/06-devops/01-deployment.md`「工作流冒烟（W3 审批路径）」
- **状态**：清单已写；线上通过后把下方 P0 勾选

## [变更] 工作流复制（2026-11-26）

- **原因**：P2；改图前先留一份
- **落地**：`POST .../clone`；副本 draft；跨仓列表复制按钮
- **含代码**：`CloneWorkflow`；Web `index.vue`

## [变更] 从节点开始调试（2026-11-26）

- **原因**：P1；复杂图要跳过已验证前置
- **落地**：`start_from_node`；`ApplyStartFrom` 跳过祖先（保留 start）；Web 抽屉「从此调试」
- **含代码**：`workflow_engine.go`、`dto`/`service`；跨仓抽屉按钮
- **说明**：首版不自动灌上游输出，依赖调试入参；后续可接 seed_execution

## [变更] 审批人工动作审计（2026-11-26）

- **原因**：P1；approve/reject 无可观测「谁、何时、哪个 wait」
- **落地**：写 `human_action` node_run；详情 API 带回；Web 时间线展示
- **含代码**：`workflow/service.go`；跨仓调试时间线
- **文档**：API v1.75、库设计 v1.33、调试 UX

## [变更] 弱节点 config 映射（2026-11-26）

- **原因**：条件/HTTP/延时/循环/代码画布字段与引擎 config 不一致，侧栏表单无法落到执行
- **落地**：`vueDataToConfig` 增加 http/delay/loop/code/condition 分支；条件支持单条 field/operator/value
- **含代码**：`workflow_engine.go`；跨仓 Web 侧栏表单
- **跨仓**：Web 配置抽屉 + i18n

## [变更] 修复 resume 后 end 卡住（2026-11-26）

- **原因**：known-issues §10；审批后 end node_run 停在 running、整次不 completed
- **落地**：跳过已完成节点不改写历史；end 轻量输出；persist 失败回退写终态；Debug OnNodeStart 只改 current_node
- **含代码**：`workflow_engine.go`、`start_end.go`、`workflow/service.go`、`resume_end_test.go`

## [变更] 工作流优先级待办 + 线头拖拽连线（2026-11-26）

- **原因**：对照业务场景排序；画布连线需 ProcessOn 式「线头拖到目标」作为 P0
- **落地**：见下方「后续待办 · 工作流」；线头拖拽由 Web 实现（跨仓）
- **跨仓**：Web 画布 Handle + Loose 连线

## [变更] 代办补金融扩展：知识密级与人侧 clearance（2026-11-25）

- **原因**：金融银行场景「知识安全等级」必须与「谁拥有可访问密级」成对设计，否则密级字段无效
- **约定**：通用版先做状态+有效期+可见范围；金融扩展再做知识 `security_level` + 角色（优先）/人员 `max_security_level`；部门偏可见范围，不与密级混用
- **跨仓**：Web 开发计划同步摘要

## [变更] 知识状态约定：草稿/审核/发布/废止（2026-11-25）

- **原因**：补齐知识生命周期状态枚举，避免代办写成 archived 等歧义值
- **约定**：业务状态 = **草稿 / 审核 / 发布 / 废止**（与解析进度 status 分开存）
- **跨仓**：Web 开发计划同步

## [变更] 代办：知识文档生效/失效时间（2026-11-25）

- **原因**：政策/活动类知识有时间窗；现网文档 `status` 只表示解析进度（pending/processing/completed/failed），库级 `status` 仅 active，**无生效/失效时间字段**，检索也无法按「知识状态 + 当前是否在有效期内」过滤
- **本期**：只记入后续待办，不改表、不改 API
- **目标能力（摘要）**：见下方「后续待办 · 知识有效期与检索过滤」
- **跨仓**：Web 开发计划同步记入

## [变更] 开始节点入参变量（2026-11-24）

- **原因**：流程入参靠手写 JSON，无契约；缺必填/默认
- **落地**：`start` config.variables（name/type/required/default/description）；执行时补默认并校验必填
- **含代码**：`nodes/start_end.go`、`vueDataToConfig`；跨仓 Web 抽屉与调试表单

## [变更] 工作流 search 检索覆盖（2026-11-24）

- **原因**：节点只配 Top-K，看不到库默认的方式/Rerank/混合；流程侧需要可临时覆盖
- **落地**：Search 请求透传 rerank / hybrid；未覆盖则用库默认；跨仓 Web 只读展示库默认 + 本次覆盖表单
- **含代码**：`nodes/search.go`、`knowledge/service.go`、`vueDataToConfig`

## [变更] 工作流调试 UX 设计（2026-11-24）

- **原因**：多次试跑与同次多次审批扁平展示，无法分层；缺「从节点调试」等产品结论
- **落地**：`docs/01-requirements/12-workflow-debug-ux-design.md`；跨仓 Web 首批做「这一次」时间线 + 历史折叠
- **含代码**：需求文档；Web 另仓实现

## [变更] 工作流知识库检索节点（2026-11-24）

- **原因**：面板缺「知识库检索」；执行器未注册
- **落地**：`SearchNodeExecutor` + 注入 Knowledge；跨仓 Web 面板加回 search 并配置 KB/query/topK
- **含代码**：`nodes/search.go`、`engine.go`、`deps.go`、`router.go`、`vueDataToConfig`

## [变更] 阶段十九 Pipeline 一键成图（2026-11-24）

- **落地**：`POST /teams/:id/expand-pipeline`；Agent 串联 `last_agent_content`；小队页生成/打开流水线
- **跨仓**：`pages/teams`、画布 agent 绑定下拉
- **下一步**：并行工人（M4）
- **文档**：需求 11 v0.8；API v1.71

## [变更] 阶段十九 /run + 画布 team（2026-11-23）

- **落地**：`POST /teams/:id/run`（`RunTask`，不落 chat）；引擎 `team` 节点；Web 画布选小队+任务
- **跨仓**：`workflows/[id].vue` 节点面板；`useTeams.run`
- **下一步**：~~Pipeline 一键成图~~（2026-11-24 已跟）→ 并行工人
- **文档**：需求 11 v0.7；API v1.70

## [变更] 阶段十九 §12 跟拍（2026-11-23）

- **落地**：工人软失败 + `worker_retry_once`；`chat_conversations.team_id`；Redis `cogniforge:team:run:*`；chat 回 `conversation_id`
- **跨仓**：Web 小队预览续聊 / 拉历史 / 失败提示
- **下一步**：~~画布 `team` 节点、`/teams/:id/run`~~（2026-11-23 已跟）
- **文档**：需求 11 v0.6；库表 v1.32；API v1.69

## [变更] 阶段十九 M2 小队 chat（2026-11-23）

- **落地**：`POST /teams/:id/chat`；编排工具 `delegate_to_agent` / `handoff_to_agent`；响应含 `run_state`
- **下一步**：~~run 持久化、handoff 续聊、Web 小队页~~（2026-11-23 §12 已跟）→ 画布 team / `/run`
- **文档**：需求 11 v0.3；API v1.67

## [变更] 阶段十九 M1 起步（2026-11-23）

- **变更原因**：多 Agent 从设计进入实现
- **落地**：`agent_teams`；`GET/POST/PUT/DELETE /api/v1/teams`；`orchestration/team.RunState`（handoff/delegate 门禁）
- **下一步**：~~Team chat / delegate~~（M2 已起步）→ Web 小队页
- **文档**：需求 11 v0.2；库表 v1.31；API v1.66

## [变更] 多 Agent 框架设计草案（2026-11-23）

- **变更原因**：用户需要「一队智能体协作」；现网仅有单 Agent + 工作流串行 Agent 节点
- **范围**：~~仅设计，不写代码~~（2026-11-23）→ M1 已开工
- **文档**：`docs/01-requirements/11-multi-agent-framework-design.md`（阶段十九 M0）
- **路线摘要**：Pipeline（已有）→ Supervisor → Handoff；编排真相仍是工作流 checkpoint

## [变更] 工作室构建固化配置（2026-11-23）

- **变更原因**：Web 构建需对齐「目标+工具+示例→固化」
- **影响范围**：`cogniforge-web`；文档跨仓同步
- **行为**：见前端设计 v1.88、Web 开发计划 v1.73

## [变更] 共用聊天面板 + 去重 backlog（2026-11-20）

- **变更原因**：Web 对话页与工作室聊天重复；列表删除/空态等可共用
- **影响范围**：`cogniforge-web`；文档跨仓同步
- **行为**：见前端设计 v1.87、Web 开发计划 v1.68
- **后续去重**：见下方「后续待办 · 前端组件去重」

## [变更] 智能体工作室后续 TODO（2026-11-20）

- **变更原因**：工作室骨架已上，截图未做能力需进 backlog，避免漏排
- **影响范围**：文档；实现落在 `cogniforge-web`（部分需 Go API）
- **后续 TODO**：见 Web 开发计划 v1.67；摘要见下方「后续待办 · 智能体工作室」
- **文档**：前端设计 v1.86

## [变更] 智能体工作室 + 卡片列表（2026-11-20）

- **变更原因**：Web 智能体新建/编辑对齐左配置右构建预览；列表卡片化并可切表格
- **影响范围**：仅 `cogniforge-web`（本仓文档跨仓同步）
- **行为**：见前端设计 v1.85、Web 开发计划 v1.66；公共 `CfViewModeToggle`、`AgentStudio`
- **包含代码**：`cogniforge-web/components/AgentStudio.vue`、`CfViewModeToggle.vue`、`pages/agents/*`

## [变更] 分层收口优化（2026-11-18）

- **变更原因**：消除 orchestration 残留 HTTP、eval→app 依赖、gateway 自建权限 SQL
- **变更后**：见分层文档 v1.10
- **包含代码**：`app/workflow`、`capability/prompt`、`governance/rbac` 权限查询、`gateway/middleware/rbac.go`

## [变更] governance / token HTTP → app（2026-11-18）

- **变更原因**：HTTP 收口到 app，与 capability/runtime 一致
- **变更后**：`app/{quota,eval,monitor,rbac,token}`；见分层文档 v1.9
- **包含代码**：上述 app 包、`app/router`、`quota.LoadUser`、token HTTP 测迁移

## [变更] e2e 验收与合 main 准备（2026-11-18）

- **变更原因**：分层后脚本路径过期；需验收后再合生产分支
- **变更后**：`scripts/e2e-memory-test.sh` 对齐新目录；Go 全量单测通过；Web Playwright 12/12
- **包含代码**：`scripts/e2e-memory-test.sh`；分层文档 v1.8

## [变更] capability CRUD HTTP → app（2026-11-18）

- **变更原因**：handler 与能力实现分离
- **变更后**：`app/{provider,memory,mcp,skill,skillimport,knowledge}`；capability 无 HTTP。见分层文档 v1.7
- **包含代码**：上述 app 包、`app/router`、`provider.ToResponseFor` 导出

## [变更] chat/agent HTTP → app（2026-11-18）

- **变更原因**：handler 与执行核分离
- **变更后**：`app/{chat,agent}`；`runtime/{chat,agent}` 只留执行核。见分层文档 v1.6
- **包含代码**：`internal/app/{chat,agent}`、`internal/app/router`、runtime 导出辅助函数

## [变更] 锁定 Memory / Provider 归属（2026-11-18）

- **变更原因**：确认不把对话相关一律塞进 runtime；积木与执行循环分开
- **变更后**：provider/memory 留 `capability`；context 不单独立包，由 runtime 组装。见分层文档 v1.5
- **包含代码**：`docs/02-architecture/02-layering.md`；`internal/{runtime,capability}/doc.go`

## [变更] gateway 边缘鉴权与限流（2026-11-17）

- **变更原因**：JWT/CORS/RBAC 门禁/HTTP 限流属请求入口，不应堆在 infra；登录业务与配额策略仍分属 app / governance
- **变更后**：`gateway/middleware`；`gateway.RateLimit` / `RateLimitFromQuota`；chat 路径不挂网关限流以免双重扣次
- **包含代码**：见 `docs/02-architecture/02-layering.md` v1.4

## [变更] runtime + app + infra 边界收口（2026-11-17）

- **变更原因**：执行循环进 runtime；账号/提示词/路由进 app；中间件与配置进 infra
- **变更后**：`runtime/{chat,agent}`；`app/{auth,user,prompt,router}`；`infra` 增补 middleware/config/token/modelcache/scheduler
- **包含代码**：见 `docs/02-architecture/02-layering.md` v1.3


## [变更] governance + orchestration + shared（2026-11-17）

- **变更原因**：监控/配额/权限/评测同属治理；编排与公共响应继续收敛
- **变更后**：`governance/{monitor,quota,rbac,eval}`（评测在此）；`orchestration/{engine,workflow}`；`shared/{response,util}`
- **包含代码**：见 `docs/02-architecture/02-layering.md` v1.2

## [变更] develop 启动单体分层（2026-11-17）

- **变更原因**：要按 Agent 平台理清依赖，但不拆微服务、不新建仓
- **分支**：`release-20261117` 备份迁移前 main；改动只在 `develop`；测通后再合 `main`
- **变更后**：新增 `docs/02-architecture/02-layering.md`；`internal/infra/{database,crypto,logger,httpclient,trace,mail}`；层占位 `capability` / `runtime` / `app` / `shared`
- **包含代码**：`internal/infra/*`、层 `doc.go`、分层文档

## [变更] 网页抓取 Jina / Firecrawl（跨仓，2026-11-16）

- **变更原因**：简易 GET 不够；Key 要和模型页统一；Crawl4AI 先不做
- **变更后**：`capabilities` 增加 `web_fetch`；模型页可配 Jina / Firecrawl API Key；`documents/url` 支持 `engine`。见 API v1.63、前端设计 v1.81
- **包含代码**：`internal/webfetch`、`internal/model/*`、`internal/provider/service.go`、Web `models.vue` / `[id].vue`
- **后续 TODO（约一周后，目标 2026-11-23）**：`cogniforge-ai` 同仓加 `crawl/` + `Dockerfile.crawl` + compose 第二服务（Crawl4AI），Go 再接该服务；本期不做

## [变更] 上传三步数据源向导（跨仓，2026-11-16）

- **变更原因**：入库需要本地文件、网页、自定义文本，并在上传前确认列表
- **变更后**：Go 新增 `POST .../documents/text`、`.../documents/url`；Web 三步：选择数据源 → 本次分段 → 确认上传（名称/状态/删除）。见 API v1.62、前端设计 v1.80
- **包含代码**：`internal/knowledge/*`、`cogniforge-web/pages/knowledge/[id].vue`、`useKnowledgeBases.ts`

## [变更] 上传弹窗页脚分层（跨仓，2026-11-16）

- **变更原因**：按钮和内容挤在一起
- **变更后**：去掉重置；操作进弹窗页脚。见前端设计 v1.79
- **包含代码**：`cogniforge-web/pages/knowledge/[id].vue`

## [变更] 检索测试切换方式（跨仓，2026-11-16）

- **变更原因**：测试时要临时换检索方式
- **变更后**：问句框上方芯片 + 右侧栏。见前端设计 v1.77
- **包含代码**：`cogniforge-web/pages/knowledge/[id].vue`；`SearchRequest` 可带 `search_mode` / `rerank`（引擎后续接）

## [变更] 知识库检索方式设置（跨仓，2026-11-16）

- **变更原因**：设置入口应与标签一致；内容改为检索方式而非默认分段
- **变更后**：KB 增 `search_mode` / `rerank_*`；Web 第三标签「设置」。见前端设计 v1.76、库表 v1.27、API v1.60
- **包含代码**：`internal/model/kb.go`、`internal/knowledge/*`、`cogniforge-web/pages/knowledge/[id].vue`

## [变更] 知识库文档独立页（跨仓，2026-11-16）

- **变更原因**：侧栏叠上传和列表不好用
- **变更后**：点卡片进 `/knowledge/:id`；添加文件用大弹窗步骤。见前端设计 v1.75
- **包含代码**：`cogniforge-web/pages/knowledge/`

## [变更] 「设置默认」进标签栏（跨仓，2026-11-16）

- **变更原因**：库默认设置不该跟上传步骤挤在一起
- **变更后**：按钮在文档/检索标签同一行右侧。见前端设计 v1.74
- **包含代码**：`cogniforge-web/pages/knowledge.vue`

## [变更] 上传可点步骤条（跨仓，2026-11-16）

- **变更原因**：步骤标签点了没反应，也不像向导
- **变更后**：可点步骤条，完成打勾、有连线；可回退；无文件时第 2 步禁用。见前端设计 v1.73
- **包含代码**：`cogniforge-web/pages/knowledge.vue`

## [变更] 上传「返回」靠左（跨仓，2026-11-16）

- **变更原因**：返回和重置、上传挤在右边
- **变更后**：「返回」在最左，重置和上传仍靠右。见前端设计 v1.72
- **包含代码**：`cogniforge-web/pages/knowledge.vue`

## [变更] 预览分块超限说明（跨仓，2026-11-16）

- **变更原因**：大文件点预览后内容区是空的，网关 413 被收成看不懂的 HTTP 字样
- **变更后**：超过 50MB 在上传第二步写明原因；前端 Nginx `client_max_body_size` 改为 60MB。见前端设计 v1.71、部署说明 v1.41
- **包含代码**：`cogniforge-web/pages/knowledge.vue`、`cogniforge-web/nginx.conf`

## [变更] 文档抽屉上传区常驻（跨仓，2026-11-16）

- **变更原因**：上传和列表要在同一页；标题栏过高且文档数重复
- **变更后**：上传两步常驻；标题只留库名。见前端设计 v1.70
- **包含代码**：`cogniforge-web/pages/knowledge.vue`

## [变更] 知识库文档抽屉改版（跨仓，2026-11-16）

- **变更原因**：上传弹窗点了没反应；设置不必单独占标签
- **变更后**：文档分页；上传在抽屉内分步；「设置默认」弹窗。见前端设计 v1.69
- **包含代码**：`cogniforge-web/pages/knowledge.vue`、`CfModal.vue`

## [变更] 上传目录用用户名（2026-11-16）

- **变更原因**：用户 ID 看不出是谁；用户名已经全局唯一，适合当目录
- **变更后**：`uploads/documents/{用户名}/{库名}/`。改用户名时搬走该用户目录并更新文档路径。注册和管理员新建都会拒绝重复用户名（`uk_users_name`）
- **包含代码**：`internal/knowledge/service.go`、`internal/user/service.go`

## [变更] 知识库列表搜索（跨仓，2026-11-16）

- **变更原因**：首页需要按关键字找库
- **变更后**：列表上方搜索框，无标签、占位符、自带搜索图标；匹配名称和说明
- **包含代码**：`cogniforge-web/pages/knowledge.vue`；见前端设计 v1.68

## [变更] 知识库文件目录用库名（2026-11-16）

- **变更原因**：相对路径用 UUID，磁盘上对不上知识库名
- **变更后**：`uploads/documents/{用户}/{库名}/`；同名加 `-2`；改名同步搬家。向量检索仍用知识库 ID
- **包含代码**：`internal/model/kb.go`、`internal/knowledge/service.go`；见数据库设计 v1.26、API v1.59

## [变更] 知识库去掉目录层（跨仓，2026-11-16）

- **变更原因**：知识库名就是那一箱文件的名字，目录只是列表分组
- **变更后**：页面不再展示、创建目录；`/knowledge/folders` 接口仍在，暂不删表
- **包含代码**：`cogniforge-web/pages/knowledge.vue`；见前端设计 v1.67

## [变更] 知识库层级说明与目录操作（跨仓，2026-11-16）

- **变更原因**：向量模型必须跟库走；分段默认和本次上传要能分清；「新建目录」不能像普通选项
- **变更后**：编辑时模型只读；设置/上传文案分层；下拉底部分隔 + 小加号 + 强调色
- **包含代码**：`cogniforge-web/pages/knowledge.vue`、i18n；见前端设计 v1.66

## [变更] 模型供应商 Scope + 权限一期（跨仓，2026-11-15）

- **目标**：管理员发布公开模型（共用 Key）；普通用户可建私有；写权限 = owner（仅 private）或 admin
- **库表**：`ai_providers.owner_user_id` / `scope`；`user_settings.preferred_*_provider_id`
- **后端**：List/Get 按可见性；CUD/测连鉴权；设默认区分全站 vs 个人；`GetActiveForChat(userID)`
- **Web**：徽章、admin 公开开关、无 `can_write` 只读、普通用户设个人默认
- **文档**：`docs/04-database` v1.25、`docs/03-api` v1.58

## [变更] 弹窗下拉 + PDF 预览（跨仓，2026-11-15）

- **变更原因**：分段方式下拉被挡住；PDF 预览失败信息不清
- **包含代码**：Web Select `portal=false`；Go `toSharedUploadPath`；AI 缺文件/空 PDF 提示
- **影响范围**：知识库上传第二步

## [变更] 弹窗取消去 X 图标（跨仓，2026-11-15）

- **变更原因**：页脚取消与弹窗右上角关闭重复
- **包含代码**：Web `knowledge.vue` 各弹窗取消去图标
- **影响范围**：知识库页弹窗

## [变更] 卡片悬停操作 + 删除确认（跨仓，2026-11-15）

- **变更原因**：图标常显吵；删除防误触
- **包含代码**：Web 悬停显示操作；删库/删文档确认弹窗文案
- **影响范围**：知识库首页卡片与文档列表删除

## [变更] 知识库卡片图标操作（跨仓，2026-11-15）

- **变更原因**：卡片只有「⋯」，操作不好发现
- **包含代码**：Web `knowledge.vue` 卡片右上改为文档/编辑/删除图标
- **影响范围**：知识库首页卡片

## [变更] CfModal 内 Select 下拉抬层（跨仓，2026-11-15）

- **变更原因**：弹窗里点目录等下拉看不见，像卡顿/点不动
- **包含代码**：Web `main.css` / `CfModal`；Select content z-300
- **影响范围**：所有 CfModal 内的 USelect / Menu / Popover

## [变更] 文档预览 / Markdown 编辑（跨仓，2026-11-15）

- **变更原因**：知识库右侧预览只能看，无法改 Markdown
- **包含代码**：Go `PUT .../documents/:docId/content`；Web 预览/编辑切换
- **影响范围**：md/txt/html；保存默认重新解析

## [变更] 阶段3 知识库设置 + 权限占位（跨仓，2026-11-15）

- **变更原因**：默认分段/检索需可配置；库级 ACL 先占位
- **包含代码**：Web 抽屉「设置」；Go `visibility` 暂强制 private
- **影响范围**：知识库模块；组织共享后续再做

## [变更] 阶段2 检索 Top-K / 最低分（跨仓，2026-11-15）

- **变更原因**：检索测试与缺省参数应跟知识库配置走
- **包含代码**：Go `SearchByUser` 回落 KB；Web 检索面板 Top-K / min_score
- **后续**：阶段3 设置页编辑默认值 + 权限占位

## [变更] 阶段1 上传分段 + 分块预览（跨仓，2026-11-15）

- **变更原因**：对标 Ragflow/Dify，上传前可调分段并预览
- **包含代码**：AI `factory`/`preview`；Go upload form + `documents/preview` + KB 默认字段；Web 两步上传
- **影响范围**：知识库上传；重启 Go AutoMigrate；部署 AI 后预览可用
- **后续**：阶段2 检索 Top-K/最低分；阶段3 设置页 + 权限占位

## [变更] CfModal 叠在抽屉上可点（跨仓，2026-11-15）

- **变更原因**：知识库侧栏打开后再开上传弹窗，看得见但点不动（Dialog 锁住 body 指针事件）
- **包含代码**：Web `CfModal.vue`；`knowledge.vue` 未选文件提示
- **影响范围**：所有从 `USlideover` 再开 `CfModal` 的场景

## [变更] 知识库目录分组（跨仓，2026-11-15）

- **变更原因**：创建知识库时需要按目录归类，并支持「+」新建目录
- **包含代码**：`knowledge_folders` + `folder_id`；Web 创建表单下拉+加号；列表按目录分段
- **影响范围**：知识库模块；重启 Go 跑 AutoMigrate

## [变更] 知识库文档可预览（跨仓，2026-11-15）

- **变更原因**：文档列表无法点开查看正文
- **包含代码**：Go `GET .../documents/:docId`；Web 抽屉加宽为列表+右侧预览
- **影响范围**：知识库模块；md/txt/html 可预览，pdf/docx 暂提示不支持

## [变更] 客服场景验收（2026-11-15）

- **变更原因**：按清单自测 Agent+KB+工作流+评估
- **结果**：知识库「客服政策」5 文档 completed；Agent 勾选 KB 测 ORD-10086/10087；工作流至审批+通知；评估集「客服政策与边界」6/6 pass
- **遗留**：工作流 end 节点偶发停在 running（见 known-issues §10）

## [变更] pgvector 回滚/维度重建（跨仓，2026-11-15）

- **变更原因**：解析后连接报 `transaction is aborted`；换智谱 embedding-3（2048 维）后与旧表维度冲突
- **包含代码**：`cogniforge-ai/services/rag/vector_store/pgvector_store.py`
- **影响范围**：知识库解析/检索；部署后需重传或重新解析文档
- **运维**：生产启用智谱为向量默认（`embedding-3`）

## [变更] AI 上传路径对齐 + local embedder 回退（跨仓，2026-11-15）

- **变更原因**：客服政策知识库 5 篇文档解析失败；路径落在宿主机 `/opt/data/cogniforge/uploads`，容器只挂 `/app/uploads`；`EMBEDDER_TYPE=local` 时镜像无 sentence-transformers
- **包含代码**：`cogniforge-ai` `app/routers/rag.py`、`services/rag/embedding/__init__.py`、`docker-compose-ai.yml`
- **影响范围**：知识库解析/检索；部署后需对失败文档「重新解析」
- **跨仓**：本仓文档 `03-known-issues.md` §8

## [变更] Agent 对话查询失败（2026-11-14）


- **变更原因**：`POST /agents/:id/chat` 返回「查询 Agent 失败」，而 `GET /agents/:id` 正常
- **根因**：`AgentChat` 用匿名 struct + Select，GORM 无法走 `agents` 表名
- **包含代码**：`internal/agent/handler.go`
- **影响范围**：智能体对话；需重新部署后生效

## [变更] 工作流执行空 500（2026-11-13）

- **变更原因**：生产点「执行」报错；API 500 空 body；调试接口正常
- **包含代码**：`workflow_engine.go` generateID→uuid；`llm.go` 无 prompt 兜底；`JSONRecovery`
- **影响范围**：`POST /api/v1/workflows/:id/execute`；需重新部署 Go 服务后生效
- **跨仓**：Web 增加 LLM「用户提示」配置（`pages/workflows/[id].vue`）

## [变更] 前端 SSE 流式加固（跨仓 Web，2026-11-11）

- **Web**：`utils/sseStream.ts`；Playground / Agent / 提示词试跑共用；连接重试 1 次；中途断线保留已收文字
- **下一步**：对话页冒烟停生成 + 断网场景

## [变更] 评估页聊天模型下拉（跨仓 Web，2026-11-09）

- **Web**：`/evals` 目标 model / prompt 时，聊天模型从 `GET /api/v1/models` 下拉，不再手抄
- **下一步**：刷新评估页冒烟；列表空时确认提示去模型页

## [变更] 卡片小字跟厂商（2026-11-08）

- **原因**：`provider` 默认 openai，页面又把它说成可选模板，保存后小字停在 OpenAI
- **包含**：Web 新增不预选，预览小字；Go 列表把 openai+已知其它地址改成对应厂商键（智谱地址 → `zhipu`）
- **下一步**：打开模型页看已有智谱卡片小字；新加时先点「智谱 BigModel」

## [变更] 智谱 BigModel（2026-11-08）

- **包含**：`provider=zhipu`；默认免费 `glm-4.7-flash`；Catalog 免费优先；`aiOpenAIPath` 支持 `/v4`
- **Web**：模型页类型「智谱」+ 提示先用免费 Flash
- **下一步**：填 Key 后设为对话默认；按控制台资源包选用 `glm-4.5-air` 等

## [变更] 模型页快捷模板不锁死（2026-11-08）

- **包含**：Update 可选 `provider`；Web 模板预填 + 模型手填 +「自定义兼容」
- **下一步**：用户按 Key 自配智谱/其它 OpenAI 兼容端点

## [变更] 17.14 Agent 对话 variables（2026-11-07）

- **包含**：`POST /agents/:id/chat` 可选 `variables`；Playground 变量表单 + 必填校验；`useAgentChat` 透传
- **下一步**：17.16 Tags / 17.15 行级 diff；线上冒烟 W0–W3

## [变更] Agent 构成一览（跨仓 Web，2026-11-07）

- **Web**：详情「构成一览」；新建「从哪开始 / 它是谁 / 它能用什么」
- **下一步**：~~17.14~~；线上冒烟 W0–W3

## [变更] 17.11 从 Skill 导入提示词（2026-11-06）

- **包含**：`POST /prompts/import` 增加 `skill_id`；`ImportFromSkill`；提示词页导入可选 Agent 或 Skill
- **下一步**：~~17.14~~ / 17.16 Tags / 17.15 行级 diff

## [变更] 阶段十八 W3：审批 / 超时 / 锁（2026-10-26）

- **包含**：approve/reject/callback；`wait_until` 扫描；resume Redis 锁；`idempotency_key`；前端审批按钮
- **下一步**：部署冒烟 W0–W3；提示词 P2 / 17.0 可并行

## [变更] 阶段十八 W2：checkpoint + resume（2026-10-26）

- **包含**：`workflow_checkpoints`；`wait` 节点；`POST .../resume`、`GET .../checkpoints`；前端继续/取消
- **下一步**：~~W3~~

## [变更] 阶段十八 W1：node_runs（2026-10-26）

- **包含代码**：`model.WorkflowNodeRun`；引擎持久化；执行详情 `node_runs`；Web 画布高亮
- **下一步**：~~W2~~ → ~~W3~~

## [变更] 阶段十八 W0：LLM/Agent 接真（2026-10-26）

- **变更原因**：模拟节点无法验收 Agent 编排
- **包含代码**：`internal/engine/nodes/llm.go`、`agent.go`；`NewEngineWithDeps`；`router` 注入；`ExecutionContext.UserID`
- **下一步**：~~W1~~ → ~~W2~~ → ~~W3~~

## [变更] 阶段十八立项：工作流 + Checkpoint（2026-10-26）

- **变更原因**：Agent 平台需要可恢复编排；LLM/Agent 节点仍为模拟；无 checkpoint
- **路线**：加强现有 Vue Flow + Go `WorkflowEngine`（不嵌 n8n / 不做 Java 状态机引擎）
- **详细设计**：`docs/01-requirements/10-workflow-checkpoint-design.md` v1.0
- **排期**：W0 接真 → W1 node_runs → W2 checkpoint/resume → W3 审批/超时
- **下一步开工**：~~W0~~ → ~~W1~~ → ~~W2~~ → ~~W3~~ → 部署冒烟

## [变更] 阶段十七 P1：试跑 / 变量表单 / 顶栏邮箱（2026-10-24）

- **变更原因**：工业闭环已可用，但验人设要开评估集、变量靠手写 JSON、同名用户难区分
- **包含代码（web）**：`pages/prompts.vue` 试跑；`pages/evals.vue` + `PromptVarForm`；`layouts/default.vue` 顶栏邮箱；`utils/promptVars.ts`
- **复用**：试跑 = `POST /prompts/:id/render` + `POST /chat/stream`（不新增后端接口）
- **状态**：17.10 / 17.12 / 17.13 ✅；17.0 仍需线上冒烟确认

## [变更] 评估公开业务标准审计（2026-10-17）

- **结论**：产品内质量回归 MVP ✅；企业/公开评测平台 ❌（缺 16.6 异步、Run 对比、导出、CI）
- **详细**：`docs/01-requirements/08-eval-system-design.md` v1.5

## [变更] 提示词来源 + 再导入策略（2026-10-17）

- **变更原因**：同 Agent 多次导入加 (2) 不好；需要来源可追溯
- **设计**：`source_type/id/name`；同来源再导入发新版本；名称仍用户内唯一
- **详细**：`docs/01-requirements/09-prompt-engineering-design.md` v2.3

## [变更] 提示词名称唯一、无编码（2026-10-17）

- **变更原因**：不另设 slug；导入/新建同名会撞
- **设计**：`uk_prompts_user_name`；新建冲突报错；删前改名释放；UI 不展示 UUID
- **详细**：`docs/01-requirements/09-prompt-engineering-design.md` v2.2

## [变更] 用户名格式规范（2026-10-17）

- **变更原因**：禁止空格并统一注册/管理端校验
- **包含代码**：`internal/util/username.go`；auth/user 创建改名；Web `utils/username.ts`、注册页、用户管理页
- **规则**：2–20 字；无空格；字母、数字、`_`、`-`、中文

## [变更] 补 purge-seed-admin 脚本（2026-10-17）

- **变更原因**：运维要能在库上手动清种子账号，不只靠启动时 Go 代码
- **脚本**：`scripts/purge-seed-admin.sh` / `scripts/purge-seed-admin.sql`（预览同名后物理删 `admin@cogniforge.local`）
- **用法**：服务器上 `PG_CONTAINER=pgsql ./scripts/purge-seed-admin.sh`

## [变更] 用户名唯一 + 清理种子 admin（2026-10-17）

- **变更原因**：线上两个 `name=admin`（`admin@cogniforge.local` 与 foxmail）导致同站数据互不可见；种子账号每次启动可能重建
- **包含代码**：`model.User` `uk_users_name`；注册/创建/改名校验；`PrepareUserNameUniqueness`（AutoMigrate 前：物理删种子邮箱、释放软删占用的 name、活跃同名只留最早一条）；`InitDefaultAdmin` 仅空库创建；删用户前改名改邮箱释放唯一键
- **线上**：已软删 `admin@cogniforge.local`；Cursor 浏览器已清掉该账号 cookie；部署后 Purge 会物理清种子行并加唯一索引
- **说明**：邮箱、用户名全局唯一；**密码不要求唯一**（bcrypt 哈希后无法合理做跨用户查重）
- **运维脚本**：见上节 `purge-seed-admin`

## [变更] 阶段十七任务表对齐（2026-10-17）

- **变更原因**：工业闭环已写完，但阶段十七表仍写 17.5/17.6 未开始；需列出剩余项
- **包含文档**：本文件 §阶段十七；`docs/01-requirements/09-prompt-engineering-design.md` v2.1
- **剩余（摘要）**：P0 部署冒烟；P2 行级 diff、Tags；P3 归档与 e2e（试跑/变量表单/Skill 导入/对话 variables 已完成）

## [变更] 提示词工业闭环（2026-10-17）

- **变更原因**：要可上线：发布门禁、变量契约、Agent 绑定、评估代入
- **包含代码**：`internal/model/prompt.go`、`internal/prompt/*`、`agent`、`eval`；需求 09 v2.0；API v1.33
- **跨仓库**：cogniforge-web `/prompts` `/agents` `/evals`

## [变更] 提示词删除 / 对比 / 变量预览（2026-10-17）

- **变更原因**：模块过薄；缺版本删除与并排对比
- **包含代码**：`internal/prompt/*`；cogniforge-web `/prompts`、e2e；需求 09 / API v1.32
- **跨仓库**：cogniforge-web 同步

## [变更] COGNIFORGE_PORT（2026-10-17）

- **变更原因**：共享 `.env` 下通用 `PORT` 易与 AI 8086 混淆
- **包含代码**：`cmd/server/main.go`、`configs/config.yaml`、`.env.example`；部署文档 v1.39
- **变更前 vs 变更后**：~~`PORT`~~ → `COGNIFORGE_PORT`（仍兼容旧 `PORT`）

## [变更] compose 业务配置一律 .env（2026-10-17）

- **变更原因**：compose `environment` 写死 `COGNIFORGE_API_URL` 等，与共享 `.env` 冲突且难改
- **包含代码**：`docker-compose.yml`、`cogniforge-ai/docker-compose-ai.yml`、`.env.example`；部署文档 v1.38
- **变更前 vs 变更后**：~~compose 写死 GIN_MODE / AI_SERVICE_URL / COGNIFORGE_API_URL / REDIS_*~~ → 只 `env_file: .env`
- **跨仓库**：cogniforge-ai 同步；服务器 `.env` 须含 `RAG_PYTHON_URL`、`COGNIFORGE_API_URL`

## [变更] 修 web_search 对话 500（2026-10-17）

- **变更原因**：开「网络搜索」问天气时 HTTP 500 空包；Tavily keyless 非 200 时 `return nil, err`（err 仍为 nil）→ `(nil,nil)` → 解引用 panic
- **包含代码**：`internal/mcp/web_search.go`、`executor.go`；`chat` 工具系统提示 + `tool_choice=auto`；单测
- **变更后**：搜索失败降级为工具 JSON `status=error`，对话不崩；引导模型先调工具再答

## [变更] LLM 传输层设计（Completions / Responses）（2026-10-17）

- **变更原因**：要在保留现有 `/chat/completions` 的同时，可切换到 `/responses`（官方联网等）
- **包含文档**：`docs/02-architecture/01-technical-architecture.md` §3.1
- **设计**：对内 DTO 不变；`LLMTransport` + Completions/Responses Adapter；`ai_providers.api_protocol` 切换
- **实现**：尚未写代码；先抽 Completions，再加 Responses

## [变更] CD 等 CI 成功再部署（2026-10-17）

- **变更原因**：CI/CD 并行 `on.push` 时测试失败仍可能部署
- **包含代码**：三仓 `.github/workflows/cd.yml`；deploy / github-cicd-template skill
- **变更前 vs 变更后**：~~CD `on.push`~~ → `workflow_run` 监听 CI success + main
- **跨仓库**：cogniforge-ai / cogniforge-web 同步；详见 `docs/06-devops/01-deployment.md`

## [变更] 修 cogniforge-ai Docker 构建（2026-10-16）

- **变更原因**：`pip install .` 缺 README + hatch 找不到包 → CD build 失败
- **包含代码**：`cogniforge-ai/Dockerfile`、`.dockerignore`、`pyproject.toml`
- **跨仓库**：部署说明见 `docs/06-devops/01-deployment.md`

## [变更] GHCR 镜像扁平化（2026-10-16）

- **变更原因**：与 ai-job-hunter 一致，让 `GITHUB_TOKEN` 首次推送自动绑仓库
- **包含代码**：三仓 CD + compose；`docs/06-devops/01-deployment.md`
- **变更前 vs 变更后**：~~`owner/cogniforge/<name>`~~ → `owner/<name>`（name = 仓名）
- **跨仓库**：cogniforge-ai / cogniforge-web 同步；服务器 compose 须手工改 image 行

## [变更] CD GHCR 改用 GITHUB_TOKEN（2026-10-16）

- **变更原因**：`IMAGE_REGISTRY_TOKEN` 登录 ghcr.io 报 `denied: denied`
- **包含代码**：三仓 `.github/workflows/cd.yml`；文档 `docs/06-devops/01-deployment.md`
- **变更前 vs 变更后**：~~PAT Secret~~ → Actions 自带 `GITHUB_TOKEN` + `packages: write`

## [变更] 16.5 llm_judge（2026-10-15）

- **变更原因**：开放式回答需要裁判模型，而非关键词
- **包含代码**：`internal/eval/llm_judge.go`；运行循环分支
- **变更前 vs 变更后**：~~一律 skip~~（2026-10-15）→ 解析 score；失败降级 skip

## [变更] MCP Streamable HTTP（2026-10-18）

- **变更原因**：飞书等第三方需标准 MCP，不能只靠简化网关
- **包含代码**：`internal/mcp/http_client.go`；Registry 发现；Agent/Playground 注入前 Ensure
- **能力**：initialize / tools/list / tools/call；JSON 与 SSE 响应；Session 头；旧网关回退
- **未做**：托管 stdio（npx 飞书包）

## [变更] MCP 内置明细 + 飞书配置路径（2026-10-18）

- **变更原因**：MCP 列表只有「内置」标签；新建表单无法指导飞书等第三方配置
- **包含代码**：`internal/model/mcp.go`（description/tools metadata、Enabled）；`internal/mcp/{handler,service,registry}.go`；Web `pages/mcp.vue` + i18n
- **能力**：点行看工具名/参数；HTTP 创建（名称/说明/URL/鉴权/启用）；禁止创建 built-in

## [变更] 16.4.2 评估 Agent MCP（2026-10-15）

- **变更原因**：工具题（天气等）评估必须走工具循环
- **包含代码**：`internal/eval/{service,handler}.go`；`router` 注入 Registry
- **变更前 vs 变更后**：~~agent 仅普通 Chat~~（2026-10-15）→ 按 `agents.tools` 注入并 `ChatWithTools`

## [变更] 阶段十七：提示词工程一期（2026-10-15）

- **变更原因**：评估要对比多版 system prompt；提示词应作为可版本化资产
- **详细设计**：`docs/01-requirements/09-prompt-engineering-design.md`
- **包含代码**：`internal/model/prompt.go`、`internal/prompt/*`；评估 Run 扩展；Web `/prompts` + `/evals` 表单
- **变更前 vs 变更后**：~~提示词只在 Agent 字段~~（2026-10-15）→ 提示词库 + 版本 + 评估联动
- **跨仓库**：cogniforge-web `pages/prompts.vue`、`composables/usePrompts.ts`、`pages/evals.vue`、nav/i18n

## [变更] 阶段十六：设计评估体系立项并落地骨架（2026-10-15）

- **变更原因**：产品 FT-020 模型评估；需要可重复的质量考试卷，而不只靠人工点对话
- **详细设计**：`docs/01-requirements/08-eval-system-design.md`
- **包含代码**：`internal/model/eval.go`、`internal/eval/*`；Web `pages/evals.vue`、`composables/useEvals.ts`
- **变更前 vs 变更后**：~~无评估模块~~（2026-10-15）→ 评测集/用例 CRUD + 同步跑模型 contains/exact 打分 + 配置菜单入口
- **跨仓库**：cogniforge-web `/evals`

## [变更] Playground MCP + Registry 注入（2026-10-15）

- **变更原因**：`agentHandler.SetMCPRegistry` 从未在 router 调用，Agent 勾选工具也不生效；Playground 无 Agent 时无法查天气等实时信息
- **包含代码**：`router` 注入 Registry；`chat.InjectMCPTools` / `ChatStream` 支持 `mcp_servers`；Web 默认开「网络搜索」
- **变更前 vs 变更后**：~~Registry 未注入 + Playground 无 MCP~~（2026-10-15）→ 两端可用；无 Agent 时默认 `web_search`
- **跨仓库**：cogniforge-web `PlaygroundConfigPanel` / `playground.vue`

## [变更] Agent 流式 MCP 工具循环修复（2026-10-15）

- **变更原因**：对话页默认 `stream=true`，工具循环被跳过；查天气等实时问题模型只能说「不支持」
- **包含代码**：`internal/agent/handler.go`、`internal/chat/{dto,service}.go`、`internal/mcp/registry.go`；Web `playground.vue`（兼容 `data.choices`）
- **变更前 vs 变更后**：~~流式不跑工具~~（2026-10-15）→ 有工具先 `ChatWithTools` 再 SSE 最终回复；按 Agent 勾选 Server 注入
- **影响范围**：`POST /api/v1/agents/:id/chat`；普通 Playground（不选 Agent）仍无 MCP
- **跨仓库**：cogniforge-web 同步解析 Agent JSON 响应

## [变更] 排队消息带附件（2026-10-12）

- **变更原因**：流式中入队此前拒绝文件；阶段十三后应支持
- **包含代码**：`ConversationQueueItem.Attachments`；Web `enqueueFromComposer` / `drainQueueIfNeeded` / `PlaygroundQueueBar`
- **变更前 vs 变更后**：~~排队禁文件~~（2026-10-12）→ 排队可带已上传 `attachments`，出队照常 RAG
- **影响范围**：Playground 排队；上传中仍不可入队

## [变更] Agent 对话 RAG 注入（2026-10-12）

- **变更原因**：Playground 选 Agent 时走 `/agents/:id/chat`，此前不读 attachments / 不做检索
- **包含代码**：`chat.InjectRAGSystemIfNeeded`；`internal/agent/handler.go`；`router` 注入 KnowledgeService
- **变更前 vs 变更后**：~~仅 playground stream 有 RAG~~（2026-10-12）→ Agent 聊天同样支持附件与 `rag_kb_ids`
- **影响范围**：`POST /api/v1/agents/:id/chat`

## [变更] 阶段十三 13.6 端到端链路验收（2026-10-11）

- **变更原因**：阶段十三代码已齐，补自动化联调覆盖关键路径
- **包含代码**：`internal/chat/rag_test.go`（`TestStage13_E2E_*`）
- **变更前 vs 变更后**：~~13.6 🔴~~（2026-10-11）→ 13.6 ✅；人工 PDF 验收清单仍见需求文档 §10
- **影响范围**：阶段十三全部子项完成；下一优先级见文末「下一阶段」

## [变更] 阶段十五 15.5 code_execute 沙箱（2026-10-11）

- **变更原因**：内置工具 `code_execute_*` 此前为占位，无法真正跑代码
- **包含代码**：`internal/mcp/code_execute.go`（python3/node/go 子进程 + 超时 + 输出截断 + 精简环境变量）
- **变更前 vs 变更后**：~~placeholder 文案~~（2026-10-11）→ 本地沙箱执行；`CODE_EXECUTE_DISABLED=1` 可关
- **影响范围**：MCP 内置工具；非 Docker 网络隔离，生产若需强隔离后续再换容器

## [变更] 阶段十三 13.5 RAG Top-K 配置（2026-10-11）

- **变更原因**：检索片段数与最低分需可调，默认走环境变量，对话页可覆盖
- **包含代码**：`configs/config.yaml`、`internal/config`、`internal/chat/rag.go`、`dto.go`；Web `PlaygroundConfigPanel` / `params.rag_*`
- **变更前 vs 变更后**：~~写死 top_k=3 / min_score=0.5~~（2026-10-11）→ `RAG_TOP_K` / `RAG_MIN_SCORE` / `RAG_MAX_TOKENS` + 请求体 `rag_top_k` / `rag_min_score`
- **影响范围**：chat/stream；下一步 13.6 端到端联调

## [变更] 阶段十三 13.3 前端附件上传（2026-10-11）

- **变更原因**：发送框需粘贴/拖入/选择 PDF 等文件，上传知识库后随消息带 `attachments[]`
- **包含代码**（cogniforge-web）：`pages/playground.vue`、`utils/chatAttachments.ts`、`composables/useConversations.ts`、`i18n/messages.ts`
- **变更前 vs 变更后**：~~13.3 🔴~~（2026-10-11）→ 13.3 ✅；无 KB 时自动创建 `Playground` 知识库
- **影响范围**：Web Playground；排队消息暂不支持文件；气泡附件芯片已一并展示（覆盖 13.4 基础）

## [变更] 阶段十三 13.2 RAG 检索注入（2026-10-11）

- **变更原因**：对话时按 `rag_kb_ids` / 会话绑定 / 附件所属知识库做 Top-K 检索并注入 system
- **包含代码**：`internal/chat/rag.go`、`internal/chat/handler.go`、`internal/knowledge/service.go`（`SearchByUser`）、`internal/router/router.go`
- **变更前 vs 变更后**：~~13.2 🔴~~（2026-10-11）→ 13.2 ✅；检索失败仅跳过该 KB，对话继续
- **影响范围**：`POST /api/v1/chat/stream`；默认 top_k=3、min_score=0.5；前端附件 UI 仍待 13.3

## [变更] 阶段十三 13.1 Attachments DTO（2026-10-11）

- **变更原因**：门槛已满足，开工阶段十三；先落地请求/会话字段，再接检索
- **包含代码**：`internal/chat/dto.go`、`internal/model/conversation.go`、`internal/chat/conversation.go`、`internal/chat/attachment_test.go`
- **变更前 vs 变更后**：~~13.0/13.1 🔴~~（2026-10-11）→ 13.0/13.1 ✅；下一步 13.2 ChatService RAG 检索注入
- **影响范围**：Go chat DTO + conversations 表字段；前端上传 UI 仍待 13.3

## [变更] 阶段十四 Chat 记忆方案（2026-08-27）

- **变更原因**：Playground / Agent 只有聊天存档，没有短期窗口和跨会话长期记忆；Agent `memory_turns` 字段空转
- **详细需求**：`docs/01-requirements/05-chat-memory.md`
- **变更前 vs 变更后**：~~MEM-001/002/003 仅 PRD 条目、无落地设计~~（2026-08-27）→ 场景 + 技术 + 四步排期；代码未改
- **影响范围**：阶段十四；依赖 embedding 才做长期；不替代阶段十三知识库文件
- **最新更新**（2026-09-02）：Python 直调上游 LLM，Go 只发 JWT 临时凭证（Redis 缓存，TTL 5min），屏障降级走 Go 代理；HMAC key 复用 `JWT_SECRET`

## [变更] 对话与向量默认分开（2026-08-25）

- **变更原因**：DeepSeek 聊天模型没有 embeddings，知识库不能跟对话共用一条默认
- **包含代码**：Go `ai_providers.capabilities / embedding_model / is_default_embedding`；Web 模型页；Python 回调不再塞对话模型名
- **变更前 vs 变更后**：~~一个默认供应商同时用于聊天和向量~~（2026-08-25）→ 对话默认与向量默认分开选

## [变更] 修复 RAG 分块死循环（2026-08-22）

- **变更原因**：知识库 reprocess 把 613 字切成 10 万块，Go `/embeddings` 502
- **包含代码**：`cogniforge-ai/services/rag/splitters/recursive_splitter.py`、`tests/test_recursive_splitter.py`
- **变更前 vs 变更后**：~~`start = end - overlap` 在文末不前进~~（2026-08-22）→ 始终前进，切完即停
- **影响范围**：文档解析分块；PyCharm 热重载会加载新 splitter

## [变更] 顶栏菜单整理（2026-08-22）

- **变更原因**：按约定收拢配置，用量进头像
- **包含代码**：Web `constants/nav.ts`、`layouts/default.vue`；文档 `03-ui-redesign-shadcn.md` §4.1
- **变更前 vs 变更后**：~~顶栏 9 项平铺含 Usage/Monitor/Models/Keys~~（2026-08-22）→ 顶栏 6 项；配置下拉模型/密钥；用量与监控在头像

## [变更] 阶段十三：发送框文件等 RAG 就绪（2026-08-22）

- **变更原因**：发送框已能贴图片；PDF 等文件必须等 RAG 完全可用，否则会把全文塞进对话
- **包含代码**：本文排期；需求 `docs/01-requirements/04-playground-files-rag.md`
- **状态**：🔴 未开始；**门槛未满足前禁止开工**
- **变更前 vs 变更后**：~~文件能力没有正式排期~~（2026-08-22）→ 锁定为阶段十三，依赖 RAG 闭环

## [变更] 发送框粘贴访达文件（2026-08-22）

- **变更原因**：复制本地图片文件粘贴进发送框无效
- **包含代码**：Web `chatImages.ts` / `playground.vue`
- **变更前 vs 变更后**：~~只认剪贴板里的 image/* 条目~~（2026-08-22）→ 访达复制的图片文件也能贴进发送框

## [变更] 排队编辑走发送框（2026-08-22）

- **变更原因**：行内弹层和发送区取消按钮不好用
- **包含代码**：Web `PlaygroundQueueBar.vue`、`playground.vue`；需求 `03-chat-queue-insert.md`
- **变更前 vs 变更后**：~~点文字弹出编辑框~~（2026-08-22）→ 点编辑进发送框；该行「编辑中 ×」取消

## [变更] Playground 排队 + 插入（2026-08-21）

- **变更原因**：流式连问与改中间一问
- **包含代码**：Go `message_queue`；Web `PlaygroundQueueBar.vue` / `playground.vue`；需求 `01-requirements/03-chat-queue-insert.md`
- **影响范围**：conversations API、DB JSONB、跨仓库前端；插入为硬截断 + 确认
- **变更前 vs 变更后**：~~流式中只能干等 / 无法从中间改问~~（2026-08-21）→ 可排队；可插入并截断后续

## [变更] Playground 历史搜索（2026-08-21）

- **变更原因**：对话多了难找
- **包含代码**：`PlaygroundHistoryPanel.vue`；文档 `03-ui-redesign-shadcn.md`
- **变更前 vs 变更后**：~~只能滚列表找~~（2026-08-21）→ 按标题本地搜索

## [变更] Playground 上传发图（2026-08-21）

- **变更原因**：用户需要把图片发给识图模型
- **包含代码**：Go `ChatMessage.Content any`；Web `chatImages.ts` / `playground.vue`；历史 `messages.images`
- **影响范围**：chat/stream、agents/:id/chat、conversations 存档
- **变更前 vs 变更后**：~~只能发文字~~（2026-08-21）→ 可附图；须选用支持 vision 的模型

## [变更] Playground 聊天图片展示（2026-08-21）

- **变更原因**：回复里的图片链接/Markdown 图看不成图
- **包含代码**：`cogniforge-web/utils/chatMarkdown.ts`、`pages/playground.vue`
- **影响范围**：仅前端渲染；API / 存档格式不变
- **变更前 vs 变更后**：~~图片 URL 当普通文字~~（2026-08-21）→ 渲染为图片并可点开
- **不做**：上传发图、多模态 vision

## [变更] Playground 历史置顶（2026-08-21）

- **变更原因**：常用对话需要固定在历史列表顶部
- **包含代码**：Go `internal/model/conversation.go`、`internal/chat/conversation*.go`；Web `PlaygroundHistoryPanel.vue`、`playground.vue`、`useConversations.ts`
- **影响范围**：`chat_conversations.pinned`；列表排序置顶优先；跨仓库前端同步
- **变更前 vs 变更后**：~~历史仅按更新时间倒序~~（2026-08-21）→ 可 pin/unpin，置顶段单独展示

## [变更] QQ SMTP 发信（2026-08-20）

- **变更原因**：DuckDNS 无法做 Resend 发信域名；改用 QQ 邮箱 SMTP 授权码
- **包含代码**：`internal/mail/smtp.go`；默认 `MAIL_PROVIDER=smtp`
- **怎么开**：QQ 邮箱开 SMTP → 授权码写入 `.env` 的 `SMTP_PASSWORD`

## [变更] Resend 邮件重置（2026-08-20）

- **变更原因**：用户选定 Resend 做免费发信
- **包含代码**：`internal/mail`；auth forgot/reset；Web 忘记/重置页；Redis `cogniforge:pwdreset:*`
- **配置**：`.env` 中 `RESEND_API_KEY`、`MAIL_FROM`
- **变更前 vs 变更后**：~~仅管理员临时密码~~（2026-08-20）→ 可邮件自助；未配 Key 时前端仍显示管理员指引

## [变更] 忘记密码（2026-08-20）

- **变更原因**：登录缺少忘记密码；无邮件服务，不能做邮箱链接重置
- **包含代码**：`POST /admin/users/:id/reset-password`；`/forgot-password`；用户管理重置
- **变更前 vs 变更后**：~~无入口~~（2026-08-20）→ 管理员生成临时密码；邮件自助版以后再做

## [变更] 渐变氛围壳（2026-08-19）

- **变更原因**：两侧空白显得隔离；想要 JetBrains 那种光从中间漫出来的感觉
- **包含代码**：`cogniforge-web` 主题 `--cf-bg-aura`、Dashboard 半透明卡片、顶栏透底
- **变更前 vs 变更后**：~~铺满拉内容 / 硬白卡片~~（2026-08-19）→ 背景满屏渐变，内容 1200px 居中

## [变更] 控制台铺满窗口（2026-08-19）

- **变更原因**：宽屏左右留白、Dashboard 下两列与上面卡片不对齐
- **包含代码**：`cogniforge-web` `.cf-page` / 顶栏 / Dashboard
- **变更前 vs 变更后**：~~1120px 居中窄栏~~（2026-08-19）→ 铺满可用宽度；下两列 1:1

## [变更] Usage 空数据进度条（2026-08-19）

- **变更原因**：用量为 0 时卡片进度条仍在滑动，像还在加载
- **包含代码**：`cogniforge-web/pages/usage.vue`
- **变更前 vs 变更后**：~~UProgress 把 0 当成不确定进度~~（2026-08-19）→ 静止空槽；趋势 0 不画矮柱

## [变更] 会话页加载卡死 + 细权限后期排期（2026-08-19）

- **变更原因**：Sessions 用裸 `$fetch('/api/v1/settings/sessions')`，不带 JWT、还打到 Nuxt 自己，请求挂起，「其他会话」一直转圈，页面像卡死
- **包含代码**：`composables/useSessions.ts`、`components/SessionsSection.vue`、`e2e/sessions.spec.ts`
- **变更前 vs 变更后**：~~Nuxt `$fetch` 无 Token / 错地址~~（2026-08-19）→ `useApi` 打 Go `/api/v1/settings/sessions`；列表强制为数组
- **不做（后期）**：细权限码接到接口、自定义角色真正挡门。现在仍只用 `admin` / `user`

## [变更] 修复改密码未带 JWT（2026-08-19）

- **变更原因**：设置页改密码用裸 `$fetch`，不走 `useApi`，请求没有 Authorization，本地还打不到 Go
- **包含代码**：`SecuritySection.vue`；Go ChangePassword 错误码；`internal/user/password_test.go`；`e2e/password.spec.ts`
- **变更前 vs 变更后**：~~无 Token 的 `$fetch`~~（2026-08-19）→ `useApi().post`；旧密码错 5011；测试覆盖成功/错旧密/弱密/无登录

## [变更] 按钮能点用主题实心色（2026-08-19）

- **变更原因**：浅青绿软底看起来像禁用；禁用又残留绿色
- **包含代码**：`cogniforge-web` `CfButton` + `main.css`；文档 `03-ui-redesign-shadcn.md` §2.8
- **测试**：前端 `pnpm test`（按钮映射 + 配额）；`pnpm test:e2e`（登录 / 注册按钮 / 对话发送禁用）；Go `internal/quota` 新用户默认限额 HTTP
- **变更前 vs 变更后**：~~主按钮 soft 淡底~~（2026-08-19）→ 保存/登录/确认实心主题色；灰 = 不能点

## [变更] 阶段十二配额落地（2026-08-18）

- **变更原因**：按方案一实现，避免 Playground 无限刷共用 Key
- **包含代码**：Go `internal/quota`、聊天须登录、Web `/usage` / Playground 额度条 / Dashboard 条 / admin 策略
- **变更前 vs 变更后**：~~仅有设计文档~~（2026-08-18）→ 代码已落地；未登录不能 `/chat/stream`；超限 5016

## [变更] 阶段十二 配额（2026-08-18）

- **变更原因**：Playground 走共用模型 Key，可被无限使用
- **详细设计**：`docs/01-requirements/02-quota-design.md`
- **包含代码**：本文为排期；落地后 Go `internal/quota`、Web `/usage` 与 Playground 额度条
- **变更前 vs 变更后**：~~无额度~~（2026-08-18）→ 必须登录 + 日/月限额 + 图表；Java 计费服务仍不启用

## [变更] 未配置模型时友好提示（2026-08-16）

- **变更原因**：没填 API Key、没设默认模型时，对话会返回 `Mock stream response...`，用户以为模型在说话
- **包含代码**：Go `internal/chat`、`internal/agent/handler.go`、`internal/response`；Web `pages/playground.vue`、`i18n/messages.ts`
- **影响范围**：`POST /api/v1/chat/stream`、`/chat/completions`、`/agents/:id/chat`；智能体对话改为走真实 ChatService
- **变更前 vs 变更后**：~~SSE 输出 mock 文本~~（2026-08-16）→ HTTP 503，业务码 `4010`，提示去「模型」页填写 Key 并设默认模型

## [变更] 前端 Docker 钉 pnpm@9（2026-08-16）

- **变更原因**：CD 构建 web 镜像时 `npm install -g pnpm` 装到最新 10/11，依赖构建脚本被默认拦截，`nuxt prepare` 之后以 `ERR_PNPM_IGNORED_BUILDS` 失败
- **包含代码**：`cogniforge-web/Dockerfile`（`pnpm@9`，与 CI `pnpm/action-setup` version 9 对齐）
- **影响范围**：仅前端镜像构建；本机 `pnpm install`、CI 测试 job 不变
- **拦截包**：`@parcel/watcher`、`esbuild`、`vue-demi`

## [变更] CORS 测试对齐 X-Trace-ID（2026-08-16）

- **变更原因**：链路跟踪后 CORS 已暴露 `X-Trace-ID`，测试还只认 `Content-Length`，CI `TestCors_ExposesHeaders` 失败
- **包含代码**：`internal/middleware/middleware_test.go`
- **影响范围**：仅测试；中间件行为不变

## [变更] 前端 Node 基线改为 22（2026-08-16）

- **变更原因**：GitHub Actions 推荐 Node 22；CI、镜像、文档要一起改，避免下次从旧项目抄到 20
- **包含代码**：`cogniforge-web` 的 `ci.yml` / `Dockerfile`；三仓 workflow 的 Action major（`checkout@v6` 等）；文档 `docs/02-architecture/01-technical-architecture.md`
- **影响范围**：仅前端构建；复用 CI 模板时默认也是 22
- **不改**：`package.json` `engines` 仍是 Node `>=20`、pnpm `>=8`
- **另**：GitHub 警告 `Node.js 20 is deprecated` 来自 `actions/checkout@v4` 等工具自身运行时，不是 `NODE_VERSION`；已升到 `@v6` / `cache@v5` / `pnpm/action-setup@v6`

## [变更] DeepSeek 增加 V4 选项（2026-08-16）

- **变更原因**：要能选 V4，但日常仍用更便宜的 `deepseek-chat`
- **包含代码**：`internal/model/provider.go`、`internal/provider/service.go`
- **影响范围**：对话/Agent 模型下拉；默认仍是 chat，V4 只是多出来的选项

## [变更] Playground 历史对话（2026-08-16）

- **变更原因**：对话刷新丢失；参数占掉左侧，没法放历史
- **包含代码**：Go `internal/chat/conversation*.go`、`internal/model/conversation.go`；Web `pages/playground.vue`、`components/PlaygroundHistoryPanel.vue`
- **影响范围**：阶段四 4.7；需登录；Go 重启后 AutoMigrate `chat_conversations`

## [变更] 模型配置两级缓存（2026-08-15）

- **变更原因**：聊天热路径少打 Postgres；多实例配置一致
- **包含代码**：Go `internal/modelcache`；Python `llm/model_config.py`
- **一致性**：`cogniforge:modelcfg:rev`，模型页增删改后 INCR

## [变更] Python LLM 回调 Go（2026-08-15）

- **变更原因**：用户要求模型配置只有一套；Python 自己读库等于第二套客户端
- **包含代码**：Go `POST /api/v1/embeddings`；Python `llm/go_gateway.py`
- **影响范围**：cogniforge-ai 只配 `COGNIFORGE_API_URL`；Playground 聊天仍直打 Go

## 总体策略

**由浅入深、逐个击破**：每个功能从前端到后端完整实现，便于学习掌握。

**测试驱动开发**：每个功能点需要完成单元测试和集成测试，确保功能可验证。

---

## 图例

| 状态 | 符号 |
|------|------|
| 未开始 | 🔴 |
| 进行中 | 🟡 |
| 完成 | 🟢 |
| 人工手动完成 | 🟢 (人工) |

> **注意**：`🟢 (人工)` 表示该任务由人工手动完成，无需代码开发（如搭建数据库），但仍需编写对应的代码测试。

---

## 测试技术方案

### 后端测试 (Go)

| 测试类型 | 工具 | 说明 |
|---------|------|------|
| 单元测试 | Go testing + testify | 业务逻辑测试 |
| HTTP 测试 | httptest | API 端点测试 |
| Mock | testify/mock | 依赖模拟 |

**测试命令**:
```bash
cd gateway
go test ./... -v -cover          # 运行所有测试
go test ./... -coverprofile=coverage.out  # 生成覆盖率报告
```

### 前端测试 (Vue/Nuxt)

| 测试类型 | 工具 | 说明 |
|---------|------|------|
| 单元测试 | Vitest | 组件和 Composables 测试 |
| 组件测试 | @vue/test-utils | Vue 组件测试 |
| E2E 测试 | Playwright | 端到端测试 |

**测试命令**:
```bash
# 前端（cogniforge-web）
pnpm test              # Vitest 单元测试
pnpm test:watch        # 监听模式
pnpm test:e2e          # Playwright：登录/注册按钮、对话发送禁用、额度用尽
# 首次 e2e：pnpm exec playwright install chromium
```

### 测试覆盖率目标

| 模块 | 最低覆盖率 |
|------|-----------|
| 后端 Handler | 70% |
| 后端 Service | 80% |
| 前端 Composables | 80% |
| 前端组件 | 60% |

---

## 开发阶段规划

### 阶段一：基础准备（1-2周）

| 序号 | 任务 | 说明 | 状态 | 测试项 | 测试时间 |
|-----|------|------|------|-------|---------|
| 1.1 | 搭建前端开发环境 | Vue + Nuxt + Element Plus | 🟢 完成 | - | - |
| 1.2 | 搭建后端 Go 开发环境 | Gin + 项目结构 | 🟢 完成 | - | - |
| 1.3 | 搭建数据库 | PostgreSQL + Redis | 🟢 完成 | 1.3.1 数据库连接测试<br>1.3.2 数据迁移测试 | 0.5天 |
| 1.4 | 前后端联调基础 | 基础 API 打通 | 🟢 完成 | 1.4.1 健康检查接口测试<br>1.4.2 CORS 配置测试 | 0.5天 |

**阶段一测试任务详情**:

- **1.3.1 数据库连接测试**: 验证 PostgreSQL/Redis 连接池正常工作
- **1.3.2 数据迁移测试**: 验证 migrations 脚本正确执行
- **1.4.1 健康检查接口测试**: `/health` 端点返回 200
- **1.4.2 CORS 配置测试**: 跨域请求能正常响应

---

### 阶段二：用户认证模块（2周）

**推荐理由**：最简单的入门模块，涉及前后端基础交互

| 序号 | 功能点 | 预计时间 | 难度 | 状态 | 测试项 | 测试时间 |
|-----|-------|---------|------|------|-------|---------|
| 2.1 | 用户注册 | 2天 | ⭐ | 🟢 完成 | 2.1.1 参数验证测试<br>2.1.2 密码加密测试<br>2.1.3 重复注册测试<br>2.1.4 前端注册表单测试 | 1天 |
| 2.2 | 用户登录 + JWT | 2天 | ⭐⭐ | 🟢 完成 | 2.2.1 登录成功测试<br>2.2.2 错误密码测试<br>2.2.3 JWT 生成测试<br>2.2.4 Token 刷新测试<br>2.2.5 前端登录表单测试 | 1.5天 |
| 2.3 | 退出登录 | 1天 | ⭐ | 🟢 完成 | 2.3.1 Token 失效测试<br>2.3.2 前端退出流程测试 | 0.5天 |
| 2.4 | 获取当前用户信息 | 1天 | ⭐ | 🟢 完成 | 2.4.1 有效 Token 获取用户测试<br>2.4.2 无效 Token 测试<br>2.4.3 前端用户信息展示测试 | 0.5天 |

**阶段二测试任务详情**:

#### 2.1 用户注册测试
- **2.1.1 参数验证测试**: 邮箱格式、密码长度验证
- **2.1.2 密码加密测试**: bcrypt 加密结果验证
- **2.1.3 重复注册测试**: 相同邮箱返回 409
- **2.1.4 前端注册表单测试**: 表单验证和提交

#### 2.2 用户登录测试
- **2.2.1 登录成功测试**: 返回 Token 和用户信息
- **2.2.2 错误密码测试**: 返回 401
- **2.2.3 JWT 生成测试**: Token 格式和 Claims 验证
- **2.2.4 Token 刷新测试**: 过期 Token 处理
- **2.2.5 前端登录表单测试**: 登录流程 E2E

#### 2.3 退出登录测试
- **2.3.1 Token 失效测试**: 登出后 Token 不可用
- **2.3.2 前端退出流程测试**: 清除本地 Token

#### 2.4 获取用户信息测试
- **2.4.1 有效 Token 获取用户测试**: 返回用户数据
- **2.4.2 无效 Token 测试**: 返回 401
- **2.4.3 前端用户信息展示测试**: 页面渲染验证

**学习要点**：
- Vue 组件开发
- Pinia 状态管理
- Go REST API
- JWT 认证流程
- 单元测试编写 (testify)
- HTTP 端点测试 (httptest)

---

### 阶段三：API 密钥管理（2周）

**推荐理由**：简单的 CRUD 操作，是调用其他 API 的基础

| 序号 | 功能点 | 预计时间 | 难度 | 状态 | 测试项 | 测试时间 |
|-----|-------|---------|------|------|-------|---------|
| 3.1 | 创建 API 密钥 | 2天 | ⭐⭐ | 🟢 完成 | 3.1.1 密钥生成测试<br>3.1.2 密钥存储测试<br>3.1.3 前端创建流程测试 | 1天 |
| 3.2 | 查看密钥列表 | 1天 | ⭐ | 🟢 完成 | 3.2.1 列表查询测试<br>3.2.2 权限过滤测试<br>3.2.3 前端列表展示测试 | 0.5天 |
| 3.3 | 撤销密钥 | 1天 | ⭐ | 🟢 完成 | 3.3.1 撤销成功测试<br>3.3.2 重复撤销测试<br>3.3.3 前端撤销操作测试 | 0.5天 |
| 3.4 | 前端密钥管理页面 | 2天 | ⭐⭐ | 🟢 完成 | 3.4.1 密钥列表组件测试<br>3.4.2 创建/撤销交互测试 | 1天 |

**阶段三测试任务详情**:

#### 3.1 创建 API 密钥测试
- **3.1.1 密钥生成测试**: 格式验证 (`sk-` 前缀)
- **3.1.2 密钥存储测试**: 数据库写入验证
- **3.1.3 前端创建流程测试**: 按钮点击 -> 显示密钥

#### 3.2 查看密钥列表测试
- **3.2.1 列表查询测试**: 返回用户密钥列表
- **3.2.2 权限过滤测试**: 只能看到自己的密钥
- **3.2.3 前端列表展示测试**: 表格渲染验证

#### 3.3 撤销密钥测试
- **3.3.1 撤销成功测试**: 密钥状态更新
- **3.3.2 重复撤销测试**: 已撤销密钥返回 404
- **3.3.3 前端撤销操作测试**: 确认弹窗 -> 更新列表

#### 3.4 前端密钥管理页面测试
- **3.4.1 密钥列表组件测试**: 加载、分页、状态
- **3.4.2 创建/撤销交互测试**: 用户操作流程

**学习要点**：
- 密钥生成与存储
- 前端列表组件
- 后端 CRUD
- 组件单元测试

---

### 阶段四：Playground 模型测试（3周）⭐核心

**推荐理由**：最常用的核心功能，涉及 SSE 流式输出

| 序号 | 功能点 | 预计时间 | 难度 | 状态 | 测试项 | 测试时间 |
|-----|-------|---------|------|------|-------|---------|
| 4.1 | 模型列表展示 | 1天 | ⭐ | 🟢 完成 | 4.1.1 模型列表 API 测试<br>4.1.2 前端模型选择器测试 | 0.5天 |
| 4.2 | 模型选择器组件 | 1天 | ⭐⭐ | 🟢 完成 | 4.2.1 下拉选择测试<br>4.2.2 组件状态测试 | 0.5天 |
| 4.3 | 参数配置面板 | 1天 | ⭐⭐ | 🟢 完成 | 4.3.1 参数表单测试<br>4.3.2 参数校验测试 | 0.5天 |
| 4.4 | 消息输入组件 | 1天 | ⭐ | 🟢 完成 | 4.4.1 输入框测试<br>4.4.2 提交事件测试 | 0.5天 |
| 4.5 | 非流式 API 调用 | 2天 | ⭐⭐⭐ | 🟢 完成 | 4.5.1 API 调用测试<br>4.5.2 响应解析测试<br>4.5.3 错误处理测试 | 1天 |
| 4.6 | SSE 流式输出 | 3天 | ⭐⭐⭐⭐ | 🟢 完成 | 4.6.1 SSE 连接测试<br>4.6.2 流式数据解析测试<br>4.6.3 中断连接测试<br>4.6.4 前端流式渲染测试 | 2天 |
| 4.7 | 多轮对话 | 2天 | ⭐⭐⭐ | 🟢 完成 | 4.7.1 对话历史测试<br>4.7.2 上下文传递测试<br>4.7.3 对话列表组件测试 | 1天 |
| 4.8 | Markdown 渲染 | 1天 | ⭐⭐ | 🟢 完成 | 4.8.1 Markdown 解析测试<br>4.8.2 代码高亮测试 | 0.5天 |

**阶段四测试任务详情**:

#### 4.5 非流式 API 测试
- **4.5.1 API 调用测试**: POST `/api/v1/chat`
- **4.5.2 响应解析测试**: JSON 响应结构验证
- **4.5.3 错误处理测试**: 网络错误、API 错误处理

#### 4.6 SSE 流式输出测试 ⭐重点
- **4.6.1 SSE 连接测试**: 建立连接、发送事件
- **4.6.2 流式数据解析测试**: `data: {...}` 格式解析
- **4.6.3 中断连接测试**: 客户端断开、服务端处理
- **4.6.4 前端流式渲染测试**: 逐字显示效果

#### 4.7 多轮对话测试
- **4.7.1 对话历史测试**: 历史消息存储
- **4.7.2 上下文传递测试**: 多轮对话连贯性
- **4.7.3 对话列表组件测试**: 消息气泡渲染

#### 4.8 Markdown 渲染测试
- **4.8.1 Markdown 解析测试**: marked 库解析
- **4.8.2 代码高亮测试**: 代码块语法高亮

**学习要点**：
- SSE 流式通信（重点）
- ReadableStream 前端处理
- Markdown 渲染
- 消息状态管理
- 流式数据测试

---

### 阶段五：Agent 管理（3周）

**推荐理由**：理解 Agent 概念，为聊天功能做准备

| 序号 | 功能点 | 预计时间 | 难度 | 状态 | 测试项 | 测试时间 |
|-----|-------|---------|------|------|-------|---------|
| 5.1 | Agent 列表页 | 1天 | ⭐ | 🟢 完成 | 5.1.1 列表 API 测试<br>5.1.2 列表组件测试 | 0.5天 |
| 5.2 | 创建 Agent 表单 | 2天 | ⭐⭐ | 🟢 完成 | 5.2.1 表单验证测试<br>5.2.2 提交成功测试<br>5.2.3 表单交互测试 | 1天 |
| 5.3 | Agent 详情页 | 1天 | ⭐⭐ | 🟢 完成 | 5.3.1 详情 API 测试<br>5.3.2 详情页渲染测试 | 0.5天 |
| 5.4 | 编辑/删除 Agent | 1天 | ⭐⭐ | 🟢 完成 | 5.4.1 更新测试<br>5.4.2 删除测试<br>5.4.3 乐观更新测试 | 0.5天 |
| 5.5 | Agent 对话测试 | 2天 | ⭐⭐⭐⭐ | 🟢 完成 | 5.5.1 对话 API 测试<br>5.5.2 SSE 流式测试<br>5.5.3 对话组件 E2E 测试 | 1.5天 |

**阶段五测试任务详情**:

#### 5.2 创建 Agent 表单测试
- **5.2.1 表单验证测试**: 必填项、格式验证
- **5.2.2 提交成功测试**: 创建成功响应
- **5.2.3 表单交互测试**: 预览、重置、保存

#### 5.4 编辑/删除测试
- **5.4.1 更新测试**: 字段更新验证
- **5.4.2 删除测试**: 软删除/硬删除
- **5.4.3 乐观更新测试**: UI 立即响应

#### 5.5 Agent 对话测试
- **5.5.1 对话 API 测试**: 消息发送/接收
- **5.5.2 SSE 流式测试**: Agent 响应流
- **5.5.3 对话组件 E2E 测试**: 完整对话流程

**学习要点**：
- 复杂表单处理
- 前端表单验证
- Agent 对话流程

---

### 阶段六：工作流编排（4周）

**推荐理由**：可视化 + 复杂状态管理

| 序号 | 功能点 | 预计时间 | 难度 | 状态 | 测试项 | 测试时间 |
|-----|-------|---------|------|------|-------|---------|
| 6.1 | 工作流列表页 | 1天 | ⭐ | 🟢 完成 | 6.1.1 列表 API 测试<br>6.1.2 列表组件测试 | 0.5天 |
| 6.2 | 可视化画布 | 3天 | ⭐⭐⭐⭐ | 🟢 完成 | 6.2.1 节点拖拽测试<br>6.2.2 连线绘制测试<br>6.2.3 画布缩放测试<br>6.2.4 画布状态保存测试 | 2天 |
| 6.3 | 节点配置面板 | 2天 | ⭐⭐⭐ | 🟢 完成 | 6.3.1 面板展开测试<br>6.3.2 配置保存测试<br>6.3.3 配置验证测试 | 1天 |
| 6.4 | 工作流保存 | 2天 | ⭐⭐⭐ | 🟢 完成 | 6.4.1 保存 API 测试<br>6.4.2 版本管理测试<br>6.4.3 自动保存测试 | 1天 |
| 6.5 | 工作流执行 | 3天 | ⭐⭐⭐⭐ | 🟢 完成 | 6.5.1 执行触发测试<br>6.5.2 节点调度测试<br>6.5.3 执行状态测试 | 2天 |
| 6.6 | 执行结果展示 | 2天 | ⭐⭐⭐ | 🟢 完成 | 6.6.1 结果展示测试<br>6.6.2 日志输出测试<br>6.6.3 可视化结果测试 | 1天 |

**阶段六测试任务详情**:

#### 6.2 可视化画布测试
- **6.2.1 节点拖拽测试**: 拖放位置正确
- **6.2.2 连线绘制测试**: 边连接正确节点
- **6.2.3 画布缩放测试**: 缩放比例正确
- **6.2.4 画布状态保存测试**: 刷新后恢复

#### 6.5 工作流执行测试
- **6.5.1 执行触发测试**: POST 执行请求
- **6.5.2 节点调度测试**: 按拓扑顺序执行
- **6.5.3 执行状态测试**: running/completed/failed

**学习要点**：
- Vue Flow 工作流编辑器
- 节点与边的数据结构
- 流程编排逻辑

---

### 阶段七：知识库服务（3周）

**推荐理由**：文件上传 + 向量检索

| 序号 | 功能点 | 预计时间 | 难度 | 状态 | 测试项 | 测试时间 |
|-----|-------|---------|------|------|-------|---------|
| 7.1 | 知识库 CRUD | 2天 | ⭐⭐ | 🟢 完成 | 7.1.1 CRUD API 测试<br>7.1.2 列表组件测试 | 1天 |
| 7.2 | 文档上传 | 2天 | ⭐⭐⭐ | 🟢 完成 | 7.2.1 文件上传测试<br>7.2.2 格式验证测试<br>7.2.3 上传进度测试 | 1天 |
| 7.3 | 文档列表与删除 | 1天 | ⭐ | 🟢 完成 | 7.3.1 列表查询测试<br>7.3.2 删除确认测试 | 0.5天 |
| 7.4 | 语义检索 API | 3天 | ⭐⭐⭐⭐ | 🟢 完成 | 7.4.1 检索接口测试<br>7.4.2 向量匹配测试<br>7.4.3 结果排序测试 | 2天 |
| 7.5 | 检索测试页面 | 2天 | ⭐⭐⭐ | 🟢 完成 | 7.5.1 搜索输入测试<br>7.5.2 结果高亮测试<br>7.5.3 检索 E2E 测试 | 1天 |

**阶段七测试任务详情**:

#### 7.2 文档上传测试
- **7.2.1 文件上传测试**: multipart/form-data
- **7.2.2 格式验证测试**: 支持的格式检查
- **7.2.3 上传进度测试**: 进度条更新

#### 7.4 语义检索 API 测试 ⭐
- **7.4.1 检索接口测试**: POST `/search`
- **7.4.2 向量匹配测试**: 相似度计算
- **7.4.3 结果排序测试**: 按相关度排序

**学习要点**：
- 文件上传与处理
- 向量数据库交互
- RAG 检索流程

**变更记录** (2026-04-09):
- **新增** `UploadDocument` 函数：`internal/handler/knowledge.go` - 支持 multipart/form-data 文件上传
- **新增** 文档异步处理：分块、状态更新
- **新增** `SearchKnowledge` 函数：基于关键词的文本检索
- **新增** 前端上传模态框和检索测试页面
- **新增** `api.upload` 方法：`utils/apiClient.ts` - 支持 FormData 上传
- **修改** `ApiResponse` 接口：必填字段改为可选

---

### 阶段八：监控中心（2周）

**推荐理由**：请求日志记录 + 用量统计图表

| 序号 | 功能点 | 预计时间 | 难度 | 状态 | 测试项 | 测试时间 |
|-----|-------|---------|------|------|-------|---------|
| 8.1 | 请求日志列表 | 2天 | ⭐⭐ | 🟢 完成 | 8.1.1 日志查询 API 测试<br>8.1.2 分页测试<br>8.1.3 日志列表组件测试 | 1天 |
| 8.2 | 日志详情查看 | 1天 | ⭐⭐ | 🟢 完成 | 8.2.1 详情 API 测试<br>8.2.2 详情面板测试 | 0.5天 |
| 8.3 | 用量统计图表 | 3天 | ⭐⭐⭐ | 🟢 完成 | 8.3.1 统计数据 API 测试<br>8.3.2 图表渲染测试<br>8.3.3 数据聚合测试 | 1.5天 |
| 8.4 | 监控仪表板 | 2天 | ⭐⭐⭐ | 🟢 完成 | 8.4.1 仪表板组件测试<br>8.4.2 实时更新测试 | 1天 |

**阶段八测试任务详情**:

#### 8.1 请求日志列表测试
- **8.1.1 日志查询 API 测试**: 时间范围筛选
- **8.1.2 分页测试**: offset/limit
- **8.1.3 日志列表组件测试**: 表格渲染

#### 8.3 用量统计图表测试
- **8.3.1 统计数据 API 测试**: 聚合数据
- **8.3.2 图表渲染测试**: ECharts 图表
- **8.3.3 数据聚合测试**: 按日/周/月统计

**学习要点**：
- 请求日志中间件开发
- 数据聚合统计 (GORM)
- 图表可视化 (ECharts)

**变更记录** (2026-04-11):
- **新增** `RequestLog` 模型：`internal/model/model.go` - 记录方法、路径、状态码、耗时、用户代理等
- **新增** `RequestLogger` 中间件：`internal/middleware/request_logger.go` - 自动记录所有请求
- **新增** `ListRequestLogs` API：`internal/handler/monitor.go` - 支持分页和筛选
- **新增** `GetUsageStats` API：返回总请求数、平均耗时、错误率等
- **新增** `GetRealtimeStats` API：返回最近 5 分钟实时统计
- **新增** 前端监控仪表板：`pages/monitor.vue` + `composables/useMonitor.ts`
- **更新** `layouts/default.vue`：添加监控中心导航菜单

---

### 阶段九：用户管理与个人设置（3周）⭐ P0

**推荐理由**：RBAC 权限系统基础 + 用户自助服务，企业客户必需功能

|| 序号 | 功能点 | 预计时间 | 难度 | 状态 | 测试项 | 测试时间 |
||-----|-------|---------|------|------|-------|---------|
|| 9.1 | 用户列表页面 | 2天 | ⭐⭐ | 🟢 完成 | 9.1.1 用户列表 API 测试<br>9.1.2 用户表格组件测试 | 1天 |
|| 9.2 | 用户创建/编辑 | 2天 | ⭐⭐ | 🟢 完成 | 9.2.1 创建用户 API 测试<br>9.2.2 表单验证测试<br>9.2.3 前端表单交互测试 | 1天 |
|| 9.3 | 用户状态管理 | 1天 | ⭐ | 🟢 完成 | 9.3.1 启用/禁用 API 测试<br>9.3.2 状态变更测试 | 0.5天 |
|| 9.4 | **个人设置页面** | **2天** | **⭐⭐** | **🟢 完成** | **9.4.1 个人信息更新 API 测试<br>9.4.2 头像上传测试<br>9.4.3 密码修改 API 测试** | **1天** |
|| 9.5 | 个人安全设置 | 1天 | ⭐⭐ | 🟢 完成 | 9.5.1 修改密码流程测试<br>9.5.2 会话管理测试 | 0.5天 |
|| 9.6 | 角色管理页面 | 2天 | ⭐⭐⭐ | 🟢 完成 | 9.6.1 角色 CRUD API 测试<br>9.6.2 权限配置测试 | 1天 |
|| 9.7 | 权限分配界面 | 1天 | ⭐⭐⭐ | 🟢 完成 | 9.7.1 角色权限关联测试<br>9.7.2 前端权限检查测试 | 0.5天 |

**阶段九测试任务详情**：

#### 9.4 个人设置测试 ⭐ **用户最直接感知**
- **9.4.1 个人信息更新 API 测试**: 修改姓名、头像 URL、联系方式
- **9.4.2 头像上传测试**: 文件上传、裁剪、存储路径
- **9.4.3 密码修改 API 测试**: 旧密码验证、新密码强度、确认密��

#### 9.5 个人安全设置测试
- **9.5.1 修改密码流程测试**: 密码确认、成功/失败场景、消息提示
- **9.5.2 会话管理测试**: 查看登录设备列表、远程登出特定设备

#### 9.6 角色管理测��
- **9.6.1 角色 CRUD API 测试**: 创建/编辑/删除角色、预置角色保护
- **9.6.2 权限配置测试**: 权限点树形选择、权限 JSON 存储验证

#### 9.7 权限分配测试
- **9.7.1 角色权限关联测试**: 角色-权限多对多绑定
- **9.7.2 前端权限检查测试**: 菜单项显示/隐藏、按钮级权限控制

**学习要点**：
- 用户信息更新与文件上传（头像）
- 密码安全（bcrypt + salt + 强度校验）
- RBAC 权限模型设计（用户-角色-权限）
- 前端路由守卫 + 自定义权限指令
- 会话管理与安全审计

**后端实现要点**：
```go
// 新增 internal/handler/user.go - 用户 CRUD
// 新增 internal/handler/settings.go - 个人设置（密码修改、个人信息）
// 新增 internal/handler/roles.go - 角色与权限管理
// 新增 internal/middleware/rbac.go - RBAC 权限中间件

// 新增模型：
// - UserSettings: 用户设置表
// - UserSession: 用户会话表（记录登录设备）
// - Permission: 权限点表
// - RolePermission: 角色权限关联表
```

**前端实现要点**：
```vue
// 新增页面：
// - /settings/profile.vue        # 个人资料（头像、姓名、邮箱）
// - /settings/security.vue       # 安全设置（密码、2FA）
// - /settings/sessions.vue       # 登录会话管理
// - /admin/users.vue             # 用户管理（管理员）
// - /admin/roles.vue             # 角色权限管理（管理员）

// 新增组件：
// - AvatarUpload.vue              # 头像上传组件
// - PasswordStrength.vue          # 密码强度提示
// - PermissionTree.vue            # 权限树选择器
// - SessionList.vue               # 会话设备列表
```

**变更记录** (2026-04-11):
- **新增** 用户管理 API：`internal/handler/user.go` - 用户列表/创建/编辑/状态变更
- **新增** 个人设置 API：`internal/handler/settings.go` - 个人信息更新、头像上传、密码修改
- **新增** 会话管理 API：`internal/handler/sessions.go` - 用户会话列表/远程登出
- **新增** 角色权限 API：`internal/handler/roles.go` - 角色 CRUD、权限配置、用户角色分配
- **新增** 用户模型扩展：`internal/model/model.go` - UserSettings、UserSession、Permission 表
- **新增** 前端个人设置页面：`pages/settings/profile.vue` + `pages/settings/security.vue`
- **新增** 前端用户管理页面：`pages/admin/users.vue`（管理员可见）
- **新增** 前端角色管理页面：`pages/admin/roles.vue`（管理员可见）
- **新增** RBAC 中间件：`internal/middleware/rbac.go` - 权限校验
- **更新** `layouts/default.vue`：个人设置菜单指向 `/settings/profile`

---

### 阶段十：工作流引擎完善（2周）

**推荐理由**：让工作流从"可设计"变为"可执行"

|| 序号 | 功能点 | 预计时间 | 难度 | 状态 | 测试项 | 测试时间 |
||-----|-------|---------|------|------|-------|---------|
|| 10.1 | 节点执行引擎 | 3天 | ⭐⭐⭐⭐ | 🟢 完成 | 10.1.1 节点调度测试<br>10.1.2 并行执行测试 | 2天 |
|| 10.2 | 条件分支节点 | 2天 | ⭐⭐⭐ | 🟢 完成 | 10.2.1 条件判断测试<br>10.2.2 分支流转测试 | 1天 |
|| 10.3 | 循环节点 | 1天 | ⭐⭐⭐ | 🟢 完成 | 10.3.1 循环执行测试<br>10.3.2 终止条件测试 | 0.5天 |
|| 10.4 | 定时触发（Cron） | 2天 | ⭐⭐⭐ | 🟢 完成 | 10.4.1 定时任务测试<br>10.4.2 时区处理测试 | 1天 |
|| 10.5 | 工作流调试模式 | 2天 | ⭐⭐⭐ | 🟢 完成 | 10.5.1 单步执行测试<br>10.5.2 断点调试测试 | 1天 |

**阶段十测试任务详情**：

#### 10.1 节点执行引擎测试 ⭐ 核心
- **10.1.1 节点调度测试**: 按拓扑顺序执行、依赖检查
- **10.1.2 并行执行测试**: 无依赖节点并发执行、结果聚合

#### 10.2 条件分支节点测试
- **10.2.1 条件判断测试**: true/false 分支、多条件判断
- **10.2.2 分支流转测试**: 条件表达式解析、变量引用

#### 10.3 循环节点测试
- **10.3.1 循环执行测试**: 固定次数、条件循环
- **10.3.2 终止条件测试**: 最大迭代次数、break 条件

#### 10.4 定时触发测试
- **10.4.1 定时任务测试**: Cron 表达式解析、触发执行
- **10.4.2 时区处理测试**: 跨时区定时任务

#### 10.5 调试模式测试
- **10.5.1 单步执行测试**: 逐节点执行、暂停/继续
- **10.5.2 断点调试测试**: 断点设置、变量查看

**学习要点**：
- 状态机设计（节点状态流转）
- 拓扑排序算法（依赖解析）
- 并发执行控制（goroutine + sync）
- Cron 表达式解析（robfig/cron）
- 调试协议设计

---

### 阶段十一：前端 UI 重设计（Nuxt UI + 四主题）（进行中）⭐

**设计文档**：`docs/05-frontend/03-ui-redesign-shadcn.md`（v1.9）  
**分支**：`cogniforge-web` → `feat/nuxt-shadcn-vue`  
**排期说明**：下列为 UI 重设计独立排期；与阶段二～十业务功能并行不冲突。状态随开发实时更新。

**目标**：Nuxt**4** + Tailwind4 + **Nuxt UI 为主**；四套主题可切换（默认 Aurora）；导航 IA 冻结；Vue Flow / API / CI 尽量不动。

#### 排期总览

| Phase | 内容 | 预计 | 状态 |
|-------|------|------|------|
| P0 | 基建：Nuxt UI + 四主题 Token + Header 壳 | 1天 | 🟢 完成 |
| P1 | 登录/注册换皮 + 默认布局切换 | 1–2天 | 🟢 完成 |
| P2 | 列表页迁移（Console/Agents/Models/Knowledge/Keys/Monitor/Admin） | 3天 | 🟢 完成 |
| P3 | Playground（UChat 左右分侧）+ Settings（含外观主题切换） | 2–3天 | 🟢 完成 |
| P4 | Workflows 壳层换皮（画布逻辑冻结） | 2天 | 🟢 完成 |
| P5 | 移除 Naive/Element + 构建/CI 回归 | 0.5–1天 | 🟢 完成 |
| P6 | 手机兼容打磨（不阻塞 Desktop 上线） | 1天 | 🟢 完成 |
| P7 | 各模块样式对齐 Dashboard editorial 语言 | 1天 | 🟢 完成 |

#### 任务明细

| 序号 | 功能点 | 预计 | 难度 | 状态 | 说明 |
|-----|-------|------|------|------|------|
| 11.1 | 设计系统文档与示意 | 0.5天 | ⭐ | 🟢 完成 | 文档 v1.9；四主题示意已确认 |
| 11.2 | P0 基建：`@nuxt/ui` + Tailwind4 + 主题 CSS | 0.5天 | ⭐⭐ | 🟢 完成 | Nuxt 升至 4.5（UI4 要求）；四主题 data-theme |
| 11.3 | P0：`UHeader` 导航壳（IA 冻结 8 模块+用户菜单） | 0.5天 | ⭐⭐ | 🟢 完成 | 含主题快捷切换；`pnpm build` 通过 |
| 11.4 | P1：登录 / 注册换皮 | 1天 | ⭐⭐ | 🟢 完成 | UForm/UInput/UButton + Forge 品牌区；API 不变 |
| 11.5 | P1：默认布局全面切到新壳 | 0.5天 | ⭐ | 🟢 完成 | 随 P0 Header 已切换 |
| 11.6 | P2：控制台首页 | 0.5天 | ⭐⭐ | 🟢 完成 | Nuxt UI + 主题变量；入口不变 |
| 11.7 | P2：Agents / Models / Keys | 1天 | ⭐⭐ | 🟢 完成 | Agents/Keys/Models 已迁 Nuxt UI 并提交 |
| 11.8 | P2：Knowledge（含 FileUpload） | 0.5天 | ⭐⭐ | 🟢 完成 | 已提交 |
| 11.9 | P2：Monitor + Admin Users/Roles | 1天 | ⭐⭐ | 🟢 完成 | 已提交 |
| 11.10 | P3：Playground UChat 左右分侧 + 适配层 | 1.5天 | ⭐⭐⭐ | 🟢 完成 | `playground.vue`：UChat* + mapToUIMessage；侧栏 USelect/USlider；零 naive-ui |
| 11.11 | P3：Settings + 外观四主题切换入口 | 1天 | ⭐⭐ | 🟢 完成 | Preferences 接 useTheme；Settings 零 naive |
| 11.12 | P4：Workflows 列表/编辑器壳 | 2天 | ⭐⭐ | 🟢 完成 | Vue Flow 冻结；壳层 Nuxt UI |
| 11.13 | P5：移除 naive-ui / element-plus | 0.5天 | ⭐ | 🟢 完成 | **最终目标已达成** |
| 11.14 | P6：手机导航 Slideover 等 | 1天 | ⭐⭐ | 🟢 完成 | 导航滑层 + Playground 参数 + 工作流桌面提示 |
| 11.15 | P7：模块页统一 chrome | 1天 | ⭐ | 🟢 完成 | `cf-page`/`cf-panel`/`cf-data-table`；英文标题；Settings/Play 壳层对齐 |

**硬约束**：
- 接口入参/出参不变
- Vue Flow 不换库、不改编排 JSON
- `Dockerfile` / `nginx.conf` / GitHub Actions 流程尽量不变
- **验收优先级**：Desktop Web 必须过 → 手机兼容可后补，不阻断上线
- **导航 IA 冻结**：旧模块路径与权限与现网一致；2026-08-18 **新增** Usage `/usage`、admin 配额策略（见配额设计）
- **主题**：Aurora（默认）/ Ink Night / Citrus / Glass 四套全部落地

---

**后端实现要点**：
```go
// 新增 internal/engine/
//   - workflow_engine.go   # 执行引擎核心
//   - node_executor.go     # 节点执行器
//   - scheduler.go         # 调度器（Cron + 手动）
//   - context.go           # 执行上下文（变量传递）
//   - debugger.go          # 调试器

// 节点类型：
//   - StartNode: 开始节点
//   - EndNode: 结束节点
//   - LLMNode: 大模型调用
//   - AgentNode: Agent 调用
//   - ConditionNode: 条件分支
//   - LoopNode: 循环
//   - HttpNode: HTTP 请求
//   - CodeNode: 代码执行
//   - DelayNode: 延时
```

**前端实现要点**：
```vue
// 新增调试面板（画布右侧）：
// - 执行进度条（当前节点 / 总节点）
// - 节点状态高亮（running/success/failed）
// - 变量查看器（当前上下文变量）
// - 日志输出面板（节点执行日志）
// - 暂停/继续/终止按钮
```

**变更记录** (2026-04-25):
- **更新** 阶段十测试完成：
  - 节点执行引擎测试 (`internal/engine/engine_test.go`) - 拓扑排序、依赖检查
  - 条件分支节点测试 (`internal/engine/condition_test.go`) - 多操作符支持、变量引用
  - 循环节点测试 (`internal/engine/loop_test.go`) - times/while/for_each 循环
  - Cron 调度器测试 (`internal/scheduler/scheduler_test.go`) - Cron 表达式解析
  - 工作流调试器 (`internal/engine/debugger.go`) - 单步执行、断点、变量查看
- **修复** while 循环 bug：`loop.index` 在条件判断前设置

---

### 阶段十二：Playground 配额与用量（约 1.5 周）⭐ P0

**推荐理由**：对话走平台共用 Key，现网可无限刷甚至不登录。详细设计见 `docs/01-requirements/02-quota-design.md`（方案一：次数 + Token + RPM）。

| 序号 | 功能点 | 预计时间 | 难度 | 状态 | 测试项 | 测试时间 |
|-----|-------|---------|------|------|-------|---------|
| 12.1 | 聊天必须登录 + RPM | 1天 | ⭐⭐ | 🟢 完成 | 12.1.1 未登录 401<br>12.1.2 超 RPM 返回 5014 且不打上游 | 0.5天 |
| 12.2 | 日/月限额闸门 | 2天 | ⭐⭐⭐ | 🟢 完成 | 12.2.1 超次数 5016<br>12.2.2 管理员默认不限<br>12.2.3 Redis 挂了则拒绝对话 | 1天 |
| 12.3 | 记录 Token + `GET /quota/me` | 2天 | ⭐⭐ | 🟢 完成 | 12.3.1 事件表写入<br>12.3.2 me 接口剩余数正确 | 0.5天 |
| 12.4 | `/usage` 图表 + Dashboard 卡 + Playground 额度条 | 2天 | ⭐⭐ | 🟢 完成 | 12.4.1 柱状/饼图有数据<br>12.4.2 用尽禁用发送 | 1天 |
| 12.5 | Admin 改默认限额、给某人加额、Top 用户 | 2天 | ⭐⭐ | 🟢 完成 | 12.5.1 改策略立即生效<br>12.5.2 非 admin 403 | 0.5天 |

**验收（给非技术同学）**：
- 退出登录后再点发送，聊不了
- 把上限临时改成 3 条，第 4 条被挡住，提示明天 0 点恢复
- 用量页能看到近几天高低柱状图
- 管理员能给某个人加条数

**不在本期**：充值、积分、Java 计费服务、embedding 算进个人额度

---

### 阶段十三：Playground 通用文件 + RAG（已立项）⭐ 依赖阶段七

**推荐理由**：发送框现在只能贴图片，PDF/Word 等文件走知识库 RAG 检索再注入对话。  
**详细设计**：`docs/01-requirements/07-stage-13-rag-injection.md`

**开工门槛（全部满足才开工）**：

| # | 门槛 | 状态 |
|---|------|------|
| 1 | 知识库上传→解析→向量稳定 | ✅ |
| 2 | Embedding 与聊天模型分开 | ✅ |
| 3 | 向量语义检索（返回片段+分数） | ✅ |
| 4 | 对话时召回知识库片段 | ✅ |
| 5 | Embedding 不算用户额度 | ✅ |

| 序号 | 功能点 | 预计时间 | 难度 | 状态 | 测试项 | 测试时间 |
|-----|-------|---------|------|------|-------|---------|
| 13.0 | RAG 门槛验收 | 1天 | ⭐⭐ | ✅ | 13.0.1 上传到可检索闭环 | 0.5天 |
| 13.1 | ChatMessage + Attachments DTO | 0.5天 | ⭐ | ✅ | 13.1.1 attachments 序列化 | 0.25天 |
| 13.2 | ChatService RAG 检索集成 | 2天 | ⭐⭐⭐ | ✅ | 13.2.1 Top-K 检索<br>13.2.2 System Prompt 组装 | 1天 |
| 13.3 | 前端发送框附件上传 | 1.5天 | ⭐⭐ | ✅ | 13.3.1 粘贴/拖入/选择<br>13.3.2 上传进度 | 0.5天 |
| 13.4 | 前端消息气泡附件展示 | 0.5天 | ⭐ | ✅ | 13.4.1 图标+文件名<br>13.4.2 状态徽章 | 0.25天 |
| 13.5 | RAG Top-K 配置 | 0.5天 | ⭐ | ✅ | 13.5.1 top_k/min_score 配置 | 0.25天 |
| 13.6 | 端到端联调测试 | 1天 | ⭐⭐ | ✅ | 13.6.1 PDF 检索问答（链路单测 + 人工清单） | 0.5天 |

**验收（给非技术同学）**：

- 上传一份 PDF 后，问 PDF 里的内容，AI 能正确回答
- 附件显示文件名和状态
- RAG 服务挂了，对话仍能正常回答（降级）

**验收（给非技术同学）**：

- RAG 还经常失败时：发送框贴 PDF 仍然被拒绝，只收图片
- RAG 稳了以后：贴一份说明书 PDF，问里面的一句话，回答能对上，而不是把整份 PDF 丢给模型

**不在本期**：把 PDF 当图片发给 vision；整份文档 base64 进聊天记录

---

### 阶段十四：Chat 短期 / 长期记忆（✅ 14.0–14.5 已完成）⭐

**推荐理由**：现在对话把整段原文塞给模型，换窗口即失忆。先做短期窗口控 Token，再做跨会话笔记本。  
**详细需求**：`docs/01-requirements/05-chat-memory.md`

**依赖**：第 1–2 步不依赖 RAG；第 3 步长期记忆依赖向量默认供应商 + `/embeddings` 稳定（与阶段十三门槛部分重叠）。

| 序号 | 功能点 | 预计时间 | 难度 | 状态 | 测试项 | 测试时间 |
|-----|-------|---------|------|------|-------|---------|
| 14.0 | Go 签发 JWT 临时凭证（Python 直调用） | 1天 | ⭐⭐ | ✅ 完成 | 14.0.1 Redis 缓存 TTL 5min<br>14.0.2 屏障降级走 Go 代理 | 0.5天 |
| 14.1 | 服务端滑动窗口 + Token 预算 | 2天 | ⭐⭐⭐ | ✅ 完成 | 14.1.1 只带最近 N 轮<br>14.1.2 本轮 user 不裁<br>14.1.3 Agent `memory_turns` 生效 | 1天 |
| 14.2 | Playground 露出「记住最近 N 轮」 | 0.5天 | ⭐ | ✅ 完成 | 14.2.1 N=2 时早期细节丢失 | 0.5天 |
| 14.3 | 滚动摘要（窗口外压缩） | 3天 | ⭐⭐⭐⭐ | ✅ 完成 | 14.3.1 超长会话仍能答早期结论<br>14.3.2 摘要失败降级为仅窗口 | 1天 |
| 14.4 | 长期记忆表 + 抽取 + 检索注入 | 5天 | ⭐⭐⭐⭐ | ✅ 完成 | 14.4.1 新对话能用上偏好<br>14.4.2 删除后不再召回<br>14.4.3 不跨用户 | 2天 |
| 14.5 | 记忆列表/删除 API + Agent `memory_type` | 2天 | ⭐⭐ | ✅ 完成 | 14.5.1 off/short_term/full<br>14.5.2 清空确认 | 1天 |

**验收（给非技术同学）**：

- 14.0 Python 抽摘要直调上游（无 Key），屏障降级走 Go 代理不卡对话
- 把「记住最近 N 轮」调成 2：第三句之前的细节模型会忘（证明真的在裁）
- 同一会话聊很久，问很早的一个结论，还能大致说对，费用不像全文那么贵
- 对话 1 说「叫我小明、回复要短」；新开对话 2（开启长期）仍按这个来；设置里删掉这条后不再出现

**不在本期**：把全部历史向量化当搜索；记忆写入知识库表；Python 进程内存当生产记忆；跨用户共享记忆

---

### 阶段十五：MCP + SKILL（约 1 周）⭐

**推荐理由**：让 Agent 能真正调用外部工具，可复用技能模板。  
**详细设计**：`docs/01-requirements/06-mcp-skill-design.md`

| 序号 | 功能点 | 预计时间 | 难度 | 状态 | 测试项 | 测试时间 |
|-----|-------|---------|------|------|-------|---------|
| 15.1 | MCP 数据模型 + Registry | 1天 | ⭐⭐ | ✅ 完成 | 15.1.1 McpServer CRUD<br>15.1.2 Registry 加载/刷新 | 0.5天 |
| 15.2 | MCP 客户端 + ChatService 集成 | 2天 | ⭐⭐⭐ | ✅ 完成 | 15.2.1 HTTP Client<br>15.2.2 工具调用循环（MaxToolCalls=5）<br>15.2.3 超时降级 | 1天 |
| 15.3 | SKILL 模型 + Service | 1天 | ⭐⭐ | ✅ 完成 | 15.3.1 Skill CRUD<br>15.3.2 Agent 绑定 SKILL | 0.5天 |
| 15.4 | 前端 MCP Server 管理页 | 1天 | ⭐⭐ | ✅ 完成 | 15.4.1 列表/创建/编辑/删除<br>15.4.2 Agent 表单集成 SKILL 选择器 | 1天 |
| 15.5 | 内置工具实现 | 2天 | ⭐⭐⭐ | ✅ | 15.5.1 fetch（网页抓取）<br>15.5.2 web_search（搜索）<br>15.5.3 code_execute（本地沙箱） | 1天 |

**验收（给非技术同学）**：

- Agent 对话时可调用网页抓取工具，回答包含实时网页内容
- 从 SKILL 创建 Agent 时，自动带入工具配置和人设
- MCP Server 管理页可添加/编辑/删除外部 MCP Server

**不在本期**：MCP Server 实现（只做客户端）；本地 stdio 类型；Playground MCP 配置

**代码落地**（2026-09-04）：
- Go: `internal/model/mcp.go`、`internal/model/skill.go`、`internal/mcp/{registry,service,handler,executor}.go`、`internal/skill/{service,handler}.go`、`internal/chat/{dto,service}.go`（工具循环）、`internal/agent/handler.go`（MCP 注入）
- Web: `composables/useMcpServers.ts`、`composables/useSkills.ts`、`pages/mcp.vue`、`pages/agents.vue`（SKILL 选择器）、`constants/nav.ts`、`i18n/messages.ts`

---

### 阶段十六：设计评估体系（约 1 周）⭐

**推荐理由**：对齐 FT-020；用「评测集 + 运行」量化模型/Agent 质量，支持回归。  
**详细设计**：`docs/01-requirements/08-eval-system-design.md`

| 序号 | 功能点 | 预计时间 | 难度 | 状态 | 测试项 | 测试时间 |
|-----|-------|---------|------|------|-------|---------|
| 16.1 | 数据模型 + Suite/Case CRUD | 1天 | ⭐⭐ | ✅ 完成 | 16.1.1 建删改查<br>16.1.2 用户隔离 | 0.5天 |
| 16.2 | Run：模型同步评测 + contains/exact | 2天 | ⭐⭐⭐ | ✅ 完成 | 16.2.1 关键词命中<br>16.2.2 exact<br>16.2.3 llm_judge 跳过 | 1天 |
| 16.3 | 前端 `/evals` 页 | 1.5天 | ⭐⭐ | ✅ 完成 | 16.3.1 建集加题<br>16.3.2 跑模型看明细 | 0.5天 |
| 16.4 | Agent 目标 + 工具题 | 2天 | ⭐⭐⭐ | ✅ 完成 | 16.4.1 target=agent ✅<br>16.4.2 Agent.tools→ChatWithTools ✅ | 1天 |
| 16.5 | llm_judge 裁判模型 | 2天 | ⭐⭐⭐⭐ | ✅ 完成 | 16.5.1 0–1 分 ✅<br>16.5.2 失败降级 skip ✅ | 1天 |
| 16.6 | 异步队列 + 进度 | 2天 | ⭐⭐⭐ | 🔴 未开始 | 16.6.1 长卷不超时<br>16.6.2 SSE 进度 | 1天 |

**验收（给非技术同学）**：

- 配置 → 评估：新建评测集，加 2 道「包含关键词」题，对默认模型点运行，能看到通过/失败和原话

**不在本期**：微调数据集联动、公开榜、A/B 自动选模

**代码落地**（2026-10-15）：
- Go: `internal/model/eval.go`、`internal/eval/{dto,judge,service,handler}.go`；`cmd/server` AutoMigrate；router 注册
- Web: `pages/evals.vue`、`composables/useEvals.ts`、`constants/nav.ts`、`i18n/messages.ts`

---

### 阶段十七：提示词工程（工业闭环 + 剩余）⭐

**推荐理由**：评估「考试」需要可管理的「人设/提示词」考生；版本对比是提示词迭代的基本功。  
**详细设计**：`docs/01-requirements/09-prompt-engineering-design.md`（v2.1 backlog）

| 序号 | 功能点 | 预计时间 | 难度 | 状态 | 测试项 | 测试时间 |
|-----|-------|---------|------|------|-------|---------|
| 17.1 | Prompt / Version 表 + CRUD | 1天 | ⭐⭐ | ✅ 完成 | 17.1.1 建删改查<br>17.1.2 用户隔离 | 0.5天 |
| 17.2 | 评估 Run：system_prompt + target=prompt | 0.5天 | ⭐⭐ | ✅ 完成 | 17.2.1 版本正文<br>17.2.2 覆盖生效 | 0.5天 |
| 17.3 | 前端 `/prompts` | 1天 | ⭐⭐ | ✅ 完成 | 17.3.1 建词发版 | 0.5天 |
| 17.4 | 评估页选 prompt / 临时 system | 0.5天 | ⭐ | ✅ 完成 | 17.4.1 表单可跑 | 0.5天 |
| 17.5a | `{{var}}` 预览 | 0.5天 | ⭐ | ✅ 完成 | 预览替换 | 0.5天 |
| 17.5b | 从 Agent 导入 | 0.5天 | ⭐⭐ | ✅ 完成 | import API + UI | 0.5天 |
| 17.5c | 变量定义 + render + 评估/Agent 渲染 | 1天 | ⭐⭐⭐ | ✅ 完成 | Render/Eval Variables | 0.5天 |
| 17.6 | 双版本并排对比 UI | 1天 | ⭐⭐ | ✅ 完成 | 勾选两版对比 | 0.5天 |
| 17.7 | 删版 / 设当前 / 详情删 | 0.5天 | ⭐ | ✅ 完成 | 至少留一版 | 0.5天 |
| 17.8 | draft / publish 门禁 | 0.5天 | ⭐⭐ | ✅ 完成 | 草稿不可上线 | 0.5天 |
| 17.9 | Agent `prompt_id` + usages | 1天 | ⭐⭐ | ✅ 完成 | 对话优先绑定 Prompt | 0.5天 |
| 17.0 | **合入部署**工业闭环到线上 | 0.5天 | ⭐ | 🟡 CD/冒烟 | 代码已 push；确认线上 | — |
| 17.10 | 提示词页试跑（版本+变量+模型一轮） | 1.5天 | ⭐⭐⭐ | ✅ 完成 | 试跑成功可见回答 | 0.5天 |
| 17.12 | 评估变量：按定义生成表单（替 JSON） | 1天 | ⭐⭐ | ✅ 完成 | 必填校验 | 0.5天 |
| 17.13 | 顶栏展示邮箱，区分同名用户 | 0.5天 | ⭐ | ✅ 完成 | 两 admin 可辨 | 0.5天 |
| 17.11 | 从 Skill 导入 | 0.5天 | ⭐⭐ | ✅ 完成 | 与 Agent 导入对称 | 2026-11-06 |
| 17.14 | Agent 对话请求可传 variables | 0.5天 | ⭐⭐ | ✅ 完成 | 覆盖 default | 2026-11-07 |
| 17.15 | 版本行级 diff | 1天 | ⭐⭐ | ✅ 完成 | 长文可读 | — |
| 17.16 | Tags 编辑 + 列表筛选 | 0.5天 | ⭐ | ✅ 完成 | 字段已有 | — |
| 17.17 | 归档/回滚发版 | 1天 | ⭐⭐ | ✅ 完成 | archive + rollback 发新版 | — |
| 17.18 | 工业能力 e2e 补齐 | 1天 | ⭐⭐ | ✅ | 发布/导入/绑定 usages/变量试跑 e2e 已补（2026-11-27） | — |

**验收（给非技术同学）**：

- ~~配置 → 提示词：新建并发布新版本；评估里用版本或临时 system prompt 跑同一套题~~（2026-10-15 一期）
- **工业（部署后）**：草稿→发布→设当前；变量代入评估；Agent 绑定；从 Agent 导入；双版对比；删版
- **下一步优先**：17.0 冒烟；17.15 行级 diff / 17.16 Tags；主线阶段十八已完成 W0–W3

**不在本期**：提示词市场、自动优化（APE）、多轮模板编排器、跨租户共享

**代码落地**：
- 一期（2026-10-15）：Go `internal/prompt/*`；Web `/prompts`；评估选版
- 工业闭环（2026-10-17）：`render.go`、publish、Agent `prompt_id`、eval `variables`；Web prompts/agents/evals
- P1（2026-10-24）：试跑 / 评估变量表单 / 顶栏邮箱（web）
- P2（2026-11-06/07）：Skill 导入；Agent 对话 `variables` + Playground 表单

---

### 阶段十八：工作流真实 AI 节点 + Checkpoint ⭐

**推荐理由**：Agent 平台编排要「能跑真模型、能暂停恢复」；现有 Vue Flow + Go 引擎方向正确，补齐执行层即可。  
**详细设计**：`docs/01-requirements/10-workflow-checkpoint-design.md`（v1.0）

| 序号 | 功能点 | 预计时间 | 难度 | 状态 | 测试项 | 测试时间 |
|-----|-------|---------|------|------|-------|---------|
| 18.0 / W0 | LLM + Agent 节点接真（Chat / ChatWithTools） | 2天 | ⭐⭐⭐ | ✅ 完成 | 真回答；工具题可用 | 0.5天 |
| 18.1 / W1 | `workflow_node_runs` + current_node + 画布高亮 | 2天 | ⭐⭐ | ✅ 完成 | 看到跑到哪/失败点 | 0.5天 |
| 18.2 / W2 | checkpoints + waiting/resume/cancel | 2.5天 | ⭐⭐⭐⭐ | ✅ 已完成 | waiting 后继续不重头跑 | 2026-10-26 |
| 18.3 / W3 | 审批门 / 超时扫描 / 工具幂等 | 3天 | ⭐⭐⭐⭐ | ✅ 已完成 | 人审通过再续 | 2026-10-26 |

**验收（给非技术同学）**：

1. ✅ 工作流里 LLM/Agent 出真实回答（不是 Simulated）— 需部署后冒烟  
2. ✅ 执行能看出当前节点与失败节点（W1）  
3. ✅（W2）waiting 后 resume，不从第一个节点重来  

**不在本期**：嵌 n8n、Temporal、Java 通用状态机引擎、LangGraph 当平台真相

**下一步**：部署冒烟 W0–W3；提示词 P2 / 17.0 可并行

**代码落地**：W0–W3 已合入；wait→approve/reject→timeout 需部署验证

---

## 测试执行流程

每个功能开发完成后，必须完成以下测试步骤才能标记为完成：

```
功能开发完成
    │
    ▼
编写单元测试 (通过)
    │
    ▼
编写集成测试 (通过)
    │
    ▼
前端组件测试 (通过)
    │
    ▼
E2E 测试 (通过)
    │
    ▼
功能标记为 🟢 完成
```

---

## 推荐开发顺序

```
阶段一～十四：全部完成 ✅
    │
    ▼
阶段十三：发送框文件 + RAG ◄────── 等知识库检索稳（待开工）
```

---

## 每个功能的开发模板

每个功能开发时，按以下顺序进行：

### 1. 后端开发
```
a. 设计数据库表结构
b. 编写 Go REST API 接口
c. 单元测试  ← 新增：必须完成
d. API 文档
```

### 2. 前端开发
```
a. 设计前端页面结构
b. 编写 API 调用 composable
c. 编写 Pinia store（可选）
d. 编写 Vue 组件
e. 页面整合
f. 组件单元测试  ← 新增：必须完成
g. 联调测试
```

---

## 测试文件命名规范

### 后端 (Go)
```
pkg/orjrs/gw/
├── handler/
│   ├── auth.go           # 业务代码
│   └── auth_test.go      # Handler 测试
├── service/
│   ├── auth_service.go  # 业务代码
│   └── auth_service_test.go
└── middleware/
    ├── middleware.go     # 业务代码
    └── middleware_test.go
```

### 前端 (Vue/Nuxt)
```
pages/
├── login.vue             # 页面组件
├── login.test.ts         # 页面测试
└── __tests__/
    └── components/
        └── LoginForm.vue # 组件
        └── LoginForm.test.ts

composables/
├── useApi.ts             # Composable
└── useApi.test.ts        # 测试
```

---

## 预计总周期（含测试）

| 阶段 | 开发时间 | 测试时间 | 小计 |
|-----|---------|---------|------|
| 阶段一：基础准备 | 1-2周 | 1天 | 1.5-2.5周 |
| 阶段二：用户认证 | 6天 | 3.5天 | 1.5周 |
| 阶段三：API 密钥 | 6天 | 3天 | 1.5周 |
| 阶段四：Playground | 11天 | 6天 | 2.5周 |
| 阶段五：Agent | 7天 | 4天 | 1.5周 |
| 阶段六：工作流 | 10天 | 6.5天 | 2.5周 |
| 阶段七：知识库 | 8天 | 5.5天 | 2周 |
| 阶段八：监控中心 | 6天 | 3.5天 | 1.5周 |
| 阶段九：用户管理与个人设置 | 15天 | 8天 | 3周 |
| 阶段十：工作流引擎完善 | 11天 | 6天 | 2.5周 |
| 阶段十二：Playground 配额 | 9天 | 3.5天 | 1.5周 |
| 阶段十三：发送框文件+RAG | ✅ 13.0–13.6 完成 | — | — |
| 阶段十四：Chat 记忆 | 12.5天 | 5.5天 | 约 2.5周 |
| **总计** | **约18周** | **约9周** | **约 6.5 个月** |
## 📅 近3个月详细迭代计划（基于当前进度）

**当前已完成**：阶段一～阶段十四全部代码落地（2026-09-04 补录阶段一～八）
> **说明**：阶段十三（RAG）未开始，不计入。Java 计费中心仍不启用。

### 第1个月（4月中旬 - 5月中旬）：阶段九「用户管理与个人设置」（3周）

**核心目标**：实现 RBAC 权限系统 + 用户自助服务（解决"个人设置"功能缺失问题）

**Week 1（4.15-4.21）**：用户与角色 API
- 用户列表/创建/编辑/状态 API（`internal/handler/user.go`）
- 角色 CRUD + 权限配置 API（`internal/handler/roles.go`）
- 单元测试

**Week 2（4.22-4.28）**：个人设置 API + 前端页面
- 个人资料/密码修改/头像上传 API（`internal/handler/settings.go`）
- 前端个人设置页面：`/settings/profile`、`/settings/security`
- 头像上传组件

**Week 3（4.29-5.5）**：权限中间件 + 管理界面
- RBAC 中间件（`internal/middleware/rbac.go`）
- 前端用户管理页面：`/admin/users`
- 前端角色管理页面：`/admin/roles`

**里程碑**：
- ✅ 个人设置功能可用
- ✅ 管理员可管理用户和角色
- ✅ 前端基于权限显示菜单/按钮

---

### 第2个月（5月中旬 - 6月中旬）：阶段十「工作流引擎完善」（2.5周）

**Week 1-2**：执行引擎核心（拓扑排序、并发调度、条件/循环节点）
**Week 3**：Cron 定时触发 + 调试模式

**里程碑**：
- ✅ 工作流可执行
- ✅ 支持条件分支和循环
- ✅ 可视化调试

---

### 第3个月（6月 - 7月）：知识库攻坚（3周）

**Week 1-2**：Python 文档处理服务 + Milvus/Qdrant 向量数据库
**Week 3**：RAG 增强 + 端到端联调

**里程碑**：
- ✅ 文档自动处理（解析→分块→向量化）
- ✅ 语义检索可用
- ✅ 知识库功能完整闭环

---

## 🎯 Q3（7月 - 9月）重点

- **7月**：微调训练 + 多模型支持
- **8月**：企业级特性（限流、细粒度权限）→ **配额改为阶段十二优先**（2026-08-18）
- **9月**：监控告警 + 性能优化

---

## ⚠️ 关键依赖与风险

| 依赖项 | 当前状态 | 计划完成 | 风险等级 |
|--------|---------|---------|---------|
| 向量数据库 | 未部署 | 6月中旬 | 🟡 中 |
| Python 文档处理服务 | 存根 | 6月中旬 | 🟡 中 |
| Kafka | 未接入 | Q3 | 🟢 低 |

**风险应对**：若向量数据库集成遇到问题，先用 PostgreSQL 全文搜索临时替代。

---

## 📋 后续待办

- [x] 配额设计文档（2026-08-18，`docs/01-requirements/02-quota-design.md`）
- [x] 落地阶段十二代码（Go `internal/quota` + Web `/usage`）
- [x] 文档同步（2026-09-04：阶段一～八代码已落地，补全开发计划文档）
- [x] 阶段十三 Playground 文件 + RAG（2026-10-11）
- [x] 阶段十五内置工具 fetch / web_search / code_execute（2026-10-11）
- [x] Agent 对话 RAG 注入（2026-10-12）
- [x] 更新技术架构文档（MCP Registry 注入热路径，2026-10-15；用户管理/RBAC 表仍可后续补）
- [x] ~~创建 UserSettings、Permission 等 GORM 模型~~（已有 user/rbac 模型）
- [ ] 规划 Milvus 部署方案（可选；现网用 pgvector）
- [x] ~~准备 Python 开发环境~~（cogniforge-ai FastAPI 已落地）
- [x] 排队消息带附件（2026-10-12）
- [ ] 生产环境人工验收：PDF 附件问答；可选 code_execute 容器强隔离

### 智能体工作室（对照竞品截图未做，2026-11-20）

**优先（可接现有能力）**

- [x] 工作室绑定知识库（多选；对话 `rag_kb_ids`；使用者鉴权仍可选后续）
- [x] 对话开场白 + 预设问题（Agent 字段；预览/Playground 首屏）
- [x] 预览区文件上传开关（对齐 Playground attachments）
- [x] 提示词 `/` 插变量、`@` 插技能/工具/知识库（标注+绑定；无运行时 token）
- [x] 「了解更多」链到帮助文档（`/help/agent-studio`）
- [x] 顶栏「对话日志」（该 Agent 历史会话 → Playground）
- [x] 配置版本历史（`agent_versions` + 工作室版本侧栏）

**中期**

- [x] 顶栏「发布渠道」（Web / API / 嵌入；IM UI 占位）
- [x] 「猜你想问」（空态启发式 + 一键写入预设）

**远期**

- [ ] 虚拟机运行时（套餐门禁 + 沙箱；UI 占位已做）
- [x] 语音播放（浏览器 TTS；云 TTS 另排）
- [x] 语音输入（浏览器 STT；云 ASR 另排）

### 前端组件去重（2026-11-20）

- [x] `CfChatPanel`：对话页 + 智能体工作室共用消息区/输入框
- [x] `useChatStream` + `mapChatHttpError`：通用 `/chat/stream`
- [x] Playground 选 Agent 时改走 `useAgentChat`（无 Agent 走 `useChatStream`）
- [x] `CfConfirmModal`：各列表删除确认（agents/teams/models/keys/workflows/knowledge/prompts/mcp/users/roles）
- [x] `CfEmptyState` / `CfLoadingState`：主要列表页
- [x] `CfFieldHelp`：表单帮助图标（知识库检索/分段）
- [x] 可选 `CfResourceCard`（agents/knowledge/teams/workflows/prompts/keys/mcp/evals/users/roles 已接）；知识库 / MCP / 评估 / 用户 / 角色复用 `CfViewModeToggle`

### 工作流（2026-11-26，按优先级）

**P0**

- [x] 画布线头拖拽连线（ProcessOn：从节点边缘圆点拖到目标；不用 + 号菜单出箭头）— Web
- [x] 修审批通过后 end 可能一直 `running`、整次不 `completed`（known-issues §10）
- [ ] 部署冒烟：执行 → 等待 → 审批 → 完成（清单见 `docs/06-devops/01-deployment.md`；待线上勾选）

**P1**

- [x] 条件 / HTTP / 循环 / 延时 / 代码 配置表单补齐（单条条件；HTTP/延时/循环/代码基础字段）— Web + `vueDataToConfig`
- [x] 审批动作审计（谁、何时、对哪个 wait）— `human_action` node_run + Web 时间线
- [x] 从某节点开始调试 — `start_from_node` + 抽屉「从此调试」（首版不灌上游输出）

**P2**

- [x] 工作流复制 — `POST .../clone` + 列表按钮
- [x] 简单版本回滚 — `workflow_versions` + 编辑器版本弹窗
- [x] Cron / 完成回调（Webhook）产品化 — schedules API + `webhook_url`；暂停/恢复/立刻跑
- [x] 知识有效期/状态过滤接到 search — lifecycle 过滤（RAG/search 共用；有效期表单与密级仍待）

**P3**

- [x] 子流程节点 MVP（`subflow` 同步嵌套；深度 3；暂不支持嵌套 wait）
- [x] 代码节点真沙箱（python/js 本地子进程；与 MCP code_execute 同源）
- [x] LLM 节点流式收集（`stream` + ChatCollectStream；调试画布/侧栏进度预览）
- [x] 并行工人（M4）引擎同层并行 + Team `layout=parallel` 扇出成图

### 知识有效期、密级与检索过滤（2026-11-25，未做）

**现状**：文档现有 `status` = 解析流水（pending/processing/completed/failed）；无业务生命周期态；无 `effective_at` / `expire_at`；无知识密级与人侧 clearance；RAG / 工作流 search / 检索测试均不按状态、时间窗、密级过滤。

**设计原则**

- **两套能力可叠加，不是二选一**：① 可见范围 + 状态 + 有效期（通用）；② 安全等级（金融扩展）。
- **有知识密级，必须有人侧「最高可访问密级」**，否则密级只是摆设。
- **部门**优先当「可见范围 / 归属」，不要和密级混成同一字段；密级优先挂在**角色**，人员做特例覆盖。

#### A. 通用必做（个人 / 中小团队也适用）

**业务状态（固定枚举）**

| 中文 | 建议字段值 | 说明 |
|------|------------|------|
| 草稿 | `draft` | 编辑中，默认不进检索 |
| 审核 | `review` | 待审，默认不进检索 |
| 发布 | `published` | 可检索（仍受生效/失效时间约束） |
| 废止 | `abolished` | 下线，不进检索 |

> 解析进度与业务状态**分字段**，避免「处理中」和「审核中」挤在同一个 status。

- [x] 文档增加业务状态（草稿/审核/发布/废止）+ 生效时间、失效时间（空=不限）
- [x] 管理页可改状态与时间窗；列表展示业务状态
- [x] 可见范围继续用库级 `visibility`（private / org）；~~组织共享按原规划推进~~（2026-11-28：org=本站可读、仅所有者可写；部门表仍非目标）
- [x] 检索默认只返回：**发布** + 当前时刻在有效期内 的文档分块
- [x] 对话 RAG、工作流 search 节点、知识库检索测试共用同一过滤规则
- [x] 检索可选 `include_drafts` / `ignore_validity`（API + 检索测试侧栏开关）

#### B. 金融扩展（银行 / 强合规；通用版可隐藏）

**知识密级（建议四级）**

| 中文 | 建议字段值 |
|------|------------|
| 公开 | `public` |
| 内部 | `internal` |
| 机密 | `confidential` |
| 绝密 | `secret` |

**人侧 clearance（与知识密级成对）**

| 挂载点 | 建议 | 说明 |
|--------|------|------|
| 角色 | **优先做** | 如客服/柜员/客户经理/风控/合规 → 各有 `max_security_level` |
| 人员 | 可选 | 特批/借调时覆盖角色上限 |
| 部门 | 不做密级主字段 | 用可见范围/归属表达「哪个分行/部门能进库」 |

- [x] 文档可设 `security_level`（预览 + lifecycle API）；默认 `internal`（上传默认靠列默认）
- [x] 谁有权把文档抬到「机密/绝密」单独鉴权（clearance≥目标或 admin）
- [x] 角色增加 `max_security_level`；人员可覆盖（用户管理 UI）
- [x] 检索强制：`人的可用密级 ≥ 知识密级`（`KB_ENFORCE_SECURITY_LEVEL` 开关；默认关）
- [x] 改文档密级、角色/用户 clearance、密级强制检索留审计日志（`security_audit_logs` + 监控 Tab）
- [x] 通用版 UI 隐藏密级；`NUXT_PUBLIC_SHOW_SECURITY_LEVEL=1` 才展示

#### C. 检索总规则（金融全开时）

> 能进该库（可见范围） **且** 人的可用密级 ≥ 知识密级 **且** 文档状态=发布 **且** 当前在有效期内 → 才可被召回

#### D. 中期 / 按需

- [ ] 库级是否需要整体生效窗（多数场景文档级即可）
- [ ] 向量侧元数据同步密级与有效期（过滤下推，少召回再丢弃）
- [ ] 导出 / 下载同样走密级与审计（不只检索）

---
---

## 开始建议

**建议从阶段二「用户认证」开始**，这是最简单的模块，可以快速掌握：
- Vue 组件开发
- Pinia 状态管理
- Go REST API
- JWT 认证
- 单元测试编写

---

**下一阶段**：部署冒烟阶段十八 W0–W3；并行提示词 P2 / 17.0。
