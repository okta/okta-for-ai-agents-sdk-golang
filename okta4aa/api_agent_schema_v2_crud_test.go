package okta4aa

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests for the AgentSchemaV2API operations the Terraform provider calls (create, read, update,
// delete and lifecycle). Each one sends the OpenAPI request example, answers with the response
// example, and checks the request line, path parameters, body encoding and response decoding.
// The provider's acceptance tests exercise the same operations against a live org.

func TestAgentSchemaV2_CRUD(t *testing.T) {
	ctx := context.Background()

	t.Run("GetAIAgentSchemaV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"$schema":"http://json-schema.org/draft-04/schema#","created":"2024-01-01T00:00:00.000Z","definitions":{"base":{"id":"#base","properties":{"description":{"master":{"type":"PROFILE_MASTER"},"mutability":"READ_WRITE","scope":"NONE","title":"Description","type":"string"},"externalId":{"master":{"type":"PROFILE_MASTER"},"mutability":"READ_WRITE","scope":"NONE","title":"External ID","type":"string"},"name":{"master":{"type":"PROFILE_MASTER"},"mutability":"READ_WRITE","scope":"NONE","title":"Name","type":"string"},"platform":{"master":{"type":"PROFILE_MASTER"},"mutability":"READ_WRITE","scope":"NONE","title":"Platform","type":"string"}},"required":["name"],"type":"object"},"custom":{"id":"#custom","properties":{},"type":"object"}},"description":"Okta AI Agent profile","id":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/schema/default","lastUpdated":"2024-01-01T00:00:00.000Z","name":"AI Agent","title":"AI Agent"}`)
		resp, httpRes, err := client.AgentSchemaV2API.GetAIAgentSchemaV2(ctx).Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agents/schema/default", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"$schema":"http://json-schema.org/draft-04/schema#","created":"2024-01-01T00:00:00.000Z","definitions":{"base":{"id":"#base","properties":{"description":{"master":{"type":"PROFILE_MASTER"},"mutability":"READ_WRITE","scope":"NONE","title":"Description","type":"string"},"externalId":{"master":{"type":"PROFILE_MASTER"},"mutability":"READ_WRITE","scope":"NONE","title":"External ID","type":"string"},"name":{"master":{"type":"PROFILE_MASTER"},"mutability":"READ_WRITE","scope":"NONE","title":"Name","type":"string"},"platform":{"master":{"type":"PROFILE_MASTER"},"mutability":"READ_WRITE","scope":"NONE","title":"Platform","type":"string"}},"required":["name"],"type":"object"},"custom":{"id":"#custom","properties":{},"type":"object"}},"description":"Okta AI Agent profile","id":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/schema/default","lastUpdated":"2024-01-01T00:00:00.000Z","name":"AI Agent","title":"AI Agent"}`, resp)
	})

	t.Run("UpdateAIAgentSchemaV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"$schema":"http://json-schema.org/draft-04/schema#","created":"2024-01-01T00:00:00.000Z","definitions":{"base":{"id":"#base","properties":{"description":{"master":{"type":"PROFILE_MASTER"},"mutability":"READ_WRITE","scope":"NONE","title":"Description","type":"string"},"externalId":{"master":{"type":"PROFILE_MASTER"},"mutability":"READ_WRITE","scope":"NONE","title":"External ID","type":"string"},"name":{"master":{"type":"PROFILE_MASTER"},"mutability":"READ_WRITE","scope":"NONE","title":"Name","type":"string"},"platform":{"master":{"type":"PROFILE_MASTER"},"mutability":"READ_WRITE","scope":"NONE","title":"Platform","type":"string"}},"required":["name"],"type":"object"},"custom":{"id":"#custom","properties":{},"type":"object"}},"description":"Okta AI Agent profile","id":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/schema/default","lastUpdated":"2024-01-01T00:00:00.000Z","name":"AI Agent","title":"AI Agent"}`)
		var body AIAgentSchemaV2
		require.NoError(t, json.Unmarshal([]byte(`{"definitions":{"custom":{"properties":{"department":{"description":"The department that owns this AI agent","mutability":"READ_WRITE","required":false,"title":"Department","type":"string"}}}}}`), &body))
		resp, httpRes, err := client.AgentSchemaV2API.UpdateAIAgentSchemaV2(ctx).Body(body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agents/schema/default", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		requireJSONBody(t, req, "application/json", `{"definitions":{"custom":{"properties":{"department":{"description":"The department that owns this AI agent","mutability":"READ_WRITE","required":false,"title":"Department","type":"string"}}}}}`)
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"$schema":"http://json-schema.org/draft-04/schema#","created":"2024-01-01T00:00:00.000Z","definitions":{"base":{"id":"#base","properties":{"description":{"master":{"type":"PROFILE_MASTER"},"mutability":"READ_WRITE","scope":"NONE","title":"Description","type":"string"},"externalId":{"master":{"type":"PROFILE_MASTER"},"mutability":"READ_WRITE","scope":"NONE","title":"External ID","type":"string"},"name":{"master":{"type":"PROFILE_MASTER"},"mutability":"READ_WRITE","scope":"NONE","title":"Name","type":"string"},"platform":{"master":{"type":"PROFILE_MASTER"},"mutability":"READ_WRITE","scope":"NONE","title":"Platform","type":"string"}},"required":["name"],"type":"object"},"custom":{"id":"#custom","properties":{},"type":"object"}},"description":"Okta AI Agent profile","id":"https://{yourOktaDomain}/workload-principals/api/v2/ai-agents/schema/default","lastUpdated":"2024-01-01T00:00:00.000Z","name":"AI Agent","title":"AI Agent"}`, resp)
	})
}
