package okta4aa

import (
	"context"
	"testing"
)

// Error-path tests for DelegationLinksV2API: every operation, for every error status it declares, must
// return a *GenericOpenAPIError carrying the decoded Error model. Operations that return a body
// are also checked against a malformed success response. See runErrorPathTests.

func TestDelegationLinksV2_ErrorPaths(t *testing.T) {
	runErrorPathTests(t, []errorPathCase{
		{name: "CreateDelegationLinkV2", codes: []int{400, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.DelegationLinksV2API.CreateDelegationLinkV2(ctx).DelegationLinkCreatableV2(mustDecode[DelegationLinkCreatableV2](`{"from":{"type":"OKTA_AUTHORIZATION_SERVER","clientOrn":"orn:okta:idp:00o11edPwGqbUrsDm0g4:apps:oidc_client:0oafxqCAJWWGELFTYASJ","tokenType":"ACCESS_TOKEN"},"to":{"resourceOrn":"orn:okta:directory:00o4p0z0f8s5rNkEJ8g6:workload-principals:ai-agents:wlp25spbxqmZzyS4f0h8"}}`)).Execute()
			return res, err
		}},
		{name: "DeleteDelegationLinkV2", codes: []int{400, 403, 404, 429}, decodesBody: false, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			return c.DelegationLinksV2API.DeleteDelegationLinkV2(ctx, "delega1").Execute()
		}},
		{name: "GetDelegationLinkV2", codes: []int{400, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.DelegationLinksV2API.GetDelegationLinkV2(ctx, "delega1").Execute()
			return res, err
		}},
		{name: "ListDelegationLinksV2", codes: []int{403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.DelegationLinksV2API.ListDelegationLinksV2(ctx).Filter("x").Execute()
			return res, err
		}},
	})
}
