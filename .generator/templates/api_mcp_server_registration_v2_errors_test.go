package okta4aa

import (
	"context"
	"testing"
)

// Error-path tests for MCPServerRegistrationV2API: every operation, for every error status it declares, must
// return a *GenericOpenAPIError carrying the decoded Error model. Operations that return a body
// are also checked against a malformed success response. See runErrorPathTests.

func TestMCPServerRegistrationV2_ErrorPaths(t *testing.T) {
	runErrorPathTests(t, []errorPathCase{
		{name: "ActivateMCPServerV2", codes: []int{400, 403, 404, 409, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.MCPServerRegistrationV2API.ActivateMCPServerV2(ctx, "mcpser1").Execute()
			return res, err
		}},
		{name: "AddMCPServerAuthorizationServerV2", codes: []int{400, 403, 404, 409, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.MCPServerRegistrationV2API.AddMCPServerAuthorizationServerV2(ctx, "mcpser1").Body(LinkMCPServerAuthorizationServerRequestV2{}).Execute()
			return res, err
		}},
		{name: "DeactivateMCPServerV2", codes: []int{400, 403, 404, 409, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.MCPServerRegistrationV2API.DeactivateMCPServerV2(ctx, "mcpser1").Execute()
			return res, err
		}},
		{name: "DeleteMCPServerV2", codes: []int{400, 403, 404, 409, 429}, decodesBody: false, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			return c.MCPServerRegistrationV2API.DeleteMCPServerV2(ctx, "mcpser1").Execute()
		}},
		{name: "GetMCPServerAuthorizationServerV2", codes: []int{403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.MCPServerRegistrationV2API.GetMCPServerAuthorizationServerV2(ctx, "mcpser1", "author1").Execute()
			return res, err
		}},
		{name: "GetMCPServerDiscoveryV2", codes: []int{403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.MCPServerRegistrationV2API.GetMCPServerDiscoveryV2(ctx, "mcpser1", "discov1").Execute()
			return res, err
		}},
		{name: "GetMCPServerToolV2", codes: []int{403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.MCPServerRegistrationV2API.GetMCPServerToolV2(ctx, "mcpser1", "toolid1").Execute()
			return res, err
		}},
		{name: "GetMCPServerV2", codes: []int{400, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.MCPServerRegistrationV2API.GetMCPServerV2(ctx, "mcpser1").Execute()
			return res, err
		}},
		{name: "ListMCPServerAuthorizationServersV2", codes: []int{403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.MCPServerRegistrationV2API.ListMCPServerAuthorizationServersV2(ctx, "mcpser1").Execute()
			return res, err
		}},
		{name: "ListMCPServerDiscoveriesV2", codes: []int{403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.MCPServerRegistrationV2API.ListMCPServerDiscoveriesV2(ctx, "mcpser1").Execute()
			return res, err
		}},
		{name: "ListMCPServerToolsV2", codes: []int{403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.MCPServerRegistrationV2API.ListMCPServerToolsV2(ctx, "mcpser1").Search("x").Execute()
			return res, err
		}},
		{name: "ListMCPServersV2", codes: []int{403, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.MCPServerRegistrationV2API.ListMCPServersV2(ctx).Execute()
			return res, err
		}},
		{name: "RegisterMCPServerV2", codes: []int{400, 403, 409, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.MCPServerRegistrationV2API.RegisterMCPServerV2(ctx).Body(mustDecode[RegisterMCPServerRequestV2](`{"resourceUrl":"https://api.example.com/mcp","metadata":{"displayName":"Example MCP","description":"Example Model Context Protocol Server"}}`)).Execute()
			return res, err
		}},
		{name: "RemoveMCPServerAuthorizationServerV2", codes: []int{400, 403, 404, 429}, decodesBody: false, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			return c.MCPServerRegistrationV2API.RemoveMCPServerAuthorizationServerV2(ctx, "mcpser1", "author1").Execute()
		}},
		{name: "StartMCPServerDiscoveryV2", codes: []int{400, 403, 404, 409, 429}, decodesBody: false, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			return c.MCPServerRegistrationV2API.StartMCPServerDiscoveryV2(ctx, "mcpser1").DiscoverMCPServerRequestV2(*NewDiscoverMCPServerRequestV2(MCPServerDiscoveryCredentialClientAuthInputV2AsMCPServerDiscoveryCredentialInputV2(NewMCPServerDiscoveryCredentialClientAuthInputV2("CLIENT_AUTH", "orn:cas1")))).Execute()
		}},
		{name: "UpdateMCPServerAuthorizationServerV2", codes: []int{400, 403, 404, 409, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.MCPServerRegistrationV2API.UpdateMCPServerAuthorizationServerV2(ctx, "mcpser1", "author1").Body(PatchMCPServerAuthorizationServerRequestV2{}).Execute()
			return res, err
		}},
		{name: "UpdateMCPServerV2", codes: []int{400, 403, 404, 409, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.MCPServerRegistrationV2API.UpdateMCPServerV2(ctx, "mcpser1").Body(PatchMCPServerRequestV2{}).Execute()
			return res, err
		}},
	})
}
