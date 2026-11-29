package core

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"cogniforge/internal/infra/trace"
)

type ExecutionContext struct {
	WorkflowID     string
	ExecutionID    string
	UserID         string // 执行所属用户（配额 / Agent 归属）
	TraceID        string          // 新增：请求追踪 ID
	Context        context.Context // 新增：用于传递 traceId
	NodeID         string
	Variables      map[string]any
	Input          map[string]any
	Output         map[string]any
	State          map[string]string
	DefinitionHash string // 工作流定义哈希（checkpoint）
	SubflowDepth   int    // 嵌套子流程深度（根=0）
	StartTime      time.Time
	mu             *sync.RWMutex
	Logger         *ExecutionLogger
	OnNodeStart    func(nodeID string)
	OnNodeEnd      func(nodeID string, status string)
	OnProgress     func(nodeID string, message string)
	// OnDelta LLM 流式原文片段（浏览器 SSE）；与 OnProgress 摘要可并存
	OnDelta func(nodeID string, delta string)
}

// NewExecutionContext 创建执行上下文，可选传入 traceId
func NewExecutionContext(workflowID, executionID string, input map[string]any) *ExecutionContext {
	return NewExecutionContextWithTraceID(workflowID, executionID, input, "")
}

// NewExecutionContextWithTraceID 创建带 traceId 的执行上下文
func NewExecutionContextWithTraceID(workflowID, executionID string, input map[string]any, traceID string) *ExecutionContext {
	var ctx context.Context
	if traceID != "" {
		ctx = context.WithValue(context.Background(), trace.TraceIDKey, traceID)
	} else {
		ctx = context.Background()
	}
	vars := make(map[string]any)
	if input != nil {
		for k, v := range input {
			vars[k] = v
		}
	}
	return &ExecutionContext{
		WorkflowID:  workflowID,
		ExecutionID: executionID,
		TraceID:     traceID,
		Context:     ctx,
		Variables:   vars,
		Input:       input,
		Output:      make(map[string]any),
		State:       make(map[string]string),
		StartTime:   time.Now(),
		mu:          &sync.RWMutex{},
		Logger:      NewExecutionLogger(executionID, traceID),
	}
}

// ForNode 浅拷贝上下文并固定 NodeID（并行波次每节点一份，共享 Variables/Output/锁）
func (ctx *ExecutionContext) ForNode(nodeID string) *ExecutionContext {
	if ctx == nil {
		return nil
	}
	child := *ctx
	child.NodeID = nodeID
	return &child
}

// SetNodeOutput 线程安全写入节点输出
func (ctx *ExecutionContext) SetNodeOutput(nodeID string, value any) {
	ctx.ensureMu()
	ctx.mu.Lock()
	defer ctx.mu.Unlock()
	if ctx.Output == nil {
		ctx.Output = make(map[string]any)
	}
	ctx.Output[nodeID] = value
}

// LookupOutput 线程安全读取 Output 映射
func (ctx *ExecutionContext) LookupOutput(key string) (any, bool) {
	ctx.ensureMu()
	ctx.mu.RLock()
	defer ctx.mu.RUnlock()
	if ctx.Output == nil {
		return nil, false
	}
	v, ok := ctx.Output[key]
	return v, ok
}

// WithUserID 设置执行用户（链式）
func (ctx *ExecutionContext) WithUserID(userID string) *ExecutionContext {
	ctx.UserID = userID
	return ctx
}

func (ctx *ExecutionContext) ensureMu() {
	if ctx.mu == nil {
		ctx.mu = &sync.RWMutex{}
	}
}

func (ctx *ExecutionContext) SetVariable(key string, value any) {
	ctx.ensureMu()
	ctx.mu.Lock()
	defer ctx.mu.Unlock()
	ctx.Variables[key] = value
}

func (ctx *ExecutionContext) GetVariable(key string) (any, bool) {
	ctx.ensureMu()
	ctx.mu.RLock()
	defer ctx.mu.RUnlock()
	v, ok := ctx.Variables[key]
	return v, ok
}

func (ctx *ExecutionContext) SetNodeState(nodeID, status string) {
	ctx.ensureMu()
	ctx.mu.Lock()
	defer ctx.mu.Unlock()
	ctx.State[nodeID] = status
}

func (ctx *ExecutionContext) GetNodeState(nodeID string) string {
	ctx.ensureMu()
	ctx.mu.RLock()
	defer ctx.mu.RUnlock()
	return ctx.State[nodeID]
}

type ExecutionLogger struct {
	ExecutionID string
	TraceID     string // 新增：请求追踪 ID
	Logs        []LogEntry
	mu          sync.Mutex
}

type LogEntry struct {
	Time     time.Time `json:"time"`
	NodeID   string    `json:"node_id"`
	Level    string    `json:"level"`
	Message  string    `json:"message"`
	Duration int64     `json:"duration_ms"`
}

func NewExecutionLogger(executionID string, traceID string) *ExecutionLogger {
	return &ExecutionLogger{
		ExecutionID: executionID,
		TraceID:     traceID,
		Logs:        make([]LogEntry, 0),
	}
}

func (l *ExecutionLogger) Log(nodeID, level, message string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.Logs = append(l.Logs, LogEntry{
		Time:    time.Now(),
		NodeID:  nodeID,
		Level:   level,
		Message: message,
	})
}

func (l *ExecutionLogger) Logf(nodeID, level, format string, args ...any) {
	l.Log(nodeID, level, fmt.Sprintf(format, args...))
}

type NodeExecutor interface {
	Execute(ctx *ExecutionContext, config json.RawMessage) (any, error)
}

type WorkflowDefinition struct {
	Nodes []NodeDefinition `json:"nodes"`
	Edges []EdgeDefinition `json:"edges"`
}

type NodeDefinition struct {
	ID       string          `json:"id"`
	Type     string          `json:"type"`
	Name     string          `json:"name"`
	Config   json.RawMessage `json:"config"`
	Position Position        `json:"position"`
}

type EdgeDefinition struct {
	ID           string `json:"id"`
	Source       string `json:"source"`
	Target       string `json:"target"`
	SourceHandle string `json:"source_handle,omitempty"`
	TargetHandle string `json:"target_handle,omitempty"`
}

// UnmarshalJSON 兼容前端 camelCase（sourceHandle）与 snake_case（source_handle）
func (e *EdgeDefinition) UnmarshalJSON(data []byte) error {
	var raw struct {
		ID            string `json:"id"`
		Source        string `json:"source"`
		Target        string `json:"target"`
		SourceHandle  string `json:"source_handle"`
		SourceHandleC string `json:"sourceHandle"`
		TargetHandle  string `json:"target_handle"`
		TargetHandleC string `json:"targetHandle"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	e.ID = raw.ID
	e.Source = raw.Source
	e.Target = raw.Target
	if raw.SourceHandle != "" {
		e.SourceHandle = raw.SourceHandle
	} else {
		e.SourceHandle = raw.SourceHandleC
	}
	if raw.TargetHandle != "" {
		e.TargetHandle = raw.TargetHandle
	} else {
		e.TargetHandle = raw.TargetHandleC
	}
	return nil
}

type Position struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type ExecutionResult struct {
	ExecutionID string         `json:"execution_id"`
	TraceID     string         `json:"trace_id"` // 新增：请求追踪 ID
	Status      string         `json:"status"`
	Output      map[string]any `json:"output"`
	Error       string         `json:"error,omitempty"`
	Logs        []LogEntry     `json:"logs"`
	Duration    int64          `json:"duration_ms"`
	StartedAt   *time.Time     `json:"started_at,omitempty"`
	CompletedAt *time.Time     `json:"completed_at,omitempty"`
}
