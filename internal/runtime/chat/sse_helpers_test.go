package chat

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChunkRunes(t *testing.T) {
	assert.Nil(t, ChunkRunes("", 16))
	parts := ChunkRunes("你好世界AB", 2)
	assert.Equal(t, []string{"你好", "世界", "AB"}, parts)
}

func TestWriteSSEProgress(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	WriteSSEProgress(c, map[string]any{"message": "delegate → w1"})
	body := w.Body.String()
	require.Contains(t, body, "event: cogniforge.progress")
	require.Contains(t, body, `"message":"delegate → w1"`)
}
