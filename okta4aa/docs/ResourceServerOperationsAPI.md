# \ResourceServerOperationsAPI

All URIs are relative to *https://subdomain.okta.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetResourceServerOperation**](ResourceServerOperationsAPI.md#GetResourceServerOperation) | **Get** /resource-servers/api/v1/operations/{operationId} | Retrieve a resource server operation
[**ListResourceServerOperations**](ResourceServerOperationsAPI.md#ListResourceServerOperations) | **Get** /resource-servers/api/v1/operations | List all resource server operations



## GetResourceServerOperation

> ResourceServerOperationResponse GetResourceServerOperation(ctx, operationId).Execute()

Retrieve a resource server operation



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
	operationId := "op-1a2b3c4d" // string | ID of the resource server operation

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ResourceServerOperationsAPI.GetResourceServerOperation(context.Background(), operationId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ResourceServerOperationsAPI.GetResourceServerOperation``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetResourceServerOperation`: ResourceServerOperationResponse
	fmt.Fprintf(os.Stdout, "Response from `ResourceServerOperationsAPI.GetResourceServerOperation`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**operationId** | **string** | ID of the resource server operation | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetResourceServerOperationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ResourceServerOperationResponse**](ResourceServerOperationResponse.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListResourceServerOperations

> ResourceServerOperationListResponse ListResourceServerOperations(ctx).After(after).Limit(limit).Execute()

List all resource server operations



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ResourceServerOperationsAPI.ListResourceServerOperations(context.Background()).After(after).Limit(limit).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ResourceServerOperationsAPI.ListResourceServerOperations``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListResourceServerOperations`: ResourceServerOperationListResponse
	fmt.Fprintf(os.Stdout, "Response from `ResourceServerOperationsAPI.ListResourceServerOperations`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListResourceServerOperationsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **after** | **string** | The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the &#x60;Link&#x60; response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header). | 
 **limit** | **int32** | A limit on the number of objects to return | [default to 20]

### Return type

[**ResourceServerOperationListResponse**](ResourceServerOperationListResponse.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

