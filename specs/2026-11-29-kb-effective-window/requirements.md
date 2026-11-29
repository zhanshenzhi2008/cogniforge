# 知识库级整体生效窗

## 背景

文档已有 `effective_at` / `expire_at`；库级尚无。运维有时要对整个知识库统一生效/失效，不想逐文档改。

## 需求

1. `knowledge_bases` 增加可空 `effective_at`、`expire_at`（空=不限制）。
2. 检索 `searchableDocIDs`：在未 `IgnoreValidity` 时，库不在窗内 → 空允许列表；在窗内再与文档窗 **AND**。
3. 更新知识库 API 可设/清空两字段；所有者可写。
4. Web 知识库设置里可编辑（与文档预览里的时间控件风格一致即可）。

## 非目标

- 定时任务自动废除文档、改向量、Cascade 改每篇文档时间
