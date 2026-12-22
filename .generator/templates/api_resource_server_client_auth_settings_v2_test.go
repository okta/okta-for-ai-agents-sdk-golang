package okta4aa

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests for ResourceServerClientAuthSettingsV2APIService operations, run against an httptest server.
// Shared fixtures and the List endpoint harness live in api_test_helpers_test.go.

func TestResourceServerClientAuthSettingsV2_ProviderGaps(t *testing.T) {
	client, req := newCapturingTestClient(t, http.StatusOK, `{"data":[],"_links":`+apiTestSelfLink+`}`)
	resp, _, err := client.ResourceServerClientAuthSettingsV2API.ListClientAuthSettingsV2(context.Background()).Search("cas").After("c").Execute()
	require.NoError(t, err)
	require.Equal(t, http.MethodGet, req.Method)
	require.Equal(t, "/resource-servers/api/v2/client-auth-settings", req.Path)
	require.Equal(t, "cas", req.Query.Get("search"))
	require.Equal(t, "c", req.Query.Get("after"))
	require.Empty(t, resp.GetData())
}

func TestResourceServerClientAuthSettingsV2_ListEndpoints(t *testing.T) {
	runListEndpointTests(t, []listCase{
		{
			name: "ListClientAuthSettingsV2", path: "/resource-servers/api/v2/client-auth-settings",
			item:  `{"created":"` + apiTestTimestamp + `","id":"%ID%","lastUpdated":"` + apiTestTimestamp + `","protocol":"OAUTH2","purposes":["STS"],"resourceOrn":"orn:resource","name":"cas-%ID%"}`,
			links: linksFlat, paginated: true, dataRequired: true,
			call: func(ctx context.Context, c *APIClient, after string) ([]string, string, *APIResponse, error) {
				r := c.ResourceServerClientAuthSettingsV2API.ListClientAuthSettingsV2(ctx)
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
