package core

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRedisExecutionEventBus_PubSub(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	bus := NewRedisExecutionEventBus(rdb)
	require.NotNil(t, bus)

	id := "exec-redis-sse-1"
	ch, unsub := bus.Subscribe(context.Background(), id)
	defer unsub()
	time.Sleep(50 * time.Millisecond)

	bus.Publish(context.Background(), ExecutionEvent{
		Type:        "progress",
		ExecutionID: id,
		NodeID:      "llm-1",
		Message:     "streaming… 9 chars",
	})

	select {
	case ev := <-ch:
		assert.Equal(t, "progress", ev.Type)
		assert.Equal(t, "llm-1", ev.NodeID)
		assert.Contains(t, ev.Message, "streaming")
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting redis pub/sub")
	}

	assert.Equal(t, "cogniforge:workflow:exec:events:"+id, ExecEventsChannel(id))
}

func TestNewRedisExecutionEventBus_Nil(t *testing.T) {
	assert.Nil(t, NewRedisExecutionEventBus(nil))
}

func TestPublishExecutionEvent_WithRedisBusStillLocal(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	SetExecutionEventBus(NewRedisExecutionEventBus(rdb))
	defer SetExecutionEventBus(nil)

	id := "exec-local-with-redis"
	ch, unsub := SubscribeExecution(id)
	defer unsub()

	PublishProgress(id, "n1", "hi")
	select {
	case ev := <-ch:
		assert.Equal(t, "progress", ev.Type)
		assert.Equal(t, "n1", ev.NodeID)
	case <-time.After(time.Second):
		t.Fatal("local hub should still deliver")
	}
}
