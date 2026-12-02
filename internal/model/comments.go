package model

import (
	"fmt"
	"log/slog"
	"strings"

	"gorm.io/gorm"
)

// TableComments 表级中文注释（COMMENT ON TABLE）；列注释见各 struct 的 gorm comment 标签。
var TableComments = map[string]string{
	"users":                 "用户",
	"user_settings":         "用户偏好设置",
	"user_sessions":         "用户登录会话",
	"api_keys":              "用户 API Key",
	"permissions":           "权限点",
	"roles":                 "角色",
	"role_permissions":      "角色-权限关联",
	"ai_providers":          "AI 供应商配置",
	"agents":                "智能体",
	"agent_versions":        "智能体配置版本快照",
	"agent_teams":           "多 Agent 小队",
	"mcp_servers":           "MCP Server 配置",
	"agent_mcp_servers":     "智能体与 MCP Server 关联",
	"skills":                "技能模板",
	"workflows":             "工作流定义",
	"workflow_versions":     "工作流定义版本快照",
	"workflow_nodes":        "工作流节点",
	"workflow_edges":        "工作流连线",
	"workflow_executions":   "工作流执行记录",
	"workflow_node_runs":    "工作流节点运行记录",
	"workflow_checkpoints":  "工作流可恢复检查点",
	"workflow_schedules":    "工作流定时调度",
	"knowledge_folders":     "知识库目录",
	"knowledge_bases":       "知识库",
	"documents":             "知识库文档",
	"security_audit_logs":   "密级操作审计",
	"chat_conversations":    "聊天会话历史",
	"chat_memories":         "长期记忆条目",
	"request_logs":          "HTTP 请求日志",
	"quota_policies":        "配额策略",
	"llm_usage_events":      "LLM 用量明细",
	"eval_suites":           "评测集",
	"eval_cases":            "评测用例",
	"eval_runs":             "评测运行",
	"eval_results":          "评测单题结果",
	"prompts":               "提示词资产",
	"prompt_versions":       "提示词版本",
}

// ApplyTableComments 在 PostgreSQL 上幂等写入表注释。非 PG（如测试 SQLite）直接跳过。
func ApplyTableComments(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	dialect := ""
	if db.Name() != "" {
		dialect = strings.ToLower(db.Name())
	}
	if dialect != "" && dialect != "postgres" {
		return nil
	}
	for table, comment := range TableComments {
		if !db.Migrator().HasTable(table) {
			continue
		}
		safe := strings.ReplaceAll(comment, "'", "''")
		sql := fmt.Sprintf("COMMENT ON TABLE %s IS '%s'", quoteIdent(table), safe)
		if err := db.Exec(sql).Error; err != nil {
			slog.Warn("apply table comment failed", "table", table, "error", err)
		}
	}
	return nil
}

func quoteIdent(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}
