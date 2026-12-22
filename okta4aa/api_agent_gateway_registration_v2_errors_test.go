package okta4aa

import (
	"context"
	"testing"
)

// Error-path tests for AgentGatewayRegistrationV2API: every operation, for every error status it declares, must
// return a *GenericOpenAPIError carrying the decoded Error model. Operations that return a body
// are also checked against a malformed success response. See runErrorPathTests.

func TestAgentGatewayRegistrationV2_ErrorPaths(t *testing.T) {
	runErrorPathTests(t, []errorPathCase{
		{name: "ActivateAgentGatewayV2", codes: []int{400, 403, 404, 409, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentGatewayRegistrationV2API.ActivateAgentGatewayV2(ctx, "agentg1").Execute()
			return res, err
		}},
		{name: "CreateAgentGatewayV2", codes: []int{400, 403, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentGatewayRegistrationV2API.CreateAgentGatewayV2(ctx).Body(CreateAgentGatewayV2Request{}).Execute()
			return res, err
		}},
		{name: "DeactivateAgentGatewayV2", codes: []int{400, 403, 404, 409, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentGatewayRegistrationV2API.DeactivateAgentGatewayV2(ctx, "agentg1").Execute()
			return res, err
		}},
		{name: "DeleteAgentGatewayV2", codes: []int{400, 403, 404, 409, 429}, decodesBody: false, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			return c.AgentGatewayRegistrationV2API.DeleteAgentGatewayV2(ctx, "agentg1").Execute()
		}},
		{name: "GetAgentGatewayV2", codes: []int{403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentGatewayRegistrationV2API.GetAgentGatewayV2(ctx, "agentg1").Execute()
			return res, err
		}},
		{name: "ListAgentGatewaysV2", codes: []int{403, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentGatewayRegistrationV2API.ListAgentGatewaysV2(ctx).Execute()
			return res, err
		}},
		{name: "UpdateAgentGatewayV2", codes: []int{400, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentGatewayRegistrationV2API.UpdateAgentGatewayV2(ctx, "agentg1").Body(PatchAgentGatewayV2Request{}).Execute()
			return res, err
		}},
	})
}
