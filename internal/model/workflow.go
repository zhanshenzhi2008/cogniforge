package model

import (
	"time"

	"gorm.io/gorm"
)

// =============================================================================
// Workflow Models - 工作流相关
// =============================================================================

// Workflow 工作流定义表
type Workflow struct {
	ID          string         `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	UserID      string         `gorm:"type:varchar(64);not null;index;comment:用户ID" json:"user_id"`
	Name        string         `gorm:"type:varchar(255);not null;comment:名称" json:"name"`
	Description string         `gorm:"type:text;comment:描述" json:"description"`
	Definition  string         `gorm:"type:text;comment:定义JSON" json:"definition"`
	Status      string         `gorm:"type:varchar(50);default:'draft';comment:状态" json:"status"`
	Version     int            `gorm:"default:1;comment:版本号" json:"version"`
	WebhookURL  string         `gorm:"type:varchar(500);comment:终态回调URL" json:"webhook_url,omitempty"`
	CreatedAt   time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index;comment:软删时间" json:"-"`
}

func (Workflow) TableName() string {
	return "workflows"
}

// WorkflowVersion 工作流定义历史快照（简单回滚用）
type WorkflowVersion struct {
	ID         string    `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	WorkflowID string    `gorm:"type:varchar(64);not null;uniqueIndex:uk_wf_ver,priority:1;index:idx_wf_ver_workflow;comment:工作流ID" json:"workflow_id"`
	Version    int       `gorm:"not null;uniqueIndex:uk_wf_ver,priority:2;comment:版本号" json:"version"`
	Definition string    `gorm:"type:text;not null;comment:定义JSON" json:"definition"`
	Note       string    `gorm:"type:varchar(255);comment:备注" json:"note,omitempty"`
	CreatedAt  time.Time `gorm:"comment:创建时间" json:"created_at"`
}

func (WorkflowVersion) TableName() string {
	return "workflow_versions"
}

// WorkflowNode 工作流节点表
type WorkflowNode struct {
	ID         string         `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	WorkflowID string         `gorm:"type:varchar(64);not null;index;comment:工作流ID" json:"workflow_id"`
	Type       string         `gorm:"type:varchar(50);comment:节点类型" json:"type"`
	Name       string         `gorm:"type:varchar(255);comment:节点名" json:"name"`
	Config     string         `gorm:"type:text;comment:配置JSON" json:"config"`
	PositionX  float64        `gorm:"comment:画布X" json:"position_x"`
	PositionY  float64        `gorm:"comment:画布Y" json:"position_y"`
	CreatedAt  time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt  time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index;comment:软删时间" json:"-"`
}

func (WorkflowNode) TableName() string {
	return "workflow_nodes"
}

// WorkflowEdge 工作流边表（节点连接关系）
type WorkflowEdge struct {
	ID         string         `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	WorkflowID string         `gorm:"type:varchar(64);not null;index;comment:工作流ID" json:"workflow_id"`
	SourceID   string         `gorm:"type:varchar(64);comment:源节点ID" json:"source_id"`
	TargetID   string         `gorm:"type:varchar(64);comment:目标节点ID" json:"target_id"`
	Config     string         `gorm:"type:text;comment:配置JSON" json:"config"`
	CreatedAt  time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt  time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index;comment:软删时间" json:"-"`
}

func (WorkflowEdge) TableName() string {
	return "workflow_edges"
}

// WorkflowExecution 工作流执行记录表
type WorkflowExecution struct {
	ID          string         `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	TraceID     string         `gorm:"type:varchar(64);index;comment:追踪ID" json:"trace_id"`
	WorkflowID  string         `gorm:"type:varchar(64);not null;index;comment:工作流ID" json:"workflow_id"`
	UserID      string         `gorm:"type:varchar(64);not null;index;comment:用户ID" json:"user_id"`
	Status      string         `gorm:"type:varchar(50);default:'pending';comment:状态" json:"status"`
	WaitReason  string         `gorm:"type:varchar(64);comment:等待原因" json:"wait_reason,omitempty"`
	WaitUntil   *time.Time     `gorm:"comment:等待截止时间" json:"wait_until,omitempty"`
	Input       JSONBMap       `gorm:"type:jsonb;comment:输入" json:"input"`
	Output      string         `gorm:"type:text;comment:输出" json:"output"`
	Error       string         `gorm:"type:text;comment:错误" json:"error"`
	CurrentNode string         `gorm:"type:varchar(64);comment:当前节点" json:"current_node"`
	StartedAt   *time.Time     `gorm:"comment:开始时间" json:"started_at"`
	CompletedAt *time.Time     `gorm:"comment:完成时间" json:"completed_at"`
	CreatedAt   time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index;comment:软删时间" json:"-"`
}

func (WorkflowExecution) TableName() string {
	return "workflow_executions"
}

// WorkflowNodeRun 单次执行中某个节点的一次尝试（阶段十八 W1）
type WorkflowNodeRun struct {
	ID          string     `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	ExecutionID string     `gorm:"type:varchar(64);not null;index:idx_wnr_execution;index:idx_wnr_exec_node,priority:1;comment:执行ID" json:"execution_id"`
	NodeID      string     `gorm:"type:varchar(64);not null;index:idx_wnr_exec_node,priority:2;comment:节点ID" json:"node_id"`
	NodeType    string     `gorm:"type:varchar(50);not null;comment:节点类型" json:"node_type"`
	Attempt     int        `gorm:"not null;default:1;comment:尝试次数" json:"attempt"`
	Status      string     `gorm:"type:varchar(20);not null;default:'pending';comment:状态" json:"status"`
	Input       JSONBMap   `gorm:"type:jsonb;comment:输入" json:"input,omitempty"`
	Output      JSONBMap   `gorm:"type:jsonb;comment:输出" json:"output,omitempty"`
	Error       string     `gorm:"type:text;comment:错误" json:"error,omitempty"`
	Detail      JSONBMap   `gorm:"type:jsonb;comment:详情" json:"detail,omitempty"`
	StartedAt   *time.Time `gorm:"comment:开始时间" json:"started_at,omitempty"`
	FinishedAt  *time.Time `gorm:"comment:结束时间" json:"finished_at,omitempty"`
	DurationMS  int64      `gorm:"column:duration_ms;comment:耗时毫秒" json:"duration_ms"`
	CreatedAt   time.Time  `gorm:"comment:创建时间" json:"created_at"`
}

func (WorkflowNodeRun) TableName() string {
	return "workflow_node_runs"
}

// WorkflowCheckpoint 可恢复执行快照（阶段十八 W2）
type WorkflowCheckpoint struct {
	ID               string     `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	ExecutionID      string     `gorm:"type:varchar(64);not null;uniqueIndex:uk_wcp_exec_seq,priority:1;index:idx_wcp_execution;comment:执行ID" json:"execution_id"`
	Seq              int        `gorm:"not null;uniqueIndex:uk_wcp_exec_seq,priority:2;comment:序号" json:"seq"`
	CursorNodeID     string     `gorm:"type:varchar(64);comment:游标节点ID" json:"cursor_node_id"`
	Variables        JSONBMap   `gorm:"type:jsonb;comment:变量" json:"variables,omitempty"`
	Outputs          JSONBMap   `gorm:"type:jsonb;comment:节点输出" json:"outputs,omitempty"`
	CompletedNodeIDs JSONBArray `gorm:"type:jsonb;not null;comment:已完成节点ID" json:"completed_node_ids"`
	Reason           string     `gorm:"type:varchar(32);not null;comment:原因" json:"reason"`
	EngineVersion    string     `gorm:"type:varchar(32);comment:引擎版本" json:"engine_version,omitempty"`
	DefinitionHash   string     `gorm:"type:varchar(64);comment:定义哈希" json:"definition_hash,omitempty"`
	CreatedAt        time.Time  `gorm:"comment:创建时间" json:"created_at"`
}

func (WorkflowCheckpoint) TableName() string {
	return "workflow_checkpoints"
}

// WorkflowSchedule 工作流定时调度表
type WorkflowSchedule struct {
	ID             string         `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	WorkflowID     string         `gorm:"type:varchar(64);not null;index;comment:工作流ID" json:"workflow_id"`
	UserID         string         `gorm:"type:varchar(64);not null;index;comment:用户ID" json:"user_id"`
	Name           string         `gorm:"type:varchar(255);comment:名称" json:"name"`
	CronExpression string         `gorm:"type:varchar(100);comment:Cron表达式" json:"cron_expression"`
	IsActive       bool           `gorm:"default:true;comment:是否启用" json:"is_active"`
	DefaultInput   JSONBMap       `gorm:"type:jsonb;comment:默认输入" json:"default_input"`
	LastRun        *time.Time     `gorm:"comment:上次运行" json:"last_run"`
	LastError      string         `gorm:"type:text;comment:上次错误" json:"last_error"`
	NextRun        *time.Time     `gorm:"comment:下次运行" json:"next_run"`
	RunCount       int            `gorm:"default:0;comment:运行次数" json:"run_count"`
	CreatedAt      time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt      time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index;comment:软删时间" json:"-"`
}

func (WorkflowSchedule) TableName() string {
	return "workflow_schedules"
}

// =============================================================================
// Agent Models - AI Agent
// =============================================================================

type Agent struct {
	ID                  string         `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	UserID              string         `gorm:"type:varchar(64);not null;index;comment:用户ID" json:"user_id"`
	Name                string         `gorm:"type:varchar(255);not null;comment:名称" json:"name"`
	Description         string         `gorm:"type:text;comment:描述" json:"description"`
	Model               string         `gorm:"type:varchar(100);comment:模型" json:"model"`
	SystemPrompt        string         `gorm:"type:text;comment:系统提示" json:"system_prompt"`
	PromptID            string         `gorm:"type:varchar(64);index:idx_agents_prompt_id;comment:绑定提示词ID" json:"prompt_id"`
	OpeningMessage      string         `gorm:"type:text;comment:开场白" json:"opening_message"`
	SuggestedPrompts    JSONBArray     `gorm:"type:jsonb;comment:预设问题" json:"suggested_prompts"`
	RAGKnowledgeBaseIDs JSONBArray     `gorm:"type:jsonb;column:rag_kb_ids;comment:绑定知识库ID" json:"rag_kb_ids"`
	AllowAttachments    bool           `gorm:"default:false;comment:是否允许附件" json:"allow_attachments"`
	Tools               JSONBArray     `gorm:"type:jsonb;comment:MCP Server ID列表" json:"tools"`
	SkillID             string         `gorm:"type:varchar(64);comment:来源技能ID" json:"skill_id"`
	MemoryType          string         `gorm:"type:varchar(50);comment:记忆类型" json:"memory_type"`
	MemoryTurns         int            `gorm:"default:10;comment:记忆轮数" json:"memory_turns"`
	InputFilter         bool           `gorm:"default:true;comment:输入过滤" json:"input_filter"`
	OutputFilter        bool           `gorm:"default:true;comment:输出过滤" json:"output_filter"`
	Status              string         `gorm:"type:varchar(50);default:'active';comment:状态" json:"status"`
	Version             int            `gorm:"default:1;comment:配置版本号" json:"version"`
	Metadata            JSONBMap       `gorm:"type:jsonb;comment:扩展元数据" json:"metadata"`
	CreatedAt           time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt           time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt           gorm.DeletedAt `gorm:"index;comment:软删时间" json:"-"`
}

func (Agent) TableName() string {
	return "agents"
}

// AgentVersion Agent 配置历史快照（工作室简单回滚）
type AgentVersion struct {
	ID        string    `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	AgentID   string    `gorm:"type:varchar(64);not null;uniqueIndex:uk_agent_ver,priority:1;index:idx_agent_ver_agent;comment:AgentID" json:"agent_id"`
	Version   int       `gorm:"not null;uniqueIndex:uk_agent_ver,priority:2;comment:版本号" json:"version"`
	Config    string    `gorm:"type:text;not null;comment:配置JSON" json:"config"`
	Note      string    `gorm:"type:varchar(255);comment:备注" json:"note,omitempty"`
	CreatedAt time.Time `gorm:"comment:创建时间" json:"created_at"`
}

func (AgentVersion) TableName() string {
	return "agent_versions"
}
