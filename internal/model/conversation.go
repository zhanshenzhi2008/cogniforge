package model

import (
	"time"

	"gorm.io/gorm"
)

// MessageAttachment 消息附件（知识库文档引用；与 chat.MessageAttachment JSON 对齐）
type MessageAttachment struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	FileType   string `json:"file_type"`
	Status     string `json:"status,omitempty"`
	ChunkCount int    `json:"chunk_count,omitempty"`
}

// ConversationMessage 一条已保存的对话消息（Playground 历史）
type ConversationMessage struct {
	ID            string              `json:"id"`
	Role          string              `json:"role"`
	Content       string              `json:"content"`
	Images        []string            `json:"images,omitempty"`
	Attachments   []MessageAttachment `json:"attachments,omitempty"`
	ActiveAgentID string              `json:"active_agent_id,omitempty"`
	Time          string              `json:"time,omitempty"`
}

// ConversationQueueItem 待发送排队（流式中 Enter 入队）
type ConversationQueueItem struct {
	ID          string              `json:"id"`
	Content     string              `json:"content"`
	Images      []string            `json:"images,omitempty"`
	Attachments []MessageAttachment `json:"attachments,omitempty"`
	Status      string              `json:"status"`
	Sort        int                 `json:"sort"`
}

// ChatConversation 用户聊天历史（Playground；不依赖 Agent）
type ChatConversation struct {
	ID                  string                  `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	UserID              string                  `gorm:"type:varchar(64);not null;index;comment:用户ID" json:"user_id"`
	AgentID             string                  `gorm:"type:varchar(64);index;comment:AgentID" json:"agent_id"`
	TeamID              string                  `gorm:"type:varchar(64);index:idx_chat_conv_team;comment:小队预览会话" json:"team_id"`
	Title               string                  `gorm:"type:varchar(255);comment:标题" json:"title"`
	Model               string                  `gorm:"type:varchar(128);comment:模型" json:"model"`
	Pinned              bool                    `gorm:"not null;default:false;index;comment:是否置顶" json:"pinned"`
	Messages            []ConversationMessage   `gorm:"serializer:json;type:jsonb;comment:消息列表" json:"messages"`
	MessageQueue        []ConversationQueueItem `gorm:"serializer:json;type:jsonb;comment:待发送队列" json:"message_queue"`
	Summary             string                  `gorm:"type:text;comment:滚动摘要" json:"summary,omitempty"`
	RAGKnowledgeBaseIDs JSONBArray              `gorm:"type:jsonb;comment:绑定知识库ID列表" json:"rag_knowledge_base_ids,omitempty"`
	CreatedAt           time.Time               `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt           time.Time               `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt           gorm.DeletedAt          `gorm:"index;comment:软删时间" json:"-"`
}

func (ChatConversation) TableName() string {
	return "chat_conversations"
}
