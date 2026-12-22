package okta4aa

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests for the ResourceConnectionsV2API operations the Terraform provider calls (create, read, update,
// delete and lifecycle). Each one sends the OpenAPI request example, answers with the response
// example, and checks the request line, path parameters, body encoding and response decoding.
// The provider's acceptance tests exercise the same operations against a live org.

func TestResourceConnectionsV2_CRUD(t *testing.T) {
	ctx := context.Background()

	t.Run("ActivateResourceConnectionV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"actor":{"displayName":"Sales AI Agent","wlpId":"wlpkhjm0jnDp8RrUu0g4","wlpType":"AI_AGENT"},"authorizationServer":{"issuerUrl":"https://auth.example.com","orn":"orn:okta:directory:00o1n8sbwArJ7OQRw406:external-authorization-servers:eas8nUa7p0g4zrZbs2f4"},"id":"rcn1a2b3c4d5e6f7g8h9","orn":"orn:okta:idp:00o1n8sbwArJ7OQRw406:connections:rcn1a2b3c4d5e6f7g8h9","protocol":{"clientIdAtResource":"client_abc123","protocolType":"IDENTITY_ASSERTION","scopeCondition":"INCLUDE_ONLY","scopes":["repo.read","repo.write"]},"resource":{"appInstance":{"_links":{"web":"https://example-admin.okta.com/admin/app/github/instance/0oa1gjh63g214q0Hq0g4"},"displayName":"GitHub","logo":"https://example.com/img/logos/github.png","orn":"orn:okta:idp:00o1n8sbwArJ7OQRw406:apps:github:0oa1gjh63g214q0Hq0g4"},"displayName":"GitHub API","orn":"orn:okta:directory:00o1n8sbwArJ7OQRw406:resource-servers:api:api8nUa7p0g4zrZbs2f4","resourceType":"API_SERVER"},"resourceIdentifier":"https://api.example.com/mcp","status":"ACTIVE"}`)
		resp, httpRes, err := client.ResourceConnectionsV2API.ActivateResourceConnectionV2(ctx, "connec1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/resource-connections/api/v2/connections/connec1/lifecycle/activate", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"actor":{"displayName":"Sales AI Agent","wlpId":"wlpkhjm0jnDp8RrUu0g4","wlpType":"AI_AGENT"},"authorizationServer":{"issuerUrl":"https://auth.example.com","orn":"orn:okta:directory:00o1n8sbwArJ7OQRw406:external-authorization-servers:eas8nUa7p0g4zrZbs2f4"},"id":"rcn1a2b3c4d5e6f7g8h9","orn":"orn:okta:idp:00o1n8sbwArJ7OQRw406:connections:rcn1a2b3c4d5e6f7g8h9","protocol":{"clientIdAtResource":"client_abc123","protocolType":"IDENTITY_ASSERTION","scopeCondition":"INCLUDE_ONLY","scopes":["repo.read","repo.write"]},"resource":{"appInstance":{"_links":{"web":"https://example-admin.okta.com/admin/app/github/instance/0oa1gjh63g214q0Hq0g4"},"displayName":"GitHub","logo":"https://example.com/img/logos/github.png","orn":"orn:okta:idp:00o1n8sbwArJ7OQRw406:apps:github:0oa1gjh63g214q0Hq0g4"},"displayName":"GitHub API","orn":"orn:okta:directory:00o1n8sbwArJ7OQRw406:resource-servers:api:api8nUa7p0g4zrZbs2f4","resourceType":"API_SERVER"},"resourceIdentifier":"https://api.example.com/mcp","status":"ACTIVE"}`, resp)
	})

	t.Run("CreateResourceConnectionV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusCreated, `{"actor":{"displayName":"Sales AI Agent","wlpId":"wlpkhjm0jnDp8RrUu0g4","wlpType":"AI_AGENT"},"authorizationServer":{"issuerUrl":"https://auth.example.com","orn":"orn:okta:directory:00o1n8sbwArJ7OQRw406:external-authorization-servers:eas8nUa7p0g4zrZbs2f4"},"id":"rcn1a2b3c4d5e6f7g8h9","orn":"orn:okta:idp:00o1n8sbwArJ7OQRw406:connections:rcn1a2b3c4d5e6f7g8h9","protocol":{"clientIdAtResource":"client_abc123","protocolType":"IDENTITY_ASSERTION","scopeCondition":"INCLUDE_ONLY","scopes":["repo.read","repo.write"]},"resource":{"appInstance":{"_links":{"web":"https://example-admin.okta.com/admin/app/github/instance/0oa1gjh63g214q0Hq0g4"},"displayName":"GitHub","logo":"https://example.com/img/logos/github.png","orn":"orn:okta:idp:00o1n8sbwArJ7OQRw406:apps:github:0oa1gjh63g214q0Hq0g4"},"displayName":"GitHub API","orn":"orn:okta:directory:00o1n8sbwArJ7OQRw406:resource-servers:api:api8nUa7p0g4zrZbs2f4","resourceType":"API_SERVER"},"resourceIdentifier":"https://api.example.com/mcp","status":"ACTIVE"}`)
		// The spec declares the response model (ResourceConnectionV2) as the request body. It marks
		// id, orn and status as required, which only exist once the connection is created, so the
		// spec's own request example can't be decoded into it. Build the body with setters instead,
		// as the Terraform provider does: unset read-only fields are left out of the request.
		protocol := NewResourceConnectionIdentityAssertionProtocolV2(RESOURCECONNECTIONIDENTITYASSERTIONPROTOCOLTYPEV2_IDENTITY_ASSERTION)
		protocol.SetClientIdAtResource("client_abc123")
		protocol.SetScopeCondition(SCOPECONDITION_INCLUDE_ONLY)
		protocol.SetScopes([]string{"repo.read", "repo.write"})
		body := NewResourceConnectionV2WithDefaults()
		body.SetActor(*NewResourceConnectionActorV2("wlpkhjm0jnDp8RrUu0g4"))
		body.SetAuthorizationServer(*NewResourceConnectionAuthorizationServerV2("orn:okta:directory:00o1n8sbwArJ7OQRw406:external-authorization-servers:eas8nUa7p0g4zrZbs2f4"))
		body.SetProtocol(ResourceConnectionIdentityAssertionProtocolV2AsResourceConnectionProtocolV2(protocol))
		body.SetResource(ResourceConnectionApiServerResourceV2AsResourceConnectionResourceV2(NewResourceConnectionApiServerResourceV2(
			"orn:okta:directory:00o1n8sbwArJ7OQRw406:resource-servers:api:api8nUa7p0g4zrZbs2f4", RESOURCECONNECTIONAPISERVERRESOURCETYPEV2_API_SERVER)))
		body.SetResourceIdentifier("https://api.example.com/mcp")
		resp, httpRes, err := client.ResourceConnectionsV2API.CreateResourceConnectionV2(ctx).Body(*body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusCreated, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/resource-connections/api/v2/connections", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		requireJSONBody(t, req, "application/json", `{"actor":{"wlpId":"wlpkhjm0jnDp8RrUu0g4"},"authorizationServer":{"orn":"orn:okta:directory:00o1n8sbwArJ7OQRw406:external-authorization-servers:eas8nUa7p0g4zrZbs2f4"},"protocol":{"clientIdAtResource":"client_abc123","protocolType":"IDENTITY_ASSERTION","scopeCondition":"INCLUDE_ONLY","scopes":["repo.read","repo.write"]},"resource":{"orn":"orn:okta:directory:00o1n8sbwArJ7OQRw406:resource-servers:api:api8nUa7p0g4zrZbs2f4","resourceType":"API_SERVER"},"resourceIdentifier":"https://api.example.com/mcp"}`)
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"actor":{"displayName":"Sales AI Agent","wlpId":"wlpkhjm0jnDp8RrUu0g4","wlpType":"AI_AGENT"},"authorizationServer":{"issuerUrl":"https://auth.example.com","orn":"orn:okta:directory:00o1n8sbwArJ7OQRw406:external-authorization-servers:eas8nUa7p0g4zrZbs2f4"},"id":"rcn1a2b3c4d5e6f7g8h9","orn":"orn:okta:idp:00o1n8sbwArJ7OQRw406:connections:rcn1a2b3c4d5e6f7g8h9","protocol":{"clientIdAtResource":"client_abc123","protocolType":"IDENTITY_ASSERTION","scopeCondition":"INCLUDE_ONLY","scopes":["repo.read","repo.write"]},"resource":{"appInstance":{"_links":{"web":"https://example-admin.okta.com/admin/app/github/instance/0oa1gjh63g214q0Hq0g4"},"displayName":"GitHub","logo":"https://example.com/img/logos/github.png","orn":"orn:okta:idp:00o1n8sbwArJ7OQRw406:apps:github:0oa1gjh63g214q0Hq0g4"},"displayName":"GitHub API","orn":"orn:okta:directory:00o1n8sbwArJ7OQRw406:resource-servers:api:api8nUa7p0g4zrZbs2f4","resourceType":"API_SERVER"},"resourceIdentifier":"https://api.example.com/mcp","status":"ACTIVE"}`, resp)
	})

	t.Run("DeactivateResourceConnectionV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"actor":{"displayName":"Sales AI Agent","wlpId":"wlpkhjm0jnDp8RrUu0g4","wlpType":"AI_AGENT"},"id":"rcn6f7g8h9i0j1k2l3m4","orn":"orn:okta:idp:00o1n8sbwArJ7OQRw406:connections:rcn6f7g8h9i0j1k2l3m4","protocol":{"protocolType":"STS"},"resource":{"_links":{"web":"https://example.pam.okta.com/t/example-team/secrets/resource_groups/7a1c2e4b-3f5d-4e6a-9b8c-0d1e2f3a4b5c/projects/1b2c3d4e-5f6a-4b7c-8d9e-0f1a2b3c4d5e/secret/d2642f68-df50-4ba8-a898-6c0f82f89d8a"},"description":"Production DB credentials","displayName":"DB Password","orn":"orn:okta:pam:00o1n8sbwArJ7OQRw406:secrets:d2642f68-df50-4ba8-a898-6c0f82f89d8a","resourceType":"VAULT_SECRET"},"resourceIdentifier":"orn:okta:pam:00o1n8sbwArJ7OQRw406:secrets:d2642f68-df50-4ba8-a898-6c0f82f89d8a","status":"INACTIVE"}`)
		resp, httpRes, err := client.ResourceConnectionsV2API.DeactivateResourceConnectionV2(ctx, "connec1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/resource-connections/api/v2/connections/connec1/lifecycle/deactivate", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"actor":{"displayName":"Sales AI Agent","wlpId":"wlpkhjm0jnDp8RrUu0g4","wlpType":"AI_AGENT"},"id":"rcn6f7g8h9i0j1k2l3m4","orn":"orn:okta:idp:00o1n8sbwArJ7OQRw406:connections:rcn6f7g8h9i0j1k2l3m4","protocol":{"protocolType":"STS"},"resource":{"_links":{"web":"https://example.pam.okta.com/t/example-team/secrets/resource_groups/7a1c2e4b-3f5d-4e6a-9b8c-0d1e2f3a4b5c/projects/1b2c3d4e-5f6a-4b7c-8d9e-0f1a2b3c4d5e/secret/d2642f68-df50-4ba8-a898-6c0f82f89d8a"},"description":"Production DB credentials","displayName":"DB Password","orn":"orn:okta:pam:00o1n8sbwArJ7OQRw406:secrets:d2642f68-df50-4ba8-a898-6c0f82f89d8a","resourceType":"VAULT_SECRET"},"resourceIdentifier":"orn:okta:pam:00o1n8sbwArJ7OQRw406:secrets:d2642f68-df50-4ba8-a898-6c0f82f89d8a","status":"INACTIVE"}`, resp)
	})

	t.Run("DeleteResourceConnectionV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusNoContent, "")
		httpRes, err := client.ResourceConnectionsV2API.DeleteResourceConnectionV2(ctx, "connec1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, httpRes.StatusCode)
		require.Equal(t, http.MethodDelete, req.Method)
		require.Equal(t, "/resource-connections/api/v2/connections/connec1", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
	})

	t.Run("GetResourceConnectionV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"actor":{"displayName":"Sales AI Agent","wlpId":"wlpkhjm0jnDp8RrUu0g4","wlpType":"AI_AGENT"},"authorizationServer":{"issuerUrl":"https://auth.example.com","orn":"orn:okta:directory:00o1n8sbwArJ7OQRw406:external-authorization-servers:eas8nUa7p0g4zrZbs2f4"},"id":"rcn1a2b3c4d5e6f7g8h9","orn":"orn:okta:idp:00o1n8sbwArJ7OQRw406:connections:rcn1a2b3c4d5e6f7g8h9","protocol":{"clientIdAtResource":"client_abc123","protocolType":"IDENTITY_ASSERTION","scopeCondition":"INCLUDE_ONLY","scopes":["repo.read","repo.write"]},"resource":{"appInstance":{"displayName":"GitHub","logo":"https://example.com/img/logos/github.png","orn":"orn:okta:idp:00o1n8sbwArJ7OQRw406:apps:github:0oa1gjh63g214q0Hq0g4"},"displayName":"GitHub API","orn":"orn:okta:directory:00o1n8sbwArJ7OQRw406:resource-servers:api:api8nUa7p0g4zrZbs2f4","resourceType":"API_SERVER"},"resourceIdentifier":"https://api.example.com/mcp","status":"ACTIVE"}`)
		resp, httpRes, err := client.ResourceConnectionsV2API.GetResourceConnectionV2(ctx, "connec1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/resource-connections/api/v2/connections/connec1", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"actor":{"displayName":"Sales AI Agent","wlpId":"wlpkhjm0jnDp8RrUu0g4","wlpType":"AI_AGENT"},"authorizationServer":{"issuerUrl":"https://auth.example.com","orn":"orn:okta:directory:00o1n8sbwArJ7OQRw406:external-authorization-servers:eas8nUa7p0g4zrZbs2f4"},"id":"rcn1a2b3c4d5e6f7g8h9","orn":"orn:okta:idp:00o1n8sbwArJ7OQRw406:connections:rcn1a2b3c4d5e6f7g8h9","protocol":{"clientIdAtResource":"client_abc123","protocolType":"IDENTITY_ASSERTION","scopeCondition":"INCLUDE_ONLY","scopes":["repo.read","repo.write"]},"resource":{"appInstance":{"displayName":"GitHub","logo":"https://example.com/img/logos/github.png","orn":"orn:okta:idp:00o1n8sbwArJ7OQRw406:apps:github:0oa1gjh63g214q0Hq0g4"},"displayName":"GitHub API","orn":"orn:okta:directory:00o1n8sbwArJ7OQRw406:resource-servers:api:api8nUa7p0g4zrZbs2f4","resourceType":"API_SERVER"},"resourceIdentifier":"https://api.example.com/mcp","status":"ACTIVE"}`, resp)
	})

	t.Run("UpdateResourceConnectionV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"actor":{"displayName":"Sales AI Agent","wlpId":"wlpkhjm0jnDp8RrUu0g4","wlpType":"AI_AGENT"},"authorizationServer":{"issuerUrl":"https://auth.example.com","orn":"orn:okta:directory:00o1n8sbwArJ7OQRw406:external-authorization-servers:eas8nUa7p0g4zrZbs2f4"},"id":"rcn1a2b3c4d5e6f7g8h9","orn":"orn:okta:idp:00o1n8sbwArJ7OQRw406:connections:rcn1a2b3c4d5e6f7g8h9","protocol":{"clientIdAtResource":"client_abc123","protocolType":"IDENTITY_ASSERTION","scopeCondition":"INCLUDE_ONLY","scopes":["repo.read","repo.write"]},"resource":{"appInstance":{"_links":{"web":"https://example-admin.okta.com/admin/app/github/instance/0oa1gjh63g214q0Hq0g4"},"displayName":"GitHub","logo":"https://example.com/img/logos/github.png","orn":"orn:okta:idp:00o1n8sbwArJ7OQRw406:apps:github:0oa1gjh63g214q0Hq0g4"},"displayName":"GitHub API","orn":"orn:okta:directory:00o1n8sbwArJ7OQRw406:resource-servers:api:api8nUa7p0g4zrZbs2f4","resourceType":"API_SERVER"},"resourceIdentifier":"https://api.example.com/mcp","status":"ACTIVE"}`)
		var body ResourceConnectionPatchV2
		require.NoError(t, json.Unmarshal([]byte(`{"protocol":{"scopeCondition":"INCLUDE_ONLY","scopes":["repo.read","repo.write"]},"resourceIdentifier":"https://api.example.com/mcp"}`), &body))
		resp, httpRes, err := client.ResourceConnectionsV2API.UpdateResourceConnectionV2(ctx, "connec1").Body(body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodPatch, req.Method)
		require.Equal(t, "/resource-connections/api/v2/connections/connec1", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		requireJSONBody(t, req, "application/merge-patch+json", `{"protocol":{"scopeCondition":"INCLUDE_ONLY","scopes":["repo.read","repo.write"]},"resourceIdentifier":"https://api.example.com/mcp"}`)
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"actor":{"displayName":"Sales AI Agent","wlpId":"wlpkhjm0jnDp8RrUu0g4","wlpType":"AI_AGENT"},"authorizationServer":{"issuerUrl":"https://auth.example.com","orn":"orn:okta:directory:00o1n8sbwArJ7OQRw406:external-authorization-servers:eas8nUa7p0g4zrZbs2f4"},"id":"rcn1a2b3c4d5e6f7g8h9","orn":"orn:okta:idp:00o1n8sbwArJ7OQRw406:connections:rcn1a2b3c4d5e6f7g8h9","protocol":{"clientIdAtResource":"client_abc123","protocolType":"IDENTITY_ASSERTION","scopeCondition":"INCLUDE_ONLY","scopes":["repo.read","repo.write"]},"resource":{"appInstance":{"_links":{"web":"https://example-admin.okta.com/admin/app/github/instance/0oa1gjh63g214q0Hq0g4"},"displayName":"GitHub","logo":"https://example.com/img/logos/github.png","orn":"orn:okta:idp:00o1n8sbwArJ7OQRw406:apps:github:0oa1gjh63g214q0Hq0g4"},"displayName":"GitHub API","orn":"orn:okta:directory:00o1n8sbwArJ7OQRw406:resource-servers:api:api8nUa7p0g4zrZbs2f4","resourceType":"API_SERVER"},"resourceIdentifier":"https://api.example.com/mcp","status":"ACTIVE"}`, resp)
	})
}
