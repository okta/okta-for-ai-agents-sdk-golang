package okta4aa

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests for MCPServerRegistrationV2APIService operations, run against an httptest server.
// Shared fixtures and the List endpoint harness live in api_test_helpers_test.go.

func TestMCPServerRegistrationV2_ProviderGaps(t *testing.T) {
	ctx := context.Background()
	emptyList := `{"data":[],"_links":` + apiTestSelfLink + `}`

	t.Run("ListMCPServersV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, emptyList)
		resp, _, err := client.MCPServerRegistrationV2API.ListMCPServersV2(ctx).Search("mcp").Limit(5).Execute()
		require.NoError(t, err)
		require.Equal(t, "/resource-servers/api/v2/mcp-servers", req.Path)
		require.Equal(t, "mcp", req.Query.Get("search"))
		require.Equal(t, "5", req.Query.Get("limit"))
		require.Empty(t, resp.GetData())
	})

	t.Run("ListMCPServerAuthorizationServersV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, emptyList)
		_, _, err := client.MCPServerRegistrationV2API.ListMCPServerAuthorizationServersV2(ctx, "mcp1").Filter("f").Execute()
		require.NoError(t, err)
		require.Equal(t, "/resource-servers/api/v2/mcp-servers/mcp1/authorization-servers", req.Path)
		require.Equal(t, "f", req.Query.Get("filter"))
	})

	t.Run("ListMCPServerDiscoveriesV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, emptyList)
		_, _, err := client.MCPServerRegistrationV2API.ListMCPServerDiscoveriesV2(ctx, "mcp1").Search("s").Execute()
		require.NoError(t, err)
		require.Equal(t, "/resource-servers/api/v2/mcp-servers/mcp1/metadata/discovery", req.Path)
		require.Equal(t, "s", req.Query.Get("search"))
	})

	t.Run("ListMCPServerToolsV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"data":[],"_links":{"self":"https://example.okta.com/self"}}`)
		_, _, err := client.MCPServerRegistrationV2API.ListMCPServerToolsV2(ctx, "mcp1").Search("tool").Execute()
		require.NoError(t, err)
		require.Equal(t, "/resource-servers/api/v2/mcp-servers/mcp1/tools", req.Path)
		require.Equal(t, "tool", req.Query.Get("search"))
	})

	t.Run("StartMCPServerDiscoveryV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusAccepted, "")
		cred := NewMCPServerDiscoveryCredentialClientAuthInputV2("CLIENT_AUTH", "orn:cas1")
		body := NewDiscoverMCPServerRequestV2(MCPServerDiscoveryCredentialClientAuthInputV2AsMCPServerDiscoveryCredentialInputV2(cred))
		httpRes, err := client.MCPServerRegistrationV2API.StartMCPServerDiscoveryV2(ctx, "mcp1").DiscoverMCPServerRequestV2(*body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusAccepted, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/resource-servers/api/v2/mcp-servers/mcp1/metadata/discover", req.Path)

		var sent map[string]map[string]interface{}
		require.NoError(t, json.Unmarshal(req.Body, &sent))
		require.Equal(t, "CLIENT_AUTH", sent["credential"]["authType"])
		require.Equal(t, "orn:cas1", sent["credential"]["clientAuthSettingsOrn"])
	})
}

func TestListMCPServerToolsV2_RequiresSearch(t *testing.T) {
	client := newStaticListClient(t, http.StatusOK, `{"data":[],"_links":{"self":"https://example.okta.com"}}`)
	_, _, err := client.MCPServerRegistrationV2API.ListMCPServerToolsV2(context.Background(), listTestParent).Execute()
	require.ErrorContains(t, err, "search is required")
}

func TestMCPServerRegistrationV2_ListEndpoints(t *testing.T) {
	runListEndpointTests(t, []listCase{
		{
			name: "ListMCPServersV2", path: "/resource-servers/api/v2/mcp-servers",
			item:  `{"authorizationServerCount":1,"created":"` + apiTestTimestamp + `","id":"%ID%","lastUpdated":"` + apiTestTimestamp + `","metadata":{"displayName":"mcp-%ID%"},"orn":"orn:%ID%","resourceUrl":"https://%ID%.example.com","status":"ACTIVE",` + listEmbeddedCounts + `}`,
			links: linksFlat, paginated: true, dataRequired: true,
			call: func(ctx context.Context, c *APIClient, after string) ([]string, string, *APIResponse, error) {
				r := c.MCPServerRegistrationV2API.ListMCPServersV2(ctx)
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
			name: "ListMCPServerAuthorizationServersV2", path: "/resource-servers/api/v2/mcp-servers/" + listTestParent + "/authorization-servers",
			item: listAuthServerLinkItem, links: linksFlat, paginated: true, dataRequired: true,
			call: func(ctx context.Context, c *APIClient, after string) ([]string, string, *APIResponse, error) {
				r := c.MCPServerRegistrationV2API.ListMCPServerAuthorizationServersV2(ctx, listTestParent)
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
			name: "ListMCPServerDiscoveriesV2", path: "/resource-servers/api/v2/mcp-servers/" + listTestParent + "/metadata/discovery",
			item:  `{"credential":{"authType":"CLIENT_AUTH","clientAuthSettingsId":"cas1"},"id":"%ID%","mcpServerId":"` + listTestParent + `","status":"COMPLETED","toolsCount":2}`,
			links: linksFlat, paginated: true, dataRequired: true,
			call: func(ctx context.Context, c *APIClient, after string) ([]string, string, *APIResponse, error) {
				r := c.MCPServerRegistrationV2API.ListMCPServerDiscoveriesV2(ctx, listTestParent)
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
			name: "ListMCPServerToolsV2", path: "/resource-servers/api/v2/mcp-servers/" + listTestParent + "/tools",
			item:  `{"created":"` + apiTestTimestamp + `","id":"%ID%","lastUpdated":"` + apiTestTimestamp + `","name":"tool-%ID%","inputSchema":{"type":"object"}}`,
			links: linksFlat, paginated: true, dataRequired: true,
			call: func(ctx context.Context, c *APIClient, after string) ([]string, string, *APIResponse, error) {
				r := c.MCPServerRegistrationV2API.ListMCPServerToolsV2(ctx, listTestParent).Search("tool")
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
