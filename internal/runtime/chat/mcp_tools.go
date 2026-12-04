package chat

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"cogniforge/internal/capability/mcp"
)

// toolUseSystemHint 有 MCP 工具时注入，避免模型套用「去 App 开联网」话术而不调工具
const toolUseSystemHint = "你可以使用函数工具获取实时信息。用户询问天气、新闻、股价、比分等时效性问题时，必须先调用相应工具（如 web_search_search），再根据工具返回结果作答。禁止让用户去官方 App 开启联网或自行搜索；禁止声称自己无法获取实时信息（除非工具已返回失败）。"

// InjectMCPTools 按 server ID 列表把工具 schema 写入 req.Tools（已有 Tools 时追加）
// userID 非空时会先对自定义 HTTP Server 做 tools/list 发现。
func InjectMCPTools(req *ChatRequest, reg *mcp.Registry, serverIDs []string, userID ...string) {
	if req == nil || reg == nil || len(serverIDs) == 0 {
		return
	}
	uid := ""
	if len(userID) > 0 {
		uid = userID[0]
	}
	if uid != "" {
		reg.EnsureHTTPToolsByIDs(uid, serverIDs)
	}
	before := len(req.Tools)
	for _, toolDef := range reg.GetToolsForAgent(serverIDs) {
		req.Tools = append(req.Tools, ToolCallSpec{
			Type: "function",
			Function: ToolFunctionSpec{
				Name:        toolDef.Name,
				Description: toolDef.Description,
				Parameters:  toolDef.InputSchema,
			},
		})
	}
	if len(req.Tools) > before {
		ensureToolUseSystemHint(req)
	}
}

func ensureToolUseSystemHint(req *ChatRequest) {
	for _, m := range req.Messages {
		if m.Role != "system" {
			continue
		}
		if s, ok := m.Content.(string); ok && strings.Contains(s, "web_search_search") {
			return
		}
	}
	req.Messages = append([]ChatMessage{{Role: "system", Content: toolUseSystemHint}}, req.Messages...)
}

// NewMCPToolExecutor 供 ChatWithTools 使用
func NewMCPToolExecutor(reg *mcp.Registry) ToolExecutor {
	return &mcpToolExecutor{registry: reg, executor: mcp.NewBuiltInExecutor()}
}

type mcpToolExecutor struct {
	registry *mcp.Registry
	executor *mcp.BuiltInExecutor
}

func (e *mcpToolExecutor) Execute(call ToolCall) (string, error) {
	if e.registry == nil {
		return "", fmt.Errorf("mcp registry not configured")
	}
	if e.executor == nil {
		return "", fmt.Errorf("mcp executor not configured")
	}
	toolDef := e.registry.GetBuiltInTool(call.Function.Name)
	if toolDef == nil {
		return "", fmt.Errorf("unknown tool: %s", call.Function.Name)
	}
	args := map[string]interface{}{}
	if call.Function.Arguments != "" {
		if err := json.Unmarshal([]byte(call.Function.Arguments), &args); err != nil {
			return "", fmt.Errorf("invalid tool arguments: %w", err)
		}
		if args == nil {
			args = map[string]interface{}{}
		}
	}
	if toolDef.ServerType == "built-in" {
		result, err := e.executor.Execute(toolDef.Name, args)
		if err != nil {
			return "", err
		}
		b, _ := json.Marshal(result)
		return string(b), nil
	}
	srv := e.registry.GetServer(toolDef.ServerID)
	if srv == nil || srv.URL == "" {
		return "", fmt.Errorf("MCP server not available: %s", toolDef.ServerID)
	}
	result, err := e.executor.CallHTTPClient(srv.URL, srv.AuthHeader, toolDef.Name, args)
	if err != nil {
		return "", err
	}
	b, _ := json.Marshal(result)
	return string(b), nil
}

// PrepareSSEHeaders 设置 SSE 响应头（可在增量写入前调用一次）
func PrepareSSEHeaders(c *gin.Context) {
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
}

// WriteSSEContentDelta 写入一段 OpenAI 兼容 content delta
func WriteSSEContentDelta(c *gin.Context, model, delta string) {
	if delta == "" {
		return
	}
	evt := map[string]any{
		"id":      "",
		"object":  "chat.completion.chunk",
		"created": 0,
		"model":   model,
		"choices": []map[string]any{
			{
				"index": 0,
				"delta": map[string]any{
					"content": delta,
				},
			},
		},
	}
	b, _ := json.Marshal(evt)
	_, _ = c.Writer.Write([]byte("data: " + string(b) + "\n\n"))
	if f, ok := c.Writer.(http.Flusher); ok {
		f.Flush()
	}
}

// WriteSSEMeta 写入 Team 等场景的元数据（conversation_id / run_state）
func WriteSSEMeta(c *gin.Context, meta map[string]any) {
	if len(meta) == 0 {
		return
	}
	b, _ := json.Marshal(meta)
	_, _ = c.Writer.Write([]byte("event: cogniforge.meta\ndata: " + string(b) + "\n\n"))
	if f, ok := c.Writer.(http.Flusher); ok {
		f.Flush()
	}
}

// WriteSSEProgress 写入 Team 预览协作进度（delegate / handoff / 换人）
func WriteSSEProgress(c *gin.Context, progress map[string]any) {
	if len(progress) == 0 {
		return
	}
	b, _ := json.Marshal(progress)
	_, _ = c.Writer.Write([]byte("event: cogniforge.progress\ndata: " + string(b) + "\n\n"))
	if f, ok := c.Writer.(http.Flusher); ok {
		f.Flush()
	}
}

// WriteSSEDONE 结束 SSE
func WriteSSEDONE(c *gin.Context) {
	_, _ = c.Writer.Write([]byte("data: [DONE]\n\n"))
	if f, ok := c.Writer.(http.Flusher); ok {
		f.Flush()
	}
}

// ChunkRunes 按 rune 切分，供无上游流时的增量写出
func ChunkRunes(s string, size int) []string {
	if size <= 0 {
		size = 16
	}
	runes := []rune(s)
	if len(runes) == 0 {
		return nil
	}
	out := make([]string, 0, (len(runes)+size-1)/size)
	for i := 0; i < len(runes); i += size {
		j := i + size
		if j > len(runes) {
			j = len(runes)
		}
		out = append(out, string(runes[i:j]))
	}
	return out
}

// WriteResponseSSE 把非流式最终回复写成 OpenAI 兼容 SSE（整段一次；兼容旧调用方）
func WriteResponseSSE(c *gin.Context, resp *ChatResponse) {
	PrepareSSEHeaders(c)

	content := ""
	model := ""
	if resp != nil {
		model = resp.Model
		if len(resp.Choices) > 0 {
			if s, ok := resp.Choices[0].Message.Content.(string); ok {
				content = s
			}
		}
	}
	evt := map[string]any{
		"id":      "",
		"object":  "chat.completion.chunk",
		"created": 0,
		"model":   model,
		"choices": []map[string]any{
			{
				"index": 0,
				"delta": map[string]any{
					"role":    "assistant",
					"content": content,
				},
				"finish_reason": "stop",
			},
		},
	}
	if resp != nil {
		evt["id"] = resp.ID
		evt["created"] = resp.Created
		evt["model"] = resp.Model
	}
	b, _ := json.Marshal(evt)
	_, _ = c.Writer.Write([]byte("data: " + string(b) + "\n\n"))
	WriteSSEDONE(c)
}
