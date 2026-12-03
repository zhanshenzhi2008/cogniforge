# 全站默认与私有供应商冲突

## 现象

管理员在已启用的私有供应商上点「设为全站向量/对话默认」→ API 400：`site default must be public`。

## 原因

1. `ai_providers.scope` 列默认 `private`；空库种子未显式写 `public`。
2. `SetDefaultFor` 要求全站默认必须是 `public`，私有直接拒绝。

## 需求

1. 空库种子创建时 `scope=public`。
2. 管理员设全站默认时：若当前为 private，**自动改为 public** 再设默认（不要求先手改范围）。
3. 未启用仍不可设全站默认；文案中文提示先启用。

## 非目标

- 不改普通用户「个人默认」路径
- 本轮不改卡片开关 UI
