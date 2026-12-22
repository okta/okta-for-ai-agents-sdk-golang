package okta4aa

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests for ApiServerRegistrationV2APIService operations, run against an httptest server.
// Shared fixtures and the List endpoint harness live in api_test_helpers_test.go.

func TestApiServerRegistrationV2_ProviderGaps(t *testing.T) {
	ctx := context.Background()

	t.Run("ListApiServersV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"data":[],"_links":`+apiTestSelfLink+`}`)
		resp, _, err := client.ApiServerRegistrationV2API.ListApiServersV2(ctx).Search("api").Execute()
		require.NoError(t, err)
		require.Equal(t, "/resource-servers/api/v2/api-servers", req.Path)
		require.Equal(t, "api", req.Query.Get("search"))
		require.Empty(t, resp.GetData())
	})

	t.Run("ListApiServerAuthorizationServersV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"data":[],"_links":`+apiTestSelfLink+`}`)
		resp, _, err := client.ApiServerRegistrationV2API.ListApiServerAuthorizationServersV2(ctx, "api1").After("c").Execute()
		require.NoError(t, err)
		require.Equal(t, "/resource-servers/api/v2/api-servers/api1/authorization-servers", req.Path)
		require.Equal(t, "c", req.Query.Get("after"))
		require.Empty(t, resp.GetData())
	})
}

func TestApiServerRegistrationV2_ListEndpoints(t *testing.T) {
	runListEndpointTests(t, []listCase{
		{
			name: "ListApiServersV2", path: "/resource-servers/api/v2/api-servers",
			item:  `{"created":"` + apiTestTimestamp + `","id":"%ID%","lastUpdated":"` + apiTestTimestamp + `","metadata":{"displayName":"api-%ID%"},"orn":"orn:%ID%","resourceUrl":"https://%ID%.example.com","status":"ACTIVE",` + listEmbeddedCounts + `}`,
			links: linksFlat, paginated: true, dataRequired: true,
			call: func(ctx context.Context, c *APIClient, after string) ([]string, string, *APIResponse, error) {
				r := c.ApiServerRegistrationV2API.ListApiServersV2(ctx)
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
			name: "ListApiServerAuthorizationServersV2", path: "/resource-servers/api/v2/api-servers/" + listTestParent + "/authorization-servers",
			item: listAuthServerLinkItem, links: linksFlat, paginated: true, dataRequired: true,
			call: func(ctx context.Context, c *APIClient, after string) ([]string, string, *APIResponse, error) {
				r := c.ApiServerRegistrationV2API.ListApiServerAuthorizationServersV2(ctx, listTestParent)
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
