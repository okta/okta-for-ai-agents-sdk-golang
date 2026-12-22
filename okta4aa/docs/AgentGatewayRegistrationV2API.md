# \AgentGatewayRegistrationV2API

All URIs are relative to *https://subdomain.okta.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ActivateAgentGatewayV2**](AgentGatewayRegistrationV2API.md#ActivateAgentGatewayV2) | **Post** /workload-principals/api/v2/agent-gateways/{agentGatewayId}/lifecycle/activate | Activate an agent gateway
[**CreateAgentGatewayV2**](AgentGatewayRegistrationV2API.md#CreateAgentGatewayV2) | **Post** /workload-principals/api/v2/agent-gateways | Create an agent gateway
[**DeactivateAgentGatewayV2**](AgentGatewayRegistrationV2API.md#DeactivateAgentGatewayV2) | **Post** /workload-principals/api/v2/agent-gateways/{agentGatewayId}/lifecycle/deactivate | Deactivate an agent gateway
[**DeleteAgentGatewayV2**](AgentGatewayRegistrationV2API.md#DeleteAgentGatewayV2) | **Delete** /workload-principals/api/v2/agent-gateways/{agentGatewayId} | Delete an agent gateway
[**GetAgentGatewayV2**](AgentGatewayRegistrationV2API.md#GetAgentGatewayV2) | **Get** /workload-principals/api/v2/agent-gateways/{agentGatewayId} | Retrieve an agent gateway
[**ListAgentGatewaysV2**](AgentGatewayRegistrationV2API.md#ListAgentGatewaysV2) | **Get** /workload-principals/api/v2/agent-gateways | List all agent gateways
[**UpdateAgentGatewayV2**](AgentGatewayRegistrationV2API.md#UpdateAgentGatewayV2) | **Patch** /workload-principals/api/v2/agent-gateways/{agentGatewayId} | Update an agent gateway



## ActivateAgentGatewayV2

> AgentGatewayBase ActivateAgentGatewayV2(ctx, agentGatewayId).Execute()

Activate an agent gateway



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
	resp, r, err := apiClient.AgentGatewayRegistrationV2API.ActivateAgentGatewayV2(context.Background(), agentGatewayId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentGatewayRegistrationV2API.ActivateAgentGatewayV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ActivateAgentGatewayV2`: AgentGatewayBase
	fmt.Fprintf(os.Stdout, "Response from `AgentGatewayRegistrationV2API.ActivateAgentGatewayV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentGatewayId** | **string** | ID of an agent gateway | 

### Other Parameters

Other parameters are passed through a pointer to a apiActivateAgentGatewayV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**AgentGatewayBase**](AgentGatewayBase.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateAgentGatewayV2

> AgentGatewayBase CreateAgentGatewayV2(ctx).Body(body).Execute()

Create an agent gateway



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
	body := *openapiclient.NewCreateAgentGatewayV2Request(*openapiclient.NewCreateAgentGatewayV2RequestProfile("Production MCP Servers"), "production") // CreateAgentGatewayV2Request | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentGatewayRegistrationV2API.CreateAgentGatewayV2(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentGatewayRegistrationV2API.CreateAgentGatewayV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateAgentGatewayV2`: AgentGatewayBase
	fmt.Fprintf(os.Stdout, "Response from `AgentGatewayRegistrationV2API.CreateAgentGatewayV2`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateAgentGatewayV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**CreateAgentGatewayV2Request**](CreateAgentGatewayV2Request.md) |  | 

### Return type

[**AgentGatewayBase**](AgentGatewayBase.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeactivateAgentGatewayV2

> AgentGatewayBase DeactivateAgentGatewayV2(ctx, agentGatewayId).Execute()

Deactivate an agent gateway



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
	resp, r, err := apiClient.AgentGatewayRegistrationV2API.DeactivateAgentGatewayV2(context.Background(), agentGatewayId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentGatewayRegistrationV2API.DeactivateAgentGatewayV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeactivateAgentGatewayV2`: AgentGatewayBase
	fmt.Fprintf(os.Stdout, "Response from `AgentGatewayRegistrationV2API.DeactivateAgentGatewayV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentGatewayId** | **string** | ID of an agent gateway | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeactivateAgentGatewayV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**AgentGatewayBase**](AgentGatewayBase.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteAgentGatewayV2

> DeleteAgentGatewayV2(ctx, agentGatewayId).Execute()

Delete an agent gateway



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
	r, err := apiClient.AgentGatewayRegistrationV2API.DeleteAgentGatewayV2(context.Background(), agentGatewayId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentGatewayRegistrationV2API.DeleteAgentGatewayV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentGatewayId** | **string** | ID of an agent gateway | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteAgentGatewayV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

 (empty response body)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAgentGatewayV2

> AgentGatewayBase GetAgentGatewayV2(ctx, agentGatewayId).Execute()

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
	resp, r, err := apiClient.AgentGatewayRegistrationV2API.GetAgentGatewayV2(context.Background(), agentGatewayId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentGatewayRegistrationV2API.GetAgentGatewayV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAgentGatewayV2`: AgentGatewayBase
	fmt.Fprintf(os.Stdout, "Response from `AgentGatewayRegistrationV2API.GetAgentGatewayV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentGatewayId** | **string** | ID of an agent gateway | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAgentGatewayV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**AgentGatewayBase**](AgentGatewayBase.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListAgentGatewaysV2

> ListAgentGatewaysV2200Response ListAgentGatewaysV2(ctx).After(after).Limit(limit).Filter(filter).Execute()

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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentGatewayRegistrationV2API.ListAgentGatewaysV2(context.Background()).After(after).Limit(limit).Filter(filter).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentGatewayRegistrationV2API.ListAgentGatewaysV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListAgentGatewaysV2`: ListAgentGatewaysV2200Response
	fmt.Fprintf(os.Stdout, "Response from `AgentGatewayRegistrationV2API.ListAgentGatewaysV2`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListAgentGatewaysV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **after** | **string** | The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the &#x60;Link&#x60; response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header). | 
 **limit** | **int32** | A limit on the number of objects to return | [default to 20]
 **filter** | **string** | Filters agent gateways with a filtering expression. Supports the following operators: * &#x60;eq&#x60; operator for the &#x60;status&#x60; property * &#x60;sw&#x60;, &#x60;co&#x60;, and &#x60;eq&#x60; operators for the &#x60;profile.displayName&#x60; property  &gt; **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters). | 

### Return type

[**ListAgentGatewaysV2200Response**](ListAgentGatewaysV2200Response.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateAgentGatewayV2

> AgentGatewayBase UpdateAgentGatewayV2(ctx, agentGatewayId).Body(body).Execute()

Update an agent gateway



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
	body := *openapiclient.NewPatchAgentGatewayV2Request() // PatchAgentGatewayV2Request | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentGatewayRegistrationV2API.UpdateAgentGatewayV2(context.Background(), agentGatewayId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentGatewayRegistrationV2API.UpdateAgentGatewayV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateAgentGatewayV2`: AgentGatewayBase
	fmt.Fprintf(os.Stdout, "Response from `AgentGatewayRegistrationV2API.UpdateAgentGatewayV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentGatewayId** | **string** | ID of an agent gateway | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateAgentGatewayV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**PatchAgentGatewayV2Request**](PatchAgentGatewayV2Request.md) |  | 

### Return type

[**AgentGatewayBase**](AgentGatewayBase.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/merge-patch+json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

