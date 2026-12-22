package okta4aa

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests for AgentGatewayServerResourceAPIService operations, run against an httptest server.
// Shared fixtures and the List endpoint harness live in api_test_helpers_test.go.

const agentGatewayResourceJSON = `{"created":"` + apiTestTimestamp + `","id":"ag1","lastUpdated":"` + apiTestTimestamp + `","orn":"orn:ag1","profile":{"displayName":"gw","description":"d"},"status":"ACTIVE","resourcePath":"gw-path","resourceUrl":"https://gw.example.com"}`

func TestAgentGatewayServerResource_ProviderGaps(t *testing.T) {
	ctx := context.Background()

	t.Run("GetAgentGatewayServerResource", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, agentGatewayResourceJSON)
		resp, _, err := client.AgentGatewayServerResourceAPI.GetAgentGatewayServerResource(ctx, "ag1").Execute()
		require.NoError(t, err)
		require.Equal(t, "/resource-servers/api/v2/agent-gateways/ag1", req.Path)
		require.Equal(t, "ag1", resp.GetId())
		require.Equal(t, "gw", resp.Profile.GetDisplayName())
		require.Equal(t, "gw-path", resp.GetResourcePath())
	})
	t.Run("ListAgentGateways", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, listBody(agentGatewayResourceJSON))
		resp, _, err := client.AgentGatewayServerResourceAPI.ListAgentGateways(ctx).Limit(3).Expand([]string{"tools", "authorizationServers"}).Execute()
		require.NoError(t, err)
		require.Equal(t, "/resource-servers/api/v2/agent-gateways", req.Path)
		require.Equal(t, "3", req.Query.Get("limit"))
		require.ElementsMatch(t, []string{"tools", "authorizationServers"}, req.Query["expand"])
		require.Len(t, resp.GetData(), 1)
		require.Equal(t, "ag1", resp.GetData()[0].GetId())
	})
	t.Run("ListAgentGatewayAuthorizationServers", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, listBody(authServerLinkJSON))
		resp, _, err := client.AgentGatewayServerResourceAPI.ListAgentGatewayAuthorizationServers(ctx, "ag1").Execute()
		require.NoError(t, err)
		require.Equal(t, "/resource-servers/api/v2/agent-gateways/ag1/authorization-servers", req.Path)
		require.Len(t, resp.GetData(), 1)
	})
	t.Run("ListAgentGatewayTools", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"data":[],"_links":{"self":"https://example.okta.com/self"}}`)
		resp, _, err := client.AgentGatewayServerResourceAPI.ListAgentGatewayTools(ctx, "ag1").Expand("tool").Execute()
		require.NoError(t, err)
		require.Equal(t, "/resource-servers/api/v2/agent-gateways/ag1/tools", req.Path)
		require.Equal(t, "tool", req.Query.Get("expand"))
		require.Empty(t, resp.GetData())
		require.Equal(t, "https://example.okta.com/self", resp.Links.GetSelf())
	})
}

func TestAgentGatewayServerResource_ListEndpoints(t *testing.T) {
	runListEndpointTests(t, []listCase{
		{
			name: "ListAgentGateways", path: "/resource-servers/api/v2/agent-gateways",
			item:  `{"created":"` + apiTestTimestamp + `","id":"%ID%","lastUpdated":"` + apiTestTimestamp + `","orn":"orn:%ID%","profile":{"displayName":"gw-%ID%"},"status":"ACTIVE","resourcePath":"path-%ID%","resourceUrl":"https://%ID%.example.com"}`,
			links: linksFlat, paginated: true, dataRequired: true,
			call: func(ctx context.Context, c *APIClient, after string) ([]string, string, *APIResponse, error) {
				r := c.AgentGatewayServerResourceAPI.ListAgentGateways(ctx)
				if after != "" {
					r = r.After(after)
				}
				resp, res, err := r.Execute()
				if err != nil {
					return nil, "", res, err
				}
				var ids []string
				for _, d := range resp.GetData() {
					ids = append(ids, d.GetId())
				}
				return ids, resp.Links.GetNext(), res, nil
			},
		},
		{
			name: "ListAgentGatewayAuthorizationServers", path: "/resource-servers/api/v2/agent-gateways/" + listTestParent + "/authorization-servers",
			item: listAuthServerLinkItem, links: linksFlat, paginated: true, dataRequired: true,
			call: func(ctx context.Context, c *APIClient, after string) ([]string, string, *APIResponse, error) {
				r := c.AgentGatewayServerResourceAPI.ListAgentGatewayAuthorizationServers(ctx, listTestParent)
				if after != "" {
					r = r.After(after)
				}
				resp, res, err := r.Execute()
				if err != nil {
					return nil, "", res, err
				}
				var ids []string
				for _, d := range resp.GetData() {
					ids = append(ids, d.AuthorizationServer.GetId())
				}
				return ids, resp.Links.GetNext(), res, nil
			},
		},
		{
			name: "ListAgentGatewayTools", path: "/resource-servers/api/v2/agent-gateways/" + listTestParent + "/tools",
			item:  `{"connectionOrn":"orn:conn","id":"%ID%","sourceOrn":"orn:src","status":"ACTIVE"}`,
			links: linksFlat, paginated: true, dataRequired: true,
			call: func(ctx context.Context, c *APIClient, after string) ([]string, string, *APIResponse, error) {
				r := c.AgentGatewayServerResourceAPI.ListAgentGatewayTools(ctx, listTestParent)
				if after != "" {
					r = r.After(after)
				}
				resp, res, err := r.Execute()
				if err != nil {
					return nil, "", res, err
				}
				var ids []string
				for _, d := range resp.GetData() {
					ids = append(ids, d.GetId())
				}
				return ids, resp.Links.GetNext(), res, nil
			},
		},
	})
}
