package okta4aa

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests for AgentRegistrationV2APIService operations, run against an httptest server.
// Shared fixtures and the List endpoint harness live in api_test_helpers_test.go.

func TestAgentRegistrationV2_ProviderGaps(t *testing.T) {
	ctx := context.Background()

	t.Run("ListAIAgentsV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, listBody(`{"id":"agent1","status":"ACTIVE","profile":{"name":"bot"}}`))
		resp, _, err := client.AgentRegistrationV2API.ListAIAgentsV2(ctx).
			Search("bot").ProviderId("prv1").OwnerOrn([]string{"orn:u1", "orn:u2"}).OrderBy("created").SortOrder("desc").Limit(25).Execute()
		require.NoError(t, err)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agents", req.Path)
		require.Equal(t, "bot", req.Query.Get("search"))
		require.Equal(t, "prv1", req.Query.Get("providerId"))
		require.NotEmpty(t, req.Query["ownerOrn"])
		require.Equal(t, "created", req.Query.Get("orderBy"))
		require.Equal(t, "desc", req.Query.Get("sortOrder"))
		require.Equal(t, "25", req.Query.Get("limit"))
		require.Len(t, resp.GetData(), 1)
		require.Equal(t, "agent1", resp.GetData()[0].GetId())
	})

	t.Run("UpdateAIAgentV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"id":"agent1","status":"ACTIVE","profile":{"name":"renamed"}}`)
		profile := NewPatchAIAgentProfile()
		profile.SetName("renamed")
		profile.SetDescription("new description")
		body := NewPatchAIAgentRequestV2()
		body.SetProfile(*profile)
		resp, _, err := client.AgentRegistrationV2API.UpdateAIAgentV2(ctx, "agent1").Body(*body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.MethodPatch, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agents/agent1", req.Path)
		requireJSONBody(t, req, "application/merge-patch+json", `{"profile":{"name":"renamed","description":"new description"}}`)
		require.Equal(t, "agent1", resp.GetId())
	})

	t.Run("UpdateAIAgentV2 requires body", func(t *testing.T) {
		client, _ := newCapturingTestClient(t, http.StatusOK, `{}`)
		_, _, err := client.AgentRegistrationV2API.UpdateAIAgentV2(ctx, "agent1").Execute()
		require.Error(t, err)
	})
}

func TestAgentRegistrationV2_ListEndpoints(t *testing.T) {
	runListEndpointTests(t, []listCase{
		{
			name: "ListAIAgentsV2", path: "/workload-principals/api/v2/ai-agents",
			item:  `{"id":"%ID%","status":"ACTIVE","profile":{"name":"agent-%ID%"}}`,
			links: linksFlat, paginated: true, dataRequired: true,
			call: func(ctx context.Context, c *APIClient, after string) ([]string, string, *APIResponse, error) {
				r := c.AgentRegistrationV2API.ListAIAgentsV2(ctx)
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
