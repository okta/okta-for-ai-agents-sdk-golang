package okta4aa

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests for the AgentProvidersV2API operations the Terraform provider calls (create, read, update,
// delete and lifecycle). Each one sends the OpenAPI request example, answers with the response
// example, and checks the request line, path parameters, body encoding and response decoding.
// The provider's acceptance tests exercise the same operations against a live org.

func TestAgentProvidersV2_CRUD(t *testing.T) {
	ctx := context.Background()

	t.Run("ActivateAIAgentProviderV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusNoContent, "")
		httpRes, err := client.AgentProvidersV2API.ActivateAIAgentProviderV2(ctx, "provid1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agent-providers/provid1/lifecycle/activate", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
	})

	t.Run("CreateAIAgentProviderV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusCreated, `{"configuration":{"clientAuthId":"rscj6t6or3e1Ysxw9ao5","locations":["us-west1"],"platforms":["GEMINI_ENTERPRISE_AGENT_PLATFORM"],"projectId":"imports-testing"},"id":"id","integrationDate":"2024-01-01T12:00:00Z","lastImportDate":"2024-06-01T12:00:00Z","nextScheduledImportDate":"2024-07-01T12:00:00Z","owners":{"userOrns":["orn:okta:directory:00o11edPwGqbUrsDm0g4:users:00u10sfroCwbHQO4a0g4","orn:okta:directory:00o11edPwGqbUrsDm0g4:users:00u10sfroCwbHQO4a0g5"]},"schedule":{"cron":"0 0 9 ? * MON","timezone":"America/Los_Angeles"},"sourceId":"0oa8fxbh8RZS6bsV90g5","sourceName":"google","sourceOrn":"orn:okta:idp:00o10ommDunFK2nTT0g4:apps:google:0oa8fxbh8RZS6bsV90g5","sourceType":"apps","status":"ACTIVE"}`)
		var body CreateAIAgentProviderRequestV2
		require.NoError(t, json.Unmarshal([]byte(`{"configuration":{"client_auth_id":"rsc80p5m0nOFghcmB0g5","locations":["us-west1","us-east1"],"project_id":"imports-testing"},"owners":{"userOrns":["orn:okta:directory:00o11edPwGqbUrsDm0g4:users:00u10sfroCwbHQO4a0g4","orn:okta:directory:00o11edPwGqbUrsDm0g4:users:00u10sfroCwbHQO4a0g5"]},"schedule":{"cron":"0 0 9 ? * MON","timezone":"America/Los_Angeles"},"sourceOrn":"orn:okta:idp:00o10ommDunFK2nTT0g4:apps:google:0oa8fxbh8RZS6bsV90g5"}`), &body))
		resp, httpRes, err := client.AgentProvidersV2API.CreateAIAgentProviderV2(ctx).Body(body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusCreated, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agent-providers", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		requireJSONBody(t, req, "application/json", `{"configuration":{"client_auth_id":"rsc80p5m0nOFghcmB0g5","locations":["us-west1","us-east1"],"project_id":"imports-testing"},"owners":{"userOrns":["orn:okta:directory:00o11edPwGqbUrsDm0g4:users:00u10sfroCwbHQO4a0g4","orn:okta:directory:00o11edPwGqbUrsDm0g4:users:00u10sfroCwbHQO4a0g5"]},"schedule":{"cron":"0 0 9 ? * MON","timezone":"America/Los_Angeles"},"sourceOrn":"orn:okta:idp:00o10ommDunFK2nTT0g4:apps:google:0oa8fxbh8RZS6bsV90g5"}`)
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"configuration":{"clientAuthId":"rscj6t6or3e1Ysxw9ao5","locations":["us-west1"],"platforms":["GEMINI_ENTERPRISE_AGENT_PLATFORM"],"projectId":"imports-testing"},"id":"id","integrationDate":"2024-01-01T12:00:00Z","lastImportDate":"2024-06-01T12:00:00Z","nextScheduledImportDate":"2024-07-01T12:00:00Z","owners":{"userOrns":["orn:okta:directory:00o11edPwGqbUrsDm0g4:users:00u10sfroCwbHQO4a0g4","orn:okta:directory:00o11edPwGqbUrsDm0g4:users:00u10sfroCwbHQO4a0g5"]},"schedule":{"cron":"0 0 9 ? * MON","timezone":"America/Los_Angeles"},"sourceId":"0oa8fxbh8RZS6bsV90g5","sourceName":"google","sourceOrn":"orn:okta:idp:00o10ommDunFK2nTT0g4:apps:google:0oa8fxbh8RZS6bsV90g5","sourceType":"apps","status":"ACTIVE"}`, resp)
	})

	t.Run("DeactivateAIAgentProviderV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusNoContent, "")
		httpRes, err := client.AgentProvidersV2API.DeactivateAIAgentProviderV2(ctx, "provid1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, httpRes.StatusCode)
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agent-providers/provid1/lifecycle/deactivate", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
	})

	t.Run("DeleteAIAgentProviderV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusNoContent, "")
		httpRes, err := client.AgentProvidersV2API.DeleteAIAgentProviderV2(ctx, "provid1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, httpRes.StatusCode)
		require.Equal(t, http.MethodDelete, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agent-providers/provid1", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
	})

	t.Run("GetAIAgentProviderProfileMappingV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"data":[{"sourceExpression":"source.agentName","targetField":"agentName"},{"perPlatform":[{"platform":"DATABRICKS_GENIE_AGENTS","sourceExpression":"source.description"},{"platform":"DATABRICKS_AGENT_BRICKS","sourceExpression":"source.instructions"}],"sourceExpression":"platform == 'DATABRICKS_GENIE_AGENTS' ? source.description : source.instructions","targetField":"agentDescription"},{"sourceExpression":"source.agentPlatform","targetField":"agentPlatform"},{"sourceExpression":"source.agentID","targetField":"externalID"}]}`)
		resp, httpRes, err := client.AgentProvidersV2API.GetAIAgentProviderProfileMappingV2(ctx, "provid1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agent-providers/provid1/profile-mappings", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"data":[{"sourceExpression":"source.agentName","targetField":"agentName"},{"perPlatform":[{"platform":"DATABRICKS_GENIE_AGENTS","sourceExpression":"source.description"},{"platform":"DATABRICKS_AGENT_BRICKS","sourceExpression":"source.instructions"}],"sourceExpression":"platform == 'DATABRICKS_GENIE_AGENTS' ? source.description : source.instructions","targetField":"agentDescription"},{"sourceExpression":"source.agentPlatform","targetField":"agentPlatform"},{"sourceExpression":"source.agentID","targetField":"externalID"}]}`, resp)
	})

	t.Run("GetAIAgentProviderStagingStatsV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"duplicateCount":3,"ignoredCount":7,"newCount":15}`)
		resp, httpRes, err := client.AgentProvidersV2API.GetAIAgentProviderStagingStatsV2(ctx, "provid1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agent-providers/provid1/staging/stats", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"duplicateCount":3,"ignoredCount":7,"newCount":15}`, resp)
	})

	t.Run("GetAIAgentProviderStagingV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"existingAgent":{"_embedded":{"sources":{"Salesforce":[{"agentName":"Demo Agent","externalId":"my-external-agent-id","platform":"agentforce"}]}},"id":"wlpx9jQ16k9V8IFEL0g4","profile":{"externalId":"my-external-agent-id","name":"Demo Agent","platform":"SALESFORCE_AGENTFORCE"},"status":"ACTIVE"},"id":"aic-1a2b3c4d","incomingAgent":{"_embedded":{"sources":{"Salesforce":[{"agentName":"Demo Agent","externalId":"my-external-agent-id","platform":"agentforce"}]}},"profile":{"externalId":"my-external-agent-id","name":"Demo Agent","platform":"SALESFORCE_AGENTFORCE"},"status":"STAGED"},"type":"DUPLICATE"}`)
		resp, httpRes, err := client.AgentProvidersV2API.GetAIAgentProviderStagingV2(ctx, "provid1", "id2").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agent-providers/provid1/staging/id2", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"existingAgent":{"_embedded":{"sources":{"Salesforce":[{"agentName":"Demo Agent","externalId":"my-external-agent-id","platform":"agentforce"}]}},"id":"wlpx9jQ16k9V8IFEL0g4","profile":{"externalId":"my-external-agent-id","name":"Demo Agent","platform":"SALESFORCE_AGENTFORCE"},"status":"ACTIVE"},"id":"aic-1a2b3c4d","incomingAgent":{"_embedded":{"sources":{"Salesforce":[{"agentName":"Demo Agent","externalId":"my-external-agent-id","platform":"agentforce"}]}},"profile":{"externalId":"my-external-agent-id","name":"Demo Agent","platform":"SALESFORCE_AGENTFORCE"},"status":"STAGED"},"type":"DUPLICATE"}`, resp)
	})

	t.Run("GetAIAgentProviderV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"id":"id","integrationDate":"2024-01-01T12:00:00Z","lastImportDate":"2024-06-01T12:00:00Z","nextScheduledImportDate":"2024-07-01T12:00:00Z","owners":{"userOrns":["orn:okta:directory:00o11edPwGqbUrsDm0g4:users:00u10sfroCwbHQO4a0g4","orn:okta:directory:00o11edPwGqbUrsDm0g4:users:00u10sfroCwbHQO4a0g5"]},"schedule":{"cron":"0 0 9 ? * MON","timezone":"America/Los_Angeles"},"sourceId":"0oafxqCAJWWGELFTYASJ","sourceName":"Salesforce","sourceOrn":"orn:okta:idp:00o11edPwGqbUrsDm0g4:apps:salesforce:0oafxqCAJWWGELFTYASJ","sourceType":"apps","status":"ACTIVE"}`)
		resp, httpRes, err := client.AgentProvidersV2API.GetAIAgentProviderV2(ctx, "provid1").Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodGet, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agent-providers/provid1", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"id":"id","integrationDate":"2024-01-01T12:00:00Z","lastImportDate":"2024-06-01T12:00:00Z","nextScheduledImportDate":"2024-07-01T12:00:00Z","owners":{"userOrns":["orn:okta:directory:00o11edPwGqbUrsDm0g4:users:00u10sfroCwbHQO4a0g4","orn:okta:directory:00o11edPwGqbUrsDm0g4:users:00u10sfroCwbHQO4a0g5"]},"schedule":{"cron":"0 0 9 ? * MON","timezone":"America/Los_Angeles"},"sourceId":"0oafxqCAJWWGELFTYASJ","sourceName":"Salesforce","sourceOrn":"orn:okta:idp:00o11edPwGqbUrsDm0g4:apps:salesforce:0oafxqCAJWWGELFTYASJ","sourceType":"apps","status":"ACTIVE"}`, resp)
	})

	t.Run("ReplaceAIAgentProviderV2", func(t *testing.T) {
		client, req := newCapturingTestClient(t, http.StatusOK, `{"configuration":{"clientAuthId":"rscj6t6or3e1Ysxw9ao5","locations":["us-west1"],"platforms":["GEMINI_ENTERPRISE_AGENT_PLATFORM"],"projectId":"imports-testing"},"id":"id","integrationDate":"2024-01-01T12:00:00Z","lastImportDate":"2024-06-01T12:00:00Z","nextScheduledImportDate":"2024-07-01T12:00:00Z","owners":{"userOrns":["orn:okta:directory:00o11edPwGqbUrsDm0g4:users:00u10sfroCwbHQO4a0g4","orn:okta:directory:00o11edPwGqbUrsDm0g4:users:00u10sfroCwbHQO4a0g5"]},"schedule":{"cron":"0 0 9 ? * MON","timezone":"America/Los_Angeles"},"sourceId":"0oa8fxbh8RZS6bsV90g5","sourceName":"google","sourceOrn":"orn:okta:idp:00o10ommDunFK2nTT0g4:apps:google:0oa8fxbh8RZS6bsV90g5","sourceType":"apps","status":"ACTIVE"}`)
		var body ReplaceAIAgentProviderRequestV2
		require.NoError(t, json.Unmarshal([]byte(`{"configuration":{"client_auth_id":"rsc80p5m0nOFghcmB0g5","locations":["us-west1","us-east1"],"project_id":"imports-testing"},"owners":{"userOrns":["orn:okta:directory:00o11edPwGqbUrsDm0g4:users:00u10sfroCwbHQO4a0g4"]},"schedule":{"cron":"0 0 9 ? * MON","timezone":"America/Los_Angeles"}}`), &body))
		resp, httpRes, err := client.AgentProvidersV2API.ReplaceAIAgentProviderV2(ctx, "provid1").Body(body).Execute()
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, httpRes.StatusCode)
		require.Equal(t, http.MethodPut, req.Method)
		require.Equal(t, "/workload-principals/api/v2/ai-agent-providers/provid1", req.Path)
		require.Equal(t, "SSWS test-token", req.Header.Get("Authorization"))
		requireJSONBody(t, req, "application/json", `{"configuration":{"client_auth_id":"rsc80p5m0nOFghcmB0g5","locations":["us-west1","us-east1"],"project_id":"imports-testing"},"owners":{"userOrns":["orn:okta:directory:00o11edPwGqbUrsDm0g4:users:00u10sfroCwbHQO4a0g4"]},"schedule":{"cron":"0 0 9 ? * MON","timezone":"America/Los_Angeles"}}`)
		require.NotNil(t, resp)
		requireJSONEquivalent(t, `{"configuration":{"clientAuthId":"rscj6t6or3e1Ysxw9ao5","locations":["us-west1"],"platforms":["GEMINI_ENTERPRISE_AGENT_PLATFORM"],"projectId":"imports-testing"},"id":"id","integrationDate":"2024-01-01T12:00:00Z","lastImportDate":"2024-06-01T12:00:00Z","nextScheduledImportDate":"2024-07-01T12:00:00Z","owners":{"userOrns":["orn:okta:directory:00o11edPwGqbUrsDm0g4:users:00u10sfroCwbHQO4a0g4","orn:okta:directory:00o11edPwGqbUrsDm0g4:users:00u10sfroCwbHQO4a0g5"]},"schedule":{"cron":"0 0 9 ? * MON","timezone":"America/Los_Angeles"},"sourceId":"0oa8fxbh8RZS6bsV90g5","sourceName":"google","sourceOrn":"orn:okta:idp:00o10ommDunFK2nTT0g4:apps:google:0oa8fxbh8RZS6bsV90g5","sourceType":"apps","status":"ACTIVE"}`, resp)
	})
}
