package core

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProgressHub_SubscribePublish(t *testing.T) {
	id := "exec-hub-test-1"
	ch, unsub := SubscribeExecution(id)
	defer unsub()

	PublishProgress(id, "n1", "streaming… 3 chars")
	select {
	case ev := <-ch:
		assert.Equal(t, "progress", ev.Type)
		assert.Equal(t, "n1", ev.NodeID)
		assert.Contains(t, ev.Message, "streaming")
	case <-time.After(time.Second):
		t.Fatal("timeout waiting progress")
	}

	PublishStatus(id, "completed", "", "", "")
	gotDone := false
	deadline := time.After(time.Second)
	for !gotDone {
		select {
		case ev := <-ch:
			if ev.Type == "done" {
				gotDone = true
				assert.Equal(t, "completed", ev.Status)
			}
		case <-deadline:
			t.Fatal("timeout waiting done")
		}
	}
}

func TestProgressHub_NoSubscribersNoPanic(t *testing.T) {
	require.NotPanics(t, func() {
		PublishProgress("nobody", "n", "x")
		PublishDelta("nobody", "n", "tok")
		PublishStatus("nobody", "failed", "", "", "err")
	})
}

func TestPublishDelta(t *testing.T) {
	id := "exec-delta-1"
	ch, unsub := SubscribeExecution(id)
	defer unsub()
	PublishDelta(id, "llm-1", "你")
	select {
	case ev := <-ch:
		assert.Equal(t, "delta", ev.Type)
		assert.Equal(t, "llm-1", ev.NodeID)
		assert.Equal(t, "你", ev.Message)
	case <-time.After(time.Second):
		t.Fatal("timeout waiting delta")
	}
}
