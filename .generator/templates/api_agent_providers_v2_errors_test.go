package okta4aa

import (
	"context"
	"testing"
)

// Error-path tests for AgentProvidersV2API: every operation, for every error status it declares, must
// return a *GenericOpenAPIError carrying the decoded Error model. Operations that return a body
// are also checked against a malformed success response. See runErrorPathTests.

func TestAgentProvidersV2_ErrorPaths(t *testing.T) {
	runErrorPathTests(t, []errorPathCase{
		{name: "ActivateAIAgentProviderV2", codes: []int{400, 403, 429}, decodesBody: false, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			return c.AgentProvidersV2API.ActivateAIAgentProviderV2(ctx, "provid1").Execute()
		}},
		{name: "CreateAIAgentProviderV2", codes: []int{400, 403, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentProvidersV2API.CreateAIAgentProviderV2(ctx).Body(CreateAIAgentProviderRequestV2{}).Execute()
			return res, err
		}},
		{name: "DeactivateAIAgentProviderV2", codes: []int{400, 403, 429}, decodesBody: false, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			return c.AgentProvidersV2API.DeactivateAIAgentProviderV2(ctx, "provid1").Execute()
		}},
		{name: "DeleteAIAgentProviderV2", codes: []int{400, 403, 404, 429}, decodesBody: false, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			return c.AgentProvidersV2API.DeleteAIAgentProviderV2(ctx, "provid1").Execute()
		}},
		{name: "GetAIAgentProviderAttributesV2", codes: []int{403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentProvidersV2API.GetAIAgentProviderAttributesV2(ctx, "provid1").Execute()
			return res, err
		}},
		{name: "GetAIAgentProviderProfileMappingV2", codes: []int{403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentProvidersV2API.GetAIAgentProviderProfileMappingV2(ctx, "provid1").Execute()
			return res, err
		}},
		{name: "GetAIAgentProviderStagingReviewV2", codes: []int{400, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentProvidersV2API.GetAIAgentProviderStagingReviewV2(ctx, "provid1", "id1").Execute()
			return res, err
		}},
		{name: "GetAIAgentProviderStagingStatsV2", codes: []int{403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentProvidersV2API.GetAIAgentProviderStagingStatsV2(ctx, "provid1").Execute()
			return res, err
		}},
		{name: "GetAIAgentProviderStagingV2", codes: []int{400, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentProvidersV2API.GetAIAgentProviderStagingV2(ctx, "provid1", "id1").Execute()
			return res, err
		}},
		{name: "GetAIAgentProviderV2", codes: []int{400, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentProvidersV2API.GetAIAgentProviderV2(ctx, "provid1").Execute()
			return res, err
		}},
		{name: "ListAIAgentProviderSourcePrioritiesV2", codes: []int{400, 403, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentProvidersV2API.ListAIAgentProviderSourcePrioritiesV2(ctx).Execute()
			return res, err
		}},
		{name: "ListAIAgentProviderStagingV2", codes: []int{400, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentProvidersV2API.ListAIAgentProviderStagingV2(ctx, "provid1").Execute()
			return res, err
		}},
		{name: "ListAIAgentProviderStatsV2", codes: []int{400, 403, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentProvidersV2API.ListAIAgentProviderStatsV2(ctx).Ids([]string{"x"}).Execute()
			return res, err
		}},
		{name: "ListAIAgentProvidersV2", codes: []int{400, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentProvidersV2API.ListAIAgentProvidersV2(ctx).Execute()
			return res, err
		}},
		{name: "ReplaceAIAgentProviderProfileMappingV2", codes: []int{400, 403, 404, 429}, decodesBody: false, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			return c.AgentProvidersV2API.ReplaceAIAgentProviderProfileMappingV2(ctx, "provid1").Body(AIAgentProviderProfileMappingV2{}).Execute()
		}},
		{name: "ReplaceAIAgentProviderSourcePrioritiesV2", codes: []int{400, 403, 429}, decodesBody: false, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			return c.AgentProvidersV2API.ReplaceAIAgentProviderSourcePrioritiesV2(ctx).Body(ReplaceAIAgentProviderSourcePrioritiesRequestV2{}).Execute()
		}},
		{name: "ReplaceAIAgentProviderV2", codes: []int{400, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentProvidersV2API.ReplaceAIAgentProviderV2(ctx, "provid1").Body(ReplaceAIAgentProviderRequestV2{}).Execute()
			return res, err
		}},
		{name: "ResolveAIAgentProviderStagingItemV2", codes: []int{400, 403, 404, 429}, decodesBody: false, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			return c.AgentProvidersV2API.ResolveAIAgentProviderStagingItemV2(ctx, "provid1", "id1", "action1").Execute()
		}},
		{name: "ResolveAIAgentProviderStagingItemsV2", codes: []int{400, 403, 404, 429}, decodesBody: false, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			return c.AgentProvidersV2API.ResolveAIAgentProviderStagingItemsV2(ctx, "provid1", "action1").Body(AIAgentStagingBulkActionRequestV2{}).Execute()
		}},
		{name: "StartAIAgentProviderImportV2", codes: []int{400, 403, 429}, decodesBody: false, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			return c.AgentProvidersV2API.StartAIAgentProviderImportV2(ctx, "provid1").Execute()
		}},
		{name: "UpdateAIAgentProviderV2", codes: []int{400, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentProvidersV2API.UpdateAIAgentProviderV2(ctx, "provid1").Body(UpdateAIAgentProviderRequestV2{}).Execute()
			return res, err
		}},
		{name: "ValidateAIAgentProviderV2", codes: []int{400, 403, 429}, decodesBody: false, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			return c.AgentProvidersV2API.ValidateAIAgentProviderV2(ctx).Body(ValidateAIAgentProviderRequestV2{}).Execute()
		}},
	})
}
