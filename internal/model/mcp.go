package model

import (
	"time"

	"gorm.io/gorm"
)

// =============================================================================
// MCP Models - Model Context Protocol
// =============================================================================

// McpServer MCP Server 配置表（阶段十五 15.1）
type McpServer struct {
	ID         string         `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	UserID     string         `gorm:"type:varchar(64);not null;index;comment:用户ID" json:"user_id"`
	Name       string         `gorm:"type:varchar(255);comment:显示名" json:"name"`
	Type       string         `gorm:"type:varchar(50);comment:类型 built-in/http" json:"type"`
	URL        string         `gorm:"type:varchar(500);comment:HTTP地址 built-in留空" json:"url"`
	AuthHeader string         `gorm:"type:varchar(500);comment:Authorization头" json:"auth_header"`
	Enabled    bool           `gorm:"default:true;comment:是否启用" json:"enabled"`
	Metadata   JSONBMap       `gorm:"type:jsonb;comment:扩展配置" json:"metadata"`
	CreatedAt  time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt  time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index;comment:软删时间" json:"-"`
}

func (McpServer) TableName() string {
	return "mcp_servers"
}

// AgentMcpServer Agent 与 MCP Server 关联表
type AgentMcpServer struct {
	AgentID  string `gorm:"primaryKey;type:varchar(64);comment:AgentID" json:"agent_id"`
	ServerID string `gorm:"primaryKey;type:varchar(64);comment:MCP ServerID" json:"server_id"`
	Enabled  bool   `gorm:"default:true;comment:是否启用" json:"enabled"`
	Priority int    `gorm:"default:0;comment:工具优先级" json:"priority"`
}

func (AgentMcpServer) TableName() string {
	return "agent_mcp_servers"
}

// =============================================================================
// MCP Server 类型常量
// =============================================================================

const (
	McpServerTypeBuiltIn = "built-in"
	McpServerTypeHTTP    = "http"
)

// BuiltInMcpServers 内置 MCP Server 定义（代码内置，无需数据库记录）
var BuiltInMcpServers = []McpServer{
	{
		ID:      "fetch",
		Type:    McpServerTypeBuiltIn,
		Name:    "网页抓取",
		Enabled: true,
		Metadata: JSONBMap{
			"description": "获取指定 URL 的网页内容并提取正文文本。平台内置，无需填写地址。",
			"tools":       []string{"fetch_get_page"},
		},
	},
	{
		ID:      "web_search",
		Type:    McpServerTypeBuiltIn,
		Name:    "网络搜索",
		Enabled: true,
		Metadata: JSONBMap{
			"description": "搜索互联网获取实时信息（天气、新闻等）。走 Tavily，可 keyless 或配 API Key。",
			"tools":       []string{"web_search_search"},
		},
	},
	{
		ID:      "code_execute",
		Type:    McpServerTypeBuiltIn,
		Name:    "代码执行",
		Enabled: true,
		Metadata: JSONBMap{
			"description": "沙箱执行 Python / Go / JavaScript。默认本地子进程；CODE_EXECUTE_BACKEND=docker 时三者均可走无网络容器（go 仅标准库）。CODE_EXECUTE_DISABLED=1 可关。",
			"tools":       []string{"code_execute_python", "code_execute_go", "code_execute_javascript"},
		},
	},
}

// GetBuiltInServer 根据 ID 查找内置 Server
func GetBuiltInServer(id string) *McpServer {
	for i := range BuiltInMcpServers {
		if BuiltInMcpServers[i].ID == id {
			return &BuiltInMcpServers[i]
		}
	}
	return nil
}

// IsBuiltInServer 判断是否为内置 Server
func IsBuiltInServer(id string) bool {
	return GetBuiltInServer(id) != nil
}
