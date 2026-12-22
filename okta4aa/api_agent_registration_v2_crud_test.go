package okta4aa

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests for the AgentRegistrationV2API operations the Terraform provider calls (create, read, update,
// delete and lifecycle). Each one sends the OpenAPI request example, answers with the response
// example, and checks the request line, path parameters, body encoding and response decoding.
// The provider's acceptance tests exercise the same operations against a live org.

func TestAgentRegistrationV2_CRUD(t *testing.T) {
	ctx := context.Background()

	t.Run("ActivateAIAgentV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusNoContent, "")
		httpRes, err := client.AgentRegistrationV2API.ActivateAIAgentV2(ctx, "agenti1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agents/agenti1/lifecycle/activate", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
	})

	t.Run("DeactivateAIAgentV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusNoContent, "")
		httpRes, err := client.AgentRegistrationV2API.DeactivateAIAgentV2(ctx, "agenti1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agents/agenti1/lifecycle/deactivate", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
	})

	t.Run("DeleteAIAgentV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusNoContent, "")
		httpRes, err := client.AgentRegistrationV2API.DeleteAIAgentV2(ctx, "agenti1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, httpRes.StatusCode)
		require.Equal(t, http.MethodDelete, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agents/agenti1", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
	})

	t.Run("GetAIAgentV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"_links":{"providers":["https://{yourOktaDomain}/workload-principals/api/v2/ai-agent-providers/aip-1a2b3c4d"]},"created":"2025-01-27T08:00:00Z","id":"wlpx8kR27j0U7HGDM1h4","lastUpdated":"2025-01-27T08:00:00Z","profile":{"description":"Orchestrator Agent","name":"Orchestrator Agent"},"source":"MANUAL","status":"ACTIVE"}`)
		resp, httpRes, err := client.AgentRegistrationV2API.GetAIAgentV2(ctx, "agenti1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agents/agenti1", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"_links":{"providers":["https://{yourOktaDomain}/workload-principals/api/v2/ai-agent-providers/aip-1a2b3c4d"]},"created":"2025-01-27T08:00:00Z","id":"wlpx8kR27j0U7HGDM1h4","lastUpdated":"2025-01-27T08:00:00Z","profile":{"description":"Orchestrator Agent","name":"Orchestrator Agent"},"source":"MANUAL","status":"ACTIVE"}`, resp)
	})

	t.Run("RegisterAIAgentV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusCreated, `{"_links":{"providers":["https://{yourOktaDomain}/workload-principals/api/v2/ai-agent-providers/aip-1a2b3c4d"]},"created":"2025-01-27T08:00:00Z","id":"wlpx8kR27j0U7HGDM1h4","lastUpdated":"2025-01-27T08:00:00Z","profile":{"description":"Orchestrator Agent","name":"Orchestrator Agent"},"source":"MANUAL","status":"ACTIVE"}`)
		var body CreateAIAgentRequestV2
		require.NoError(t, json.Unmarshal([]byte(`{"profile":{"description":"Orchestrator AI Agent","name":"Orchestrator Agent"}}`), &body))
		resp, httpRes, err := client.AgentRegistrationV2API.RegisterAIAgentV2(ctx).Body(body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusCreated, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agents", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		requireJSONBody(t, req, "application/json", `{"profile":{"description":"Orchestrator AI Agent","name":"Orchestrator Agent"}}`)
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"_links":{"providers":["https://{yourOktaDomain}/workload-principals/api/v2/ai-agent-providers/aip-1a2b3c4d"]},"created":"2025-01-27T08:00:00Z","id":"wlpx8kR27j0U7HGDM1h4","lastUpdated":"2025-01-27T08:00:00Z","profile":{"description":"Orchestrator Agent","name":"Orchestrator Agent"},"source":"MANUAL","status":"ACTIVE"}`, resp)
	})

	t.Run("ReplaceAIAgentV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"_links":{"providers":["https://{yourOktaDomain}/workload-principals/api/v2/ai-agent-providers/aip-1a2b3c4d"]},"created":"2025-01-27T08:00:00Z","id":"wlpx8kR27j0U7HGDM1h4","lastUpdated":"2025-01-27T08:00:00Z","profile":{"description":"Orchestrator Agent","name":"Orchestrator Agent"},"source":"MANUAL","status":"ACTIVE"}`)
		var body UpdateAIAgentRequestV2
		require.NoError(t, json.Unmarshal([]byte(`{"profile":{"description":"Demo Conversational AI Agent","name":"Demo Agent"}}`), &body))
		resp, httpRes, err := client.AgentRegistrationV2API.ReplaceAIAgentV2(ctx, "agenti1").Body(body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodPut, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agents/agenti1", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		requireJSONBody(t, req, "application/json", `{"profile":{"description":"Demo Conversational AI Agent","name":"Demo Agent"}}`)
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"_links":{"providers":["https://{yourOktaDomain}/workload-principals/api/v2/ai-agent-providers/aip-1a2b3c4d"]},"created":"2025-01-27T08:00:00Z","id":"wlpx8kR27j0U7HGDM1h4","lastUpdated":"2025-01-27T08:00:00Z","profile":{"description":"Orchestrator Agent","name":"Orchestrator Agent"},"source":"MANUAL","status":"ACTIVE"}`, resp)
	})
}
