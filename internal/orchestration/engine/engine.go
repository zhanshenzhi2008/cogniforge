package engine

import (
	"cogniforge/internal/orchestration/engine/core"
	"cogniforge/internal/orchestration/engine/debug"
	"cogniforge/internal/orchestration/engine/nodes"
)

type (
	// 节点执行器
	ConditionNodeExecutor = nodes.ConditionNodeExecutor
	LoopNodeExecutor      = nodes.LoopNodeExecutor
	StartNodeExecutor     = nodes.StartNodeExecutor
	EndNodeExecutor       = nodes.EndNodeExecutor
	LLMNodeExecutor       = nodes.LLMNodeExecutor
	AgentNodeExecutor     = nodes.AgentNodeExecutor
	TeamNodeExecutor      = nodes.TeamNodeExecutor
	SubflowNodeExecutor   = nodes.SubflowNodeExecutor
	WaitNodeExecutor      = nodes.WaitNodeExecutor
	HTTPNodeExecutor      = nodes.HTTPNodeExecutor
	CodeNodeExecutor      = nodes.CodeNodeExecutor
	DelayNodeExecutor     = nodes.DelayNodeExecutor

	// 核心类型
	WorkflowDefinition = core.WorkflowDefinition
	NodeDefinition     = core.NodeDefinition
	EdgeDefinition     = core.EdgeDefinition
	ExecutionContext   = core.ExecutionContext
	ExecutionLogger    = core.ExecutionLogger
	ExecutionResult    = core.ExecutionResult
	LogEntry           = core.LogEntry
	Position           = core.Position

	// 调试器
	Debugger     = debug.Debugger
	DebugMode    = debug.DebugMode
	DebugState   = debug.DebugState
	Breakpoint   = debug.Breakpoint
	DebugStatus  = debug.DebugStatus
	DebugCommand = debug.DebugCommand
)

// 核心包函数
var (
	NewExecutionContext            = core.NewExecutionContext
	NewExecutionContextWithTraceID = core.NewExecutionContextWithTraceID
	NewExecutionLogger             = core.NewExecutionLogger
	HashDefinition                 = core.HashDefinition
	ApplyCheckpoint                = core.ApplyCheckpoint
	ApplyStartFrom                 = core.ApplyStartFrom
	PatchNodeRunProgress           = core.PatchNodeRunProgress
	PublishExecutionEvent          = core.PublishExecutionEvent
	PublishProgress                = core.PublishProgress
	PublishDelta                   = core.PublishDelta
	PublishStatus                  = core.PublishStatus
	SubscribeExecution             = core.SubscribeExecution
	SetExecutionEventBus           = core.SetExecutionEventBus
	NewRedisExecutionEventBus      = core.NewRedisExecutionEventBus
	ExecEventsChannel              = core.ExecEventsChannel
)

type (
	ExecutionEvent    = core.ExecutionEvent
	ExecutionEventBus = core.ExecutionEventBus
)


// 调试器构造函数
var NewDebugger = debug.NewDebugger

// WorkflowEngine 引擎实例
type WorkflowEngine = core.WorkflowEngine

// NewEngine 创建并初始化引擎（无 AI 依赖时 LLM/Agent 节点会报未配置）
func NewEngine() *WorkflowEngine {
	return NewEngineWithDeps(AIDeps{})
}

// NewEngineWithDeps 注册节点执行器；注入 Chat/MCP/Quota 后 LLM/Agent 走真实模型
func NewEngineWithDeps(deps AIDeps) *WorkflowEngine {
	engine := core.NewEngine()

	engine.RegisterExecutor("start", &StartNodeExecutor{})
	engine.RegisterExecutor("end", &EndNodeExecutor{})
	engine.RegisterExecutor("llm", &nodes.LLMNodeExecutor{Chat: deps.Chat, Quota: deps.Quota})
	engine.RegisterExecutor("agent", &nodes.AgentNodeExecutor{
		Chat:  deps.Chat,
		MCP:   deps.MCP,
		Quota: deps.Quota,
		DB:    deps.DB,
	})
	engine.RegisterExecutor("team", &nodes.TeamNodeExecutor{
		Chat:  deps.Chat,
		MCP:   deps.MCP,
		Quota: deps.Quota,
		DB:    deps.DB,
	})
	subflow := &nodes.SubflowNodeExecutor{}
	engine.RegisterExecutor("subflow", subflow)
	subflow.Run = engine.RunNested
	engine.RegisterExecutor("wait", &WaitNodeExecutor{})
	engine.RegisterExecutor("condition", &ConditionNodeExecutor{})
	engine.RegisterExecutor("loop", &LoopNodeExecutor{})
	engine.RegisterExecutor("http", nodes.NewHTTPNodeExecutor())
	engine.RegisterExecutor("code", &CodeNodeExecutor{})
	engine.RegisterExecutor("delay", &DelayNodeExecutor{})
	engine.RegisterExecutor("search", &nodes.SearchNodeExecutor{Knowledge: deps.Knowledge})

	return engine
}

// 调试器常量
const (
	DebugModeStep   = debug.DebugModeStep
	DebugModeResume = debug.DebugModeResume
	DebugModePause  = debug.DebugModePause
	DebugModeStop   = debug.DebugModeStop
	DebugModeAuto   = debug.DebugModeAuto

	DebugStateRunning = debug.DebugStateRunning
	DebugStatePaused  = debug.DebugStatePaused
	DebugStateStopped = debug.DebugStateStopped
	DebugStateDone    = debug.DebugStateDone
)
