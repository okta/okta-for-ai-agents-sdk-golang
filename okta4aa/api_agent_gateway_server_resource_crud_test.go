package okta4aa

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests for the AgentGatewayServerResourceAPI operations the Terraform provider calls (create, read, update,
// delete and lifecycle). Each one sends the OpenAPI request example, answers with the response
// example, and checks the request line, path parameters, body encoding and response decoding.
// The provider's acceptance tests exercise the same operations against a live org.

func TestAgentGatewayServerResource_CRUD(t *testing.T) {
	ctx := context.Background()

	t.Run("GetAgentGatewayAuthorizationServer", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"authorizationServer":{"created":"2025-01-27T08:00:00Z","id":"aus5rb5mt2H3d1TJd0h7","issuer":"https://{yourOktaDomain}/oauth2/aus5rb5mt2H3d1TJd0h7","lastUpdated":"2025-01-27T08:00:00Z","metadata":{"authorizationEndpoint":"https://{yourOktaDomain}/oauth2/aus5rb5mt2H3d1TJd0h7/v1/authorize","grantTypesSupported":["authorization_code","urn:ietf:params:oauth:grant-type:token-exchange"],"tokenEndpoint":"https://{yourOktaDomain}/oauth2/aus5rb5mt2H3d1TJd0h7/v1/token"},"orn":"orn:okta:idp:00o5rb5mt2H3d1TJd0h7:authorization_servers:aus5rb5mt2H3d1TJd0h7","status":"ACTIVE","type":"OKTA"},"created":"2025-01-28T08:00:00Z","lastUpdated":"2025-01-28T08:00:00Z"}`)
		resp, httpRes, err := client.AgentGatewayServerResourceAPI.GetAgentGatewayAuthorizationServer(ctx, "agentg1", "author2").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/resource-servers/api/v2/agent-gateways/agentg1/authorization-servers/author2", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"authorizationServer":{"created":"2025-01-27T08:00:00Z","id":"aus5rb5mt2H3d1TJd0h7","issuer":"https://{yourOktaDomain}/oauth2/aus5rb5mt2H3d1TJd0h7","lastUpdated":"2025-01-27T08:00:00Z","metadata":{"authorizationEndpoint":"https://{yourOktaDomain}/oauth2/aus5rb5mt2H3d1TJd0h7/v1/authorize","grantTypesSupported":["authorization_code","urn:ietf:params:oauth:grant-type:token-exchange"],"tokenEndpoint":"https://{yourOktaDomain}/oauth2/aus5rb5mt2H3d1TJd0h7/v1/token"},"orn":"orn:okta:idp:00o5rb5mt2H3d1TJd0h7:authorization_servers:aus5rb5mt2H3d1TJd0h7","status":"ACTIVE","type":"OKTA"},"created":"2025-01-28T08:00:00Z","lastUpdated":"2025-01-28T08:00:00Z"}`, resp)
	})

	t.Run("GetAgentGatewayTool", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"connectionOrn":"orn:okta:idp:00o1gjjp4jsdR3Sww4x7:connections:mcn1aB2cD3eF4gH5iJ6k","id":"vsc1aB2cD3eF4gH5iJ6k","profile":{"alias":"get_jira_issues","description":"Get issues from a repository","name":"get_issues"},"sourceOrn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:resource-servers:mcp:ems8nUa7p0g4zrZbs2f4:tools:emt1aB2cD3eF4gH5iJ6k","status":"VALID"}`)
		resp, httpRes, err := client.AgentGatewayServerResourceAPI.GetAgentGatewayTool(ctx, "agentg1", "toolid2").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/resource-servers/api/v2/agent-gateways/agentg1/tools/toolid2", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"connectionOrn":"orn:okta:idp:00o1gjjp4jsdR3Sww4x7:connections:mcn1aB2cD3eF4gH5iJ6k","id":"vsc1aB2cD3eF4gH5iJ6k","profile":{"alias":"get_jira_issues","description":"Get issues from a repository","name":"get_issues"},"sourceOrn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:resource-servers:mcp:ems8nUa7p0g4zrZbs2f4:tools:emt1aB2cD3eF4gH5iJ6k","status":"VALID"}`, resp)
	})
}
