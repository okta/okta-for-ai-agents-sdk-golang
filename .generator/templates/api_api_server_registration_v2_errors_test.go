package okta4aa

import (
	"context"
	"testing"
)

// Error-path tests for ApiServerRegistrationV2API: every operation, for every error status it declares, must
// return a *GenericOpenAPIError carrying the decoded Error model. Operations that return a body
// are also checked against a malformed success response. See runErrorPathTests.

func TestApiServerRegistrationV2_ErrorPaths(t *testing.T) {
	runErrorPathTests(t, []errorPathCase{
		{name: "ActivateApiServerV2", codes: []int{400, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.ApiServerRegistrationV2API.ActivateApiServerV2(ctx, "apiser1").Execute()
			return res, err
		}},
		{name: "AddApiServerAuthorizationServerV2", codes: []int{400, 403, 404, 409, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.ApiServerRegistrationV2API.AddApiServerAuthorizationServerV2(ctx, "apiser1").Body(LinkResourceServerAuthorizationServerRequestV2{}).Execute()
			return res, err
		}},
		{name: "DeactivateApiServerV2", codes: []int{400, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.ApiServerRegistrationV2API.DeactivateApiServerV2(ctx, "apiser1").Execute()
			return res, err
		}},
		{name: "DeleteApiServerV2", codes: []int{400, 403, 404, 429}, decodesBody: false, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			return c.ApiServerRegistrationV2API.DeleteApiServerV2(ctx, "apiser1").Execute()
		}},
		{name: "GetApiServerAuthorizationServerV2", codes: []int{403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.ApiServerRegistrationV2API.GetApiServerAuthorizationServerV2(ctx, "apiser1", "author1").Execute()
			return res, err
		}},
		{name: "GetApiServerV2", codes: []int{400, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.ApiServerRegistrationV2API.GetApiServerV2(ctx, "apiser1").Execute()
			return res, err
		}},
		{name: "ListApiServerAuthorizationServersV2", codes: []int{403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.ApiServerRegistrationV2API.ListApiServerAuthorizationServersV2(ctx, "apiser1").Execute()
			return res, err
		}},
		{name: "ListApiServersV2", codes: []int{403, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.ApiServerRegistrationV2API.ListApiServersV2(ctx).Execute()
			return res, err
		}},
		{name: "RegisterApiServerV2", codes: []int{400, 403, 409, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.ApiServerRegistrationV2API.RegisterApiServerV2(ctx).Body(CreateApiServerRequestV2{}).Execute()
			return res, err
		}},
		{name: "RemoveApiServerAuthorizationServerV2", codes: []int{400, 403, 404, 429}, decodesBody: false, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			return c.ApiServerRegistrationV2API.RemoveApiServerAuthorizationServerV2(ctx, "apiser1", "author1").Execute()
		}},
		{name: "UpdateApiServerV2", codes: []int{400, 403, 404, 409, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.ApiServerRegistrationV2API.UpdateApiServerV2(ctx, "apiser1").Execute()
			return res, err
		}},
	})
}
