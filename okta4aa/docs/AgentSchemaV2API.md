# \AgentSchemaV2API

All URIs are relative to *https://subdomain.okta.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetAIAgentSchemaV2**](AgentSchemaV2API.md#GetAIAgentSchemaV2) | **Get** /workload-principals/api/v2/ai-agents/schema/default | Retrieve the default AI agent schema
[**UpdateAIAgentSchemaV2**](AgentSchemaV2API.md#UpdateAIAgentSchemaV2) | **Post** /workload-principals/api/v2/ai-agents/schema/default | Update the default AI agent schema



## GetAIAgentSchemaV2

> AIAgentSchemaV2 GetAIAgentSchemaV2(ctx).Execute()

Retrieve the default AI agent schema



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentSchemaV2API.GetAIAgentSchemaV2(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentSchemaV2API.GetAIAgentSchemaV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAIAgentSchemaV2`: AIAgentSchemaV2
	fmt.Fprintf(os.Stdout, "Response from `AgentSchemaV2API.GetAIAgentSchemaV2`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiGetAIAgentSchemaV2Request struct via the builder pattern


### Return type

[**AIAgentSchemaV2**](AIAgentSchemaV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateAIAgentSchemaV2

> AIAgentSchemaV2 UpdateAIAgentSchemaV2(ctx).Body(body).Execute()

Update the default AI agent schema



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
	body := *openapiclient.NewAIAgentSchemaV2() // AIAgentSchemaV2 | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentSchemaV2API.UpdateAIAgentSchemaV2(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentSchemaV2API.UpdateAIAgentSchemaV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateAIAgentSchemaV2`: AIAgentSchemaV2
	fmt.Fprintf(os.Stdout, "Response from `AgentSchemaV2API.UpdateAIAgentSchemaV2`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUpdateAIAgentSchemaV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**AIAgentSchemaV2**](AIAgentSchemaV2.md) |  | 

### Return type

[**AIAgentSchemaV2**](AIAgentSchemaV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

