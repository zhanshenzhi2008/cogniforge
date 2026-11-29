# Validation

- [x] 开密级强制 + clearance 不足 → `ErrDownloadForbidden`（单测）
- [x] 关密级强制 → 可读即可下载（单测）
- [x] 文件缺失 → `ErrDownloadFileMissing`（单测）
- [x] 路由：`GET .../documents/:docId/download`（knowledge + knowledge-bases）
- [x] 详情页预览栏 / 不支持预览态可点下载
