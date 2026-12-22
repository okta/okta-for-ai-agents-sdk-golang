package okta4aa

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests for the MCPServerRegistrationV2API operations the Terraform provider calls (create, read, update,
// delete and lifecycle). Each one sends the OpenAPI request example, answers with the response
// example, and checks the request line, path parameters, body encoding and response decoding.
// The provider's acceptance tests exercise the same operations against a live org.

func TestMCPServerRegistrationV2_CRUD(t *testing.T) {
	ctx := context.Background()

	t.Run("ActivateMCPServerV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"_embedded":{"counts":{"authorizationServers":2,"clientAuthSettings":3}},"authorizationServerCount":2,"created":"2025-01-29T10:00:00Z","id":"ems8nUa7p0g4zrZbs2f4","lastUpdated":"2025-01-29T10:00:00Z","metadata":{"description":"Example Model Context Protocol Server","displayName":"Example MCP Server","lastRefreshedAt":"2025-01-29T10:00:00Z","resourceName":"Example MCP","scopesSupported":["mcp.read","mcp.write"]},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:resource-servers:mcp:ems8nUa7p0g4zrZbs2f4","resourceUrl":"https://api.example.com/mcp","status":"ACTIVE"}`)
		resp, httpRes, err := client.MCPServerRegistrationV2API.ActivateMCPServerV2(ctx, "mcpser1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/resource-servers/api/v2/mcp-servers/mcpser1/lifecycle/activate", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"_embedded":{"counts":{"authorizationServers":2,"clientAuthSettings":3}},"authorizationServerCount":2,"created":"2025-01-29T10:00:00Z","id":"ems8nUa7p0g4zrZbs2f4","lastUpdated":"2025-01-29T10:00:00Z","metadata":{"description":"Example Model Context Protocol Server","displayName":"Example MCP Server","lastRefreshedAt":"2025-01-29T10:00:00Z","resourceName":"Example MCP","scopesSupported":["mcp.read","mcp.write"]},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:resource-servers:mcp:ems8nUa7p0g4zrZbs2f4","resourceUrl":"https://api.example.com/mcp","status":"ACTIVE"}`, resp)
	})

	t.Run("AddMCPServerAuthorizationServerV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusCreated, `{"authorizationServer":{"created":"2025-02-01T10:00:00Z","id":"easMa1nU2aL3p0g4zrZb","issuer":"https://auth.example.com","lastUpdated":"2025-02-01T10:00:00Z","metadata":{"authorizationEndpoint":"https://auth.example.com/oauth/authorize","grantTypesSupported":["authorization_code","refresh_token"],"registrationEndpoint":"https://auth.example.com/oauth/register","tokenEndpoint":"https://auth.example.com/oauth/token","tokenEndpointAuthMethod":"client_secret_basic"},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:external-authorization-servers:easMa1nU2aL3p0g4zrZb","status":"ACTIVE","type":"MANUAL"},"created":"2025-03-04T09:12:00Z","lastUpdated":"2025-03-04T09:12:00Z"}`)
		var body LinkMCPServerAuthorizationServerRequestV2
		require.NoError(t, json.Unmarshal([]byte(`{"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:external-authorization-servers:easMa1nU2aL3p0g4zrZb"}`), &body))
		resp, httpRes, err := client.MCPServerRegistrationV2API.AddMCPServerAuthorizationServerV2(ctx, "mcpser1").Body(body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusCreated, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/resource-servers/api/v2/mcp-servers/mcpser1/authorization-servers", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		requireJSONBody(t, req, "application/json", `{"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:external-authorization-servers:easMa1nU2aL3p0g4zrZb"}`)
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"authorizationServer":{"created":"2025-02-01T10:00:00Z","id":"easMa1nU2aL3p0g4zrZb","issuer":"https://auth.example.com","lastUpdated":"2025-02-01T10:00:00Z","metadata":{"authorizationEndpoint":"https://auth.example.com/oauth/authorize","grantTypesSupported":["authorization_code","refresh_token"],"registrationEndpoint":"https://auth.example.com/oauth/register","tokenEndpoint":"https://auth.example.com/oauth/token","tokenEndpointAuthMethod":"client_secret_basic"},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:external-authorization-servers:easMa1nU2aL3p0g4zrZb","status":"ACTIVE","type":"MANUAL"},"created":"2025-03-04T09:12:00Z","lastUpdated":"2025-03-04T09:12:00Z"}`, resp)
	})

	t.Run("DeactivateMCPServerV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"_embedded":{"counts":{"authorizationServers":1,"clientAuthSettings":0}},"authorizationServerCount":1,"created":"2025-01-30T08:15:00Z","id":"emsGh4dW2vYx9kLmPs7q","lastUpdated":"2025-01-30T08:20:00Z","metadata":{"description":"OpenAI Model Context Protocol Server","displayName":"OpenAI MCP Server","lastRefreshedAt":"2025-01-30T08:20:00Z","resourceName":"OpenAI MCP","scopesSupported":["mcp.api.read","mcp.api.write"]},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:resource-servers:mcp:emsGh4dW2vYx9kLmPs7q","resourceUrl":"https://api.openai.com/mcp","status":"INACTIVE"}`)
		resp, httpRes, err := client.MCPServerRegistrationV2API.DeactivateMCPServerV2(ctx, "mcpser1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/resource-servers/api/v2/mcp-servers/mcpser1/lifecycle/deactivate", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"_embedded":{"counts":{"authorizationServers":1,"clientAuthSettings":0}},"authorizationServerCount":1,"created":"2025-01-30T08:15:00Z","id":"emsGh4dW2vYx9kLmPs7q","lastUpdated":"2025-01-30T08:20:00Z","metadata":{"description":"OpenAI Model Context Protocol Server","displayName":"OpenAI MCP Server","lastRefreshedAt":"2025-01-30T08:20:00Z","resourceName":"OpenAI MCP","scopesSupported":["mcp.api.read","mcp.api.write"]},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:resource-servers:mcp:emsGh4dW2vYx9kLmPs7q","resourceUrl":"https://api.openai.com/mcp","status":"INACTIVE"}`, resp)
	})

	t.Run("DeleteMCPServerV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusNoContent, "")
		httpRes, err := client.MCPServerRegistrationV2API.DeleteMCPServerV2(ctx, "mcpser1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, httpRes.StatusCode)
		require.Equal(t, http.MethodDelete, req.Method)
		require.Equal(t, "/resource-servers/api/v2/mcp-servers/mcpser1", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
	})

	t.Run("GetMCPServerAuthorizationServerV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"authorizationServer":{"created":"2025-02-01T10:00:00Z","id":"easMa1nU2aL3p0g4zrZb","issuer":"https://auth.example.com","lastUpdated":"2025-02-01T10:00:00Z","metadata":{"authorizationEndpoint":"https://auth.example.com/oauth/authorize","grantTypesSupported":["authorization_code","refresh_token"],"registrationEndpoint":"https://auth.example.com/oauth/register","tokenEndpoint":"https://auth.example.com/oauth/token","tokenEndpointAuthMethod":"client_secret_basic"},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:external-authorization-servers:easMa1nU2aL3p0g4zrZb","status":"ACTIVE","type":"MANUAL"},"created":"2025-03-04T09:12:00Z","lastUpdated":"2025-03-04T09:12:00Z"}`)
		resp, httpRes, err := client.MCPServerRegistrationV2API.GetMCPServerAuthorizationServerV2(ctx, "mcpser1", "author2").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/resource-servers/api/v2/mcp-servers/mcpser1/authorization-servers/author2", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"authorizationServer":{"created":"2025-02-01T10:00:00Z","id":"easMa1nU2aL3p0g4zrZb","issuer":"https://auth.example.com","lastUpdated":"2025-02-01T10:00:00Z","metadata":{"authorizationEndpoint":"https://auth.example.com/oauth/authorize","grantTypesSupported":["authorization_code","refresh_token"],"registrationEndpoint":"https://auth.example.com/oauth/register","tokenEndpoint":"https://auth.example.com/oauth/token","tokenEndpointAuthMethod":"client_secret_basic"},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:external-authorization-servers:easMa1nU2aL3p0g4zrZb","status":"ACTIVE","type":"MANUAL"},"created":"2025-03-04T09:12:00Z","lastUpdated":"2025-03-04T09:12:00Z"}`, resp)
	})

	t.Run("GetMCPServerDiscoveryV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"credential":{"authType":"BROKERED_CONSENT","clientAuthSettingsId":"rsc2c8xwvBn4h2Ry50g7"},"id":"emd1a2b3c4d5e6f7g8h9","lastDiscoveredAt":"2026-01-29T12:00:00Z","mcpServerId":"ems8nUa7p0g4zrZbs2f4","status":"READY","toolsCount":12}`)
		resp, httpRes, err := client.MCPServerRegistrationV2API.GetMCPServerDiscoveryV2(ctx, "mcpser1", "discov2").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/resource-servers/api/v2/mcp-servers/mcpser1/metadata/discovery/discov2", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"credential":{"authType":"BROKERED_CONSENT","clientAuthSettingsId":"rsc2c8xwvBn4h2Ry50g7"},"id":"emd1a2b3c4d5e6f7g8h9","lastDiscoveredAt":"2026-01-29T12:00:00Z","mcpServerId":"ems8nUa7p0g4zrZbs2f4","status":"READY","toolsCount":12}`, resp)
	})

	t.Run("GetMCPServerToolV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"created":"2026-01-29T12:00:00Z","credential":{"authType":"BROKERED_CONSENT","clientAuthSettingsId":"rsc2c8xwvBn4h2Ry50g7"},"description":"Creates a new pull request in a GitHub repository","id":"emt1a2b3c4d5e6f7g8h9","inputSchema":{"properties":{"base":{"description":"Branch to merge into","type":"string"},"body":{"description":"Body content of the pull request","type":"string"},"head":{"description":"Branch to merge from","type":"string"},"repo":{"description":"Repository name in owner/repo format","type":"string"},"title":{"description":"Title of the pull request","type":"string"}},"required":["repo","title"],"type":"object"},"lastUpdated":"2026-01-29T12:00:00Z","name":"create_pull_request"}`)
		resp, httpRes, err := client.MCPServerRegistrationV2API.GetMCPServerToolV2(ctx, "mcpser1", "toolid2").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/resource-servers/api/v2/mcp-servers/mcpser1/tools/toolid2", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"created":"2026-01-29T12:00:00Z","credential":{"authType":"BROKERED_CONSENT","clientAuthSettingsId":"rsc2c8xwvBn4h2Ry50g7"},"description":"Creates a new pull request in a GitHub repository","id":"emt1a2b3c4d5e6f7g8h9","inputSchema":{"properties":{"base":{"description":"Branch to merge into","type":"string"},"body":{"description":"Body content of the pull request","type":"string"},"head":{"description":"Branch to merge from","type":"string"},"repo":{"description":"Repository name in owner/repo format","type":"string"},"title":{"description":"Title of the pull request","type":"string"}},"required":["repo","title"],"type":"object"},"lastUpdated":"2026-01-29T12:00:00Z","name":"create_pull_request"}`, resp)
	})

	t.Run("GetMCPServerV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"_embedded":{"counts":{"authorizationServers":2,"clientAuthSettings":3}},"authorizationServerCount":2,"created":"2025-01-29T10:00:00Z","id":"ems8nUa7p0g4zrZbs2f4","lastUpdated":"2025-01-29T10:00:00Z","metadata":{"description":"Example Model Context Protocol Server","displayName":"Example MCP Server","lastRefreshedAt":"2025-01-29T10:00:00Z","resourceName":"Example MCP","scopesSupported":["mcp.read","mcp.write"]},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:resource-servers:mcp:ems8nUa7p0g4zrZbs2f4","resourceUrl":"https://api.example.com/mcp","status":"ACTIVE"}`)
		resp, httpRes, err := client.MCPServerRegistrationV2API.GetMCPServerV2(ctx, "mcpser1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/resource-servers/api/v2/mcp-servers/mcpser1", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"_embedded":{"counts":{"authorizationServers":2,"clientAuthSettings":3}},"authorizationServerCount":2,"created":"2025-01-29T10:00:00Z","id":"ems8nUa7p0g4zrZbs2f4","lastUpdated":"2025-01-29T10:00:00Z","metadata":{"description":"Example Model Context Protocol Server","displayName":"Example MCP Server","lastRefreshedAt":"2025-01-29T10:00:00Z","resourceName":"Example MCP","scopesSupported":["mcp.read","mcp.write"]},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:resource-servers:mcp:ems8nUa7p0g4zrZbs2f4","resourceUrl":"https://api.example.com/mcp","status":"ACTIVE"}`, resp)
	})

	t.Run("RegisterMCPServerV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusCreated, `{"_embedded":{"counts":{"authorizationServers":0,"clientAuthSettings":0}},"authorizationServerCount":0,"created":"2025-02-01T10:00:00Z","id":"emsMa1nU2aL3p0g4zrZb","lastUpdated":"2025-02-01T10:00:00Z","metadata":{"description":"MCP server registered with manually supplied metadata","displayName":"Manually registered MCP Server","scopesSupported":["mcp.read","mcp.write"]},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:resource-servers:mcp:emsMa1nU2aL3p0g4zrZb","resourceUrl":"https://mcp.example.com","status":"ACTIVE"}`)
		var body RegisterMCPServerRequestV2
		require.NoError(t, json.Unmarshal([]byte(`{"metadata":{"description":"Example Model Context Protocol Server","displayName":"Example MCP"},"resourceUrl":"https://api.example.com/mcp"}`), &body))
		resp, httpRes, err := client.MCPServerRegistrationV2API.RegisterMCPServerV2(ctx).Body(body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusCreated, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/resource-servers/api/v2/mcp-servers", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		requireJSONBody(t, req, "application/json", `{"metadata":{"description":"Example Model Context Protocol Server","displayName":"Example MCP"},"resourceUrl":"https://api.example.com/mcp"}`)
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"_embedded":{"counts":{"authorizationServers":0,"clientAuthSettings":0}},"authorizationServerCount":0,"created":"2025-02-01T10:00:00Z","id":"emsMa1nU2aL3p0g4zrZb","lastUpdated":"2025-02-01T10:00:00Z","metadata":{"description":"MCP server registered with manually supplied metadata","displayName":"Manually registered MCP Server","scopesSupported":["mcp.read","mcp.write"]},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:resource-servers:mcp:emsMa1nU2aL3p0g4zrZb","resourceUrl":"https://mcp.example.com","status":"ACTIVE"}`, resp)
	})

	t.Run("RemoveMCPServerAuthorizationServerV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusNoContent, "")
		httpRes, err := client.MCPServerRegistrationV2API.RemoveMCPServerAuthorizationServerV2(ctx, "mcpser1", "author2").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, httpRes.StatusCode)
		require.Equal(t, http.MethodDelete, req.Method)
		require.Equal(t, "/resource-servers/api/v2/mcp-servers/mcpser1/authorization-servers/author2", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
	})

	t.Run("UpdateMCPServerAuthorizationServerV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"authorizationServer":{"created":"2025-02-01T10:00:00Z","id":"easMa1nU2aL3p0g4zrZb","issuer":"https://slack.com","lastUpdated":"2025-02-01T10:00:00Z","metadata":{"authorizationEndpoint":"https://slack.com/oauth/v2/authorize","grantTypesSupported":["authorization_code","refresh_token"],"protocolSupported":["STS","IDENTITY_ASSERTION"],"tokenEndpoint":"https://slack.com/api/oauth.v2.access"},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:external-authorization-servers:easMa1nU2aL3p0g4zrZb","status":"ACTIVE","subjectMappingExpression":"user.email","type":"MANUAL"},"created":"2025-03-04T09:12:00Z","lastUpdated":"2025-03-05T14:02:00Z","protocolConfigurations":{"identityAssertion":{"enabled":true,"tenantId":"T0ABCDEF1"},"sts":{"enabled":true}}}`)
		var body PatchMCPServerAuthorizationServerRequestV2
		require.NoError(t, json.Unmarshal([]byte(`{"protocolConfigurations":{"identityAssertion":{"tenantId":"T0ABCDEF1"},"sts":{"enabled":true}}}`), &body))
		resp, httpRes, err := client.MCPServerRegistrationV2API.UpdateMCPServerAuthorizationServerV2(ctx, "mcpser1", "author2").Body(body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodPatch, req.Method)
		require.Equal(t, "/resource-servers/api/v2/mcp-servers/mcpser1/authorization-servers/author2", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		requireJSONBody(t, req, "application/merge-patch+json", `{"protocolConfigurations":{"identityAssertion":{"tenantId":"T0ABCDEF1"},"sts":{"enabled":true}}}`)
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"authorizationServer":{"created":"2025-02-01T10:00:00Z","id":"easMa1nU2aL3p0g4zrZb","issuer":"https://slack.com","lastUpdated":"2025-02-01T10:00:00Z","metadata":{"authorizationEndpoint":"https://slack.com/oauth/v2/authorize","grantTypesSupported":["authorization_code","refresh_token"],"protocolSupported":["STS","IDENTITY_ASSERTION"],"tokenEndpoint":"https://slack.com/api/oauth.v2.access"},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:external-authorization-servers:easMa1nU2aL3p0g4zrZb","status":"ACTIVE","subjectMappingExpression":"user.email","type":"MANUAL"},"created":"2025-03-04T09:12:00Z","lastUpdated":"2025-03-05T14:02:00Z","protocolConfigurations":{"identityAssertion":{"enabled":true,"tenantId":"T0ABCDEF1"},"sts":{"enabled":true}}}`, resp)
	})

	t.Run("UpdateMCPServerV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"_embedded":{"counts":{"authorizationServers":2,"clientAuthSettings":3}},"authorizationServerCount":2,"created":"2025-01-29T10:00:00Z","id":"ems8nUa7p0g4zrZbs2f4","lastUpdated":"2025-01-29T10:00:00Z","metadata":{"description":"Example Model Context Protocol Server","displayName":"Example MCP Server","lastRefreshedAt":"2025-01-29T10:00:00Z","resourceName":"Example MCP","scopesSupported":["mcp.read","mcp.write"]},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:resource-servers:mcp:ems8nUa7p0g4zrZbs2f4","resourceUrl":"https://api.example.com/mcp","status":"ACTIVE"}`)
		var body PatchMCPServerRequestV2
		require.NoError(t, json.Unmarshal([]byte(`{"metadata":{"description":"Updated description for Example MCP","displayName":"Example MCP (Updated)"}}`), &body))
		resp, httpRes, err := client.MCPServerRegistrationV2API.UpdateMCPServerV2(ctx, "mcpser1").Body(body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodPatch, req.Method)
		require.Equal(t, "/resource-servers/api/v2/mcp-servers/mcpser1", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		requireJSONBody(t, req, "application/merge-patch+json", `{"metadata":{"description":"Updated description for Example MCP","displayName":"Example MCP (Updated)"}}`)
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"_embedded":{"counts":{"authorizationServers":2,"clientAuthSettings":3}},"authorizationServerCount":2,"created":"2025-01-29T10:00:00Z","id":"ems8nUa7p0g4zrZbs2f4","lastUpdated":"2025-01-29T10:00:00Z","metadata":{"description":"Example Model Context Protocol Server","displayName":"Example MCP Server","lastRefreshedAt":"2025-01-29T10:00:00Z","resourceName":"Example MCP","scopesSupported":["mcp.read","mcp.write"]},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:resource-servers:mcp:ems8nUa7p0g4zrZbs2f4","resourceUrl":"https://api.example.com/mcp","status":"ACTIVE"}`, resp)
	})
}
