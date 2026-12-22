package okta4aa

import (
	"context"
	"testing"
)

// Error-path tests for ResourceServerClientAuthSettingsV2API: every operation, for every error status it declares, must
// return a *GenericOpenAPIError carrying the decoded Error model. Operations that return a body
// are also checked against a malformed success response. See runErrorPathTests.

func TestResourceServerClientAuthSettingsV2_ErrorPaths(t *testing.T) {
	runErrorPathTests(t, []errorPathCase{
		{name: "CreateClientAuthSettingsV2", codes: []int{400, 403, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.ResourceServerClientAuthSettingsV2API.CreateClientAuthSettingsV2(ctx).ClientAuthSettingsCreatableV2(ClientAuthSettingsCreatableV2{}).Execute()
			return res, err
		}},
		{name: "DeleteClientAuthSettingsV2", codes: []int{403, 404, 429}, decodesBody: false, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			return c.ResourceServerClientAuthSettingsV2API.DeleteClientAuthSettingsV2(ctx, "client1").Execute()
		}},
		{name: "GetClientAuthSettingsV2", codes: []int{403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.ResourceServerClientAuthSettingsV2API.GetClientAuthSettingsV2(ctx, "client1").Execute()
			return res, err
		}},
		{name: "ListClientAuthSettingsV2", codes: []int{403, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.ResourceServerClientAuthSettingsV2API.ListClientAuthSettingsV2(ctx).Execute()
			return res, err
		}},
		{name: "UpdateClientAuthSettingsV2", codes: []int{400, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.ResourceServerClientAuthSettingsV2API.UpdateClientAuthSettingsV2(ctx, "client1").ClientAuthSettingsPatchableV2(ClientAuthSettingsPatchableV2{}).Execute()
			return res, err
		}},
	})
}
