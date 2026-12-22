package okta4aa

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests for the ApiServerRegistrationV2API operations the Terraform provider calls (create, read, update,
// delete and lifecycle). Each one sends the OpenAPI request example, answers with the response
// example, and checks the request line, path parameters, body encoding and response decoding.
// The provider's acceptance tests exercise the same operations against a live org.

func TestApiServerRegistrationV2_CRUD(t *testing.T) {
	ctx := context.Background()

	t.Run("ActivateApiServerV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"_embedded":{"counts":{"authorizationServers":2,"clientAuthSettings":5}},"created":"2025-01-29T10:00:00Z","id":"api8nUa7p0g4zrZbs2f4","lastUpdated":"2025-01-29T10:00:00Z","metadata":{"description":"Example API server","displayName":"Example API"},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:resource-servers:api:api8nUa7p0g4zrZbs2f4","resourceUrl":"https://api.example.com","status":"ACTIVE"}`)
		resp, httpRes, err := client.ApiServerRegistrationV2API.ActivateApiServerV2(ctx, "apiser1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/resource-servers/api/v2/api-servers/apiser1/lifecycle/activate", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"_embedded":{"counts":{"authorizationServers":2,"clientAuthSettings":5}},"created":"2025-01-29T10:00:00Z","id":"api8nUa7p0g4zrZbs2f4","lastUpdated":"2025-01-29T10:00:00Z","metadata":{"description":"Example API server","displayName":"Example API"},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:resource-servers:api:api8nUa7p0g4zrZbs2f4","resourceUrl":"https://api.example.com","status":"ACTIVE"}`, resp)
	})

	t.Run("AddApiServerAuthorizationServerV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusCreated, `{"authorizationServer":{"created":"2025-02-01T10:00:00Z","id":"easMa1nU2aL3p0g4zrZb","issuer":"https://auth.example.com","lastUpdated":"2025-02-01T10:00:00Z","metadata":{"authorizationEndpoint":"https://auth.example.com/oauth/authorize","grantTypesSupported":["authorization_code","refresh_token"],"registrationEndpoint":"https://auth.example.com/oauth/register","tokenEndpoint":"https://auth.example.com/oauth/token"},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:external-authorization-servers:easMa1nU2aL3p0g4zrZb","status":"ACTIVE","type":"MANUAL"},"created":"2025-03-04T09:12:00Z","lastUpdated":"2025-03-04T09:12:00Z"}`)
		var body LinkResourceServerAuthorizationServerRequestV2
		require.NoError(t, json.Unmarshal([]byte(`{"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:external-authorization-servers:easMa1nU2aL3p0g4zrZb"}`), &body))
		resp, httpRes, err := client.ApiServerRegistrationV2API.AddApiServerAuthorizationServerV2(ctx, "apiser1").Body(body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusCreated, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/resource-servers/api/v2/api-servers/apiser1/authorization-servers", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		requireJSONBody(t, req, "application/json", `{"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:external-authorization-servers:easMa1nU2aL3p0g4zrZb"}`)
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"authorizationServer":{"created":"2025-02-01T10:00:00Z","id":"easMa1nU2aL3p0g4zrZb","issuer":"https://auth.example.com","lastUpdated":"2025-02-01T10:00:00Z","metadata":{"authorizationEndpoint":"https://auth.example.com/oauth/authorize","grantTypesSupported":["authorization_code","refresh_token"],"registrationEndpoint":"https://auth.example.com/oauth/register","tokenEndpoint":"https://auth.example.com/oauth/token"},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:external-authorization-servers:easMa1nU2aL3p0g4zrZb","status":"ACTIVE","type":"MANUAL"},"created":"2025-03-04T09:12:00Z","lastUpdated":"2025-03-04T09:12:00Z"}`, resp)
	})

	t.Run("DeactivateApiServerV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"_embedded":{"counts":{"authorizationServers":0,"clientAuthSettings":0}},"created":"2025-01-30T08:15:00Z","id":"apiGh4dW2vYx9kLmPs7q","lastUpdated":"2025-01-30T08:20:00Z","metadata":{"description":"SendGrid email delivery API","displayName":"SendGrid API"},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:resource-servers:api:apiGh4dW2vYx9kLmPs7q","resourceUrl":"https://api.sendgrid.com","status":"INACTIVE"}`)
		resp, httpRes, err := client.ApiServerRegistrationV2API.DeactivateApiServerV2(ctx, "apiser1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/resource-servers/api/v2/api-servers/apiser1/lifecycle/deactivate", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"_embedded":{"counts":{"authorizationServers":0,"clientAuthSettings":0}},"created":"2025-01-30T08:15:00Z","id":"apiGh4dW2vYx9kLmPs7q","lastUpdated":"2025-01-30T08:20:00Z","metadata":{"description":"SendGrid email delivery API","displayName":"SendGrid API"},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:resource-servers:api:apiGh4dW2vYx9kLmPs7q","resourceUrl":"https://api.sendgrid.com","status":"INACTIVE"}`, resp)
	})

	t.Run("DeleteApiServerV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusNoContent, "")
		httpRes, err := client.ApiServerRegistrationV2API.DeleteApiServerV2(ctx, "apiser1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, httpRes.StatusCode)
		require.Equal(t, http.MethodDelete, req.Method)
		require.Equal(t, "/resource-servers/api/v2/api-servers/apiser1", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
	})

	t.Run("GetApiServerAuthorizationServerV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"authorizationServer":{"created":"2025-02-01T10:00:00Z","id":"easMa1nU2aL3p0g4zrZb","issuer":"https://auth.example.com","lastUpdated":"2025-02-01T10:00:00Z","metadata":{"authorizationEndpoint":"https://auth.example.com/oauth/authorize","grantTypesSupported":["authorization_code","refresh_token"],"registrationEndpoint":"https://auth.example.com/oauth/register","tokenEndpoint":"https://auth.example.com/oauth/token"},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:external-authorization-servers:easMa1nU2aL3p0g4zrZb","status":"ACTIVE","type":"MANUAL"},"created":"2025-03-04T09:12:00Z","lastUpdated":"2025-03-04T09:12:00Z"}`)
		resp, httpRes, err := client.ApiServerRegistrationV2API.GetApiServerAuthorizationServerV2(ctx, "apiser1", "author2").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/resource-servers/api/v2/api-servers/apiser1/authorization-servers/author2", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"authorizationServer":{"created":"2025-02-01T10:00:00Z","id":"easMa1nU2aL3p0g4zrZb","issuer":"https://auth.example.com","lastUpdated":"2025-02-01T10:00:00Z","metadata":{"authorizationEndpoint":"https://auth.example.com/oauth/authorize","grantTypesSupported":["authorization_code","refresh_token"],"registrationEndpoint":"https://auth.example.com/oauth/register","tokenEndpoint":"https://auth.example.com/oauth/token"},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:external-authorization-servers:easMa1nU2aL3p0g4zrZb","status":"ACTIVE","type":"MANUAL"},"created":"2025-03-04T09:12:00Z","lastUpdated":"2025-03-04T09:12:00Z"}`, resp)
	})

	t.Run("GetApiServerV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"_embedded":{"counts":{"authorizationServers":2,"clientAuthSettings":5}},"created":"2025-01-29T10:00:00Z","id":"api8nUa7p0g4zrZbs2f4","lastUpdated":"2025-01-29T10:00:00Z","metadata":{"description":"Example API server","displayName":"Example API"},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:resource-servers:api:api8nUa7p0g4zrZbs2f4","resourceUrl":"https://api.example.com","status":"ACTIVE"}`)
		resp, httpRes, err := client.ApiServerRegistrationV2API.GetApiServerV2(ctx, "apiser1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/resource-servers/api/v2/api-servers/apiser1", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"_embedded":{"counts":{"authorizationServers":2,"clientAuthSettings":5}},"created":"2025-01-29T10:00:00Z","id":"api8nUa7p0g4zrZbs2f4","lastUpdated":"2025-01-29T10:00:00Z","metadata":{"description":"Example API server","displayName":"Example API"},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:resource-servers:api:api8nUa7p0g4zrZbs2f4","resourceUrl":"https://api.example.com","status":"ACTIVE"}`, resp)
	})

	t.Run("RegisterApiServerV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusCreated, `{"_embedded":{"counts":{"authorizationServers":2,"clientAuthSettings":5}},"created":"2025-01-29T10:00:00Z","id":"api8nUa7p0g4zrZbs2f4","lastUpdated":"2025-01-29T10:00:00Z","metadata":{"description":"Example API server","displayName":"Example API"},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:resource-servers:api:api8nUa7p0g4zrZbs2f4","resourceUrl":"https://api.example.com","status":"ACTIVE"}`)
		var body CreateApiServerRequestV2
		require.NoError(t, json.Unmarshal([]byte(`{"metadata":{"description":"Example API server","displayName":"Example API"},"resourceUrl":"https://api.example.com"}`), &body))
		resp, httpRes, err := client.ApiServerRegistrationV2API.RegisterApiServerV2(ctx).Body(body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusCreated, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/resource-servers/api/v2/api-servers", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		requireJSONBody(t, req, "application/json", `{"metadata":{"description":"Example API server","displayName":"Example API"},"resourceUrl":"https://api.example.com"}`)
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"_embedded":{"counts":{"authorizationServers":2,"clientAuthSettings":5}},"created":"2025-01-29T10:00:00Z","id":"api8nUa7p0g4zrZbs2f4","lastUpdated":"2025-01-29T10:00:00Z","metadata":{"description":"Example API server","displayName":"Example API"},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:resource-servers:api:api8nUa7p0g4zrZbs2f4","resourceUrl":"https://api.example.com","status":"ACTIVE"}`, resp)
	})

	t.Run("RemoveApiServerAuthorizationServerV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusNoContent, "")
		httpRes, err := client.ApiServerRegistrationV2API.RemoveApiServerAuthorizationServerV2(ctx, "apiser1", "author2").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, httpRes.StatusCode)
		require.Equal(t, http.MethodDelete, req.Method)
		require.Equal(t, "/resource-servers/api/v2/api-servers/apiser1/authorization-servers/author2", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
	})

	t.Run("UpdateApiServerV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"_embedded":{"counts":{"authorizationServers":2,"clientAuthSettings":5}},"created":"2025-01-29T10:00:00Z","id":"api8nUa7p0g4zrZbs2f4","lastUpdated":"2025-01-29T10:00:00Z","metadata":{"description":"Example API server","displayName":"Example API"},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:resource-servers:api:api8nUa7p0g4zrZbs2f4","resourceUrl":"https://api.example.com","status":"ACTIVE"}`)
		var body PatchApiServerRequestV2
		require.NoError(t, json.Unmarshal([]byte(`{"metadata":{"description":"Updated description for Example API","displayName":"Example API (Updated)"}}`), &body))
		resp, httpRes, err := client.ApiServerRegistrationV2API.UpdateApiServerV2(ctx, "apiser1").Body(body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodPatch, req.Method)
		require.Equal(t, "/resource-servers/api/v2/api-servers/apiser1", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		requireJSONBody(t, req, "application/merge-patch+json", `{"metadata":{"description":"Updated description for Example API","displayName":"Example API (Updated)"}}`)
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"_embedded":{"counts":{"authorizationServers":2,"clientAuthSettings":5}},"created":"2025-01-29T10:00:00Z","id":"api8nUa7p0g4zrZbs2f4","lastUpdated":"2025-01-29T10:00:00Z","metadata":{"description":"Example API server","displayName":"Example API"},"orn":"orn:okta:directory:00o1gjjp4jsdR3Sww4x7:resource-servers:api:api8nUa7p0g4zrZbs2f4","resourceUrl":"https://api.example.com","status":"ACTIVE"}`, resp)
	})
}
