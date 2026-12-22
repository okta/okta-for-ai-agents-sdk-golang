# \AgentGatewayServerResourceAPI

All URIs are relative to *https://subdomain.okta.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetAgentGatewayAuthorizationServer**](AgentGatewayServerResourceAPI.md#GetAgentGatewayAuthorizationServer) | **Get** /resource-servers/api/v2/agent-gateways/{agentGatewayId}/authorization-servers/{authorizationServerId} | Retrieve an authorization server link for an agent gateway
[**GetAgentGatewayServerResource**](AgentGatewayServerResourceAPI.md#GetAgentGatewayServerResource) | **Get** /resource-servers/api/v2/agent-gateways/{agentGatewayId} | Retrieve an agent gateway
[**GetAgentGatewayTool**](AgentGatewayServerResourceAPI.md#GetAgentGatewayTool) | **Get** /resource-servers/api/v2/agent-gateways/{agentGatewayId}/tools/{toolId} | Retrieve a tool for an agent gateway
[**ListAgentGatewayAuthorizationServers**](AgentGatewayServerResourceAPI.md#ListAgentGatewayAuthorizationServers) | **Get** /resource-servers/api/v2/agent-gateways/{agentGatewayId}/authorization-servers | List all authorization server links for an agent gateway
[**ListAgentGatewayTools**](AgentGatewayServerResourceAPI.md#ListAgentGatewayTools) | **Get** /resource-servers/api/v2/agent-gateways/{agentGatewayId}/tools | List all tools for an agent gateway
[**ListAgentGateways**](AgentGatewayServerResourceAPI.md#ListAgentGateways) | **Get** /resource-servers/api/v2/agent-gateways | List all agent gateways



## GetAgentGatewayAuthorizationServer

> ResourceServerAuthorizationServerLinkV2 GetAgentGatewayAuthorizationServer(ctx, agentGatewayId, authorizationServerId).Execute()

Retrieve an authorization server link for an agent gateway



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/okta/okta-for-ai-agents-sdk-golang"
)

func main() {
	agentGatewayId := "wlp1aB2cD3eF4gH5iJ6k" // string | ID of an agent gateway
	authorizationServerId := "eas8nUa7p0g4zrZbs2f4" // string | ID of an authorization server

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentGatewayServerResourceAPI.GetAgentGatewayAuthorizationServer(context.Background(), agentGatewayId, authorizationServerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentGatewayServerResourceAPI.GetAgentGatewayAuthorizationServer``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAgentGatewayAuthorizationServer`: ResourceServerAuthorizationServerLinkV2
	fmt.Fprintf(os.Stdout, "Response from `AgentGatewayServerResourceAPI.GetAgentGatewayAuthorizationServer`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentGatewayId** | **string** | ID of an agent gateway | 
**authorizationServerId** | **string** | ID of an authorization server | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAgentGatewayAuthorizationServerRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**ResourceServerAuthorizationServerLinkV2**](ResourceServerAuthorizationServerLinkV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAgentGatewayServerResource

> AgentGatewayServerResource GetAgentGatewayServerResource(ctx, agentGatewayId).Execute()

Retrieve an agent gateway



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/okta/okta-for-ai-agents-sdk-golang"
)

func main() {
	agentGatewayId := "wlp1aB2cD3eF4gH5iJ6k" // string | ID of an agent gateway

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentGatewayServerResourceAPI.GetAgentGatewayServerResource(context.Background(), agentGatewayId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentGatewayServerResourceAPI.GetAgentGatewayServerResource``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAgentGatewayServerResource`: AgentGatewayServerResource
	fmt.Fprintf(os.Stdout, "Response from `AgentGatewayServerResourceAPI.GetAgentGatewayServerResource`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentGatewayId** | **string** | ID of an agent gateway | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAgentGatewayServerResourceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**AgentGatewayServerResource**](AgentGatewayServerResource.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAgentGatewayTool

> AgentGatewaySelectedTool GetAgentGatewayTool(ctx, agentGatewayId, toolId).Expand(expand).Execute()

Retrieve a tool for an agent gateway



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/okta/okta-for-ai-agents-sdk-golang"
)

func main() {
	agentGatewayId := "wlp1aB2cD3eF4gH5iJ6k" // string | ID of an agent gateway
	toolId := "vsc1aB2cD3eF4gH5iJ6k" // string | ID of a specific tool selected for the agent gateway
	expand := "expand_example" // string | Use `inputSchema` to embed each tool's input schema inline under `_embedded`. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentGatewayServerResourceAPI.GetAgentGatewayTool(context.Background(), agentGatewayId, toolId).Expand(expand).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentGatewayServerResourceAPI.GetAgentGatewayTool``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAgentGatewayTool`: AgentGatewaySelectedTool
	fmt.Fprintf(os.Stdout, "Response from `AgentGatewayServerResourceAPI.GetAgentGatewayTool`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentGatewayId** | **string** | ID of an agent gateway | 
**toolId** | **string** | ID of a specific tool selected for the agent gateway | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAgentGatewayToolRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **expand** | **string** | Use &#x60;inputSchema&#x60; to embed each tool&#39;s input schema inline under &#x60;_embedded&#x60;. | 

### Return type

[**AgentGatewaySelectedTool**](AgentGatewaySelectedTool.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListAgentGatewayAuthorizationServers

> ResourceServerAuthorizationServerLinkListV2 ListAgentGatewayAuthorizationServers(ctx, agentGatewayId).After(after).Limit(limit).Filter(filter).Execute()

List all authorization server links for an agent gateway



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/okta/okta-for-ai-agents-sdk-golang"
)

func main() {
	agentGatewayId := "wlp1aB2cD3eF4gH5iJ6k" // string | ID of an agent gateway
	after := "after_example" // string | The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the `Link` response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header). (optional)
	limit := int32(56) // int32 | A limit on the number of objects to return (optional) (default to 20)
	filter := "status eq "ACTIVE"" // string | Filters the results with a filtering expression. This supports the following operators: *  `eq` operator for the `status` property  > **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters). (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentGatewayServerResourceAPI.ListAgentGatewayAuthorizationServers(context.Background(), agentGatewayId).After(after).Limit(limit).Filter(filter).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentGatewayServerResourceAPI.ListAgentGatewayAuthorizationServers``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListAgentGatewayAuthorizationServers`: ResourceServerAuthorizationServerLinkListV2
	fmt.Fprintf(os.Stdout, "Response from `AgentGatewayServerResourceAPI.ListAgentGatewayAuthorizationServers`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentGatewayId** | **string** | ID of an agent gateway | 

### Other Parameters

Other parameters are passed through a pointer to a apiListAgentGatewayAuthorizationServersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **after** | **string** | The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the &#x60;Link&#x60; response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header). | 
 **limit** | **int32** | A limit on the number of objects to return | [default to 20]
 **filter** | **string** | Filters the results with a filtering expression. This supports the following operators: *  &#x60;eq&#x60; operator for the &#x60;status&#x60; property  &gt; **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters). | 

### Return type

[**ResourceServerAuthorizationServerLinkListV2**](ResourceServerAuthorizationServerLinkListV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListAgentGatewayTools

> ListAgentGatewayTools200Response ListAgentGatewayTools(ctx, agentGatewayId).After(after).Limit(limit).Expand(expand).Execute()

List all tools for an agent gateway



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/okta/okta-for-ai-agents-sdk-golang"
)

func main() {
	agentGatewayId := "wlp1aB2cD3eF4gH5iJ6k" // string | ID of an agent gateway
	after := "after_example" // string | The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the `Link` response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header). (optional)
	limit := int32(56) // int32 | A limit on the number of objects to return (optional) (default to 20)
	expand := "expand_example" // string | Use `inputSchema` to embed each tool's input schema inline under `_embedded`. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentGatewayServerResourceAPI.ListAgentGatewayTools(context.Background(), agentGatewayId).After(after).Limit(limit).Expand(expand).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentGatewayServerResourceAPI.ListAgentGatewayTools``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListAgentGatewayTools`: ListAgentGatewayTools200Response
	fmt.Fprintf(os.Stdout, "Response from `AgentGatewayServerResourceAPI.ListAgentGatewayTools`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentGatewayId** | **string** | ID of an agent gateway | 

### Other Parameters

Other parameters are passed through a pointer to a apiListAgentGatewayToolsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **after** | **string** | The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the &#x60;Link&#x60; response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header). | 
 **limit** | **int32** | A limit on the number of objects to return | [default to 20]
 **expand** | **string** | Use &#x60;inputSchema&#x60; to embed each tool&#39;s input schema inline under &#x60;_embedded&#x60;. | 

### Return type

[**ListAgentGatewayTools200Response**](ListAgentGatewayTools200Response.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListAgentGateways

> ListAgentGateways200Response ListAgentGateways(ctx).After(after).Limit(limit).Filter(filter).Expand(expand).Execute()

List all agent gateways



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/okta/okta-for-ai-agents-sdk-golang"
)

func main() {
	after := "after_example" // string | The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the `Link` response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header). (optional)
	limit := int32(56) // int32 | A limit on the number of objects to return (optional) (default to 20)
	filter := "profile.displayName sw "Production" and status eq "ACTIVE"" // string | Filters agent gateways with a filtering expression. Supports the following operators: * `eq` operator for the `status` property * `sw`, `co`, and `eq` operators for the `profile.displayName` property  > **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters). (optional)
	expand := []string{"Expand_example"} // []string | Adds data to each item under `_embedded`. Repeat the parameter to request multiple values (e.g. `?expand=connectedResources&expand=attachedAgents`).  Supported values: * `connectedResources`: Adds `_embedded.connectedResources` with a summary of the resource connections currently bound to the agent gateway. Full details live at the [connections list endpoint](#tag/VirtualMCPConnections/operation/listVirtualMCPConnections). * `attachedAgents`: Adds `_embedded.attachedAgents` with a summary of the AI agents allow-listed to call the agent gateway. Full agent details live at the [AI agent get endpoint](#tag/AgentRegistration/operation/getAIAgent). (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentGatewayServerResourceAPI.ListAgentGateways(context.Background()).After(after).Limit(limit).Filter(filter).Expand(expand).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentGatewayServerResourceAPI.ListAgentGateways``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListAgentGateways`: ListAgentGateways200Response
	fmt.Fprintf(os.Stdout, "Response from `AgentGatewayServerResourceAPI.ListAgentGateways`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListAgentGatewaysRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **after** | **string** | The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the &#x60;Link&#x60; response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header). | 
 **limit** | **int32** | A limit on the number of objects to return | [default to 20]
 **filter** | **string** | Filters agent gateways with a filtering expression. Supports the following operators: * &#x60;eq&#x60; operator for the &#x60;status&#x60; property * &#x60;sw&#x60;, &#x60;co&#x60;, and &#x60;eq&#x60; operators for the &#x60;profile.displayName&#x60; property  &gt; **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters). | 
 **expand** | **[]string** | Adds data to each item under &#x60;_embedded&#x60;. Repeat the parameter to request multiple values (e.g. &#x60;?expand&#x3D;connectedResources&amp;expand&#x3D;attachedAgents&#x60;).  Supported values: * &#x60;connectedResources&#x60;: Adds &#x60;_embedded.connectedResources&#x60; with a summary of the resource connections currently bound to the agent gateway. Full details live at the [connections list endpoint](#tag/VirtualMCPConnections/operation/listVirtualMCPConnections). * &#x60;attachedAgents&#x60;: Adds &#x60;_embedded.attachedAgents&#x60; with a summary of the AI agents allow-listed to call the agent gateway. Full agent details live at the [AI agent get endpoint](#tag/AgentRegistration/operation/getAIAgent). | 

### Return type

[**ListAgentGateways200Response**](ListAgentGateways200Response.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

