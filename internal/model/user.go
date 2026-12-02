package model

import (
	"time"

	"gorm.io/gorm"
)

// User 用户表
type User struct {
	ID               string         `gorm:"primaryKey;type:varchar(64);comment:用户ID" json:"id"`
	Email            string         `gorm:"uniqueIndex:uk_users_email;type:varchar(255);not null;comment:邮箱" json:"email"`
	Name             string         `gorm:"uniqueIndex:uk_users_name;type:varchar(100);not null;comment:登录用户名" json:"name"`
	Password         string         `gorm:"type:varchar(255);not null;comment:密码哈希" json:"-"`
	AvatarURL        string         `gorm:"type:varchar(500);comment:头像地址" json:"avatar_url"`
	Status           string         `gorm:"type:varchar(50);default:'active';comment:状态 active/disabled/locked" json:"status"`
	Role             string         `gorm:"type:varchar(100);default:'user';comment:角色码对应 roles.code" json:"role"`
	MaxSecurityLevel string         `gorm:"type:varchar(32);default:'';comment:人员密级上限 空=用角色" json:"max_security_level,omitempty"`
	CreatedAt        time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt        time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index;comment:软删时间" json:"-"`
}

func (User) TableName() string {
	return "users"
}

// UserSettings 用户设置表
type UserSettings struct {
	ID                           string    `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	UserID                       string    `gorm:"type:varchar(64);not null;uniqueIndex;comment:用户ID" json:"user_id"`
	AvatarURL                    string    `gorm:"type:varchar(500);comment:头像地址" json:"avatar_url"`
	Theme                        string    `gorm:"type:varchar(50);default:'light';comment:主题 light/dark" json:"theme"`
	Language                     string    `gorm:"type:varchar(20);default:'zh-CN';comment:语言" json:"language"`
	Timezone                     string    `gorm:"type:varchar(50);default:'Asia/Shanghai';comment:时区" json:"timezone"`
	PreferredChatProviderID      string    `gorm:"type:varchar(64);comment:个人对话默认供应商" json:"preferred_chat_provider_id"`
	PreferredEmbeddingProviderID string    `gorm:"type:varchar(64);comment:个人向量默认供应商" json:"preferred_embedding_provider_id"`
	Metadata                     JSONBMap  `gorm:"type:jsonb;comment:其它设置 JSON" json:"metadata"`
	CreatedAt                    time.Time `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt                    time.Time `gorm:"comment:更新时间" json:"updated_at"`
}

func (UserSettings) TableName() string {
	return "user_settings"
}

// UserSession 用户会话表（记录登录设备）
type UserSession struct {
	ID        string         `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	UserID    string         `gorm:"type:varchar(64);not null;index:idx_user_active,priority:1;comment:用户ID" json:"user_id"`
	TokenID   string         `gorm:"type:varchar(255);not null;uniqueIndex;comment:JWT jti" json:"token_id"`
	UserAgent string         `gorm:"type:varchar(500);comment:User-Agent" json:"user_agent"`
	IPAddress string         `gorm:"type:varchar(50);comment:IP" json:"ip_address"`
	Device    string         `gorm:"type:varchar(100);comment:设备信息" json:"device"`
	Location  string         `gorm:"type:varchar(255);comment:登录地点" json:"location"`
	ExpiresAt time.Time      `gorm:"comment:过期时间" json:"expires_at"`
	LastUsed  time.Time      `gorm:"comment:最后使用时间" json:"last_used"`
	IsActive  bool           `gorm:"default:true;index:idx_user_active,priority:2;comment:是否活跃" json:"is_active"`
	CreatedAt time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:软删时间" json:"-"`
}

func (UserSession) TableName() string {
	return "user_sessions"
}

// ApiKey API Key 表
type ApiKey struct {
	ID        string         `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	UserID    string         `gorm:"type:varchar(64);not null;index;comment:用户ID" json:"user_id"`
	Name      string         `gorm:"type:varchar(255);not null;comment:名称" json:"name"`
	Key       string         `gorm:"type:varchar(255);not null;comment:密钥" json:"key"`
	CreatedAt time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:软删时间" json:"-"`
}

func (ApiKey) TableName() string {
	return "api_keys"
}
