package team

import (
	"testing"

	"github.com/stretchr/testify/require"

	"cogniforge/internal/model"
)

func TestOrchestrationToolsFor(t *testing.T) {
	team := &model.AgentTeam{
		Mode:              model.TeamModeSupervisor,
		SupervisorAgentID: "sup",
		MemberAgentIDs:    model.JSONBArray{"w1", "w2"},
	}

	supTools := OrchestrationToolsFor(team, "sup")
	require.Len(t, supTools, 2)
	require.Equal(t, ToolDelegate, supTools[0].Function.Name)
	require.Equal(t, ToolHandoff, supTools[1].Function.Name)

	workerTools := OrchestrationToolsFor(team, "w1")
	require.Len(t, workerTools, 1)
	require.Equal(t, ToolHandoff, workerTools[0].Function.Name)

	handoffTeam := &model.AgentTeam{
		Mode:              model.TeamModeHandoff,
		SupervisorAgentID: "sup",
		MemberAgentIDs:    model.JSONBArray{"w1"},
	}
	require.Len(t, OrchestrationToolsFor(handoffTeam, "w1"), 2)

	pipeline := &model.AgentTeam{
		Mode:           model.TeamModePipeline,
		MemberAgentIDs: model.JSONBArray{"a", "b"},
	}
	require.Nil(t, OrchestrationToolsFor(pipeline, "a"))
}

func TestHandoffToolSpecs(t *testing.T) {
	specs := HandoffToolSpecs()
	require.Len(t, specs, 1)
	require.Equal(t, ToolHandoff, specs[0].Function.Name)
}
