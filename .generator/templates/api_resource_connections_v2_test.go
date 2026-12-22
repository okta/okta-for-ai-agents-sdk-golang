package okta4aa

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests for ResourceConnectionsV2APIService operations, run against an httptest server.
// Shared fixtures and the List endpoint harness live in api_test_helpers_test.go.

func TestResourceConnectionsV2_ProviderGaps(t *testing.T) {
	ctx := context.Background()
	emptyList := `{"data":[],"_links":` + apiTestSelfLink + `}`

	t.Run("ListResourceConnectionsV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, emptyList)
		resp, _, err := client.ResourceConnectionsV2API.ListResourceConnectionsV2(ctx).Search("c").Links("true").Execute()
		require.NoError(t, err)
		require.Equal(t, "/resource-connections/api/v2/connections", req.Path)
		require.Equal(t, "c", req.Query.Get("search"))
		require.Equal(t, "true", req.Query.Get("links"))
		require.Empty(t, resp.GetData())
	})

	t.Run("ListPotentialConnectionsV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, emptyList)
		resp, _, err := client.ResourceConnectionsV2API.ListPotentialConnectionsV2(ctx).Match("agent1").Limit(7).Execute()
		require.NoError(t, err)
		require.Equal(t, "/resource-connections/api/v2/potential-connections", req.Path)
		require.Equal(t, "agent1", req.Query.Get("match"))
		require.Equal(t, "7", req.Query.Get("limit"))
		require.Empty(t, resp.GetData())
	})
}

func TestResourceConnectionsV2_ListEndpoints(t *testing.T) {
	runListEndpointTests(t, []listCase{
		{
			name: "ListResourceConnectionsV2", path: "/resource-connections/api/v2/connections",
			item:  `{"actor":{"wlpId":"agent1"},"id":"%ID%","orn":"orn:%ID%","protocol":{"protocolType":"STS"},"status":"ACTIVE"}`,
			links: linksFlat, paginated: true, dataRequired: true,
			call: func(ctx context.Context, c *APIClient, after string) ([]string, string, *APIResponse, error) {
				r := c.ResourceConnectionsV2API.ListResourceConnectionsV2(ctx)
				if after != "" {
					r = r.After(after)
				}
				resp, res, err := r.Execute()
				if err != nil {
					return nil, "", res, err
				}
				var ids []string
				for _, d := range resp.GetData() {
					if d.Protocol.ResourceConnectionStsProtocolV2 == nil {
						return nil, "", res, errors.New("expected STS protocol variant")
					}
					ids = append(ids, d.GetId())
				}
				return ids, resp.Links.GetNext(), res, nil
			},
		},
		{
			name: "ListPotentialConnectionsV2", path: "/resource-connections/api/v2/potential-connections",
			item:  `{"protocol":{"protocolType":"STS"},"resourceIdentifier":"%ID%","scopesSupported":["read"]}`,
			links: linksFlat, paginated: true, dataRequired: true,
			call: func(ctx context.Context, c *APIClient, after string) ([]string, string, *APIResponse, error) {
				r := c.ResourceConnectionsV2API.ListPotentialConnectionsV2(ctx)
				if after != "" {
					r = r.After(after)
				}
				resp, res, err := r.Execute()
				if err != nil {
					return nil, "", res, err
				}
				var ids []string
				for _, d := range resp.GetData() {
					ids = append(ids, d.GetResourceIdentifier())
				}
				return ids, resp.Links.GetNext(), res, nil
			},
		},
	})
}
