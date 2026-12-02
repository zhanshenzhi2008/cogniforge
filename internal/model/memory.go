package model

import (
	"time"

	"gorm.io/gorm"
)

// ChatMemory 长期记忆条目（阶段十四 14.4/14.5）
// 向量存 Python pgvector（collection=chat_memories），Go 只存文本 + 过滤字段。
type ChatMemory struct {
	ID             string         `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	UserID         string         `gorm:"type:varchar(64);not null;index;comment:用户ID" json:"user_id"`
	AgentID        string         `gorm:"type:varchar(64);index;comment:AgentID 空=用户全局" json:"agent_id,omitempty"`
	ConversationID string         `gorm:"type:varchar(64);comment:来源会话ID" json:"conversation_id,omitempty"`
	Kind           string         `gorm:"type:varchar(32);not null;comment:类型 profile/preference/decision/episode" json:"kind"`
	Content        string         `gorm:"type:text;not null;comment:记忆文本" json:"content"`
	Importance     int            `gorm:"default:5;comment:重要性1-10" json:"importance"`
	Metadata       []byte         `gorm:"type:text;default:'{}';comment:扩展字段" json:"metadata"`
	CreatedAt      time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt      time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	LastAccessedAt *time.Time     `gorm:"comment:最近访问时间" json:"last_accessed_at,omitempty"`
	DeletedAt      gorm.DeletedAt `gorm:"index;comment:软删时间" json:"-"`
}

func (ChatMemory) TableName() string {
	return "chat_memories"
}
