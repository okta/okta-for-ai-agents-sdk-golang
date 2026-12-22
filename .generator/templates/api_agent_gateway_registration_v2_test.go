package okta4aa

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests for AgentGatewayRegistrationV2APIService operations, run against an httptest server.
// Shared fixtures and the List endpoint harness live in api_test_helpers_test.go.

func TestAgentGatewayRegistrationV2_ProviderGaps(t *testing.T) {
	ctx := context.Background()

	t.Run("ListAgentGatewaysV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"data":[],"_links":`+apiTestSelfLink+`}`)
		resp, _, err := client.AgentGatewayRegistrationV2API.ListAgentGatewaysV2(ctx).After("c").Limit(20).Filter(`status eq "ACTIVE"`).Execute()
		require.NoError(t, err)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/workload-principals/api/v2/agent-gateways", req.Path)
		require.Equal(t, "c", req.Query.Get("after"))
		require.Equal(t, "20", req.Query.Get("limit"))
		require.Equal(t, `status eq "ACTIVE"`, req.Query.Get("filter"))
		require.Empty(t, resp.GetData())
	})
}

func TestAgentGatewayRegistrationV2_ListEndpoints(t *testing.T) {
	runListEndpointTests(t, []listCase{
		{
			name: "ListAgentGatewaysV2", path: "/workload-principals/api/v2/agent-gateways",
			item:  `{"created":"` + apiTestTimestamp + `","id":"%ID%","lastUpdated":"` + apiTestTimestamp + `","orn":"orn:%ID%","profile":{"displayName":"gw-%ID%"},"status":"ACTIVE"}`,
			links: linksFlat, paginated: true, dataRequired: true,
			call: func(ctx context.Context, c *APIClient, after string) ([]string, string, *APIResponse, error) {
				r := c.AgentGatewayRegistrationV2API.ListAgentGatewaysV2(ctx)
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
