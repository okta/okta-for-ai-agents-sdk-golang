package okta4aa

import (
	"context"
	"testing"
)

// Error-path tests for ResourceConnectionsV2API: every operation, for every error status it declares, must
// return a *GenericOpenAPIError carrying the decoded Error model. Operations that return a body
// are also checked against a malformed success response. See runErrorPathTests.

func TestResourceConnectionsV2_ErrorPaths(t *testing.T) {
	runErrorPathTests(t, []errorPathCase{
		{name: "ActivateResourceConnectionV2", codes: []int{400, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.ResourceConnectionsV2API.ActivateResourceConnectionV2(ctx, "connec1").Execute()
			return res, err
		}},
		{name: "CreateResourceConnectionV2", codes: []int{400, 403, 404, 409, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.ResourceConnectionsV2API.CreateResourceConnectionV2(ctx).Body(validResourceConnectionBody()).Execute()
			return res, err
		}},
		{name: "DeactivateResourceConnectionV2", codes: []int{403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.ResourceConnectionsV2API.DeactivateResourceConnectionV2(ctx, "connec1").Execute()
			return res, err
		}},
		{name: "DeleteResourceConnectionV2", codes: []int{403, 404, 409, 429}, decodesBody: false, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			return c.ResourceConnectionsV2API.DeleteResourceConnectionV2(ctx, "connec1").Execute()
		}},
		{name: "GetResourceConnectionV2", codes: []int{403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.ResourceConnectionsV2API.GetResourceConnectionV2(ctx, "connec1").Execute()
			return res, err
		}},
		{name: "ListPotentialConnectionsV2", codes: []int{400, 403, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.ResourceConnectionsV2API.ListPotentialConnectionsV2(ctx).Execute()
			return res, err
		}},
		{name: "ListResourceConnectionsV2", codes: []int{400, 403, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.ResourceConnectionsV2API.ListResourceConnectionsV2(ctx).Execute()
			return res, err
		}},
		{name: "UpdateResourceConnectionV2", codes: []int{400, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.ResourceConnectionsV2API.UpdateResourceConnectionV2(ctx, "connec1").Body(ResourceConnectionPatchV2{}).Execute()
			return res, err
		}},
	})
}
