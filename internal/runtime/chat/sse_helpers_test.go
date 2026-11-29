package chat

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestChunkRunes(t *testing.T) {
	assert.Nil(t, ChunkRunes("", 16))
	parts := ChunkRunes("你好世界AB", 2)
	assert.Equal(t, []string{"你好", "世界", "AB"}, parts)
}
