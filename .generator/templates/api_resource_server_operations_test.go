package okta4aa

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests for ResourceServerOperationsAPIService operations, run against an httptest server.
// Shared fixtures and the List endpoint harness live in api_test_helpers_test.go.

func TestResourceServerOperations_ProviderGaps(t *testing.T) {
	client, req := newCapturingTestClient(t, http.StatusOK, `{"data":[{"id":"op1","created":"`+apiTestTimestamp+`","status":"COMPLETED","type":"DISCOVERY"}]}`)
	resp, _, err := client.ResourceServerOperationsAPI.ListResourceServerOperations(context.Background()).Limit(1).Execute()
	require.NoError(t, err)
	require.Equal(t, http.MethodGet, req.Method)
	require.Equal(t, "/resource-servers/api/v1/operations", req.Path)
	require.Equal(t, "1", req.Query.Get("limit"))
	require.Len(t, resp.GetData(), 1)
	require.Equal(t, "op1", resp.GetData()[0].GetId())
	require.Equal(t, "COMPLETED", resp.GetData()[0].GetStatus())
}

func TestResourceServerOperations_ListEndpoints(t *testing.T) {
	runListEndpointTests(t, []listCase{
		{
			name: "ListResourceServerOperations", path: "/resource-servers/api/v1/operations",
			item:  `{"id":"%ID%","created":"` + apiTestTimestamp + `","status":"COMPLETED","type":"DISCOVERY"}`,
			links: linksHref, paginated: true,
			call: func(ctx context.Context, c *APIClient, after string) ([]string, string, *APIResponse, error) {
				r := c.ResourceServerOperationsAPI.ListResourceServerOperations(ctx)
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
				links := resp.GetLinks()
				next := ""
				if links.Next != nil {
					next = links.Next.GetHref()
				}
				return ids, next, res, nil
			},
		},
	})
}
