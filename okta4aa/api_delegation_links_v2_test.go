package okta4aa

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests for DelegationLinksV2APIService operations, run against an httptest server.
// Shared fixtures and the List endpoint harness live in api_test_helpers_test.go.

func TestDelegationLinksV2_ProviderGaps(t *testing.T) {
	client, req := newCapturingTestClient(t, http.StatusOK, `{"data":[],"_links":`+apiTestSelfLink+`}`)
	resp, _, err := client.DelegationLinksV2API.ListDelegationLinksV2(context.Background()).
		Filter(`agentId eq "agent1"`).Limit(10).Expand([]string{"agent"}).Execute()
	require.NoError(t, err)
	require.Equal(t, http.MethodGet, req.Method)
	require.Equal(t, "/workload-principals/api/v2/delegation-links", req.Path)
	require.Equal(t, `agentId eq "agent1"`, req.Query.Get("filter"))
	require.Equal(t, "10", req.Query.Get("limit"))
	require.Equal(t, []string{"agent"}, req.Query["expand"])
	require.Empty(t, resp.GetData())
}

func TestListDelegationLinksV2_RequiresFilter(t *testing.T) {
	client := newStaticListClient(t, http.StatusOK, `{"data":[],"_links":{"self":"https://example.okta.com"}}`)
	_, _, err := client.DelegationLinksV2API.ListDelegationLinksV2(context.Background()).Execute()
	require.ErrorContains(t, err, "filter is required")
}

func TestDelegationLinksV2_ListEndpoints(t *testing.T) {
	runListEndpointTests(t, []listCase{
		{
			name: "ListDelegationLinksV2", path: "/workload-principals/api/v2/delegation-links",
			item:  `{"id":"%ID%","from":{"type":"OKTA_AUTHORIZATION_SERVER","clientOrn":"orn:client","tokenType":"ACCESS_TOKEN"},"to":{"resourceOrn":"orn:resource"}}`,
			links: linksFlat, paginated: true, dataRequired: true,
			call: func(ctx context.Context, c *APIClient, after string) ([]string, string, *APIResponse, error) {
				r := c.DelegationLinksV2API.ListDelegationLinksV2(ctx).Filter(`from.clientOrn eq "orn:client"`)
				if after != "" {
					r = r.After(after)
				}
				resp, res, err := r.Execute()
				if err != nil {
					return nil, "", res, err
				}
				var ids []string
				for _, d := range resp.GetData() {
					if d.From.OktaAuthorizationServerDelegationLinkFromV2 == nil {
						return nil, "", res, errors.New("expected OKTA_AUTHORIZATION_SERVER from variant")
					}
					ids = append(ids, d.GetId())
				}
				return ids, resp.Links.GetNext(), res, nil
			},
		},
	})
}
