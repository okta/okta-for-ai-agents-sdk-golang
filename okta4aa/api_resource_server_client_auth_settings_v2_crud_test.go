package okta4aa

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests for the ResourceServerClientAuthSettingsV2API operations the Terraform provider calls (create, read, update,
// delete and lifecycle). Each one sends the OpenAPI request example, answers with the response
// example, and checks the request line, path parameters, body encoding and response decoding.
// The provider's acceptance tests exercise the same operations against a live org.

func TestResourceServerClientAuthSettingsV2_CRUD(t *testing.T) {
	ctx := context.Background()

	t.Run("CreateClientAuthSettingsV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusCreated, `{"created":"2024-01-29T10:30:00.000Z","id":"con1a2b3c4d5e6f7g8h9","lastUpdated":"2024-01-29T10:35:00.000Z","oauthClientConfiguration":{"clientCredentials":{"clientId":"0oa1gjh63g214q0Hq0g4","credentialType":"CLIENT_SECRET"},"grantTypes":["authorization_code"],"registrationMethod":"STATIC"},"protocol":"OAUTH2","purposes":["STS"],"resourceOrn":"orn:okta:idp:00o3qcb4dpD5lnDql0g7:apps:workday:0oa3qcb4dpD5lVyql0g7"}`)
		var body ClientAuthSettingsCreatableV2
		require.NoError(t, json.Unmarshal([]byte(`{"oauthClientConfiguration":{"clientCredentials":{"clientId":"0oa1gjh63g214q0Hq0g4","clientSecret":"very-secret-string-that-will-not-be-returned-in-responses","credentialType":"CLIENT_SECRET"},"grantTypes":["authorization_code"],"scopes":["api:read","api:write"]},"protocol":"OAUTH2","purposes":["STS"],"resourceOrn":"orn:okta:idp:00o3qcb4dpD5lnDql0g7:apps:workday:0oa3qcc5apD5lVyql0g7"}`), &body))
		resp, httpRes, err := client.ResourceServerClientAuthSettingsV2API.CreateClientAuthSettingsV2(ctx).ClientAuthSettingsCreatableV2(body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusCreated, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/resource-servers/api/v2/client-auth-settings", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		requireJSONBody(t, req, "application/json", `{"oauthClientConfiguration":{"clientCredentials":{"clientId":"0oa1gjh63g214q0Hq0g4","clientSecret":"very-secret-string-that-will-not-be-returned-in-responses","credentialType":"CLIENT_SECRET"},"grantTypes":["authorization_code"],"scopes":["api:read","api:write"]},"protocol":"OAUTH2","purposes":["STS"],"resourceOrn":"orn:okta:idp:00o3qcb4dpD5lnDql0g7:apps:workday:0oa3qcc5apD5lVyql0g7"}`)
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"created":"2024-01-29T10:30:00.000Z","id":"con1a2b3c4d5e6f7g8h9","lastUpdated":"2024-01-29T10:35:00.000Z","oauthClientConfiguration":{"clientCredentials":{"clientId":"0oa1gjh63g214q0Hq0g4","credentialType":"CLIENT_SECRET"},"grantTypes":["authorization_code"],"registrationMethod":"STATIC"},"protocol":"OAUTH2","purposes":["STS"],"resourceOrn":"orn:okta:idp:00o3qcb4dpD5lnDql0g7:apps:workday:0oa3qcb4dpD5lVyql0g7"}`, resp)
	})

	t.Run("DeleteClientAuthSettingsV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusNoContent, "")
		httpRes, err := client.ResourceServerClientAuthSettingsV2API.DeleteClientAuthSettingsV2(ctx, "client1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, httpRes.StatusCode)
		require.Equal(t, http.MethodDelete, req.Method)
		require.Equal(t, "/resource-servers/api/v2/client-auth-settings/client1", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
	})

	t.Run("GetClientAuthSettingsV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"created":"2024-01-29T10:30:00.000Z","id":"con1a2b3c4d5e6f7g8h9","lastUpdated":"2024-01-29T10:35:00.000Z","oauthClientConfiguration":{"clientCredentials":{"clientId":"0oa1gjh63g214q0Hq0g4","credentialType":"CLIENT_SECRET"},"grantTypes":["authorization_code"],"registrationMethod":"STATIC"},"protocol":"OAUTH2","purposes":["STS"],"resourceOrn":"orn:okta:idp:00o3qcb4dpD5lnDql0g7:apps:workday:0oa3qcb4dpD5lVyql0g7"}`)
		resp, httpRes, err := client.ResourceServerClientAuthSettingsV2API.GetClientAuthSettingsV2(ctx, "client1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/resource-servers/api/v2/client-auth-settings/client1", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"created":"2024-01-29T10:30:00.000Z","id":"con1a2b3c4d5e6f7g8h9","lastUpdated":"2024-01-29T10:35:00.000Z","oauthClientConfiguration":{"clientCredentials":{"clientId":"0oa1gjh63g214q0Hq0g4","credentialType":"CLIENT_SECRET"},"grantTypes":["authorization_code"],"registrationMethod":"STATIC"},"protocol":"OAUTH2","purposes":["STS"],"resourceOrn":"orn:okta:idp:00o3qcb4dpD5lnDql0g7:apps:workday:0oa3qcb4dpD5lVyql0g7"}`, resp)
	})

	t.Run("UpdateClientAuthSettingsV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"created":"2024-01-29T10:30:00.000Z","id":"con1a2b3c4d5e6f7g8h9","lastUpdated":"2024-01-29T10:35:00.000Z","oauthClientConfiguration":{"clientCredentials":{"clientId":"0oa1gjh63g214q0Hq0g4","credentialType":"CLIENT_SECRET"},"grantTypes":["authorization_code"],"registrationMethod":"STATIC"},"protocol":"OAUTH2","purposes":["STS"],"resourceOrn":"orn:okta:idp:00o3qcb4dpD5lnDql0g7:apps:workday:0oa3qcb4dpD5lVyql0g7"}`)
		var body ClientAuthSettingsPatchableV2
		require.NoError(t, json.Unmarshal([]byte(`{"name":"Updated Server Connection"}`), &body))
		resp, httpRes, err := client.ResourceServerClientAuthSettingsV2API.UpdateClientAuthSettingsV2(ctx, "client1").ClientAuthSettingsPatchableV2(body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodPatch, req.Method)
		require.Equal(t, "/resource-servers/api/v2/client-auth-settings/client1", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		requireJSONBody(t, req, "application/merge-patch+json", `{"name":"Updated Server Connection"}`)
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"created":"2024-01-29T10:30:00.000Z","id":"con1a2b3c4d5e6f7g8h9","lastUpdated":"2024-01-29T10:35:00.000Z","oauthClientConfiguration":{"clientCredentials":{"clientId":"0oa1gjh63g214q0Hq0g4","credentialType":"CLIENT_SECRET"},"grantTypes":["authorization_code"],"registrationMethod":"STATIC"},"protocol":"OAUTH2","purposes":["STS"],"resourceOrn":"orn:okta:idp:00o3qcb4dpD5lnDql0g7:apps:workday:0oa3qcb4dpD5lVyql0g7"}`, resp)
	})
}
