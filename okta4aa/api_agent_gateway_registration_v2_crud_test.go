package okta4aa

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests for the AgentGatewayRegistrationV2API operations the Terraform provider calls (create, read, update,
// delete and lifecycle). Each one sends the OpenAPI request example, answers with the response
// example, and checks the request line, path parameters, body encoding and response decoding.
// The provider's acceptance tests exercise the same operations against a live org.

func TestAgentGatewayRegistrationV2_CRUD(t *testing.T) {
	ctx := context.Background()

	t.Run("ActivateAgentGatewayV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"created":"2025-06-01T10:00:00Z","id":"wlp1aB2cD3eF4gH5iJ6k","lastUpdated":"2025-06-15T14:30:00Z","orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:workload-principals:virtual-mcp:wlp1aB2cD3eF4gH5iJ6k","profile":{"description":"Groups all production MCP servers for the engineering team","displayName":"Production MCP Servers"},"status":"ACTIVE"}`)
		resp, httpRes, err := client.AgentGatewayRegistrationV2API.ActivateAgentGatewayV2(ctx, "agentg1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/workload-principals/api/v2/agent-gateways/agentg1/lifecycle/activate", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"created":"2025-06-01T10:00:00Z","id":"wlp1aB2cD3eF4gH5iJ6k","lastUpdated":"2025-06-15T14:30:00Z","orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:workload-principals:virtual-mcp:wlp1aB2cD3eF4gH5iJ6k","profile":{"description":"Groups all production MCP servers for the engineering team","displayName":"Production MCP Servers"},"status":"ACTIVE"}`, resp)
	})

	t.Run("CreateAgentGatewayV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusCreated, `{"created":"2025-06-10T08:00:00Z","id":"wlp7lM8nO9pQ0rS1tU2v","lastUpdated":"2025-06-10T08:00:00Z","orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:workload-principals:virtual-mcp:wlp7lM8nO9pQ0rS1tU2v","profile":{"description":"Groups all staging MCP servers for testing","displayName":"Staging MCP Servers"},"status":"INACTIVE"}`)
		var body CreateAgentGatewayV2Request
		require.NoError(t, json.Unmarshal([]byte(`{"profile":{"description":"Groups all staging MCP servers for testing","displayName":"Staging MCP Servers"},"resourcePath":"staging"}`), &body))
		resp, httpRes, err := client.AgentGatewayRegistrationV2API.CreateAgentGatewayV2(ctx).Body(body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusCreated, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/workload-principals/api/v2/agent-gateways", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		requireJSONBody(t, req, "application/json", `{"profile":{"description":"Groups all staging MCP servers for testing","displayName":"Staging MCP Servers"},"resourcePath":"staging"}`)
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"created":"2025-06-10T08:00:00Z","id":"wlp7lM8nO9pQ0rS1tU2v","lastUpdated":"2025-06-10T08:00:00Z","orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:workload-principals:virtual-mcp:wlp7lM8nO9pQ0rS1tU2v","profile":{"description":"Groups all staging MCP servers for testing","displayName":"Staging MCP Servers"},"status":"INACTIVE"}`, resp)
	})

	t.Run("DeactivateAgentGatewayV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"created":"2025-06-10T08:00:00Z","id":"wlp7lM8nO9pQ0rS1tU2v","lastUpdated":"2025-06-10T08:00:00Z","orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:workload-principals:virtual-mcp:wlp7lM8nO9pQ0rS1tU2v","profile":{"description":"Groups all staging MCP servers for testing","displayName":"Staging MCP Servers"},"status":"INACTIVE"}`)
		resp, httpRes, err := client.AgentGatewayRegistrationV2API.DeactivateAgentGatewayV2(ctx, "agentg1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/workload-principals/api/v2/agent-gateways/agentg1/lifecycle/deactivate", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"created":"2025-06-10T08:00:00Z","id":"wlp7lM8nO9pQ0rS1tU2v","lastUpdated":"2025-06-10T08:00:00Z","orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:workload-principals:virtual-mcp:wlp7lM8nO9pQ0rS1tU2v","profile":{"description":"Groups all staging MCP servers for testing","displayName":"Staging MCP Servers"},"status":"INACTIVE"}`, resp)
	})

	t.Run("DeleteAgentGatewayV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusNoContent, "")
		httpRes, err := client.AgentGatewayRegistrationV2API.DeleteAgentGatewayV2(ctx, "agentg1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, httpRes.StatusCode)
		require.Equal(t, http.MethodDelete, req.Method)
		require.Equal(t, "/workload-principals/api/v2/agent-gateways/agentg1", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
	})

	t.Run("GetAgentGatewayV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"created":"2025-06-01T10:00:00Z","id":"wlp1aB2cD3eF4gH5iJ6k","lastUpdated":"2025-06-15T14:30:00Z","orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:workload-principals:virtual-mcp:wlp1aB2cD3eF4gH5iJ6k","profile":{"description":"Groups all production MCP servers for the engineering team","displayName":"Production MCP Servers"},"status":"ACTIVE"}`)
		resp, httpRes, err := client.AgentGatewayRegistrationV2API.GetAgentGatewayV2(ctx, "agentg1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/workload-principals/api/v2/agent-gateways/agentg1", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"created":"2025-06-01T10:00:00Z","id":"wlp1aB2cD3eF4gH5iJ6k","lastUpdated":"2025-06-15T14:30:00Z","orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:workload-principals:virtual-mcp:wlp1aB2cD3eF4gH5iJ6k","profile":{"description":"Groups all production MCP servers for the engineering team","displayName":"Production MCP Servers"},"status":"ACTIVE"}`, resp)
	})

	t.Run("UpdateAgentGatewayV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"created":"2025-06-01T10:00:00Z","id":"wlp1aB2cD3eF4gH5iJ6k","lastUpdated":"2025-06-15T14:30:00Z","orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:workload-principals:virtual-mcp:wlp1aB2cD3eF4gH5iJ6k","profile":{"description":"Groups all production MCP servers for the engineering team","displayName":"Production MCP Servers"},"status":"ACTIVE"}`)
		var body PatchAgentGatewayV2Request
		require.NoError(t, json.Unmarshal([]byte(`{"profile":{"description":"Updated description for the production MCP server group","displayName":"Updated Production MCP Servers"}}`), &body))
		resp, httpRes, err := client.AgentGatewayRegistrationV2API.UpdateAgentGatewayV2(ctx, "agentg1").Body(body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodPatch, req.Method)
		require.Equal(t, "/workload-principals/api/v2/agent-gateways/agentg1", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		requireJSONBody(t, req, "application/merge-patch+json", `{"profile":{"description":"Updated description for the production MCP server group","displayName":"Updated Production MCP Servers"}}`)
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"created":"2025-06-01T10:00:00Z","id":"wlp1aB2cD3eF4gH5iJ6k","lastUpdated":"2025-06-15T14:30:00Z","orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:workload-principals:virtual-mcp:wlp1aB2cD3eF4gH5iJ6k","profile":{"description":"Groups all production MCP servers for the engineering team","displayName":"Production MCP Servers"},"status":"ACTIVE"}`, resp)
	})
}
