package okta4aa

import (
	"context"
	"testing"
)

// Error-path tests for ResourceServerOperationsAPI: every operation, for every error status it declares, must
// return a *GenericOpenAPIError carrying the decoded Error model. Operations that return a body
// are also checked against a malformed success response. See runErrorPathTests.

func TestResourceServerOperations_ErrorPaths(t *testing.T) {
	runErrorPathTests(t, []errorPathCase{
		{name: "GetResourceServerOperation", codes: []int{400, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.ResourceServerOperationsAPI.GetResourceServerOperation(ctx, "operat1").Execute()
			return res, err
		}},
		{name: "ListResourceServerOperations", codes: []int{400, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.ResourceServerOperationsAPI.ListResourceServerOperations(ctx).Execute()
			return res, err
		}},
	})
}
