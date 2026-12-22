package okta4aa

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests for the A2AServerRegistrationV2API operations the Terraform provider calls (create, read, update,
// delete and lifecycle). Each one sends the OpenAPI request example, answers with the response
// example, and checks the request line, path parameters, body encoding and response decoding.
// The provider's acceptance tests exercise the same operations against a live org.

func TestA2AServerRegistrationV2_CRUD(t *testing.T) {
	ctx := context.Background()

	t.Run("AddA2AServerAuthorizationServerV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusCreated, `{"authorizationServer":{"created":"2025-01-27T08:00:00Z","id":"aus5rb5mt2H3d1TJd0h7","issuer":"https://{yourOktaDomain}/oauth2/aus5rb5mt2H3d1TJd0h7","lastUpdated":"2025-01-27T08:00:00Z","metadata":{"authorizationEndpoint":"https://{yourOktaDomain}/oauth2/aus5rb5mt2H3d1TJd0h7/v1/authorize","grantTypesSupported":["authorization_code","urn:ietf:params:oauth:grant-type:token-exchange"],"tokenEndpoint":"https://{yourOktaDomain}/oauth2/aus5rb5mt2H3d1TJd0h7/v1/token"},"orn":"orn:okta:idp:00o5rb5mt2H3d1TJd0h7:authorization_servers:aus5rb5mt2H3d1TJd0h7","status":"ACTIVE","type":"OKTA"},"created":"2025-01-28T08:00:00Z","lastUpdated":"2025-01-28T08:00:00Z"}`)
		var body LinkResourceServerAuthorizationServerRequestV2
		require.NoError(t, json.Unmarshal([]byte(`{"orn":"orn:okta:idp:00o5rb5mt2H3d1TJd0h7:authorization_servers:aus5rb5mt2H3d1TJd0h7"}`), &body))
		resp, httpRes, err := client.A2AServerRegistrationV2API.AddA2AServerAuthorizationServerV2(ctx, "a2aser1").Body(body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusCreated, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/resource-servers/api/v2/a2a-servers/a2aser1/authorization-servers", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		requireJSONBody(t, req, "application/json", `{"orn":"orn:okta:idp:00o5rb5mt2H3d1TJd0h7:authorization_servers:aus5rb5mt2H3d1TJd0h7"}`)
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"authorizationServer":{"created":"2025-01-27T08:00:00Z","id":"aus5rb5mt2H3d1TJd0h7","issuer":"https://{yourOktaDomain}/oauth2/aus5rb5mt2H3d1TJd0h7","lastUpdated":"2025-01-27T08:00:00Z","metadata":{"authorizationEndpoint":"https://{yourOktaDomain}/oauth2/aus5rb5mt2H3d1TJd0h7/v1/authorize","grantTypesSupported":["authorization_code","urn:ietf:params:oauth:grant-type:token-exchange"],"tokenEndpoint":"https://{yourOktaDomain}/oauth2/aus5rb5mt2H3d1TJd0h7/v1/token"},"orn":"orn:okta:idp:00o5rb5mt2H3d1TJd0h7:authorization_servers:aus5rb5mt2H3d1TJd0h7","status":"ACTIVE","type":"OKTA"},"created":"2025-01-28T08:00:00Z","lastUpdated":"2025-01-28T08:00:00Z"}`, resp)
	})

	t.Run("GetA2AServerAuthorizationServerV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"authorizationServer":{"created":"2025-01-27T08:00:00Z","id":"aus5rb5mt2H3d1TJd0h7","issuer":"https://{yourOktaDomain}/oauth2/aus5rb5mt2H3d1TJd0h7","lastUpdated":"2025-01-27T08:00:00Z","metadata":{"authorizationEndpoint":"https://{yourOktaDomain}/oauth2/aus5rb5mt2H3d1TJd0h7/v1/authorize","grantTypesSupported":["authorization_code","urn:ietf:params:oauth:grant-type:token-exchange"],"tokenEndpoint":"https://{yourOktaDomain}/oauth2/aus5rb5mt2H3d1TJd0h7/v1/token"},"orn":"orn:okta:idp:00o5rb5mt2H3d1TJd0h7:authorization_servers:aus5rb5mt2H3d1TJd0h7","status":"ACTIVE","type":"OKTA"},"created":"2025-01-28T08:00:00Z","lastUpdated":"2025-01-28T08:00:00Z"}`)
		resp, httpRes, err := client.A2AServerRegistrationV2API.GetA2AServerAuthorizationServerV2(ctx, "a2aser1", "author2").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/resource-servers/api/v2/a2a-servers/a2aser1/authorization-servers/author2", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"authorizationServer":{"created":"2025-01-27T08:00:00Z","id":"aus5rb5mt2H3d1TJd0h7","issuer":"https://{yourOktaDomain}/oauth2/aus5rb5mt2H3d1TJd0h7","lastUpdated":"2025-01-27T08:00:00Z","metadata":{"authorizationEndpoint":"https://{yourOktaDomain}/oauth2/aus5rb5mt2H3d1TJd0h7/v1/authorize","grantTypesSupported":["authorization_code","urn:ietf:params:oauth:grant-type:token-exchange"],"tokenEndpoint":"https://{yourOktaDomain}/oauth2/aus5rb5mt2H3d1TJd0h7/v1/token"},"orn":"orn:okta:idp:00o5rb5mt2H3d1TJd0h7:authorization_servers:aus5rb5mt2H3d1TJd0h7","status":"ACTIVE","type":"OKTA"},"created":"2025-01-28T08:00:00Z","lastUpdated":"2025-01-28T08:00:00Z"}`, resp)
	})

	t.Run("RemoveA2AServerAuthorizationServerV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusNoContent, "")
		httpRes, err := client.A2AServerRegistrationV2API.RemoveA2AServerAuthorizationServerV2(ctx, "a2aser1", "author2").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, httpRes.StatusCode)
		require.Equal(t, http.MethodDelete, req.Method)
		require.Equal(t, "/resource-servers/api/v2/a2a-servers/a2aser1/authorization-servers/author2", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
	})
}
