package model

import (
	"strings"
	"time"

	"gorm.io/gorm"
)

// =============================================================================
// Knowledge Base Models - 知识库
// =============================================================================

// KnowledgeFolder 知识库目录（用户侧分组）
type KnowledgeFolder struct {
	ID        string         `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	UserID    string         `gorm:"type:varchar(64);not null;uniqueIndex:uk_kb_folder_user_name;index:idx_kb_folder_user;comment:用户ID" json:"user_id"`
	Name      string         `gorm:"type:varchar(100);not null;uniqueIndex:uk_kb_folder_user_name;comment:目录名" json:"name"`
	SortOrder int            `gorm:"default:0;comment:排序" json:"sort_order"`
	CreatedAt time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:软删时间" json:"-"`
}

func (KnowledgeFolder) TableName() string {
	return "knowledge_folders"
}

// KnowledgeBase 知识库表
type KnowledgeBase struct {
	ID                       string         `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	UserID                   string         `gorm:"type:varchar(64);not null;index;index:idx_kb_user_storage,priority:1;comment:用户ID" json:"user_id"`
	FolderID                 string         `gorm:"type:varchar(64);index:idx_kb_folder_id;comment:目录ID 空=未分类" json:"folder_id"`
	Name                     string         `gorm:"type:varchar(255);not null;comment:名称" json:"name"`
	StorageDir               string         `gorm:"type:varchar(120);index:idx_kb_user_storage,priority:2;comment:文件目录名" json:"storage_dir"`
	Description              string         `gorm:"type:text;comment:描述" json:"description"`
	VectorDB                 string         `gorm:"type:varchar(50);default:'pgvector';comment:向量库类型" json:"vector_db"`
	EmbeddingModel           string         `gorm:"type:varchar(100);default:'text-embedding-ada-002';comment:向量模型" json:"embedding_model"`
	ChunkSize                int            `gorm:"default:512;comment:默认分块大小" json:"chunk_size"`
	ChunkOverlap             int            `gorm:"default:50;comment:分块重叠" json:"chunk_overlap"`
	SplitMode                string         `gorm:"type:varchar(32);default:'recursive';comment:切分模式" json:"split_mode"`
	SplitSeparator           string         `gorm:"type:varchar(64);default:'';comment:切分分隔符" json:"split_separator"`
	RagTopK                  int            `gorm:"default:5;comment:兼容TopK" json:"rag_top_k"`
	RagMinScore              float64        `gorm:"type:double precision;default:0.3;comment:兼容最低分" json:"rag_min_score"`
	RagTopKSemantic          int            `gorm:"default:5;comment:语义TopK" json:"rag_top_k_semantic"`
	RagMinScoreSemantic      float64        `gorm:"type:double precision;default:0.3;comment:语义最低分" json:"rag_min_score_semantic"`
	RagTopKKeyword           int            `gorm:"default:5;comment:关键词TopK" json:"rag_top_k_keyword"`
	RagMinScoreKeyword       float64        `gorm:"type:double precision;default:0.3;comment:关键词最低分" json:"rag_min_score_keyword"`
	RagTopKHybrid            int            `gorm:"default:5;comment:混合TopK" json:"rag_top_k_hybrid"`
	RagMinScoreHybrid        float64        `gorm:"type:double precision;default:0.3;comment:混合最低分" json:"rag_min_score_hybrid"`
	HybridSemanticWeight     float64        `gorm:"type:double precision;default:0.7;comment:混合语义权重" json:"hybrid_semantic_weight"`
	SearchMode               string         `gorm:"type:varchar(32);default:'semantic';comment:检索方式" json:"search_mode"`
	RerankSemantic           bool           `gorm:"default:false;comment:语义是否Rerank" json:"rerank_semantic"`
	RerankKeyword            bool           `gorm:"default:false;comment:关键词是否Rerank" json:"rerank_keyword"`
	RerankHybrid             bool           `gorm:"default:false;comment:混合是否Rerank" json:"rerank_hybrid"`
	RerankProviderSemantic   string         `gorm:"type:varchar(64);default:'';comment:语义Rerank供应商" json:"rerank_provider_semantic"`
	RerankProviderKeyword    string         `gorm:"type:varchar(64);default:'';comment:关键词Rerank供应商" json:"rerank_provider_keyword"`
	RerankProviderHybrid     string         `gorm:"type:varchar(64);default:'';comment:混合Rerank供应商" json:"rerank_provider_hybrid"`
	Visibility               string         `gorm:"type:varchar(32);default:'private';comment:可见性 private/org" json:"visibility"`
	Status                   string         `gorm:"type:varchar(50);default:'active';comment:状态" json:"status"`
	EffectiveAt              *time.Time     `gorm:"comment:库级生效时间" json:"effective_at,omitempty"`
	ExpireAt                 *time.Time     `gorm:"comment:库级过期时间" json:"expire_at,omitempty"`
	Metadata                 JSONBMap       `gorm:"type:jsonb;comment:扩展元数据" json:"metadata"`
	DocCount                 int            `gorm:"default:0;comment:文档数量" json:"doc_count"`
	CreatedAt                time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt                time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt                gorm.DeletedAt `gorm:"index;comment:软删时间" json:"-"`
}

func (KnowledgeBase) TableName() string {
	return "knowledge_bases"
}

// IsWithinValidityWindow 库级时间窗；两侧空表示不限制
func (kb *KnowledgeBase) IsWithinValidityWindow(now time.Time) bool {
	if kb == nil {
		return false
	}
	if kb.EffectiveAt != nil && now.Before(*kb.EffectiveAt) {
		return false
	}
	if kb.ExpireAt != nil && !now.Before(*kb.ExpireAt) {
		return false
	}
	return true
}

// 文档业务生命周期（与解析流水 status 分开）
const (
	DocLifecycleDraft      = "draft"
	DocLifecycleReview     = "review"
	DocLifecyclePublished  = "published"
	DocLifecycleAbolished  = "abolished"
)

// 知识密级（金融扩展；通用版可存但不强制检索过滤）
const (
	DocSecurityPublic       = "public"
	DocSecurityInternal     = "internal"
	DocSecurityConfidential = "confidential"
	DocSecuritySecret       = "secret"
)

// Document 文档表
type Document struct {
	ID              string         `gorm:"primaryKey;type:varchar(64);comment:主键" json:"id"`
	KnowledgeBaseID string         `gorm:"type:varchar(64);not null;index;comment:知识库ID" json:"knowledge_base_id"`
	UserID          string         `gorm:"type:varchar(64);not null;index;comment:用户ID" json:"user_id"`
	Name            string         `gorm:"type:varchar(255);not null;comment:显示名" json:"name"`
	FileName        string         `gorm:"type:varchar(255);comment:原始文件名" json:"file_name"`
	FileSize        int64          `gorm:"type:bigint;comment:文件大小字节" json:"file_size"`
	FileType        string         `gorm:"type:varchar(50);comment:文件类型" json:"file_type"`
	FilePath        string         `gorm:"type:text;comment:存储路径" json:"file_path"`
	Status          string         `gorm:"type:varchar(50);default:'pending';comment:解析状态" json:"status"`
	LifecycleStatus string         `gorm:"type:varchar(32);not null;default:'published';index:idx_doc_lifecycle;comment:业务生命周期" json:"lifecycle_status"`
	SecurityLevel   string         `gorm:"type:varchar(32);not null;default:'internal';index:idx_doc_security;comment:密级" json:"security_level"`
	EffectiveAt     *time.Time     `gorm:"comment:生效时间" json:"effective_at,omitempty"`
	ExpireAt        *time.Time     `gorm:"comment:过期时间" json:"expire_at,omitempty"`
	Error           string         `gorm:"type:text;comment:错误信息" json:"error"`
	ChunkCount      int            `gorm:"default:0;comment:分块数量" json:"chunk_count"`
	VectorCount     int            `gorm:"default:0;comment:向量数量" json:"vector_count"`
	Metadata        JSONBMap       `gorm:"type:jsonb;comment:扩展元数据" json:"metadata"`
	CreatedAt       time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt       time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index;comment:软删时间" json:"-"`
}

// SecurityLevelRank 密级排序：数值越大越敏感
func SecurityLevelRank(level string) int {
	switch strings.TrimSpace(strings.ToLower(level)) {
	case DocSecurityPublic, "":
		return 1
	case DocSecurityInternal:
		return 2
	case DocSecurityConfidential:
		return 3
	case DocSecuritySecret:
		return 4
	default:
		return 2 // 未知按 internal
	}
}

// AccessibleByClearance 人侧最高可访问密级 ≥ 文档密级
func (d *Document) AccessibleByClearance(maxClearance string) bool {
	if d == nil {
		return false
	}
	return SecurityLevelRank(maxClearance) >= SecurityLevelRank(d.SecurityLevel)
}

// IsSearchableNow 默认检索规则：发布且在有效期内
func (d *Document) IsSearchableNow(now time.Time) bool {
	if d == nil {
		return false
	}
	st := d.LifecycleStatus
	if st == "" {
		st = DocLifecyclePublished
	}
	if st != DocLifecyclePublished {
		return false
	}
	if d.EffectiveAt != nil && now.Before(*d.EffectiveAt) {
		return false
	}
	if d.ExpireAt != nil && !now.Before(*d.ExpireAt) {
		return false
	}
	return true
}

func (Document) TableName() string {
	return "documents"
}
