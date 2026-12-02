package model

import (
	"time"

	"gorm.io/gorm"
)

// Team 协作模式（与 docs/01-requirements/11-multi-agent-framework-design.md 对齐）
const (
	TeamModePipeline   = "pipeline"
	TeamModeSupervisor = "supervisor"
	TeamModeHandoff    = "handoff"
)

// AgentTeam 多 Agent 小队说明书（逻辑实体；执行真相仍走工作流 checkpoint / TeamRunState）
type AgentTeam struct {
	ID                string         `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	UserID            string         `gorm:"type:varchar(64);not null;index:idx_agent_teams_user_id;comment:所有者用户ID" json:"user_id"`
	Name              string         `gorm:"type:varchar(255);not null;comment:名称" json:"name"`
	Description       string         `gorm:"type:text;comment:描述" json:"description"`
	Mode              string         `gorm:"type:varchar(32);not null;default:'supervisor';comment:协作模式" json:"mode"`
	SupervisorAgentID string         `gorm:"type:varchar(64);index:idx_agent_teams_supervisor;comment:主管AgentID" json:"supervisor_agent_id"`
	MemberAgentIDs    JSONBArray     `gorm:"type:jsonb;comment:成员AgentID列表" json:"member_agent_ids"`
	WorkflowID        string         `gorm:"type:varchar(64);index:idx_agent_teams_workflow;comment:绑定工作流ID" json:"workflow_id"`
	Config            JSONBMap       `gorm:"type:jsonb;comment:配置 max_depth等" json:"config"`
	Status            string         `gorm:"type:varchar(50);default:'active';index:idx_agent_teams_status;comment:状态" json:"status"`
	CreatedAt         time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt         time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index;comment:软删时间" json:"-"`
}

func (AgentTeam) TableName() string {
	return "agent_teams"
}

// TeamConfigDefaults 写入 Config 时的推荐默认（代码侧校验也用同一套）
func TeamConfigDefaults() JSONBMap {
	return JSONBMap{
		"max_depth":                 8,
		"max_steps":                 40,
		"worker_retry_once":         false,
		"worker_auto_handoff":       false,
		"worker_fallback_agent_ids": []string{},
	}
}
