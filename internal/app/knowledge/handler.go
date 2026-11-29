package knowledge

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	"cogniforge/internal/shared/response"

	capkb "cogniforge/internal/capability/knowledge"
)

type KnowledgeHandler struct {
	service *capkb.KnowledgeService
}

func NewKnowledgeHandler(pythonClient *capkb.ServiceClient) *KnowledgeHandler {
	return &KnowledgeHandler{
		service: capkb.NewKnowledgeService(pythonClient),
	}
}

// ListFolders 知识库目录列表
func (h *KnowledgeHandler) ListFolders(c *gin.Context) {
	userID := c.GetString("user_id")
	folders, err := h.service.ListFolders(userID)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, folders)
}

// CreateFolder 创建知识库目录
func (h *KnowledgeHandler) CreateFolder(c *gin.Context) {
	userID := c.GetString("user_id")
	var req capkb.CreateFolderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数无效: "+err.Error())
		return
	}
	folder, err := h.service.CreateFolder(userID, &req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Created(c, folder)
}

// ListKnowledgeBases 获取知识库列表
func (h *KnowledgeHandler) ListKnowledgeBases(c *gin.Context) {
	userID := c.GetString("user_id")
	kbs, err := h.service.ListKnowledgeBases(userID)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, kbs)
}

// CreateKnowledgeBase 创建知识库
func (h *KnowledgeHandler) CreateKnowledgeBase(c *gin.Context) {
	userID := c.GetString("user_id")
	var req capkb.CreateKBRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数无效: "+err.Error())
		return
	}
	if req.Name == "" {
		response.BadRequest(c, "知识库名称不能为空")
		return
	}

	kb, err := h.service.CreateKnowledgeBase(userID, &req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Created(c, kb)
}

// GetKnowledgeBase 获取知识库详情
func (h *KnowledgeHandler) GetKnowledgeBase(c *gin.Context) {
	userID := c.GetString("user_id")
	kbID := c.Param("id")

	kb, err := h.service.GetKnowledgeBase(userID, kbID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}
	response.Success(c, kb)
}

// UpdateKnowledgeBase 更新知识库
func (h *KnowledgeHandler) UpdateKnowledgeBase(c *gin.Context) {
	userID := c.GetString("user_id")
	kbID := c.Param("id")

	var req capkb.UpdateKBRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数无效: "+err.Error())
		return
	}

	kb, err := h.service.UpdateKnowledgeBase(userID, kbID, &req)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}
	response.Success(c, kb)
}

// DeleteKnowledgeBase 删除知识库
func (h *KnowledgeHandler) DeleteKnowledgeBase(c *gin.Context) {
	userID := c.GetString("user_id")
	kbID := c.Param("id")

	err := h.service.DeleteKnowledgeBase(userID, kbID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}
	response.SuccessWithMessage(c, nil, "知识库已删除")
}

// ListDocuments 获取文档列表
func (h *KnowledgeHandler) ListDocuments(c *gin.Context) {
	userID := c.GetString("user_id")
	kbID := c.Param("id")

	docs, err := h.service.ListDocuments(userID, kbID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}
	response.Success(c, docs)
}

// GetDocument 文档详情（含文本预览）
func (h *KnowledgeHandler) GetDocument(c *gin.Context) {
	userID := c.GetString("user_id")
	kbID := c.Param("id")
	docID := c.Param("docId")

	doc, err := h.service.GetDocument(userID, kbID, docID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}
	response.Success(c, doc)
}

// DownloadDocument 下载原文件（密级开关开启时校验 clearance）
func (h *KnowledgeHandler) DownloadDocument(c *gin.Context) {
	userID := c.GetString("user_id")
	kbID := c.Param("id")
	docID := c.Param("docId")

	file, err := h.service.DownloadDocument(userID, kbID, docID)
	if err != nil {
		if errors.Is(err, capkb.ErrDownloadForbidden) {
			response.Forbidden(c, err.Error())
			return
		}
		if errors.Is(err, capkb.ErrDownloadNotFound) || errors.Is(err, capkb.ErrDownloadFileMissing) {
			response.NotFound(c, err.Error())
			return
		}
		response.NotFound(c, err.Error())
		return
	}
	c.FileAttachment(file.Path, file.FileName)
}

// UpdateDocumentContent 更新文本类文档正文
func (h *KnowledgeHandler) UpdateDocumentContent(c *gin.Context) {
	userID := c.GetString("user_id")
	kbID := c.Param("id")
	docID := c.Param("docId")

	var req capkb.UpdateDocumentContentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数无效: "+err.Error())
		return
	}

	doc, err := h.service.UpdateDocumentContent(c.Request.Context(), userID, kbID, docID, &req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, doc)
}

// ListSecurityAudits 管理员：密级变更审计列表
func (h *KnowledgeHandler) ListSecurityAudits(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	rows, err := h.service.ListSecurityAudits(limit)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, rows)
}

// UpdateDocumentLifecycle 更新业务状态与有效期
func (h *KnowledgeHandler) UpdateDocumentLifecycle(c *gin.Context) {
	userID := c.GetString("user_id")
	kbID := c.Param("id")
	docID := c.Param("docId")

	var req capkb.UpdateDocumentLifecycleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数无效: "+err.Error())
		return
	}

	doc, err := h.service.UpdateDocumentLifecycle(userID, kbID, docID, &req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, doc)
}

// DeleteDocument 删除文档
func (h *KnowledgeHandler) DeleteDocument(c *gin.Context) {
	userID := c.GetString("user_id")
	kbID := c.Param("id")
	docID := c.Param("docId")

	err := h.service.DeleteDocument(userID, kbID, docID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}
	response.SuccessWithMessage(c, nil, "文档已删除")
}

// ReparseDocument 重新解析文档
func (h *KnowledgeHandler) ReparseDocument(c *gin.Context) {
	userID := c.GetString("user_id")
	kbID := c.Param("id")

	var req capkb.ReparseDocumentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数无效: "+err.Error())
		return
	}

	doc, err := h.service.ReparseDocument(c.Request.Context(), userID, kbID, req.DocumentID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}
	response.Success(c, doc)
}

// UploadDocument 上传文档
func (h *KnowledgeHandler) UploadDocument(c *gin.Context) {
	userID := c.GetString("user_id")
	kbID := c.Param("id")

	file, err := c.FormFile("file")
	if err != nil {
		response.BadRequest(c, "请选择要上传的文件")
		return
	}

	opts := parseOptionsFromForm(c)
	doc, err := h.service.UploadDocument(c.Request.Context(), userID, kbID, file, opts)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Created(c, doc)
}

// CreateTextDocument 自定义文本入库
func (h *KnowledgeHandler) CreateTextDocument(c *gin.Context) {
	userID := c.GetString("user_id")
	kbID := c.Param("id")
	var req capkb.CreateTextDocumentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请提供名称和正文")
		return
	}
	doc, err := h.service.CreateDocumentFromText(c.Request.Context(), userID, kbID, &req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Created(c, doc)
}

// CreateURLDocument 网页抓取入库
func (h *KnowledgeHandler) CreateURLDocument(c *gin.Context) {
	userID := c.GetString("user_id")
	kbID := c.Param("id")
	var req capkb.CreateURLDocumentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请提供网页地址")
		return
	}
	doc, err := h.service.CreateDocumentFromURL(c.Request.Context(), userID, kbID, &req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Created(c, doc)
}

// PreviewChunks 上传前预览分块（不入库）
func (h *KnowledgeHandler) PreviewChunks(c *gin.Context) {
	userID := c.GetString("user_id")
	kbID := c.Param("id")

	file, err := c.FormFile("file")
	if err != nil {
		response.BadRequest(c, "请选择要预览的文件")
		return
	}

	opts := parseOptionsFromForm(c)
	result, err := h.service.PreviewChunks(c.Request.Context(), userID, kbID, file, opts)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, result)
}

// SearchKnowledge 知识库检索
func (h *KnowledgeHandler) SearchKnowledge(c *gin.Context) {
	userID := c.GetString("user_id")
	kbID := c.Param("id")

	var req capkb.SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请提供检索关键词")
		return
	}

	result, err := h.service.SearchKnowledge(c, userID, kbID, &req)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}
	response.Success(c, result)
}

// RegisterRoutes 注册路由
func (h *KnowledgeHandler) RegisterRoutes(rg *gin.RouterGroup) {
	kbs := rg.Group("/knowledge-bases")
	{
		kbs.GET("/folders", h.ListFolders)
		kbs.POST("/folders", h.CreateFolder)
		kbs.GET("", h.ListKnowledgeBases)
		kbs.POST("", h.CreateKnowledgeBase)
		kbs.GET("/:id", h.GetKnowledgeBase)
		kbs.PUT("/:id", h.UpdateKnowledgeBase)
		kbs.DELETE("/:id", h.DeleteKnowledgeBase)
		kbs.GET("/:id/documents", h.ListDocuments)
		kbs.GET("/:id/documents/:docId", h.GetDocument)
		kbs.GET("/:id/documents/:docId/download", h.DownloadDocument)
		kbs.PUT("/:id/documents/:docId/content", h.UpdateDocumentContent)
		kbs.PUT("/:id/documents/:docId/lifecycle", h.UpdateDocumentLifecycle)
		kbs.DELETE("/:id/documents/:docId", h.DeleteDocument)
		kbs.POST("/:id/documents/upload", h.UploadDocument)
		kbs.POST("/:id/documents/text", h.CreateTextDocument)
		kbs.POST("/:id/documents/url", h.CreateURLDocument)
		kbs.POST("/:id/documents/preview", h.PreviewChunks)
		kbs.POST("/:id/documents/reparse", h.ReparseDocument)
		kbs.POST("/:id/search", h.SearchKnowledge)
	}
}

func parseOptionsFromForm(c *gin.Context) *capkb.ParseOptions {
	opts := &capkb.ParseOptions{}
	has := false
	if v := c.PostForm("chunk_size"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			opts.ChunkSize = n
			has = true
		}
	}
	if v := c.PostForm("chunk_overlap"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			opts.ChunkOverlap = n
			has = true
		}
	}
	if v := c.PostForm("split_mode"); v != "" {
		opts.SplitMode = v
		has = true
	}
	if v := c.PostForm("split_separator"); v != "" {
		opts.SplitSeparator = v
		has = true
	}
	if !has {
		return nil
	}
	return opts
}
