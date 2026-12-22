package okta4aa

import (
	"context"
	"testing"
)

// Error-path tests for AgentRegistrationV2API: every operation, for every error status it declares, must
// return a *GenericOpenAPIError carrying the decoded Error model. Operations that return a body
// are also checked against a malformed success response. See runErrorPathTests.

func TestAgentRegistrationV2_ErrorPaths(t *testing.T) {
	runErrorPathTests(t, []errorPathCase{
		{name: "ActivateAIAgentV2", codes: []int{400, 403, 404, 429}, decodesBody: false, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			return c.AgentRegistrationV2API.ActivateAIAgentV2(ctx, "agenti1").Execute()
		}},
		{name: "DeactivateAIAgentV2", codes: []int{400, 403, 404, 429}, decodesBody: false, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			return c.AgentRegistrationV2API.DeactivateAIAgentV2(ctx, "agenti1").Execute()
		}},
		{name: "DeleteAIAgentV2", codes: []int{400, 403, 404, 429}, decodesBody: false, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			return c.AgentRegistrationV2API.DeleteAIAgentV2(ctx, "agenti1").Execute()
		}},
		{name: "GetAIAgentV2", codes: []int{400, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentRegistrationV2API.GetAIAgentV2(ctx, "agenti1").Execute()
			return res, err
		}},
		{name: "ListAIAgentsV2", codes: []int{403, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentRegistrationV2API.ListAIAgentsV2(ctx).Execute()
			return res, err
		}},
		{name: "RegisterAIAgentV2", codes: []int{400, 403, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentRegistrationV2API.RegisterAIAgentV2(ctx).Body(CreateAIAgentRequestV2{}).Execute()
			return res, err
		}},
		{name: "ReplaceAIAgentV2", codes: []int{400, 403, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentRegistrationV2API.ReplaceAIAgentV2(ctx, "agenti1").Body(UpdateAIAgentRequestV2{}).Execute()
			return res, err
		}},
		{name: "UpdateAIAgentV2", codes: []int{400, 403, 404, 409, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentRegistrationV2API.UpdateAIAgentV2(ctx, "agenti1").Body(PatchAIAgentRequestV2{}).Execute()
			return res, err
		}},
	})
}
