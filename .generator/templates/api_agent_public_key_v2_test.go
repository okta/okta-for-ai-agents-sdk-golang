package okta4aa

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests for AgentPublicKeyV2APIService operations, run against an httptest server.
// Shared fixtures and the List endpoint harness live in api_test_helpers_test.go.

func TestAgentPublicKeyV2_ProviderGaps(t *testing.T) {
	ctx := context.Background()

	t.Run("ListAgentClientSecretsV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"data":[]}`)
		resp, _, err := client.AgentPublicKeyV2API.ListAgentClientSecretsV2(ctx, "agent1").Links("true").Execute()
		require.NoError(t, err)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agents/agent1/credentials/secrets", req.Path)
		require.Equal(t, "true", req.Query.Get("links"))
		require.Empty(t, resp.GetData())
	})

	t.Run("ListAgentJwkV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"data":[]}`)
		resp, _, err := client.AgentPublicKeyV2API.ListAgentJwkV2(ctx, "agent1").Execute()
		require.NoError(t, err)
		require.Equal(t, "/workload-principals/api/v2/ai-agents/agent1/credentials/jwks", req.Path)
		require.Empty(t, resp.GetData())
	})
}

func TestAgentPublicKeyV2_ListEndpoints(t *testing.T) {
	runListEndpointTests(t, []listCase{
		{
			name: "ListAgentClientSecretsV2", path: "/workload-principals/api/v2/ai-agents/" + listTestParent + "/credentials/secrets",
			item:  `{"id":"%ID%","status":"ACTIVE","secret_hash":"hash-%ID%","created":"` + apiTestTimestamp + `"}`,
			links: linksSelfOnly, dataRequired: true,
			call: func(ctx context.Context, c *APIClient, _ string) ([]string, string, *APIResponse, error) {
				resp, res, err := c.AgentPublicKeyV2API.ListAgentClientSecretsV2(ctx, listTestParent).Execute()
				if err != nil {
					return nil, "", res, err
				}
				var ids []string
				for _, d := range resp.GetData() {
					ids = append(ids, d.GetId())
				}
				return ids, "", res, nil
			},
		},
		{
			name: "ListAgentJwkV2", path: "/workload-principals/api/v2/ai-agents/" + listTestParent + "/credentials/jwks",
			item:  `{"kty":"RSA","id":"%ID%","kid":"kid-%ID%","e":"AQAB","n":"modulus","alg":"RS256","use":"sig","status":"ACTIVE"}`,
			links: linksSelfOnly, dataRequired: true,
			call: func(ctx context.Context, c *APIClient, _ string) ([]string, string, *APIResponse, error) {
				resp, res, err := c.AgentPublicKeyV2API.ListAgentJwkV2(ctx, listTestParent).Execute()
				if err != nil {
					return nil, "", res, err
				}
				var ids []string
				for _, d := range resp.GetData() {
					if d.AgentJsonWebKeyRsaResponseV2 == nil {
						return nil, "", res, errors.New("expected RSA key variant")
					}
					ids = append(ids, d.AgentJsonWebKeyRsaResponseV2.GetId())
				}
				return ids, "", res, nil
			},
		},
	})
}
