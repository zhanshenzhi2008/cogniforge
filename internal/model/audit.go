package model

import "time"

// SecurityAuditLog 密级相关操作审计（金融扩展）
type SecurityAuditLog struct {
	ID              string    `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	ActorUserID     string    `gorm:"column:actor_user_id;type:varchar(64);index:idx_secaudit_actor_ct,priority:1;comment:操作者用户ID" json:"actor_user_id"`
	Action          string    `gorm:"type:varchar(64);not null;index:idx_secaudit_action;comment:动作" json:"action"`
	ResourceType    string    `gorm:"type:varchar(32);not null;comment:资源类型" json:"resource_type"`
	ResourceID      string    `gorm:"type:varchar(64);index:idx_secaudit_res;comment:资源ID" json:"resource_id"`
	KnowledgeBaseID string    `gorm:"column:knowledge_base_id;type:varchar(64);index:idx_secaudit_kb;comment:知识库ID" json:"knowledge_base_id,omitempty"`
	OldValue        string    `gorm:"type:varchar(32);comment:旧值" json:"old_value,omitempty"`
	NewValue        string    `gorm:"type:varchar(32);comment:新值" json:"new_value,omitempty"`
	Result          string    `gorm:"type:varchar(16);not null;comment:结果 success/denied" json:"result"`
	Detail          string    `gorm:"type:text;comment:详情" json:"detail,omitempty"`
	CreatedAt       time.Time `gorm:"index:idx_secaudit_actor_ct,priority:2,sort:desc;index:idx_secaudit_ct,sort:desc;comment:创建时间" json:"created_at"`
}

func (SecurityAuditLog) TableName() string {
	return "security_audit_logs"
}
