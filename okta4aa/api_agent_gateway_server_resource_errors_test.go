package okta4aa

import (
	"context"
	"testing"
)

// Error-path tests for AgentGatewayServerResourceAPI: every operation, for every error status it declares, must
// return a *GenericOpenAPIError carrying the decoded Error model. Operations that return a body
// are also checked against a malformed success response. See runErrorPathTests.

func TestAgentGatewayServerResource_ErrorPaths(t *testing.T) {
	runErrorPathTests(t, []errorPathCase{
		{name: "GetAgentGatewayAuthorizationServer", codes: []int{403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentGatewayServerResourceAPI.GetAgentGatewayAuthorizationServer(ctx, "agentg1", "author1").Execute()
			return res, err
		}},
		{name: "GetAgentGatewayServerResource", codes: []int{403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentGatewayServerResourceAPI.GetAgentGatewayServerResource(ctx, "agentg1").Execute()
			return res, err
		}},
		{name: "GetAgentGatewayTool", codes: []int{403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentGatewayServerResourceAPI.GetAgentGatewayTool(ctx, "agentg1", "toolid1").Execute()
			return res, err
		}},
		{name: "ListAgentGatewayAuthorizationServers", codes: []int{403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentGatewayServerResourceAPI.ListAgentGatewayAuthorizationServers(ctx, "agentg1").Execute()
			return res, err
		}},
		{name: "ListAgentGatewayTools", codes: []int{403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentGatewayServerResourceAPI.ListAgentGatewayTools(ctx, "agentg1").Execute()
			return res, err
		}},
		{name: "ListAgentGateways", codes: []int{403, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentGatewayServerResourceAPI.ListAgentGateways(ctx).Execute()
			return res, err
		}},
	})
}
