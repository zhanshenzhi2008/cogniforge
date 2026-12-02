package model

import (
	"time"

	"gorm.io/gorm"
)

// =============================================================================
// Eval Models - 设计评估体系（阶段十六）
// =============================================================================

const (
	EvalJudgeContains = "contains"
	EvalJudgeExact    = "exact"
	EvalJudgeLLM      = "llm_judge"

	EvalTargetModel  = "model"
	EvalTargetAgent  = "agent"
	EvalTargetPrompt = "prompt" // 提示词版本 id；需配合 CreateRunRequest.Model

	EvalRunPending   = "pending"
	EvalRunRunning   = "running"
	EvalRunCompleted = "completed"
	EvalRunFailed    = "failed"

	EvalResultPass  = "pass"
	EvalResultFail  = "fail"
	EvalResultSkip  = "skip"
	EvalResultError = "error"
)

// EvalSuite 评测集
type EvalSuite struct {
	ID          string         `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	UserID      string         `gorm:"type:varchar(64);not null;index:idx_eval_suites_user_id;comment:用户ID" json:"user_id"`
	Name        string         `gorm:"type:varchar(255);not null;comment:名称" json:"name"`
	Description string         `gorm:"type:text;comment:描述" json:"description"`
	CreatedAt   time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index;comment:软删时间" json:"-"`
}

func (EvalSuite) TableName() string { return "eval_suites" }

// EvalCase 评测用例
type EvalCase struct {
	ID          string         `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	SuiteID     string         `gorm:"type:varchar(64);not null;index:idx_eval_cases_suite_id;comment:评测集ID" json:"suite_id"`
	UserID      string         `gorm:"type:varchar(64);not null;index:idx_eval_cases_user_id;comment:用户ID" json:"user_id"`
	Name        string         `gorm:"type:varchar(255);comment:用例名" json:"name"`
	Input       string         `gorm:"type:text;not null;comment:输入" json:"input"`
	Expected    string         `gorm:"type:text;comment:期望输出" json:"expected"`
	JudgeType   string         `gorm:"type:varchar(32);not null;default:contains;comment:评判类型" json:"judge_type"`
	JudgeConfig JSONBMap       `gorm:"type:jsonb;comment:评判配置" json:"judge_config"`
	Weight      float64        `gorm:"default:1;comment:权重" json:"weight"`
	SortOrder   int            `gorm:"default:0;comment:排序" json:"sort_order"`
	CreatedAt   time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index;comment:软删时间" json:"-"`
}

func (EvalCase) TableName() string { return "eval_cases" }

// EvalRun 一次评测运行
type EvalRun struct {
	ID           string         `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	SuiteID      string         `gorm:"type:varchar(64);not null;index:idx_eval_runs_suite_id;comment:评测集ID" json:"suite_id"`
	UserID       string         `gorm:"type:varchar(64);not null;index:idx_eval_runs_user_id;comment:用户ID" json:"user_id"`
	TargetType   string         `gorm:"type:varchar(32);not null;comment:目标类型" json:"target_type"`
	TargetID     string         `gorm:"type:varchar(255);not null;comment:目标ID" json:"target_id"`
	Model        string         `gorm:"type:varchar(100);comment:聊天模型" json:"model,omitempty"`
	SystemPrompt string         `gorm:"type:text;comment:实际system提示" json:"system_prompt,omitempty"`
	Status       string         `gorm:"type:varchar(32);not null;default:pending;comment:状态" json:"status"`
	PassCount    int            `gorm:"comment:通过数" json:"pass_count"`
	FailCount    int            `gorm:"comment:失败数" json:"fail_count"`
	SkipCount    int            `gorm:"comment:跳过数" json:"skip_count"`
	Score        float64        `gorm:"comment:得分" json:"score"`
	ErrorMessage string         `gorm:"type:text;comment:错误信息" json:"error_message,omitempty"`
	StartedAt    *time.Time     `gorm:"comment:开始时间" json:"started_at,omitempty"`
	FinishedAt   *time.Time     `gorm:"comment:结束时间" json:"finished_at,omitempty"`
	CreatedAt    time.Time      `gorm:"comment:创建时间" json:"created_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index;comment:软删时间" json:"-"`
}

func (EvalRun) TableName() string { return "eval_runs" }

// EvalResult 单题结果
type EvalResult struct {
	ID           string    `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	RunID        string    `gorm:"type:varchar(64);not null;index:idx_eval_results_run_id;comment:运行ID" json:"run_id"`
	CaseID       string    `gorm:"type:varchar(64);not null;index:idx_eval_results_case_id;comment:用例ID" json:"case_id"`
	Status       string    `gorm:"type:varchar(32);not null;comment:状态" json:"status"`
	Score        float64   `gorm:"comment:得分" json:"score"`
	ActualOutput string    `gorm:"type:text;comment:实际输出" json:"actual_output"`
	LatencyMS    int64     `gorm:"comment:耗时毫秒" json:"latency_ms"`
	Detail       JSONBMap  `gorm:"type:jsonb;comment:详情" json:"detail"`
	CreatedAt    time.Time `gorm:"comment:创建时间" json:"created_at"`
}

func (EvalResult) TableName() string { return "eval_results" }
