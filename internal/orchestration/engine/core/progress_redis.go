package core

import (
	"context"
	"encoding/json"
	"sync"

	"github.com/redis/go-redis/v9"
)

// Redis 通道：cogniforge:workflow:exec:events:{execution_id}
const execEventsChannelPrefix = "cogniforge:workflow:exec:events:"

func ExecEventsChannel(executionID string) string {
	return execEventsChannelPrefix + executionID
}

type redisExecutionEventBus struct {
	rdb *redis.Client
}

// NewRedisExecutionEventBus Redis Pub/Sub 总线；rdb 为 nil 时返回 nil
func NewRedisExecutionEventBus(rdb *redis.Client) ExecutionEventBus {
	if rdb == nil {
		return nil
	}
	return &redisExecutionEventBus{rdb: rdb}
}

func (b *redisExecutionEventBus) Publish(ctx context.Context, ev ExecutionEvent) {
	if b == nil || b.rdb == nil || ev.ExecutionID == "" {
		return
	}
	payload, err := json.Marshal(ev)
	if err != nil {
		return
	}
	_ = b.rdb.Publish(ctx, ExecEventsChannel(ev.ExecutionID), payload).Err()
}

func (b *redisExecutionEventBus) Subscribe(ctx context.Context, executionID string) (<-chan ExecutionEvent, func()) {
	out := make(chan ExecutionEvent, execHubBuf)
	if b == nil || b.rdb == nil || executionID == "" {
		close(out)
		return out, func() {}
	}
	subCtx, cancel := context.WithCancel(ctx)
	pubsub := b.rdb.Subscribe(subCtx, ExecEventsChannel(executionID))
	ch := pubsub.Channel()

	var once sync.Once
	unsub := func() {
		once.Do(cancel) // 仅取消；由生产者 goroutine 关闭 out，避免与发送竞态
	}

	go func() {
		defer close(out)
		defer func() { _ = pubsub.Close() }()
		for {
			select {
			case <-subCtx.Done():
				return
			case msg, ok := <-ch:
				if !ok {
					return
				}
				var ev ExecutionEvent
				if err := json.Unmarshal([]byte(msg.Payload), &ev); err != nil {
					continue
				}
				if ev.ExecutionID == "" {
					ev.ExecutionID = executionID
				}
				select {
				case out <- ev:
				case <-subCtx.Done():
					return
				default:
				}
			}
		}
	}()
	return out, unsub
}
