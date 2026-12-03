# Plan

## 怎么做（实现顺序）

1. **运维**：生产打开 `CODE_EXECUTE_BACKEND=docker` + `CODE_EXECUTE_SANDBOX_IMAGE=...`（若尚未开）；确认 Go 容器能调宿主机 docker.sock 或 docker CLI（现网路径已有则不动）。
2. **会话目录**：`/data/sandbox/{user_id}/{agent_id}/{session_id}/`（或 uploads 下子目录）；执行时 `-v` 挂到容器 `/workspace`。
3. **Agent 配置**：`agents` 增加 `enable_code_sandbox bool`（或复用 metadata）；工作室开关解禁，文案改为「代码沙箱」。
4. **运行时**：Agent 对话挂上 `code_execute` 工具当开关为真；传入 `workdir` = 会话目录。
5. **回收**：会话结束 / 空闲 N 小时删目录；并发上限（如全站同时 2～4 个 docker run）。
6. **套餐**：先 env：`SANDBOX_MAX_CONCURRENT`、`SANDBOX_DAILY_PER_USER`；真套餐表 Later。

## 容量（共享小机）

| 项 | 建议 |
|---|---|
| 单次容器 | ~128MB RAM + 0.5 CPU（已有） |
| 同时 2 个 | ~256MB 峰值，可忽略磁盘（tmpfs 64m + 工作区每会话几十 MB） |
| 镜像 | `cogniforge-sandbox` 已 CD，磁盘约数百 MB 一次拉取 |
| 是否新机器 | **不需要**；与 API 同机 Docker 即可 |

风险：小机若内存 &lt;2GB 且与 PG/Redis 同机，把并发顶到 1～2，并保留 `CODE_EXECUTE_DISABLED` 应急。

- [ ] requirements 已定
- [ ] Agent 字段 + 工作室开关
- [ ] code_execute 挂载 session workdir
- [ ] 并发/回收
- [ ] 运维开关文档一句
