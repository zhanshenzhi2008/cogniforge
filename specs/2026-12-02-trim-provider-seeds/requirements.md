# 空库供应商种子去掉网页抓取 / Rerank 模板

## 背景

模型页空库会种 12 条模板。其中 Jina Reader、Firecrawl 是网页抓取工具，Jina Reranker 是检索重排；放在默认种子里易被当成「必配模型」。

## 需求

1. `DefaultProviders` **不再**包含网页抓取种子：`jina`（Reader / `r.jina.ai`）、`firecrawl`。
2. ~~不再包含 `jina-rerank`~~（修订见下）。
3. `InitDefaultProviders` 行为不变：只按 `id` **补缺**，**不删除**库里已有行。
4. 抓取代码路径与 `capabilities` 枚举保留；用户仍可手动添加网页抓取供应商。

## 修订（2026-12-02）：Jina 向量 / Rerank 重新进种子

**原因**：Jina 官方确有 Embeddings（`/v1/embeddings`）与 Reranker（`/v1/rerank`），属模型能力，不是网页抓取工具。

**变更**：
- 种子增加 `jina-embed`：`https://api.jina.ai/v1`，`jina-embeddings-v3`，仅 `embedding`
- 种子增加 `jina-rerank`：同 Base URL，`jina-reranker-v2-base-multilingual`，仅 `rerank`
- 仍不种 Reader / Firecrawl

## 非目标

- 不新建「工具」独立配置页（可 Later）
- 不自动 DROP 已有 `ai_providers` 行
