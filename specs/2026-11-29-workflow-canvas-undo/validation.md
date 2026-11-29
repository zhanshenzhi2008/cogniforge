# Validation: 工作流画布撤回 / 恢复

- [x] 单测：undo/redo 与拖动一次 checkpoint（`useWorkflowCanvasHistory.spec.ts`）
- [x] 顶栏有撤回/恢复图标；空栈时禁用
- [x] 加节点后撤回可还原；再恢复可回来
- [x] 拖动节点只记一次历史
- [x] 输入框内 Ctrl+Z 不触发画布撤回
