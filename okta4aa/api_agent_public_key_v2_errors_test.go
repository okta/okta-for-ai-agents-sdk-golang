package okta4aa

import (
	"context"
	"testing"
)

// Error-path tests for AgentPublicKeyV2API: every operation, for every error status it declares, must
// return a *GenericOpenAPIError carrying the decoded Error model. Operations that return a body
// are also checked against a malformed success response. See runErrorPathTests.

func TestAgentPublicKeyV2_ErrorPaths(t *testing.T) {
	runErrorPathTests(t, []errorPathCase{
		{name: "ActivateAgentClientSecretV2", codes: []int{401, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentPublicKeyV2API.ActivateAgentClientSecretV2(ctx, "agenti1", "secret1").Execute()
			return res, err
		}},
		{name: "ActivateAgentJsonWebKeyV2", codes: []int{401, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentPublicKeyV2API.ActivateAgentJsonWebKeyV2(ctx, "agenti1", "keyid1").Execute()
			return res, err
		}},
		{name: "AddAgentJwkV2", codes: []int{400, 401, 403, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentPublicKeyV2API.AddAgentJwkV2(ctx, "agenti1").AgentJsonSigningKeyRequestV2(mustDecode[AgentJsonSigningKeyRequestV2](`{"kid":"ASHJHGasa782333-Sla3x3POBiIxDreBCdZuFs5B","kty":"RSA","alg":"RS256","use":"sig","e":"AQAB","n":"AJncrzOrouIUCSMlRL0HU.....Kuine49_CEVR4GPn=","status":"ACTIVE"}`)).Execute()
			return res, err
		}},
		{name: "CreateAgentClientSecretV2", codes: []int{400, 401, 403, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentPublicKeyV2API.CreateAgentClientSecretV2(ctx, "agenti1").Execute()
			return res, err
		}},
		{name: "DeactivateAgentClientSecretV2", codes: []int{400, 401, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentPublicKeyV2API.DeactivateAgentClientSecretV2(ctx, "agenti1", "secret1").Execute()
			return res, err
		}},
		{name: "DeactivateAgentJsonWebKeyV2", codes: []int{400, 401, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentPublicKeyV2API.DeactivateAgentJsonWebKeyV2(ctx, "agenti1", "keyid1").Execute()
			return res, err
		}},
		{name: "DeleteAgentClientSecretV2", codes: []int{400, 401, 403, 404, 429}, decodesBody: false, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			return c.AgentPublicKeyV2API.DeleteAgentClientSecretV2(ctx, "agenti1", "secret1").Execute()
		}},
		{name: "DeleteAgentJwkV2", codes: []int{400, 401, 403, 404, 429}, decodesBody: false, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			return c.AgentPublicKeyV2API.DeleteAgentJwkV2(ctx, "agenti1", "keyid1").Execute()
		}},
		{name: "GetAgentClientSecretV2", codes: []int{401, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentPublicKeyV2API.GetAgentClientSecretV2(ctx, "agenti1", "secret1").Execute()
			return res, err
		}},
		{name: "GetAgentJwkV2", codes: []int{401, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentPublicKeyV2API.GetAgentJwkV2(ctx, "agenti1", "keyid1").Execute()
			return res, err
		}},
		{name: "GetAgentJwksUriV2", codes: []int{401, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentPublicKeyV2API.GetAgentJwksUriV2(ctx, "agenti1").Execute()
			return res, err
		}},
		{name: "GetAgentPublicKeyModeV2", codes: []int{401, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentPublicKeyV2API.GetAgentPublicKeyModeV2(ctx, "agenti1").Execute()
			return res, err
		}},
		{name: "ListAgentClientSecretsV2", codes: []int{401, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentPublicKeyV2API.ListAgentClientSecretsV2(ctx, "agenti1").Execute()
			return res, err
		}},
		{name: "ListAgentJwkV2", codes: []int{401, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentPublicKeyV2API.ListAgentJwkV2(ctx, "agenti1").Execute()
			return res, err
		}},
		{name: "SetAgentJwksUriV2", codes: []int{400, 401, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentPublicKeyV2API.SetAgentJwksUriV2(ctx, "agenti1").AgentJwksUriRequestV2(AgentJwksUriRequestV2{}).Execute()
			return res, err
		}},
		{name: "SetAgentPublicKeyModeV2", codes: []int{400, 401, 403, 404, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentPublicKeyV2API.SetAgentPublicKeyModeV2(ctx, "agenti1").AgentPublicKeyModeRequestV2(AgentPublicKeyModeRequestV2{}).Execute()
			return res, err
		}},
	})
}
