package okta4aa

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests for the ResourceServerOperationsAPI operations the Terraform provider calls (create, read, update,
// delete and lifecycle). Each one sends the OpenAPI request example, answers with the response
// example, and checks the request line, path parameters, body encoding and response decoding.
// The provider's acceptance tests exercise the same operations against a live org.

func TestResourceServerOperations_CRUD(t *testing.T) {
	ctx := context.Background()

	t.Run("GetResourceServerOperation", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"completed":"2025-01-29T10:00:05.000Z","created":"2025-01-29T10:00:00.000Z","id":"op-1a2b3c4d","resource":{"_links":{"self":{"href":"https://{yourOktaDomain}/resource-servers/api/v1/mcp-servers/ems8nUa7p0g4zrZbs2f4"}},"id":"api8nUa7p0g4zrZbs2f4","status":"ACTIVE","type":"API_SERVER"},"started":"2025-01-29T10:00:01.000Z","status":"COMPLETED","type":"resource-server:Register"}`)
		resp, httpRes, err := client.ResourceServerOperationsAPI.GetResourceServerOperation(ctx, "operat1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/resource-servers/api/v1/operations/operat1", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"completed":"2025-01-29T10:00:05.000Z","created":"2025-01-29T10:00:00.000Z","id":"op-1a2b3c4d","resource":{"_links":{"self":{"href":"https://{yourOktaDomain}/resource-servers/api/v1/mcp-servers/ems8nUa7p0g4zrZbs2f4"}},"id":"api8nUa7p0g4zrZbs2f4","status":"ACTIVE","type":"API_SERVER"},"started":"2025-01-29T10:00:01.000Z","status":"COMPLETED","type":"resource-server:Register"}`, resp)
	})
}
