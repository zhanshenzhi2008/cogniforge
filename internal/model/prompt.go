package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// =============================================================================
// Prompt Models - 提示词工程（阶段十七 / 工业落地）
// =============================================================================

const (
	PromptVersionDraft     = "draft"
	PromptVersionPublished = "published"
	PromptVersionArchived  = "archived"

	PromptSourceManual = "manual" // 手建
	PromptSourceAgent  = "agent"  // 从 Agent 导入
	PromptSourceSkill  = "skill"  // 从 Skill 导入（预留）
)

// PromptVarDef 提示词变量定义（工业：声明式，评估/运行时代入）
type PromptVarDef struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Default     string `json:"default,omitempty"`
	Required    bool   `json:"required,omitempty"`
}

// PromptVarDefs 变量定义列表（Postgres JSONB / SQLite TEXT）
type PromptVarDefs []PromptVarDef

func (j *PromptVarDefs) Scan(value any) error {
	if value == nil {
		*j = PromptVarDefs{}
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		if s, ok := value.(string); ok {
			bytes = []byte(s)
		} else {
			return fmt.Errorf("failed to scan PromptVarDefs: not a byte slice")
		}
	}
	if len(bytes) == 0 {
		*j = PromptVarDefs{}
		return nil
	}
	return json.Unmarshal(bytes, j)
}

func (j PromptVarDefs) Value() (driver.Value, error) {
	if j == nil {
		return []byte("[]"), nil
	}
	return json.Marshal(j)
}

// Prompt 提示词资产（无独立编码；对人只展示 name。同一用户下 name 唯一。）
// 来源：手建 / Agent / Skill；同一用户同一来源只对应一条资产（再导入发新版本，不加 (2)）。
type Prompt struct {
	ID               string         `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	UserID           string         `gorm:"type:varchar(64);not null;uniqueIndex:uk_prompts_user_name;uniqueIndex:uk_prompts_user_source,priority:1;comment:用户ID" json:"user_id"`
	Name             string         `gorm:"type:varchar(255);not null;uniqueIndex:uk_prompts_user_name;comment:名称" json:"name"`
	Description      string         `gorm:"type:text;comment:描述" json:"description"`
	SourceType       string         `gorm:"type:varchar(32);not null;default:'manual';uniqueIndex:uk_prompts_user_source,priority:2;comment:来源类型" json:"source_type"`
	SourceID         *string        `gorm:"type:varchar(64);uniqueIndex:uk_prompts_user_source,priority:3;comment:来源Agent/SkillID" json:"source_id,omitempty"`
	SourceName       string         `gorm:"type:varchar(255);comment:来源展示名快照" json:"source_name,omitempty"`
	CurrentVersionID string         `gorm:"type:varchar(64);comment:当前版本ID" json:"current_version_id"`
	Variables        PromptVarDefs  `gorm:"type:jsonb;comment:声明式变量" json:"variables"`
	Tags             JSONBArray     `gorm:"type:jsonb;comment:标签" json:"tags"`
	CreatedAt        time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt        time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index;comment:软删时间" json:"-"`
}

func (Prompt) TableName() string { return "prompts" }

// PromptVersion 提示词版本（draft → published → archived；current 指向已发布版）
type PromptVersion struct {
	ID          string     `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	PromptID    string     `gorm:"type:varchar(64);not null;index:idx_prompt_versions_prompt_id;comment:提示词ID" json:"prompt_id"`
	UserID      string     `gorm:"type:varchar(64);not null;index:idx_prompt_versions_user_id;comment:用户ID" json:"user_id"`
	Version     int        `gorm:"not null;default:1;comment:版本号" json:"version"`
	Status      string     `gorm:"type:varchar(32);not null;default:'published';index:idx_prompt_ver_status;comment:状态" json:"status"`
	Content     string     `gorm:"type:text;not null;comment:正文" json:"content"`
	Changelog   string     `gorm:"type:text;comment:变更说明" json:"changelog"`
	PublishedAt *time.Time `gorm:"comment:发布时间" json:"published_at,omitempty"`
	CreatedAt   time.Time  `gorm:"comment:创建时间" json:"created_at"`
}

func (PromptVersion) TableName() string { return "prompt_versions" }
