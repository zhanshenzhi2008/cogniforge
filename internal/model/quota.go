package model

import "time"

// QuotaPolicy 配额策略。user_id 为空表示全站默认，有值则覆盖该用户。
type QuotaPolicy struct {
	ID             string    `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	UserID         *string   `gorm:"type:varchar(64);index;comment:用户ID 空=全站默认" json:"user_id"`
	DailyRequests  int       `gorm:"not null;default:30;comment:日请求上限" json:"daily_requests"`
	DailyTokens    int64     `gorm:"not null;default:100000;comment:日 token 上限" json:"daily_tokens"`
	MonthlyTokens  int64     `gorm:"not null;default:1000000;comment:月 token 上限" json:"monthly_tokens"`
	RPM            int       `gorm:"not null;default:8;comment:每分钟请求上限" json:"rpm"`
	AdminUnlimited bool      `gorm:"not null;default:true;comment:管理员是否不限" json:"admin_unlimited"`
	Enabled        bool      `gorm:"not null;default:true;comment:是否启用" json:"enabled"`
	CreatedAt      time.Time `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt      time.Time `gorm:"comment:更新时间" json:"updated_at"`
}

func (QuotaPolicy) TableName() string {
	return "quota_policies"
}

// LLMUsageEvent 每次模型调用的用量明细（图表原料，与 request_logs 分开）。
type LLMUsageEvent struct {
	ID               string    `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	UserID           string    `gorm:"type:varchar(64);index:idx_llm_usage_user_created,priority:1;comment:用户ID" json:"user_id"`
	Source           string    `gorm:"type:varchar(32);not null;comment:来源" json:"source"`
	Model            string    `gorm:"type:varchar(100);comment:模型名" json:"model"`
	PromptTokens     int       `gorm:"not null;default:0;comment:输入 token" json:"prompt_tokens"`
	CompletionTokens int       `gorm:"not null;default:0;comment:输出 token" json:"completion_tokens"`
	TotalTokens      int       `gorm:"not null;default:0;comment:总 token" json:"total_tokens"`
	TokensEstimated  bool      `gorm:"not null;default:false;comment:是否估算" json:"tokens_estimated"`
	Status           string    `gorm:"type:varchar(32);not null;comment:状态" json:"status"`
	LatencyMS        int64     `gorm:"comment:耗时毫秒" json:"latency_ms"`
	TraceID          string    `gorm:"type:varchar(64);comment:追踪ID" json:"trace_id"`
	CreatedAt        time.Time `gorm:"index:idx_llm_usage_user_created,priority:2;index:idx_llm_usage_created;comment:创建时间" json:"created_at"`
}

func (LLMUsageEvent) TableName() string {
	return "llm_usage_events"
}
