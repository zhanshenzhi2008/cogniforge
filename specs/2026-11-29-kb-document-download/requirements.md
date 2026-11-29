# 知识库文档下载：密级闸门 + 审计

## 背景

预览对非文本只提示「请下载」，但没有下载接口；`GetDocument` 只做知识库读 ACL，不按密级 clearance 拦截，也不写审计。

## 需求

1. 新增 `GET /api/knowledge-bases/:id/documents/:docId/download`：校验知识库可读（所有者或 `visibility=org`）。
2. 当 `KB_ENFORCE_SECURITY_LEVEL` 开启时，须 `AccessibleByClearance(用户 clearance)`，否则 403。
3. 成功下载写安全审计（如 `document_download`），含文档/库 ID 与 clearance。
4. 按 `FilePath` 流式返回原文件；缺文件 404。
5. Web 知识库详情页提供下载入口（有权限时）。

## 非目标

- 批量导出 ZIP、外链签名 URL、改检索/预览语义