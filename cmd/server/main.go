package main

import (
	"log/slog"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"cogniforge/internal/app/auth"
	apprbac "cogniforge/internal/app/rbac"
	"cogniforge/internal/app/router"
	"cogniforge/internal/gateway/middleware"
	"cogniforge/internal/infra/config"
	"cogniforge/internal/infra/crypto"
	"cogniforge/internal/infra/database"
	"cogniforge/internal/infra/logger"
	"cogniforge/internal/model"
	"cogniforge/internal/shared/util"
)

func main() {
	// 本地补齐 .env：已存在的环境变量（IDEA Run / 系统 / Docker）优先，不被覆盖。
	for _, p := range []string{".env", "../.env", "../../.env"} {
		if err := godotenv.Load(p); err == nil {
			slog.Info("loaded env file", "path", p, "note", "existing env vars win over .env")
			break
		}
	}

	logger.Init()

	gin.SetMode(os.Getenv("GIN_MODE"))

	cfg := config.Load()

	crypto.Init(cfg.Encryption.Key)

	db, err := database.Connect(cfg)
	if err != nil {
		slog.Error("failed to connect database", "error", err)
		return
	}
	// 清理种子账号 + 同名冲突，再 AutoMigrate 加 uk_users_name
	if err := auth.PrepareUserNameUniqueness(db); err != nil {
		slog.Warn("prepare username uniqueness failed", "error", err)
	}
	if err := db.AutoMigrate(
		&model.User{},
		&model.UserSettings{},
		&model.UserSession{},
		&model.ApiKey{},
		&model.Agent{},
		&model.McpServer{},
		&model.AgentMcpServer{},
		&model.Skill{},
		&model.Workflow{},
		&model.WorkflowNode{},
		&model.WorkflowEdge{},
		&model.WorkflowExecution{},
		&model.WorkflowNodeRun{},
		&model.WorkflowCheckpoint{},
		&model.KnowledgeFolder{},
		&model.KnowledgeBase{},
		&model.Document{},
		&model.RequestLog{},
		&model.Permission{},
		&model.Role{},
		&model.RolePermission{},
		&model.AIProvider{},
		&model.ChatConversation{},
		&model.QuotaPolicy{},
		&model.LLMUsageEvent{},
		&model.ChatMemory{},
		&model.EvalSuite{},
		&model.EvalCase{},
		&model.EvalRun{},
		&model.EvalResult{},
		&model.Prompt{},
		&model.PromptVersion{},
	); err != nil {
		slog.Error("failed to migrate database", "error", err)
		return
	}
	if err := model.ApplyTableComments(db); err != nil {
		slog.Warn("apply table comments failed", "error", err)
	}

	// 初始化默认 AI 供应商
	if err := model.InitDefaultProviders(db); err != nil {
		slog.Warn("failed to init default AI providers", "error", err)
	}
	if err := model.RestoreSeededDeepSeekChatDefault(db); err != nil {
		slog.Warn("failed to restore DeepSeek chat default", "error", err)
	}

	// 初始化默认管理员（仅空库）
	authHandler := auth.NewAuthHandler()
	authHandler.InitDefaultAdmin()

	// 初始化默认角色和权限（仅 roles 表为空时）
	rbacHandler := apprbac.NewRBACHandler()
	rbacHandler.InitDefaultRoles()

	// 初始化 GeoIP 数据库
	if err := util.InitGeoIP(util.DefaultGeoIPPath()); err != nil {
		slog.Warn("failed to initialize GeoIP database", "error", err, "path", util.DefaultGeoIPPath())
	} else {
		slog.Info("GeoIP database initialized", "path", util.DefaultGeoIPPath())
	}

	// 创建 gin engine
	r := gin.New()
	r.Use(middleware.JSONRecovery())
	r.Use(middleware.Cors())
	r.Use(middleware.RequestLogger())
	r.Use(middleware.Logger())

	r.RemoveExtraSlash = true
	r.MaxMultipartMemory = 50 << 20

	// 设置路由
	router.SetupRoutes(r, cfg, db)

	// COGNIFORGE_PORT 优先；兼容旧 PORT；默认 8080（勿与 AI 的 8086 混用）
	port := os.Getenv("COGNIFORGE_PORT")
	if port == "" {
		port = os.Getenv("PORT")
	}
	if port == "" {
		port = "8080"
	}

	slog.Info("server starting", "port", port)
	if err := r.Run(":" + port); err != nil {
		slog.Error("failed to start server", "error", err)
		return
	}
}
