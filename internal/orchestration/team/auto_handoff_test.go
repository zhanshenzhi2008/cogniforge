package team

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"cogniforge/internal/model"
	"cogniforge/internal/runtime/chat"
)

type fakeTeamChat struct {
	failAgentIDs map[string]bool
	calls        []string
}

func (f *fakeTeamChat) Chat(req *chat.ChatRequest) (*chat.ChatResponse, error) {
	f.calls = append(f.calls, req.AgentID)
	if f.failAgentIDs[req.AgentID] {
		return nil, fmt.Errorf("boom from %s", req.AgentID)
	}
	return &chat.ChatResponse{
		Choices: []chat.ChatChoice{{
			Message: chat.ChatMessage{Role: "assistant", Content: "ok-from-" + req.AgentID},
		}},
	}, nil
}

func (f *fakeTeamChat) ChatWithTools(req *chat.ChatRequest, _ chat.ToolExecutor) (*chat.ChatResponse, error) {
	return f.Chat(req)
}

func (f *fakeTeamChat) ChatCollectStream(_ context.Context, req *chat.ChatRequest, _ func(string)) (*chat.StreamCollectResult, error) {
	resp, err := f.Chat(req)
	if err != nil {
		return nil, err
	}
	return &chat.StreamCollectResult{Content: extractAssistantText(resp)}, nil
}

func TestDelegateAutoHandoffUsesFallback(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.Agent{}))

	uid := "u1"
	for _, id := range []string{"sup", "w1", "w2"} {
		require.NoError(t, db.Create(&model.Agent{
			ID:     id,
			UserID: uid,
			Name:   id,
			Model:  "m",
			Status: "active",
		}).Error)
	}

	fake := &fakeTeamChat{failAgentIDs: map[string]bool{"w1": true}}
	deps := &ChatDeps{ChatSvc: fake, DB: db}
	team := &model.AgentTeam{
		ID:                "t1",
		UserID:            uid,
		Name:              "demo",
		Mode:              model.TeamModeSupervisor,
		SupervisorAgentID: "sup",
		MemberAgentIDs:    model.JSONBArray{"w1", "w2"},
		Config: model.JSONBMap{
			"worker_auto_handoff":       true,
			"worker_fallback_agent_ids": []string{"w2"},
		},
	}
	state := NewRunState(team.ID, "sup", "goal", 8, 40)
	exec := &compositeExecutor{deps: deps, userID: uid, team: team, state: state}

	progress := []string{}
	deps.OnProgress = func(message string) { progress = append(progress, message) }

	out, err := exec.delegate(chat.ToolCall{
		Function: chat.ToolCallFunction{
			Name:      ToolDelegate,
			Arguments: `{"agent_id":"w1","task":"research"}`,
		},
	})
	require.NoError(t, err)
	require.Contains(t, out, "ok-from-w2")
	require.Equal(t, []string{"w1", "w2"}, fake.calls)
	require.Len(t, state.DelegateHistory, 1)
	require.Equal(t, "w2", state.DelegateHistory[0].WorkerAgentID)
	require.Contains(t, state.DelegateHistory[0].ResultSummary, "自动换人")
	require.NotEmpty(t, progress)
}
