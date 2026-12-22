# \AgentProvidersV2API

All URIs are relative to *https://subdomain.okta.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ActivateAIAgentProviderV2**](AgentProvidersV2API.md#ActivateAIAgentProviderV2) | **Post** /workload-principals/api/v2/ai-agent-providers/{providerId}/lifecycle/activate | Activate an AI agent provider
[**CreateAIAgentProviderV2**](AgentProvidersV2API.md#CreateAIAgentProviderV2) | **Post** /workload-principals/api/v2/ai-agent-providers | Create an AI agent provider
[**DeactivateAIAgentProviderV2**](AgentProvidersV2API.md#DeactivateAIAgentProviderV2) | **Post** /workload-principals/api/v2/ai-agent-providers/{providerId}/lifecycle/deactivate | Deactivate an AI agent provider
[**DeleteAIAgentProviderV2**](AgentProvidersV2API.md#DeleteAIAgentProviderV2) | **Delete** /workload-principals/api/v2/ai-agent-providers/{providerId} | Delete an AI agent provider
[**GetAIAgentProviderAttributesV2**](AgentProvidersV2API.md#GetAIAgentProviderAttributesV2) | **Get** /workload-principals/api/v2/ai-agents/provider-attributes/{providerName} | Retrieve the provider&#39;s AI agent attributes
[**GetAIAgentProviderProfileMappingV2**](AgentProvidersV2API.md#GetAIAgentProviderProfileMappingV2) | **Get** /workload-principals/api/v2/ai-agent-providers/{providerId}/profile-mappings | Retrieve the profile mappings for an AI agent provider
[**GetAIAgentProviderStagingReviewV2**](AgentProvidersV2API.md#GetAIAgentProviderStagingReviewV2) | **Get** /workload-principals/api/v2/ai-agent-providers/{providerId}/staging/{id}/review | Retrieve a staging item review
[**GetAIAgentProviderStagingStatsV2**](AgentProvidersV2API.md#GetAIAgentProviderStagingStatsV2) | **Get** /workload-principals/api/v2/ai-agent-providers/{providerId}/staging/stats | Retrieve the staging stats for an AI agent provider
[**GetAIAgentProviderStagingV2**](AgentProvidersV2API.md#GetAIAgentProviderStagingV2) | **Get** /workload-principals/api/v2/ai-agent-providers/{providerId}/staging/{id} | Retrieve a staging item for an AI agent provider
[**GetAIAgentProviderV2**](AgentProvidersV2API.md#GetAIAgentProviderV2) | **Get** /workload-principals/api/v2/ai-agent-providers/{providerId} | Retrieve an AI agent provider
[**ListAIAgentProviderSourcePrioritiesV2**](AgentProvidersV2API.md#ListAIAgentProviderSourcePrioritiesV2) | **Get** /workload-principals/api/v2/ai-agent-providers/priorities | List the integration source priority order
[**ListAIAgentProviderStagingV2**](AgentProvidersV2API.md#ListAIAgentProviderStagingV2) | **Get** /workload-principals/api/v2/ai-agent-providers/{providerId}/staging | List all staging items for an AI agent provider
[**ListAIAgentProviderStatsV2**](AgentProvidersV2API.md#ListAIAgentProviderStatsV2) | **Get** /workload-principals/api/v2/ai-agent-providers/stats | List all stats for AI agent providers
[**ListAIAgentProvidersV2**](AgentProvidersV2API.md#ListAIAgentProvidersV2) | **Get** /workload-principals/api/v2/ai-agent-providers | List all AI agent providers
[**ReplaceAIAgentProviderProfileMappingV2**](AgentProvidersV2API.md#ReplaceAIAgentProviderProfileMappingV2) | **Put** /workload-principals/api/v2/ai-agent-providers/{providerId}/profile-mappings | Replace the profile mappings for an AI agent provider
[**ReplaceAIAgentProviderSourcePrioritiesV2**](AgentProvidersV2API.md#ReplaceAIAgentProviderSourcePrioritiesV2) | **Put** /workload-principals/api/v2/ai-agent-providers/priorities | Replace the integration source priority order
[**ReplaceAIAgentProviderV2**](AgentProvidersV2API.md#ReplaceAIAgentProviderV2) | **Put** /workload-principals/api/v2/ai-agent-providers/{providerId} | Replace an AI agent provider
[**ResolveAIAgentProviderStagingItemV2**](AgentProvidersV2API.md#ResolveAIAgentProviderStagingItemV2) | **Post** /workload-principals/api/v2/ai-agent-providers/{providerId}/staging/{id}/{action} | Resolve a staging item
[**ResolveAIAgentProviderStagingItemsV2**](AgentProvidersV2API.md#ResolveAIAgentProviderStagingItemsV2) | **Post** /workload-principals/api/v2/ai-agent-providers/{providerId}/staging/actions/bulk/{action} | Resolve multiple staging items
[**StartAIAgentProviderImportV2**](AgentProvidersV2API.md#StartAIAgentProviderImportV2) | **Post** /workload-principals/api/v2/ai-agent-providers/{providerId}/import | Start the import of an AI agent provider
[**UpdateAIAgentProviderV2**](AgentProvidersV2API.md#UpdateAIAgentProviderV2) | **Patch** /workload-principals/api/v2/ai-agent-providers/{providerId} | Update an AI agent provider
[**ValidateAIAgentProviderV2**](AgentProvidersV2API.md#ValidateAIAgentProviderV2) | **Post** /workload-principals/api/v2/ai-agent-providers/validate | Validate an AI agent provider



## ActivateAIAgentProviderV2

> ActivateAIAgentProviderV2(ctx, providerId).Execute()

Activate an AI agent provider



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
	providerId := "aip-1a2b3c4d" // string | ID of the AI agent provider

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.AgentProvidersV2API.ActivateAIAgentProviderV2(context.Background(), providerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentProvidersV2API.ActivateAIAgentProviderV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**providerId** | **string** | ID of the AI agent provider | 

### Other Parameters

Other parameters are passed through a pointer to a apiActivateAIAgentProviderV2Request struct via the builder pattern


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


## CreateAIAgentProviderV2

> AIAgentProviderV2 CreateAIAgentProviderV2(ctx).Body(body).Execute()

Create an AI agent provider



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
	body := *openapiclient.NewCreateAIAgentProviderRequestV2(map[string]interface{}{"key": interface{}(123)}, "SourceOrn_example") // CreateAIAgentProviderRequestV2 | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentProvidersV2API.CreateAIAgentProviderV2(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentProvidersV2API.CreateAIAgentProviderV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateAIAgentProviderV2`: AIAgentProviderV2
	fmt.Fprintf(os.Stdout, "Response from `AgentProvidersV2API.CreateAIAgentProviderV2`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateAIAgentProviderV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**CreateAIAgentProviderRequestV2**](CreateAIAgentProviderRequestV2.md) |  | 

### Return type

[**AIAgentProviderV2**](AIAgentProviderV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeactivateAIAgentProviderV2

> DeactivateAIAgentProviderV2(ctx, providerId).Execute()

Deactivate an AI agent provider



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
	providerId := "aip-1a2b3c4d" // string | ID of the AI agent provider

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.AgentProvidersV2API.DeactivateAIAgentProviderV2(context.Background(), providerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentProvidersV2API.DeactivateAIAgentProviderV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**providerId** | **string** | ID of the AI agent provider | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeactivateAIAgentProviderV2Request struct via the builder pattern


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


## DeleteAIAgentProviderV2

> DeleteAIAgentProviderV2(ctx, providerId).Execute()

Delete an AI agent provider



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
	providerId := "aip-1a2b3c4d" // string | ID of the AI agent provider

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.AgentProvidersV2API.DeleteAIAgentProviderV2(context.Background(), providerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentProvidersV2API.DeleteAIAgentProviderV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**providerId** | **string** | ID of the AI agent provider | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteAIAgentProviderV2Request struct via the builder pattern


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


## GetAIAgentProviderAttributesV2

> AIAgentProviderAttributesV2 GetAIAgentProviderAttributesV2(ctx, providerName).Platforms(platforms).Execute()

Retrieve the provider's AI agent attributes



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
	providerName := "salesforce" // string | The name of the AI agent provider
	platforms := []string{"Inner_example"} // []string | Filters the returned attributes to those belonging to the specified platforms. Provide the parameter multiple times to filter by several platforms, for example, `?platforms=AWS_BEDROCK_AGENTCORE&platforms=AWS_BEDROCK_AGENTS`. If omitted, all attributes are returned regardless of platform.  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentProvidersV2API.GetAIAgentProviderAttributesV2(context.Background(), providerName).Platforms(platforms).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentProvidersV2API.GetAIAgentProviderAttributesV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAIAgentProviderAttributesV2`: AIAgentProviderAttributesV2
	fmt.Fprintf(os.Stdout, "Response from `AgentProvidersV2API.GetAIAgentProviderAttributesV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**providerName** | **string** | The name of the AI agent provider | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAIAgentProviderAttributesV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **platforms** | **[]string** | Filters the returned attributes to those belonging to the specified platforms. Provide the parameter multiple times to filter by several platforms, for example, &#x60;?platforms&#x3D;AWS_BEDROCK_AGENTCORE&amp;platforms&#x3D;AWS_BEDROCK_AGENTS&#x60;. If omitted, all attributes are returned regardless of platform.  | 

### Return type

[**AIAgentProviderAttributesV2**](AIAgentProviderAttributesV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAIAgentProviderProfileMappingV2

> AIAgentProviderProfileMappingV2 GetAIAgentProviderProfileMappingV2(ctx, providerId).Execute()

Retrieve the profile mappings for an AI agent provider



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
	providerId := "aip-1a2b3c4d" // string | ID of the AI agent provider

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentProvidersV2API.GetAIAgentProviderProfileMappingV2(context.Background(), providerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentProvidersV2API.GetAIAgentProviderProfileMappingV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAIAgentProviderProfileMappingV2`: AIAgentProviderProfileMappingV2
	fmt.Fprintf(os.Stdout, "Response from `AgentProvidersV2API.GetAIAgentProviderProfileMappingV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**providerId** | **string** | ID of the AI agent provider | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAIAgentProviderProfileMappingV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**AIAgentProviderProfileMappingV2**](AIAgentProviderProfileMappingV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAIAgentProviderStagingReviewV2

> AIAgentStagingReviewV2 GetAIAgentProviderStagingReviewV2(ctx, providerId, id).Execute()

Retrieve a staging item review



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
	providerId := "aip-1a2b3c4d" // string | ID of the AI agent provider
	id := "aic-1a2b3c4d" // string | ID of the staging item

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentProvidersV2API.GetAIAgentProviderStagingReviewV2(context.Background(), providerId, id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentProvidersV2API.GetAIAgentProviderStagingReviewV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAIAgentProviderStagingReviewV2`: AIAgentStagingReviewV2
	fmt.Fprintf(os.Stdout, "Response from `AgentProvidersV2API.GetAIAgentProviderStagingReviewV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**providerId** | **string** | ID of the AI agent provider | 
**id** | **string** | ID of the staging item | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAIAgentProviderStagingReviewV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**AIAgentStagingReviewV2**](AIAgentStagingReviewV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAIAgentProviderStagingStatsV2

> AIAgentStagingStatsV2 GetAIAgentProviderStagingStatsV2(ctx, providerId).Execute()

Retrieve the staging stats for an AI agent provider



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
	providerId := "aip-1a2b3c4d" // string | ID of the AI agent provider

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentProvidersV2API.GetAIAgentProviderStagingStatsV2(context.Background(), providerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentProvidersV2API.GetAIAgentProviderStagingStatsV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAIAgentProviderStagingStatsV2`: AIAgentStagingStatsV2
	fmt.Fprintf(os.Stdout, "Response from `AgentProvidersV2API.GetAIAgentProviderStagingStatsV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**providerId** | **string** | ID of the AI agent provider | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAIAgentProviderStagingStatsV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**AIAgentStagingStatsV2**](AIAgentStagingStatsV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAIAgentProviderStagingV2

> AIAgentStagingV2 GetAIAgentProviderStagingV2(ctx, providerId, id).Execute()

Retrieve a staging item for an AI agent provider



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
	providerId := "aip-1a2b3c4d" // string | ID of the AI agent provider
	id := "aic-1a2b3c4d" // string | ID of the staging item

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentProvidersV2API.GetAIAgentProviderStagingV2(context.Background(), providerId, id).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentProvidersV2API.GetAIAgentProviderStagingV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAIAgentProviderStagingV2`: AIAgentStagingV2
	fmt.Fprintf(os.Stdout, "Response from `AgentProvidersV2API.GetAIAgentProviderStagingV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**providerId** | **string** | ID of the AI agent provider | 
**id** | **string** | ID of the staging item | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAIAgentProviderStagingV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**AIAgentStagingV2**](AIAgentStagingV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAIAgentProviderV2

> AIAgentProviderV2 GetAIAgentProviderV2(ctx, providerId).Expand(expand).Execute()

Retrieve an AI agent provider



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
	providerId := "aip-1a2b3c4d" // string | ID of the AI agent provider
	expand := "profileMapping" // string | Valid value: `profileMapping`. If specified, the provider's profile mapping is included in the `_embedded` attribute. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentProvidersV2API.GetAIAgentProviderV2(context.Background(), providerId).Expand(expand).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentProvidersV2API.GetAIAgentProviderV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAIAgentProviderV2`: AIAgentProviderV2
	fmt.Fprintf(os.Stdout, "Response from `AgentProvidersV2API.GetAIAgentProviderV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**providerId** | **string** | ID of the AI agent provider | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAIAgentProviderV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **expand** | **string** | Valid value: &#x60;profileMapping&#x60;. If specified, the provider&#39;s profile mapping is included in the &#x60;_embedded&#x60; attribute. | 

### Return type

[**AIAgentProviderV2**](AIAgentProviderV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListAIAgentProviderSourcePrioritiesV2

> AIAgentProviderSourcePriorityListV2 ListAIAgentProviderSourcePrioritiesV2(ctx).After(after).Limit(limit).SourceInstanceName(sourceInstanceName).Execute()

List the integration source priority order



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
	sourceInstanceName := "sourceInstanceName_example" // string | Searches for integration sources where the source name of the app instance contains the specified value (minimum 3 characters) (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentProvidersV2API.ListAIAgentProviderSourcePrioritiesV2(context.Background()).After(after).Limit(limit).SourceInstanceName(sourceInstanceName).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentProvidersV2API.ListAIAgentProviderSourcePrioritiesV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListAIAgentProviderSourcePrioritiesV2`: AIAgentProviderSourcePriorityListV2
	fmt.Fprintf(os.Stdout, "Response from `AgentProvidersV2API.ListAIAgentProviderSourcePrioritiesV2`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListAIAgentProviderSourcePrioritiesV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **after** | **string** | The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the &#x60;Link&#x60; response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header). | 
 **limit** | **int32** | A limit on the number of objects to return | [default to 20]
 **sourceInstanceName** | **string** | Searches for integration sources where the source name of the app instance contains the specified value (minimum 3 characters) | 

### Return type

[**AIAgentProviderSourcePriorityListV2**](AIAgentProviderSourcePriorityListV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListAIAgentProviderStagingV2

> AIAgentStagingListV2 ListAIAgentProviderStagingV2(ctx, providerId).After(after).Limit(limit).Type_(type_).Execute()

List all staging items for an AI agent provider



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
	providerId := "aip-1a2b3c4d" // string | ID of the AI agent provider
	after := "after_example" // string | The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the `Link` response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header). (optional)
	limit := int32(56) // int32 | A limit on the number of objects to return (optional) (default to 20)
	type_ := openapiclient.AIAgentStagingType("DUPLICATE") // AIAgentStagingType | Filters staging items by type (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentProvidersV2API.ListAIAgentProviderStagingV2(context.Background(), providerId).After(after).Limit(limit).Type_(type_).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentProvidersV2API.ListAIAgentProviderStagingV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListAIAgentProviderStagingV2`: AIAgentStagingListV2
	fmt.Fprintf(os.Stdout, "Response from `AgentProvidersV2API.ListAIAgentProviderStagingV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**providerId** | **string** | ID of the AI agent provider | 

### Other Parameters

Other parameters are passed through a pointer to a apiListAIAgentProviderStagingV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **after** | **string** | The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the &#x60;Link&#x60; response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header). | 
 **limit** | **int32** | A limit on the number of objects to return | [default to 20]
 **type_** | [**AIAgentStagingType**](AIAgentStagingType.md) | Filters staging items by type | 

### Return type

[**AIAgentStagingListV2**](AIAgentStagingListV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListAIAgentProviderStatsV2

> AIAgentProviderStatsListV2 ListAIAgentProviderStatsV2(ctx).Ids(ids).Execute()

List all stats for AI agent providers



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
	ids := []string{"Inner_example"} // []string | Comma-separated list of AI agent provider IDs to fetch stats for. Maximum of 200 IDs per request.  > **Note:** Provider IDs that don't exist or have no associated agents are omitted from the response. Callers should treat any missing ID as having an `agentCount` of `0`.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentProvidersV2API.ListAIAgentProviderStatsV2(context.Background()).Ids(ids).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentProvidersV2API.ListAIAgentProviderStatsV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListAIAgentProviderStatsV2`: AIAgentProviderStatsListV2
	fmt.Fprintf(os.Stdout, "Response from `AgentProvidersV2API.ListAIAgentProviderStatsV2`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListAIAgentProviderStatsV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ids** | **[]string** | Comma-separated list of AI agent provider IDs to fetch stats for. Maximum of 200 IDs per request.  &gt; **Note:** Provider IDs that don&#39;t exist or have no associated agents are omitted from the response. Callers should treat any missing ID as having an &#x60;agentCount&#x60; of &#x60;0&#x60;. | 

### Return type

[**AIAgentProviderStatsListV2**](AIAgentProviderStatsListV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListAIAgentProvidersV2

> AIAgentProvidersV2 ListAIAgentProvidersV2(ctx).After(after).Limit(limit).Search(search).SourceInstanceName(sourceInstanceName).OrderBy(orderBy).SortOrder(sortOrder).Expand(expand).Execute()

List all AI agent providers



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
	search := "sourceName eq "salesforce" and sourceId eq "0oa1qmn4LZQQEH0wZ0g4" and status eq "ACTIVE"" // string | Searches for AI agent providers with a filtering expression. This supports the following operators: *  `eq` operator for the `id`, `sourceOrn`, `sourceId`, `sourceName`, `sourceType`, and `status` properties *  `pr` and `not ({propertyName} pr)` operators for the `schedule` property  > **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters). (optional)
	sourceInstanceName := "sourceInstanceName_example" // string | Searches for AI agent providers where the source name of the app instance contains the specified value (optional)
	orderBy := "orderBy_example" // string | Specifies the sort field for the returned list. If not specified, results are sorted by descending creation date. (optional)
	sortOrder := "sortOrder_example" // string | Specifies the sort direction when `orderBy` is set (optional) (default to "desc")
	expand := "profileMapping" // string | Valid value: `profileMapping`. If specified, each provider's profile mapping is included in the `_embedded` attribute. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentProvidersV2API.ListAIAgentProvidersV2(context.Background()).After(after).Limit(limit).Search(search).SourceInstanceName(sourceInstanceName).OrderBy(orderBy).SortOrder(sortOrder).Expand(expand).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentProvidersV2API.ListAIAgentProvidersV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListAIAgentProvidersV2`: AIAgentProvidersV2
	fmt.Fprintf(os.Stdout, "Response from `AgentProvidersV2API.ListAIAgentProvidersV2`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListAIAgentProvidersV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **after** | **string** | The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the &#x60;Link&#x60; response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header). | 
 **limit** | **int32** | A limit on the number of objects to return | [default to 20]
 **search** | **string** | Searches for AI agent providers with a filtering expression. This supports the following operators: *  &#x60;eq&#x60; operator for the &#x60;id&#x60;, &#x60;sourceOrn&#x60;, &#x60;sourceId&#x60;, &#x60;sourceName&#x60;, &#x60;sourceType&#x60;, and &#x60;status&#x60; properties *  &#x60;pr&#x60; and &#x60;not ({propertyName} pr)&#x60; operators for the &#x60;schedule&#x60; property  &gt; **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters). | 
 **sourceInstanceName** | **string** | Searches for AI agent providers where the source name of the app instance contains the specified value | 
 **orderBy** | **string** | Specifies the sort field for the returned list. If not specified, results are sorted by descending creation date. | 
 **sortOrder** | **string** | Specifies the sort direction when &#x60;orderBy&#x60; is set | [default to &quot;desc&quot;]
 **expand** | **string** | Valid value: &#x60;profileMapping&#x60;. If specified, each provider&#39;s profile mapping is included in the &#x60;_embedded&#x60; attribute. | 

### Return type

[**AIAgentProvidersV2**](AIAgentProvidersV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ReplaceAIAgentProviderProfileMappingV2

> ReplaceAIAgentProviderProfileMappingV2(ctx, providerId).Body(body).Execute()

Replace the profile mappings for an AI agent provider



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
	providerId := "aip-1a2b3c4d" // string | ID of the AI agent provider
	body := *openapiclient.NewAIAgentProviderProfileMappingV2([]openapiclient.AIAgentProviderProfileMappingProperty{*openapiclient.NewAIAgentProviderProfileMappingProperty()}) // AIAgentProviderProfileMappingV2 | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.AgentProvidersV2API.ReplaceAIAgentProviderProfileMappingV2(context.Background(), providerId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentProvidersV2API.ReplaceAIAgentProviderProfileMappingV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**providerId** | **string** | ID of the AI agent provider | 

### Other Parameters

Other parameters are passed through a pointer to a apiReplaceAIAgentProviderProfileMappingV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**AIAgentProviderProfileMappingV2**](AIAgentProviderProfileMappingV2.md) |  | 

### Return type

 (empty response body)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ReplaceAIAgentProviderSourcePrioritiesV2

> ReplaceAIAgentProviderSourcePrioritiesV2(ctx).Body(body).Execute()

Replace the integration source priority order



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
	body := *openapiclient.NewReplaceAIAgentProviderSourcePrioritiesRequestV2([]openapiclient.AIAgentProviderSourcePriorityItem{*openapiclient.NewAIAgentProviderSourcePriorityItem("Id_example")}) // ReplaceAIAgentProviderSourcePrioritiesRequestV2 | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.AgentProvidersV2API.ReplaceAIAgentProviderSourcePrioritiesV2(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentProvidersV2API.ReplaceAIAgentProviderSourcePrioritiesV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiReplaceAIAgentProviderSourcePrioritiesV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**ReplaceAIAgentProviderSourcePrioritiesRequestV2**](ReplaceAIAgentProviderSourcePrioritiesRequestV2.md) |  | 

### Return type

 (empty response body)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ReplaceAIAgentProviderV2

> AIAgentProviderV2 ReplaceAIAgentProviderV2(ctx, providerId).Body(body).Execute()

Replace an AI agent provider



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
	providerId := "aip-1a2b3c4d" // string | ID of the AI agent provider
	body := *openapiclient.NewReplaceAIAgentProviderRequestV2(map[string]interface{}{"key": interface{}(123)}) // ReplaceAIAgentProviderRequestV2 | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentProvidersV2API.ReplaceAIAgentProviderV2(context.Background(), providerId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentProvidersV2API.ReplaceAIAgentProviderV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ReplaceAIAgentProviderV2`: AIAgentProviderV2
	fmt.Fprintf(os.Stdout, "Response from `AgentProvidersV2API.ReplaceAIAgentProviderV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**providerId** | **string** | ID of the AI agent provider | 

### Other Parameters

Other parameters are passed through a pointer to a apiReplaceAIAgentProviderV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**ReplaceAIAgentProviderRequestV2**](ReplaceAIAgentProviderRequestV2.md) |  | 

### Return type

[**AIAgentProviderV2**](AIAgentProviderV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ResolveAIAgentProviderStagingItemV2

> ResolveAIAgentProviderStagingItemV2(ctx, providerId, id, action).Execute()

Resolve a staging item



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
	providerId := "aip-1a2b3c4d" // string | ID of the AI agent provider
	id := "aic-1a2b3c4d" // string | ID of the staging item
	action := "action_example" // string | The action to perform on the staging item

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.AgentProvidersV2API.ResolveAIAgentProviderStagingItemV2(context.Background(), providerId, id, action).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentProvidersV2API.ResolveAIAgentProviderStagingItemV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**providerId** | **string** | ID of the AI agent provider | 
**id** | **string** | ID of the staging item | 
**action** | **string** | The action to perform on the staging item | 

### Other Parameters

Other parameters are passed through a pointer to a apiResolveAIAgentProviderStagingItemV2Request struct via the builder pattern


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


## ResolveAIAgentProviderStagingItemsV2

> ResolveAIAgentProviderStagingItemsV2(ctx, providerId, action).Body(body).Execute()

Resolve multiple staging items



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
	providerId := "aip-1a2b3c4d" // string | ID of the AI agent provider
	action := "action_example" // string | The action to perform on the staging item
	body := *openapiclient.NewAIAgentStagingBulkActionRequestV2([]string{"Ids_example"}) // AIAgentStagingBulkActionRequestV2 | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.AgentProvidersV2API.ResolveAIAgentProviderStagingItemsV2(context.Background(), providerId, action).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentProvidersV2API.ResolveAIAgentProviderStagingItemsV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**providerId** | **string** | ID of the AI agent provider | 
**action** | **string** | The action to perform on the staging item | 

### Other Parameters

Other parameters are passed through a pointer to a apiResolveAIAgentProviderStagingItemsV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **body** | [**AIAgentStagingBulkActionRequestV2**](AIAgentStagingBulkActionRequestV2.md) |  | 

### Return type

 (empty response body)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## StartAIAgentProviderImportV2

> StartAIAgentProviderImportV2(ctx, providerId).Execute()

Start the import of an AI agent provider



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
	providerId := "aip-1a2b3c4d" // string | ID of the AI agent provider

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.AgentProvidersV2API.StartAIAgentProviderImportV2(context.Background(), providerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentProvidersV2API.StartAIAgentProviderImportV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**providerId** | **string** | ID of the AI agent provider | 

### Other Parameters

Other parameters are passed through a pointer to a apiStartAIAgentProviderImportV2Request struct via the builder pattern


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


## UpdateAIAgentProviderV2

> AIAgentProviderV2 UpdateAIAgentProviderV2(ctx, providerId).Body(body).Execute()

Update an AI agent provider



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
	providerId := "aip-1a2b3c4d" // string | ID of the AI agent provider
	body := *openapiclient.NewUpdateAIAgentProviderRequestV2() // UpdateAIAgentProviderRequestV2 | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentProvidersV2API.UpdateAIAgentProviderV2(context.Background(), providerId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentProvidersV2API.UpdateAIAgentProviderV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateAIAgentProviderV2`: AIAgentProviderV2
	fmt.Fprintf(os.Stdout, "Response from `AgentProvidersV2API.UpdateAIAgentProviderV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**providerId** | **string** | ID of the AI agent provider | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateAIAgentProviderV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**UpdateAIAgentProviderRequestV2**](UpdateAIAgentProviderRequestV2.md) |  | 

### Return type

[**AIAgentProviderV2**](AIAgentProviderV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/merge-patch+json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ValidateAIAgentProviderV2

> ValidateAIAgentProviderV2(ctx).Body(body).Execute()

Validate an AI agent provider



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
	body := *openapiclient.NewValidateAIAgentProviderRequestV2(map[string]interface{}{"key": interface{}(123)}, "SourceOrn_example") // ValidateAIAgentProviderRequestV2 | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.AgentProvidersV2API.ValidateAIAgentProviderV2(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentProvidersV2API.ValidateAIAgentProviderV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiValidateAIAgentProviderV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**ValidateAIAgentProviderRequestV2**](ValidateAIAgentProviderRequestV2.md) |  | 

### Return type

 (empty response body)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

