package okta4aa

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests for AgentProvidersV2APIService operations, run against an httptest server.
// Shared fixtures and the List endpoint harness live in api_test_helpers_test.go.

const aiAgentProviderJSON = `{"id":"prv1","sourceId":"src1","sourceName":"Bedrock","sourceOrn":"orn:src1","sourceType":"AWS_BEDROCK","status":"ACTIVE"}`

func TestAgentProvidersV2_ProviderGaps(t *testing.T) {
	ctx := context.Background()

	t.Run("ListAIAgentProvidersV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, listBody(aiAgentProviderJSON))
		resp, _, err := client.AgentProvidersV2API.ListAIAgentProvidersV2(ctx).
			Search("bed").SourceInstanceName("inst").OrderBy("sourceName").SortOrder("asc").Expand("stats").Limit(2).Execute()
		require.NoError(t, err)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agent-providers", req.Path)
		require.Equal(t, "bed", req.Query.Get("search"))
		require.Equal(t, "inst", req.Query.Get("sourceInstanceName"))
		require.Equal(t, "sourceName", req.Query.Get("orderBy"))
		require.Equal(t, "asc", req.Query.Get("sortOrder"))
		require.Equal(t, "stats", req.Query.Get("expand"))
		require.Equal(t, "2", req.Query.Get("limit"))
		require.Len(t, resp.GetData(), 1)
		require.Equal(t, AIAGENTPROVIDERSTATUS_ACTIVE, resp.GetData()[0].GetStatus())
	})

	t.Run("UpdateAIAgentProviderV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, aiAgentProviderJSON)
		body := NewUpdateAIAgentProviderRequestV2()
		body.SetDeDupExpression("agent.name")
		body.SetConfiguration(map[string]interface{}{"region": "us-east-1"})
		resp, _, err := client.AgentProvidersV2API.UpdateAIAgentProviderV2(ctx, "prv1").Body(*body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.MethodPatch, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agent-providers/prv1", req.Path)
		requireJSONBody(t, req, "application/merge-patch+json", `{"deDupExpression":"agent.name","configuration":{"region":"us-east-1"}}`)
		require.Equal(t, "prv1", resp.GetId())
	})

	t.Run("UpdateAIAgentProviderV2 requires body", func(t *testing.T) {
		client, _ := newCapturingTestClient(t, http.StatusOK, aiAgentProviderJSON)
		_, _, err := client.AgentProvidersV2API.UpdateAIAgentProviderV2(ctx, "prv1").Execute()
		require.Error(t, err)
	})

	t.Run("ValidateAIAgentProviderV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusNoContent, "")
		body := NewValidateAIAgentProviderRequestV2(map[string]interface{}{"roleArn": "arn:aws:iam::1:role/x"}, "orn:src1")
		httpRes, err := client.AgentProvidersV2API.ValidateAIAgentProviderV2(ctx).Body(*body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agent-providers/validate", req.Path)
		requireJSONBody(t, req, "application/json", `{"configuration":{"roleArn":"arn:aws:iam::1:role/x"},"sourceOrn":"orn:src1"}`)
	})

	t.Run("StartAIAgentProviderImportV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusAccepted, "")
		httpRes, err := client.AgentProvidersV2API.StartAIAgentProviderImportV2(ctx, "prv1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusAccepted, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agent-providers/prv1/import", req.Path)
	})

	t.Run("GetAIAgentProviderAttributesV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"data":[]}`)
		resp, _, err := client.AgentProvidersV2API.GetAIAgentProviderAttributesV2(ctx, "bedrock").Platforms([]string{"p1", "p2"}).Execute()
		require.NoError(t, err)
		require.Equal(t, "/workload-principals/api/v2/ai-agents/provider-attributes/bedrock", req.Path)
		require.NotEmpty(t, req.Query["platforms"])
		require.Empty(t, resp.GetData())
	})

	t.Run("ListAIAgentProviderStatsV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"data":[{"agentCount":4,"providerId":"prv1","stagedAgentCount":1}]}`)
		resp, _, err := client.AgentProvidersV2API.ListAIAgentProviderStatsV2(ctx).Ids([]string{"prv1", "prv2"}).Execute()
		require.NoError(t, err)
		require.Equal(t, "/workload-principals/api/v2/ai-agent-providers/stats", req.Path)
		require.Equal(t, "prv1,prv2", req.Query.Get("ids"))
		require.Len(t, resp.GetData(), 1)
		require.Equal(t, int32(4), resp.GetData()[0].GetAgentCount())
		require.Equal(t, int32(1), resp.GetData()[0].GetStagedAgentCount())
	})

	t.Run("ListAIAgentProviderStatsV2 requires ids", func(t *testing.T) {
		client, _ := newCapturingTestClient(t, http.StatusOK, `{"data":[]}`)
		_, _, err := client.AgentProvidersV2API.ListAIAgentProviderStatsV2(ctx).Execute()
		require.ErrorContains(t, err, "ids is required")
		_, _, err = client.AgentProvidersV2API.ListAIAgentProviderStatsV2(ctx).Ids([]string{}).Execute()
		require.ErrorContains(t, err, "at least 1")
	})

	t.Run("ListAIAgentProviderSourcePrioritiesV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"data":[{"id":"sp1","priority":1,"providerId":"prv1"}],"reconciliationInProgress":true,"_links":`+apiTestSelfLink+`}`)
		resp, _, err := client.AgentProvidersV2API.ListAIAgentProviderSourcePrioritiesV2(ctx).SourceInstanceName("inst").Execute()
		require.NoError(t, err)
		require.Equal(t, "/workload-principals/api/v2/ai-agent-providers/priorities", req.Path)
		require.Equal(t, "inst", req.Query.Get("sourceInstanceName"))
		require.Len(t, resp.GetData(), 1)
		require.Equal(t, int32(1), resp.GetData()[0].GetPriority())
		require.True(t, resp.GetReconciliationInProgress())
	})

	t.Run("ReplaceAIAgentProviderSourcePrioritiesV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusNoContent, "")
		body := NewReplaceAIAgentProviderSourcePrioritiesRequestV2([]AIAgentProviderSourcePriorityItem{*NewAIAgentProviderSourcePriorityItem("sp2"), *NewAIAgentProviderSourcePriorityItem("sp1")})
		_, err := client.AgentProvidersV2API.ReplaceAIAgentProviderSourcePrioritiesV2(ctx).Body(*body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.MethodPut, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agent-providers/priorities", req.Path)
		requireJSONBody(t, req, "application/json", `{"data":[{"id":"sp2"},{"id":"sp1"}]}`)
	})

	t.Run("ReplaceAIAgentProviderProfileMappingV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusNoContent, "")
		prop := NewAIAgentProviderProfileMappingProperty()
		prop.SetSourceExpression("source.name")
		prop.SetTargetField("name")
		body := NewAIAgentProviderProfileMappingV2([]AIAgentProviderProfileMappingProperty{*prop})
		_, err := client.AgentProvidersV2API.ReplaceAIAgentProviderProfileMappingV2(ctx, "prv1").Body(*body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.MethodPut, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agent-providers/prv1/profile-mappings", req.Path)
		requireJSONBody(t, req, "application/json", `{"data":[{"sourceExpression":"source.name","targetField":"name"}]}`)
	})

	t.Run("ListAIAgentProviderStagingV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, listBody(`{"id":"st1","type":"NEW","incomingAgent":{"id":"agent1"}}`))
		resp, _, err := client.AgentProvidersV2API.ListAIAgentProviderStagingV2(ctx, "prv1").Type_(AIAGENTSTAGINGTYPE_NEW).Limit(50).Execute()
		require.NoError(t, err)
		require.Equal(t, "/workload-principals/api/v2/ai-agent-providers/prv1/staging", req.Path)
		require.Equal(t, "NEW", req.Query.Get("type"))
		require.Equal(t, "50", req.Query.Get("limit"))
		require.Len(t, resp.GetData(), 1)
		staged := resp.GetData()[0]
		require.Equal(t, "st1", staged.GetId())
		require.Equal(t, AIAGENTSTAGINGTYPE_NEW, staged.GetType())
		require.Equal(t, "agent1", staged.IncomingAgent.GetId())
	})

	t.Run("GetAIAgentProviderStagingReviewV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"type":"DUPLICATE","matchingCriteria":"name","existingAgent":{"agent":{"id":"a1"}},"incomingAgent":{"agent":{"id":"a2"},"sourcePriority":2},"attributeDifferences":[]}`)
		resp, _, err := client.AgentProvidersV2API.GetAIAgentProviderStagingReviewV2(ctx, "prv1", "st1").Execute()
		require.NoError(t, err)
		require.Equal(t, "/workload-principals/api/v2/ai-agent-providers/prv1/staging/st1/review", req.Path)
		require.Equal(t, "DUPLICATE", resp.GetType())
		require.Equal(t, "a1", resp.ExistingAgent.Agent.GetId())
		require.Equal(t, int32(2), resp.IncomingAgent.GetSourcePriority())
	})

	t.Run("ResolveAIAgentProviderStagingItemV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusNoContent, "")
		_, err := client.AgentProvidersV2API.ResolveAIAgentProviderStagingItemV2(ctx, "prv1", "st1", "approve").Execute()
		require.NoError(t, err)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agent-providers/prv1/staging/st1/approve", req.Path)
	})

	t.Run("ResolveAIAgentProviderStagingItemsV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusNoContent, "")
		body := NewAIAgentStagingBulkActionRequestV2([]string{"st1", "st2"})
		_, err := client.AgentProvidersV2API.ResolveAIAgentProviderStagingItemsV2(ctx, "prv1", "ignore").Body(*body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agent-providers/prv1/staging/actions/bulk/ignore", req.Path)
		requireJSONBody(t, req, "application/json", `{"ids":["st1","st2"]}`)
	})

	t.Run("API error is surfaced", func(t *testing.T) {
		client, _ := newCapturingTestClient(t, http.StatusNotFound, `{"errorCode":"E0000007","errorSummary":"Not found: Resource not found: prv1 (AIAgentProvider)"}`)
		httpRes, err := client.AgentProvidersV2API.StartAIAgentProviderImportV2(ctx, "prv1").Execute()
		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, httpRes.StatusCode)
	})
}

func TestAgentProvidersV2_ListEndpoints(t *testing.T) {
	runListEndpointTests(t, []listCase{
		{
			name: "ListAIAgentProvidersV2", path: "/workload-principals/api/v2/ai-agent-providers",
			item:  `{"id":"%ID%","sourceId":"src","sourceName":"Bedrock","sourceOrn":"orn:src","sourceType":"AWS_BEDROCK","status":"ACTIVE"}`,
			links: linksFlat, paginated: true, dataRequired: true,
			call: func(ctx context.Context, c *APIClient, after string) ([]string, string, *APIResponse, error) {
				r := c.AgentProvidersV2API.ListAIAgentProvidersV2(ctx)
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
			name: "ListAIAgentProviderSourcePrioritiesV2", path: "/workload-principals/api/v2/ai-agent-providers/priorities",
			item:  `{"id":"%ID%","priority":1,"providerId":"prv1","enabledPlatforms":["p1"]}`,
			links: linksFlat, paginated: true, dataRequired: true,
			call: func(ctx context.Context, c *APIClient, after string) ([]string, string, *APIResponse, error) {
				r := c.AgentProvidersV2API.ListAIAgentProviderSourcePrioritiesV2(ctx)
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
			name: "ListAIAgentProviderStagingV2", path: "/workload-principals/api/v2/ai-agent-providers/" + listTestParent + "/staging",
			item:  `{"id":"%ID%","type":"DUPLICATE","incomingAgent":{"id":"in-%ID%"},"existingAgent":{"id":"ex-%ID%"}}`,
			links: linksFlat, paginated: true, dataRequired: true,
			call: func(ctx context.Context, c *APIClient, after string) ([]string, string, *APIResponse, error) {
				r := c.AgentProvidersV2API.ListAIAgentProviderStagingV2(ctx, listTestParent)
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
			name: "ListAIAgentProviderStatsV2", path: "/workload-principals/api/v2/ai-agent-providers/stats",
			item:  `{"agentCount":3,"providerId":"%ID%","stagedAgentCount":1,"mappedAttributeCount":4}`,
			links: linksNone, dataRequired: true,
			call: func(ctx context.Context, c *APIClient, _ string) ([]string, string, *APIResponse, error) {
				resp, res, err := c.AgentProvidersV2API.ListAIAgentProviderStatsV2(ctx).Ids([]string{"prv1"}).Execute()
				if err != nil {
					return nil, "", res, err
				}
				var ids []string
				for _, d := range resp.GetData() {
					ids = append(ids, d.GetProviderId())
				}
				return ids, "", res, nil
			},
		},
		{
			name: "GetAIAgentProviderAttributesV2", path: "/workload-principals/api/v2/ai-agents/provider-attributes/bedrock",
			item:  `{"name":"%ID%","type":"string"}`,
			links: linksNone,
			call: func(ctx context.Context, c *APIClient, _ string) ([]string, string, *APIResponse, error) {
				resp, res, err := c.AgentProvidersV2API.GetAIAgentProviderAttributesV2(ctx, "bedrock").Execute()
				if err != nil {
					return nil, "", res, err
				}
				var ids []string
				for _, d := range resp.GetData() {
					ids = append(ids, d.GetName())
				}
				return ids, "", res, nil
			},
		},
	})
}
