package okta4aa

import (
	"context"
	"testing"
)

// Error-path tests for AgentSchemaV2API: every operation, for every error status it declares, must
// return a *GenericOpenAPIError carrying the decoded Error model. Operations that return a body
// are also checked against a malformed success response. See runErrorPathTests.

func TestAgentSchemaV2_ErrorPaths(t *testing.T) {
	runErrorPathTests(t, []errorPathCase{
		{name: "GetAIAgentSchemaV2", codes: []int{403, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentSchemaV2API.GetAIAgentSchemaV2(ctx).Execute()
			return res, err
		}},
		{name: "UpdateAIAgentSchemaV2", codes: []int{400, 403, 429}, decodesBody: true, call: func(ctx context.Context, c *APIClient) (*APIResponse, error) {
			_, res, err := c.AgentSchemaV2API.UpdateAIAgentSchemaV2(ctx).Body(AIAgentSchemaV2{}).Execute()
			return res, err
		}},
	})
}
