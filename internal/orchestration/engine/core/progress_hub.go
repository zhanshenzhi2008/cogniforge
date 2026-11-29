package core

import (
	"context"
	"sync"
)

// ExecutionEvent 工作流执行推送给浏览器 SSE 的事件
type ExecutionEvent struct {
	Type        string `json:"type"` // progress | status | done
	ExecutionID string `json:"execution_id,omitempty"`
	NodeID      string `json:"node_id,omitempty"`
	Message     string `json:"message,omitempty"`
	Status      string `json:"status,omitempty"`
	CurrentNode string `json:"current_node,omitempty"`
	WaitReason  string `json:"wait_reason,omitempty"`
	Error       string `json:"error,omitempty"`
}

// ExecutionEventBus 可选远程总线（Redis Pub/Sub）；nil 时仅本进程
type ExecutionEventBus interface {
	Publish(ctx context.Context, ev ExecutionEvent)
	Subscribe(ctx context.Context, executionID string) (<-chan ExecutionEvent, func())
}

type execSubscriber struct {
	ch chan ExecutionEvent
}

var (
	execHubMu   sync.Mutex
	execHubSubs = map[string]map[*execSubscriber]struct{}{}
	execEventBus ExecutionEventBus
)

const execHubBuf = 32

// SetExecutionEventBus 挂远程总线（启动时注入 Redis；可传 nil 清空）
func SetExecutionEventBus(bus ExecutionEventBus) {
	execHubMu.Lock()
	execEventBus = bus
	execHubMu.Unlock()
}

func getExecutionEventBus() ExecutionEventBus {
	execHubMu.Lock()
	defer execHubMu.Unlock()
	return execEventBus
}

// SubscribeExecution 订阅某次执行的进度/状态；调用方必须 Unsub。
func SubscribeExecution(executionID string) (<-chan ExecutionEvent, func()) {
	if executionID == "" {
		ch := make(chan ExecutionEvent)
		close(ch)
		return ch, func() {}
	}
	sub := &execSubscriber{ch: make(chan ExecutionEvent, execHubBuf)}
	execHubMu.Lock()
	m := execHubSubs[executionID]
	if m == nil {
		m = map[*execSubscriber]struct{}{}
		execHubSubs[executionID] = m
	}
	m[sub] = struct{}{}
	execHubMu.Unlock()

	var remoteUnsub func()
	if bus := getExecutionEventBus(); bus != nil {
		rch, runsub := bus.Subscribe(context.Background(), executionID)
		remoteUnsub = runsub
		go func() {
			for ev := range rch {
				deliverLocal(ev)
			}
		}()
	}

	unsub := func() {
		if remoteUnsub != nil {
			remoteUnsub()
		}
		execHubMu.Lock()
		defer execHubMu.Unlock()
		if m := execHubSubs[executionID]; m != nil {
			if _, ok := m[sub]; ok {
				delete(m, sub)
				close(sub.ch)
			}
			if len(m) == 0 {
				delete(execHubSubs, executionID)
			}
		}
	}
	return sub.ch, unsub
}

func deliverLocal(ev ExecutionEvent) {
	if ev.ExecutionID == "" || ev.Type == "" {
		return
	}
	execHubMu.Lock()
	subs := execHubSubs[ev.ExecutionID]
	list := make([]*execSubscriber, 0, len(subs))
	for s := range subs {
		list = append(list, s)
	}
	execHubMu.Unlock()
	for _, s := range list {
		select {
		case s.ch <- ev:
		default:
		}
	}
}

// PublishExecutionEvent 本进程订阅者 + 可选远程总线；总线失败不影响本地。
func PublishExecutionEvent(ev ExecutionEvent) {
	if ev.ExecutionID == "" || ev.Type == "" {
		return
	}
	deliverLocal(ev)
	if bus := getExecutionEventBus(); bus != nil {
		bus.Publish(context.Background(), ev)
	}
}

func PublishProgress(executionID, nodeID, message string) {
	PublishExecutionEvent(ExecutionEvent{
		Type:        "progress",
		ExecutionID: executionID,
		NodeID:      nodeID,
		Message:     message,
	})
}

func PublishDelta(executionID, nodeID, delta string) {
	if delta == "" {
		return
	}
	PublishExecutionEvent(ExecutionEvent{
		Type:        "delta",
		ExecutionID: executionID,
		NodeID:      nodeID,
		Message:     delta,
	})
}

func PublishStatus(executionID, status, currentNode, waitReason, errMsg string) {
	PublishExecutionEvent(ExecutionEvent{
		Type:        "status",
		ExecutionID: executionID,
		Status:      status,
		CurrentNode: currentNode,
		WaitReason:  waitReason,
		Error:       errMsg,
	})
	switch status {
	case "completed", "failed", "cancelled", "succeeded", "waiting":
		PublishExecutionEvent(ExecutionEvent{
			Type:        "done",
			ExecutionID: executionID,
			Status:      status,
		})
	}
}
