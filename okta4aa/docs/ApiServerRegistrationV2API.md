# \ApiServerRegistrationV2API

All URIs are relative to *https://subdomain.okta.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ActivateApiServerV2**](ApiServerRegistrationV2API.md#ActivateApiServerV2) | **Post** /resource-servers/api/v2/api-servers/{apiServerId}/lifecycle/activate | Activate an API server
[**AddApiServerAuthorizationServerV2**](ApiServerRegistrationV2API.md#AddApiServerAuthorizationServerV2) | **Post** /resource-servers/api/v2/api-servers/{apiServerId}/authorization-servers | Add an authorization server to an API server
[**DeactivateApiServerV2**](ApiServerRegistrationV2API.md#DeactivateApiServerV2) | **Post** /resource-servers/api/v2/api-servers/{apiServerId}/lifecycle/deactivate | Deactivate an API server
[**DeleteApiServerV2**](ApiServerRegistrationV2API.md#DeleteApiServerV2) | **Delete** /resource-servers/api/v2/api-servers/{apiServerId} | Delete an API server
[**GetApiServerAuthorizationServerV2**](ApiServerRegistrationV2API.md#GetApiServerAuthorizationServerV2) | **Get** /resource-servers/api/v2/api-servers/{apiServerId}/authorization-servers/{authorizationServerId} | Retrieve an authorization server link for an API server
[**GetApiServerV2**](ApiServerRegistrationV2API.md#GetApiServerV2) | **Get** /resource-servers/api/v2/api-servers/{apiServerId} | Retrieve an API server
[**ListApiServerAuthorizationServersV2**](ApiServerRegistrationV2API.md#ListApiServerAuthorizationServersV2) | **Get** /resource-servers/api/v2/api-servers/{apiServerId}/authorization-servers | List all authorization server links for an API server
[**ListApiServersV2**](ApiServerRegistrationV2API.md#ListApiServersV2) | **Get** /resource-servers/api/v2/api-servers | List all API servers
[**RegisterApiServerV2**](ApiServerRegistrationV2API.md#RegisterApiServerV2) | **Post** /resource-servers/api/v2/api-servers | Register an API server
[**RemoveApiServerAuthorizationServerV2**](ApiServerRegistrationV2API.md#RemoveApiServerAuthorizationServerV2) | **Delete** /resource-servers/api/v2/api-servers/{apiServerId}/authorization-servers/{authorizationServerId} | Remove an authorization server from an API server
[**UpdateApiServerV2**](ApiServerRegistrationV2API.md#UpdateApiServerV2) | **Patch** /resource-servers/api/v2/api-servers/{apiServerId} | Update an API server



## ActivateApiServerV2

> ApiServerV2 ActivateApiServerV2(ctx, apiServerId).Execute()

Activate an API server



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
	apiServerId := "api8nUa7p0g4zrZbs2f4" // string | ID of an API server

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApiServerRegistrationV2API.ActivateApiServerV2(context.Background(), apiServerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApiServerRegistrationV2API.ActivateApiServerV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ActivateApiServerV2`: ApiServerV2
	fmt.Fprintf(os.Stdout, "Response from `ApiServerRegistrationV2API.ActivateApiServerV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**apiServerId** | **string** | ID of an API server | 

### Other Parameters

Other parameters are passed through a pointer to a apiActivateApiServerV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ApiServerV2**](ApiServerV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AddApiServerAuthorizationServerV2

> ApiServerAuthorizationServerLinkV2 AddApiServerAuthorizationServerV2(ctx, apiServerId).Body(body).Execute()

Add an authorization server to an API server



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
	apiServerId := "api8nUa7p0g4zrZbs2f4" // string | ID of an API server
	body := *openapiclient.NewLinkResourceServerAuthorizationServerRequestV2("orn:okta:directory:00o1gjjp4jsdR3Sww4x7:external-authorization-servers:easMa1nU2aL3p0g4zrZb") // LinkResourceServerAuthorizationServerRequestV2 | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApiServerRegistrationV2API.AddApiServerAuthorizationServerV2(context.Background(), apiServerId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApiServerRegistrationV2API.AddApiServerAuthorizationServerV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddApiServerAuthorizationServerV2`: ApiServerAuthorizationServerLinkV2
	fmt.Fprintf(os.Stdout, "Response from `ApiServerRegistrationV2API.AddApiServerAuthorizationServerV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**apiServerId** | **string** | ID of an API server | 

### Other Parameters

Other parameters are passed through a pointer to a apiAddApiServerAuthorizationServerV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**LinkResourceServerAuthorizationServerRequestV2**](LinkResourceServerAuthorizationServerRequestV2.md) |  | 

### Return type

[**ApiServerAuthorizationServerLinkV2**](ApiServerAuthorizationServerLinkV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeactivateApiServerV2

> ApiServerV2 DeactivateApiServerV2(ctx, apiServerId).Execute()

Deactivate an API server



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
	apiServerId := "api8nUa7p0g4zrZbs2f4" // string | ID of an API server

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApiServerRegistrationV2API.DeactivateApiServerV2(context.Background(), apiServerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApiServerRegistrationV2API.DeactivateApiServerV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeactivateApiServerV2`: ApiServerV2
	fmt.Fprintf(os.Stdout, "Response from `ApiServerRegistrationV2API.DeactivateApiServerV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**apiServerId** | **string** | ID of an API server | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeactivateApiServerV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ApiServerV2**](ApiServerV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteApiServerV2

> DeleteApiServerV2(ctx, apiServerId).Execute()

Delete an API server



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
	apiServerId := "api8nUa7p0g4zrZbs2f4" // string | ID of an API server

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.ApiServerRegistrationV2API.DeleteApiServerV2(context.Background(), apiServerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApiServerRegistrationV2API.DeleteApiServerV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**apiServerId** | **string** | ID of an API server | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteApiServerV2Request struct via the builder pattern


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


## GetApiServerAuthorizationServerV2

> ApiServerAuthorizationServerLinkV2 GetApiServerAuthorizationServerV2(ctx, apiServerId, authorizationServerId).Execute()

Retrieve an authorization server link for an API server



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
	apiServerId := "api8nUa7p0g4zrZbs2f4" // string | ID of an API server
	authorizationServerId := "eas8nUa7p0g4zrZbs2f4" // string | ID of an authorization server

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApiServerRegistrationV2API.GetApiServerAuthorizationServerV2(context.Background(), apiServerId, authorizationServerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApiServerRegistrationV2API.GetApiServerAuthorizationServerV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetApiServerAuthorizationServerV2`: ApiServerAuthorizationServerLinkV2
	fmt.Fprintf(os.Stdout, "Response from `ApiServerRegistrationV2API.GetApiServerAuthorizationServerV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**apiServerId** | **string** | ID of an API server | 
**authorizationServerId** | **string** | ID of an authorization server | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetApiServerAuthorizationServerV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**ApiServerAuthorizationServerLinkV2**](ApiServerAuthorizationServerLinkV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetApiServerV2

> ApiServerV2 GetApiServerV2(ctx, apiServerId).Execute()

Retrieve an API server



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
	apiServerId := "api8nUa7p0g4zrZbs2f4" // string | ID of an API server

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApiServerRegistrationV2API.GetApiServerV2(context.Background(), apiServerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApiServerRegistrationV2API.GetApiServerV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetApiServerV2`: ApiServerV2
	fmt.Fprintf(os.Stdout, "Response from `ApiServerRegistrationV2API.GetApiServerV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**apiServerId** | **string** | ID of an API server | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetApiServerV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ApiServerV2**](ApiServerV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListApiServerAuthorizationServersV2

> ApiServerAuthorizationServerLinkListV2 ListApiServerAuthorizationServersV2(ctx, apiServerId).After(after).Limit(limit).Filter(filter).Execute()

List all authorization server links for an API server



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
	apiServerId := "api8nUa7p0g4zrZbs2f4" // string | ID of an API server
	after := "after_example" // string | The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the `Link` response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header). (optional)
	limit := int32(56) // int32 | A limit on the number of objects to return (optional) (default to 20)
	filter := "status eq "ACTIVE"" // string | Filters the results with a filtering expression. This supports the following operators: *  `eq` operator for the `status` property  > **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters). (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApiServerRegistrationV2API.ListApiServerAuthorizationServersV2(context.Background(), apiServerId).After(after).Limit(limit).Filter(filter).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApiServerRegistrationV2API.ListApiServerAuthorizationServersV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListApiServerAuthorizationServersV2`: ApiServerAuthorizationServerLinkListV2
	fmt.Fprintf(os.Stdout, "Response from `ApiServerRegistrationV2API.ListApiServerAuthorizationServersV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**apiServerId** | **string** | ID of an API server | 

### Other Parameters

Other parameters are passed through a pointer to a apiListApiServerAuthorizationServersV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **after** | **string** | The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the &#x60;Link&#x60; response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header). | 
 **limit** | **int32** | A limit on the number of objects to return | [default to 20]
 **filter** | **string** | Filters the results with a filtering expression. This supports the following operators: *  &#x60;eq&#x60; operator for the &#x60;status&#x60; property  &gt; **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters). | 

### Return type

[**ApiServerAuthorizationServerLinkListV2**](ApiServerAuthorizationServerLinkListV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListApiServersV2

> ListApiServersV2200Response ListApiServersV2(ctx).After(after).Limit(limit).Search(search).Execute()

List all API servers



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
	search := "metadata.displayName sw "Example" and status eq "ACTIVE"" // string | Searches for API servers with a filtering expression. The expression supports the following [operators](https://developer.okta.com/docs/api/#operators) and properties: *  `eq` operator for the `status` property *  `sw`, `co`, and `eq` operator for the `metadata.displayName` property  > **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters). (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApiServerRegistrationV2API.ListApiServersV2(context.Background()).After(after).Limit(limit).Search(search).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApiServerRegistrationV2API.ListApiServersV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListApiServersV2`: ListApiServersV2200Response
	fmt.Fprintf(os.Stdout, "Response from `ApiServerRegistrationV2API.ListApiServersV2`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListApiServersV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **after** | **string** | The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the &#x60;Link&#x60; response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header). | 
 **limit** | **int32** | A limit on the number of objects to return | [default to 20]
 **search** | **string** | Searches for API servers with a filtering expression. The expression supports the following [operators](https://developer.okta.com/docs/api/#operators) and properties: *  &#x60;eq&#x60; operator for the &#x60;status&#x60; property *  &#x60;sw&#x60;, &#x60;co&#x60;, and &#x60;eq&#x60; operator for the &#x60;metadata.displayName&#x60; property  &gt; **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters). | 

### Return type

[**ListApiServersV2200Response**](ListApiServersV2200Response.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RegisterApiServerV2

> ApiServerV2 RegisterApiServerV2(ctx).Body(body).Execute()

Register an API server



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
	body := *openapiclient.NewCreateApiServerRequestV2("https://api.example.com") // CreateApiServerRequestV2 | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApiServerRegistrationV2API.RegisterApiServerV2(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApiServerRegistrationV2API.RegisterApiServerV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RegisterApiServerV2`: ApiServerV2
	fmt.Fprintf(os.Stdout, "Response from `ApiServerRegistrationV2API.RegisterApiServerV2`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiRegisterApiServerV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**CreateApiServerRequestV2**](CreateApiServerRequestV2.md) |  | 

### Return type

[**ApiServerV2**](ApiServerV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RemoveApiServerAuthorizationServerV2

> RemoveApiServerAuthorizationServerV2(ctx, apiServerId, authorizationServerId).Execute()

Remove an authorization server from an API server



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
	apiServerId := "api8nUa7p0g4zrZbs2f4" // string | ID of an API server
	authorizationServerId := "eas8nUa7p0g4zrZbs2f4" // string | ID of an authorization server

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.ApiServerRegistrationV2API.RemoveApiServerAuthorizationServerV2(context.Background(), apiServerId, authorizationServerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApiServerRegistrationV2API.RemoveApiServerAuthorizationServerV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**apiServerId** | **string** | ID of an API server | 
**authorizationServerId** | **string** | ID of an authorization server | 

### Other Parameters

Other parameters are passed through a pointer to a apiRemoveApiServerAuthorizationServerV2Request struct via the builder pattern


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


## UpdateApiServerV2

> ApiServerV2 UpdateApiServerV2(ctx, apiServerId).Body(body).Execute()

Update an API server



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
	apiServerId := "api8nUa7p0g4zrZbs2f4" // string | ID of an API server
	body := *openapiclient.NewPatchApiServerRequestV2() // PatchApiServerRequestV2 |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ApiServerRegistrationV2API.UpdateApiServerV2(context.Background(), apiServerId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApiServerRegistrationV2API.UpdateApiServerV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateApiServerV2`: ApiServerV2
	fmt.Fprintf(os.Stdout, "Response from `ApiServerRegistrationV2API.UpdateApiServerV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**apiServerId** | **string** | ID of an API server | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateApiServerV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**PatchApiServerRequestV2**](PatchApiServerRequestV2.md) |  | 

### Return type

[**ApiServerV2**](ApiServerV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/merge-patch+json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

