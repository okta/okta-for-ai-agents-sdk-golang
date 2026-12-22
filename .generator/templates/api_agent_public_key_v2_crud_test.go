package okta4aa

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests for the AgentPublicKeyV2API operations the Terraform provider calls (create, read, update,
// delete and lifecycle). Each one sends the OpenAPI request example, answers with the response
// example, and checks the request line, path parameters, body encoding and response decoding.
// The provider's acceptance tests exercise the same operations against a live org.

func TestAgentPublicKeyV2_CRUD(t *testing.T) {
	ctx := context.Background()

	t.Run("ActivateAgentClientSecretV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"_links":{"activate":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/secrets/ocs2f50kZB0cITmYU0g4/lifecycle/activate","deactivate":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/secrets/ocs2f50kZB0cITmYU0g4/lifecycle/deactivate","delete":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/secrets/ocs2f50kZB0cITmYU0g4"},"client_secret":"DRUFXGF9XbLn......a3x3POBiIxDreBCdZuFs5B","created":"2023-04-06T21:32:33.000Z","id":"ocs2f50kZB0cITmYU0g4","lastUpdated":"2023-04-06T21:32:33.000Z","secret_hash":"0WOOvBSzV9clc4Nr7Rbaug","status":"ACTIVE"}`)
		resp, httpRes, err := client.AgentPublicKeyV2API.ActivateAgentClientSecretV2(ctx, "agenti1", "secret2").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agents/agenti1/credentials/secrets/secret2/lifecycle/activate", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"_links":{"activate":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/secrets/ocs2f50kZB0cITmYU0g4/lifecycle/activate","deactivate":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/secrets/ocs2f50kZB0cITmYU0g4/lifecycle/deactivate","delete":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/secrets/ocs2f50kZB0cITmYU0g4"},"client_secret":"DRUFXGF9XbLn......a3x3POBiIxDreBCdZuFs5B","created":"2023-04-06T21:32:33.000Z","id":"ocs2f50kZB0cITmYU0g4","lastUpdated":"2023-04-06T21:32:33.000Z","secret_hash":"0WOOvBSzV9clc4Nr7Rbaug","status":"ACTIVE"}`, resp)
	})

	t.Run("ActivateAgentJsonWebKeyV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"_links":{"activate":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/jwks/pks2f50kZB0cITmYU0g4/lifecycle/activate","deactivate":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/jwks/pks2f50kZB0cITmYU0g4/lifecycle/deactivate","delete":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/jwks/pks2f50kZB0cITmYU0g4"},"alg":"RS256","created":"2023-04-06T21:32:33.000Z","e":"AQAB","id":"pks2f50kZB0cITmYU0g4","kid":"ASHJHGasa782333-Sla3x3POBiIxDreBCdZuFs5B","kty":"RSA","lastUpdated":"2023-04-06T21:32:33.000Z","n":"AJncrzOrouIUCSMlRL0HU.....Kuine49_CEVR4GPn=","status":"ACTIVE","use":"sig"}`)
		resp, httpRes, err := client.AgentPublicKeyV2API.ActivateAgentJsonWebKeyV2(ctx, "agenti1", "keyid2").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agents/agenti1/credentials/jwks/keyid2/lifecycle/activate", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"_links":{"activate":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/jwks/pks2f50kZB0cITmYU0g4/lifecycle/activate","deactivate":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/jwks/pks2f50kZB0cITmYU0g4/lifecycle/deactivate","delete":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/jwks/pks2f50kZB0cITmYU0g4"},"alg":"RS256","created":"2023-04-06T21:32:33.000Z","e":"AQAB","id":"pks2f50kZB0cITmYU0g4","kid":"ASHJHGasa782333-Sla3x3POBiIxDreBCdZuFs5B","kty":"RSA","lastUpdated":"2023-04-06T21:32:33.000Z","n":"AJncrzOrouIUCSMlRL0HU.....Kuine49_CEVR4GPn=","status":"ACTIVE","use":"sig"}`, resp)
	})

	t.Run("AddAgentJwkV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusCreated, `{"_links":{"activate":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/jwks/pks2f50kZB0cITmYU0g4/lifecycle/activate","deactivate":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/jwks/pks2f50kZB0cITmYU0g4/lifecycle/deactivate","delete":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/jwks/pks2f50kZB0cITmYU0g4"},"alg":"RS256","created":"2023-04-06T21:32:33.000Z","e":"AQAB","id":"pks2f50kZB0cITmYU0g4","kid":"ASHJHGasa782333-Sla3x3POBiIxDreBCdZuFs5B","kty":"RSA","lastUpdated":"2023-04-06T21:32:33.000Z","n":"AJncrzOrouIUCSMlRL0HU.....Kuine49_CEVR4GPn=","status":"ACTIVE","use":"sig"}`)
		var body AgentJsonSigningKeyRequestV2
		require.NoError(t, json.Unmarshal([]byte(`{"alg":"RS256","e":"AQAB","kid":"ASHJHGasa782333-Sla3x3POBiIxDreBCdZuFs5B","kty":"RSA","n":"AJncrzOrouIUCSMlRL0HU.....Kuine49_CEVR4GPn=","status":"ACTIVE","use":"sig"}`), &body))
		resp, httpRes, err := client.AgentPublicKeyV2API.AddAgentJwkV2(ctx, "agenti1").AgentJsonSigningKeyRequestV2(body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusCreated, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agents/agenti1/credentials/jwks", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		requireJSONBody(t, req, "application/json", `{"alg":"RS256","e":"AQAB","kid":"ASHJHGasa782333-Sla3x3POBiIxDreBCdZuFs5B","kty":"RSA","n":"AJncrzOrouIUCSMlRL0HU.....Kuine49_CEVR4GPn=","status":"ACTIVE","use":"sig"}`)
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"_links":{"activate":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/jwks/pks2f50kZB0cITmYU0g4/lifecycle/activate","deactivate":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/jwks/pks2f50kZB0cITmYU0g4/lifecycle/deactivate","delete":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/jwks/pks2f50kZB0cITmYU0g4"},"alg":"RS256","created":"2023-04-06T21:32:33.000Z","e":"AQAB","id":"pks2f50kZB0cITmYU0g4","kid":"ASHJHGasa782333-Sla3x3POBiIxDreBCdZuFs5B","kty":"RSA","lastUpdated":"2023-04-06T21:32:33.000Z","n":"AJncrzOrouIUCSMlRL0HU.....Kuine49_CEVR4GPn=","status":"ACTIVE","use":"sig"}`, resp)
	})

	t.Run("CreateAgentClientSecretV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusCreated, `{"_links":{"activate":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/secrets/ocs2f50kZB0cITmYU0g4/lifecycle/activate","deactivate":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/secrets/ocs2f50kZB0cITmYU0g4/lifecycle/deactivate","delete":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/secrets/ocs2f50kZB0cITmYU0g4"},"client_secret":"DRUFXGF9XbLn......a3x3POBiIxDreBCdZuFs5B","created":"2023-04-06T21:32:33.000Z","id":"ocs2f50kZB0cITmYU0g4","lastUpdated":"2023-04-06T21:32:33.000Z","secret_hash":"FpCwXwSjTRQNtEI11I00-g","status":"ACTIVE"}`)
		var body AgentClientSecretRequestBodyV2
		require.NoError(t, json.Unmarshal([]byte(`{}`), &body))
		resp, httpRes, err := client.AgentPublicKeyV2API.CreateAgentClientSecretV2(ctx, "agenti1").AgentClientSecretRequestBodyV2(body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusCreated, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agents/agenti1/credentials/secrets", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		requireJSONBody(t, req, "application/json", `{}`)
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"_links":{"activate":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/secrets/ocs2f50kZB0cITmYU0g4/lifecycle/activate","deactivate":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/secrets/ocs2f50kZB0cITmYU0g4/lifecycle/deactivate","delete":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/secrets/ocs2f50kZB0cITmYU0g4"},"client_secret":"DRUFXGF9XbLn......a3x3POBiIxDreBCdZuFs5B","created":"2023-04-06T21:32:33.000Z","id":"ocs2f50kZB0cITmYU0g4","lastUpdated":"2023-04-06T21:32:33.000Z","secret_hash":"FpCwXwSjTRQNtEI11I00-g","status":"ACTIVE"}`, resp)
	})

	t.Run("DeactivateAgentClientSecretV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"_links":{"activate":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/secrets/ocs2f4zrZbs8nUa7p0g4/lifecycle/activate","deactivate":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/secrets/ocs2f4zrZbs8nUa7p0g4/lifecycle/deactivate","delete":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/secrets/ocs2f4zrZbs8nUa7p0g4"},"client_secret":"DRUFXGF9XbLn......a3x3POBiIxDreBCdZuFs5B","created":"2023-02-21T20:08:24.000Z","id":"ocs2f4zrZbs8nUa7p0g4","lastUpdated":"2023-02-21T20:08:24.000Z","secret_hash":"yk4SVx4sUWVJVbHt6M-UPA","status":"INACTIVE"}`)
		resp, httpRes, err := client.AgentPublicKeyV2API.DeactivateAgentClientSecretV2(ctx, "agenti1", "secret2").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agents/agenti1/credentials/secrets/secret2/lifecycle/deactivate", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"_links":{"activate":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/secrets/ocs2f4zrZbs8nUa7p0g4/lifecycle/activate","deactivate":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/secrets/ocs2f4zrZbs8nUa7p0g4/lifecycle/deactivate","delete":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/secrets/ocs2f4zrZbs8nUa7p0g4"},"client_secret":"DRUFXGF9XbLn......a3x3POBiIxDreBCdZuFs5B","created":"2023-02-21T20:08:24.000Z","id":"ocs2f4zrZbs8nUa7p0g4","lastUpdated":"2023-02-21T20:08:24.000Z","secret_hash":"yk4SVx4sUWVJVbHt6M-UPA","status":"INACTIVE"}`, resp)
	})

	t.Run("DeactivateAgentJsonWebKeyV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"_links":{"activate":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/jwks/pks2f50kZB0cITmYU0g4/lifecycle/activate","deactivate":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/jwks/pks2f50kZB0cITmYU0g4/lifecycle/deactivate","delete":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/jwks/pks2f50kZB0cITmYU0g4"},"alg":"RS256","created":"2023-04-06T21:32:33.000Z","e":"AQAB","id":"pks2f50kZB0cITmYU0g4","kid":"ASHJHGasa782333-Sla3x3POBiIxDreBCdZuFs5B","kty":"RSA","lastUpdated":"2023-04-06T21:32:33.000Z","n":"AJncrzOrouIUCSMlRL0HU.....Kuine49_CEVR4GPn=","status":"INACTIVE","use":"sig"}`)
		resp, httpRes, err := client.AgentPublicKeyV2API.DeactivateAgentJsonWebKeyV2(ctx, "agenti1", "keyid2").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agents/agenti1/credentials/jwks/keyid2/lifecycle/deactivate", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"_links":{"activate":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/jwks/pks2f50kZB0cITmYU0g4/lifecycle/activate","deactivate":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/jwks/pks2f50kZB0cITmYU0g4/lifecycle/deactivate","delete":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/{agentId}/credentials/jwks/pks2f50kZB0cITmYU0g4"},"alg":"RS256","created":"2023-04-06T21:32:33.000Z","e":"AQAB","id":"pks2f50kZB0cITmYU0g4","kid":"ASHJHGasa782333-Sla3x3POBiIxDreBCdZuFs5B","kty":"RSA","lastUpdated":"2023-04-06T21:32:33.000Z","n":"AJncrzOrouIUCSMlRL0HU.....Kuine49_CEVR4GPn=","status":"INACTIVE","use":"sig"}`, resp)
	})

	t.Run("DeleteAgentClientSecretV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusNoContent, "")
		httpRes, err := client.AgentPublicKeyV2API.DeleteAgentClientSecretV2(ctx, "agenti1", "secret2").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, httpRes.StatusCode)
		require.Equal(t, http.MethodDelete, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agents/agenti1/credentials/secrets/secret2", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
	})

	t.Run("DeleteAgentJwkV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusNoContent, "")
		httpRes, err := client.AgentPublicKeyV2API.DeleteAgentJwkV2(ctx, "agenti1", "keyid2").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, httpRes.StatusCode)
		require.Equal(t, http.MethodDelete, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agents/agenti1/credentials/jwks/keyid2", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
	})

	t.Run("GetAgentClientSecretV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"client_secret":"DRUFXGF9XbLn......a3x3POBiIxDreBCdZuFs5B","created":"2023-04-06T21:32:33.000Z","id":"ocs2f50kZB0cITmYU0g4","lastUpdated":"2023-04-06T21:32:33.000Z","secret_hash":"FpCwXwSjTRQNtEI11I00-g","status":"ACTIVE"}`)
		resp, httpRes, err := client.AgentPublicKeyV2API.GetAgentClientSecretV2(ctx, "agenti1", "secret2").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agents/agenti1/credentials/secrets/secret2", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"client_secret":"DRUFXGF9XbLn......a3x3POBiIxDreBCdZuFs5B","created":"2023-04-06T21:32:33.000Z","id":"ocs2f50kZB0cITmYU0g4","lastUpdated":"2023-04-06T21:32:33.000Z","secret_hash":"FpCwXwSjTRQNtEI11I00-g","status":"ACTIVE"}`, resp)
	})

	t.Run("GetAgentJwkV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"alg":"RS256","created":"2023-04-06T21:32:33.000Z","e":"AQAB","id":"pks2f50kZB0cITmYU0g4","kid":"ASHJHGasa782333-Sla3x3POBiIxDreBCdZuFs5B","kty":"RSA","lastUpdated":"2023-04-06T21:32:33.000Z","n":"AJncrzOrouIUCSMlRL0HU.....Kuine49_CEVR4GPn=","status":"ACTIVE","use":"sig"}`)
		resp, httpRes, err := client.AgentPublicKeyV2API.GetAgentJwkV2(ctx, "agenti1", "keyid2").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agents/agenti1/credentials/jwks/keyid2", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"alg":"RS256","created":"2023-04-06T21:32:33.000Z","e":"AQAB","id":"pks2f50kZB0cITmYU0g4","kid":"ASHJHGasa782333-Sla3x3POBiIxDreBCdZuFs5B","kty":"RSA","lastUpdated":"2023-04-06T21:32:33.000Z","n":"AJncrzOrouIUCSMlRL0HU.....Kuine49_CEVR4GPn=","status":"ACTIVE","use":"sig"}`, resp)
	})

	t.Run("GetAgentJwksUriV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"jwks_uri":"https://agent.example.com/.well-known/jwks.json"}`)
		resp, httpRes, err := client.AgentPublicKeyV2API.GetAgentJwksUriV2(ctx, "agenti1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agents/agenti1/credentials/jwks-uri", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"jwks_uri":"https://agent.example.com/.well-known/jwks.json"}`, resp)
	})

	t.Run("GetAgentPublicKeyModeV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"mode":"JWKS_URI"}`)
		resp, httpRes, err := client.AgentPublicKeyV2API.GetAgentPublicKeyModeV2(ctx, "agenti1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agents/agenti1/credentials/public-key-mode", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"mode":"JWKS_URI"}`, resp)
	})

	t.Run("SetAgentJwksUriV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"jwks_uri":"https://agent.example.com/.well-known/jwks.json"}`)
		var body AgentJwksUriRequestV2
		require.NoError(t, json.Unmarshal([]byte(`{"jwks_uri":"https://agent.example.com/.well-known/jwks.json"}`), &body))
		resp, httpRes, err := client.AgentPublicKeyV2API.SetAgentJwksUriV2(ctx, "agenti1").AgentJwksUriRequestV2(body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodPut, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agents/agenti1/credentials/jwks-uri", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		requireJSONBody(t, req, "application/json", `{"jwks_uri":"https://agent.example.com/.well-known/jwks.json"}`)
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"jwks_uri":"https://agent.example.com/.well-known/jwks.json"}`, resp)
	})

	t.Run("SetAgentPublicKeyModeV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"mode":"JWKS_URI"}`)
		var body AgentPublicKeyModeRequestV2
		require.NoError(t, json.Unmarshal([]byte(`{"mode":"JWKS_URI"}`), &body))
		resp, httpRes, err := client.AgentPublicKeyV2API.SetAgentPublicKeyModeV2(ctx, "agenti1").AgentPublicKeyModeRequestV2(body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodPut, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agents/agenti1/credentials/public-key-mode", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		requireJSONBody(t, req, "application/json", `{"mode":"JWKS_URI"}`)
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"mode":"JWKS_URI"}`, resp)
	})
}
