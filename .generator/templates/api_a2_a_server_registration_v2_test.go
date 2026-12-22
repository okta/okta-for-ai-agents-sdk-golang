package okta4aa

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests for A2AServerRegistrationV2APIService operations, run against an httptest server.
// Shared fixtures and the List endpoint harness live in api_test_helpers_test.go.

func TestA2AServerRegistrationV2_ProviderGaps(t *testing.T) {
	ctx := context.Background()

	t.Run("GetA2AServerV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"a2aServerId":"a2a1","created":"`+apiTestTimestamp+`","lastUpdated":"`+apiTestTimestamp+`","orn":"orn:a2a1","resourceUrl":"https://a2a.example.com"}`)
		resp, httpRes, err := client.A2AServerRegistrationV2API.GetA2AServerV2(ctx, "a2a1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/resource-servers/api/v2/a2a-servers/a2a1", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.Equal(t, "a2a1", resp.GetA2aServerId())
		require.Equal(t, "https://a2a.example.com", resp.GetResourceUrl())
	})

	t.Run("ListA2AServersV2", func(t *testing.T) {
		item := `{"a2aServerId":"a2a1","created":"` + apiTestTimestamp + `","lastUpdated":"` + apiTestTimestamp + `","orn":"orn:a2a1","resourceUrl":"https://a2a.example.com"}`
		client, req := newCapturingTestClient(t, http.StatusOK, listBody(item))
		resp, _, err := client.A2AServerRegistrationV2API.ListA2AServersV2(ctx).After("cursor").Limit(5).Search("name").Execute()
		require.NoError(t, err)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/resource-servers/api/v2/a2a-servers", req.Path)
		require.Equal(t, "cursor", req.Query.Get("after"))
		require.Equal(t, "5", req.Query.Get("limit"))
		require.Equal(t, "name", req.Query.Get("search"))
		require.Len(t, resp.GetData(), 1)
		require.Equal(t, "a2a1", resp.GetData()[0].GetA2aServerId())
		require.Equal(t, "https://example.okta.com/next", resp.Links.GetNext())
	})

	t.Run("ListA2AServerAuthorizationServersV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, listBody(authServerLinkJSON))
		resp, _, err := client.A2AServerRegistrationV2API.ListA2AServerAuthorizationServersV2(ctx, "a2a1").Limit(10).Filter("x").Execute()
		require.NoError(t, err)
		require.Equal(t, "/resource-servers/api/v2/a2a-servers/a2a1/authorization-servers", req.Path)
		require.Equal(t, "10", req.Query.Get("limit"))
		require.Equal(t, "x", req.Query.Get("filter"))
		require.Len(t, resp.GetData(), 1)
	})
}

func TestA2AServerRegistrationV2_ListEndpoints(t *testing.T) {
	runListEndpointTests(t, []listCase{
		{
			name: "ListA2AServersV2", path: "/resource-servers/api/v2/a2a-servers",
			item:  `{"a2aServerId":"%ID%","created":"` + apiTestTimestamp + `","lastUpdated":"` + apiTestTimestamp + `","orn":"orn:%ID%","resourceUrl":"https://%ID%.example.com"}`,
			links: linksFlat, paginated: true, dataRequired: true,
			call: func(ctx context.Context, c *APIClient, after string) ([]string, string, *APIResponse, error) {
				r := c.A2AServerRegistrationV2API.ListA2AServersV2(ctx)
				if after != "" {
					r = r.After(after)
				}
				resp, res, err := r.Execute()
				if err != nil {
					return nil, "", res, err
				}
				var ids []string
				for _, d := range resp.GetData() {
					ids = append(ids, d.GetA2aServerId())
				}
				return ids, resp.Links.GetNext(), res, nil
			},
		},
		{
			name: "ListA2AServerAuthorizationServersV2", path: "/resource-servers/api/v2/a2a-servers/" + listTestParent + "/authorization-servers",
			item: listAuthServerLinkItem, links: linksFlat, paginated: true, dataRequired: true,
			call: func(ctx context.Context, c *APIClient, after string) ([]string, string, *APIResponse, error) {
				r := c.A2AServerRegistrationV2API.ListA2AServerAuthorizationServersV2(ctx, listTestParent)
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
	})
}
