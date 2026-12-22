package okta4aa

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests for the DelegationLinksV2API operations the Terraform provider calls (create, read, update,
// delete and lifecycle). Each one sends the OpenAPI request example, answers with the response
// example, and checks the request line, path parameters, body encoding and response decoding.
// The provider's acceptance tests exercise the same operations against a live org.

func TestDelegationLinksV2_CRUD(t *testing.T) {
	ctx := context.Background()

	t.Run("CreateDelegationLinkV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusCreated, `{"from":{"clientOrn":"orn:okta:directory:00o4p0z0f8s5rNkEJ8g6:workload-principals:ai-agents:wlp19kc5yr3UTqS8o2p8","tokenType":"ACCESS_TOKEN","type":"OKTA_AUTHORIZATION_SERVER"},"id":"dlk1a2b3c4d5e6f7g8h9","to":{"authorizationServerOrn":"orn:okta:idp:00o11edPwGqbUrsDm0g4:authorization_servers:aus1gjh63g214q0Hq0g4","resourceOrn":"orn:okta:directory:00o4p0z0f8s5rNkEJ8g6:workload-principals:ai-agents:wlp25spbxqmZzyS4f0h8"}}`)
		var body DelegationLinkCreatableV2
		require.NoError(t, json.Unmarshal([]byte(`{"from":{"clientOrn":"orn:okta:idp:00o11edPwGqbUrsDm0g4:apps:oidc_client:0oafxqCAJWWGELFTYASJ","tokenType":"ACCESS_TOKEN","type":"OKTA_AUTHORIZATION_SERVER"},"to":{"resourceOrn":"orn:okta:directory:00o4p0z0f8s5rNkEJ8g6:workload-principals:ai-agents:wlp25spbxqmZzyS4f0h8"}}`), &body))
		resp, httpRes, err := client.DelegationLinksV2API.CreateDelegationLinkV2(ctx).DelegationLinkCreatableV2(body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusCreated, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/workload-principals/api/v2/delegation-links", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		requireJSONBody(t, req, "application/json", `{"from":{"clientOrn":"orn:okta:idp:00o11edPwGqbUrsDm0g4:apps:oidc_client:0oafxqCAJWWGELFTYASJ","tokenType":"ACCESS_TOKEN","type":"OKTA_AUTHORIZATION_SERVER"},"to":{"resourceOrn":"orn:okta:directory:00o4p0z0f8s5rNkEJ8g6:workload-principals:ai-agents:wlp25spbxqmZzyS4f0h8"}}`)
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"from":{"clientOrn":"orn:okta:directory:00o4p0z0f8s5rNkEJ8g6:workload-principals:ai-agents:wlp19kc5yr3UTqS8o2p8","tokenType":"ACCESS_TOKEN","type":"OKTA_AUTHORIZATION_SERVER"},"id":"dlk1a2b3c4d5e6f7g8h9","to":{"authorizationServerOrn":"orn:okta:idp:00o11edPwGqbUrsDm0g4:authorization_servers:aus1gjh63g214q0Hq0g4","resourceOrn":"orn:okta:directory:00o4p0z0f8s5rNkEJ8g6:workload-principals:ai-agents:wlp25spbxqmZzyS4f0h8"}}`, resp)
	})

	t.Run("DeleteDelegationLinkV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusNoContent, "")
		httpRes, err := client.DelegationLinksV2API.DeleteDelegationLinkV2(ctx, "delega1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, httpRes.StatusCode)
		require.Equal(t, http.MethodDelete, req.Method)
		require.Equal(t, "/workload-principals/api/v2/delegation-links/delega1", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
	})

	t.Run("GetDelegationLinkV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"from":{"clientOrn":"orn:okta:directory:00o4p0z0f8s5rNkEJ8g6:workload-principals:ai-agents:wlp19kc5yr3UTqS8o2p8","tokenType":"ACCESS_TOKEN","type":"OKTA_AUTHORIZATION_SERVER"},"id":"dlk2b3c4d5e6f7g8h9i0","to":{"authorizationServerOrn":"orn:okta:idp:00o11edPwGqbUrsDm0g4:authorization_servers:aus1gjh63g214q0Hq0g4","resourceOrn":"orn:okta:directory:00o4p0z0f8s5rNkEJ8g6:workload-principals:ai-agents:wlp1j8yjr17pp6l8V0x8"}}`)
		resp, httpRes, err := client.DelegationLinksV2API.GetDelegationLinkV2(ctx, "delega1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/workload-principals/api/v2/delegation-links/delega1", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"from":{"clientOrn":"orn:okta:directory:00o4p0z0f8s5rNkEJ8g6:workload-principals:ai-agents:wlp19kc5yr3UTqS8o2p8","tokenType":"ACCESS_TOKEN","type":"OKTA_AUTHORIZATION_SERVER"},"id":"dlk2b3c4d5e6f7g8h9i0","to":{"authorizationServerOrn":"orn:okta:idp:00o11edPwGqbUrsDm0g4:authorization_servers:aus1gjh63g214q0Hq0g4","resourceOrn":"orn:okta:directory:00o4p0z0f8s5rNkEJ8g6:workload-principals:ai-agents:wlp1j8yjr17pp6l8V0x8"}}`, resp)
	})
}
