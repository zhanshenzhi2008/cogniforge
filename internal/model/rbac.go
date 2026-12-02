package model

import (
	"time"

	"gorm.io/gorm"
)

// =============================================================================
// RBAC Models - 用户管理与权限系统
// =============================================================================

// Permission 权限点表
type Permission struct {
	ID        string         `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	Code      string         `gorm:"type:varchar(100);not null;uniqueIndex;comment:权限代码" json:"code"`
	Name      string         `gorm:"type:varchar(255);not null;comment:权限名称" json:"name"`
	Group     string         `gorm:"type:varchar(100);comment:分组" json:"group"`
	Desc      string         `gorm:"type:text;comment:描述" json:"description"`
	CreatedAt time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:软删时间" json:"-"`
}

func (Permission) TableName() string {
	return "permissions"
}

// Role 角色表
type Role struct {
	ID               string         `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	Name             string         `gorm:"type:varchar(100);not null;comment:角色名称" json:"name"`
	Code             string         `gorm:"type:varchar(100);not null;uniqueIndex;comment:角色代码" json:"code"`
	Description      string         `gorm:"type:text;comment:描述" json:"description"`
	IsSystem         bool           `gorm:"default:false;comment:是否系统预置" json:"is_system"`
	IsDefault        bool           `gorm:"default:false;comment:是否默认角色" json:"is_default"`
	MaxSecurityLevel string         `gorm:"type:varchar(32);default:'';comment:最高可访问知识密级" json:"max_security_level"`
	Permissions      string         `gorm:"type:text;comment:权限列表缓存" json:"-"`
	CreatedAt        time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt        time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index;comment:软删时间" json:"-"`
}

func (Role) TableName() string {
	return "roles"
}

// RolePermission 角色权限关联表（多对多）
type RolePermission struct {
	ID           string         `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	RoleID       string         `gorm:"type:varchar(64);not null;index;comment:角色ID" json:"role_id"`
	PermissionID string         `gorm:"type:varchar(64);not null;index;comment:权限ID" json:"permission_id"`
	CreatedAt    time.Time      `gorm:"comment:创建时间" json:"created_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index;comment:软删时间" json:"-"`
}

func (RolePermission) TableName() string {
	return "role_permissions"
}
