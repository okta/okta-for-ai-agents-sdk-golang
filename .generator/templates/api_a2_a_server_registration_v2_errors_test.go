package okta4aa

import (
	"context"
	"testing"
)

// Error-path tests for A2AServerRegistrationV2API: every operation, for every error status it declares, must
// return a *GenericOpenAPIError carrying the decoded Error model. Operations that return a body
// are also checked against a malformed success response. See runErrorPathTests.

func TestA2AServerRegistrationV2_ErrorPaths(t *testing.T) {
	runErrorPathTests(t, []errorPathCase{
		{name: "AddA2AServerAuthorizationServerV2", codes: []int{400, 403, 404, 409, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.A2AServerRegistrationV2API.AddA2AServerAuthorizationServerV2(ctx, "a2aser1").Body(LinkResourceServerAuthorizationServerRequestV2{}).Execute()
			return res, err
		}},
		{name: "GetA2AServerAuthorizationServerV2", codes: []int{403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.A2AServerRegistrationV2API.GetA2AServerAuthorizationServerV2(ctx, "a2aser1", "author1").Execute()
			return res, err
		}},
		{name: "GetA2AServerV2", codes: []int{403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.A2AServerRegistrationV2API.GetA2AServerV2(ctx, "a2aser1").Execute()
			return res, err
		}},
		{name: "ListA2AServerAuthorizationServersV2", codes: []int{403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.A2AServerRegistrationV2API.ListA2AServerAuthorizationServersV2(ctx, "a2aser1").Execute()
			return res, err
		}},
		{name: "ListA2AServersV2", codes: []int{403, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.A2AServerRegistrationV2API.ListA2AServersV2(ctx).Execute()
			return res, err
		}},
		{name: "RemoveA2AServerAuthorizationServerV2", codes: []int{400, 403, 404, 429}, decodesBody: false, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			return c.A2AServerRegistrationV2API.RemoveA2AServerAuthorizationServerV2(ctx, "a2aser1", "author1").Execute()
		}},
	})
}
