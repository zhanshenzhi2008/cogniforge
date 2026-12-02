package model

import (
	"time"
)

// =============================================================================
// Monitor Models - 请求日志
// =============================================================================

type RequestLog struct {
	ID           string    `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	TraceID      string    `gorm:"type:varchar(64);index;comment:追踪ID" json:"trace_id"`
	UserID       string    `gorm:"type:varchar(64);index;comment:用户ID" json:"user_id"`
	Method       string    `gorm:"type:varchar(10);not null;comment:HTTP方法" json:"method"`
	Path         string    `gorm:"type:varchar(500);not null;comment:请求路径" json:"path"`
	Query        string    `gorm:"type:text;comment:查询参数" json:"query"`
	RequestBody  string    `gorm:"type:text;comment:请求体" json:"request_body"`
	StatusCode   int       `gorm:"type:smallint;default:0;comment:响应状态码" json:"status_code"`
	ResponseBody string    `gorm:"type:text;comment:响应体" json:"response_body"`
	Duration     int64     `gorm:"type:bigint;default:0;comment:耗时毫秒" json:"duration"`
	UserAgent    string    `gorm:"type:varchar(500);comment:User-Agent" json:"user_agent"`
	IP           string    `gorm:"type:varchar(50);comment:IP" json:"ip"`
	Error        string    `gorm:"type:text;comment:错误信息" json:"error"`
	CreatedAt    time.Time `gorm:"comment:创建时间" json:"created_at"`
}

func (RequestLog) TableName() string {
	return "request_logs"
}
