# \A2AServerRegistrationV2API

All URIs are relative to *https://subdomain.okta.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AddA2AServerAuthorizationServerV2**](A2AServerRegistrationV2API.md#AddA2AServerAuthorizationServerV2) | **Post** /resource-servers/api/v2/a2a-servers/{a2aServerId}/authorization-servers | Add an authorization server to an A2A server
[**GetA2AServerAuthorizationServerV2**](A2AServerRegistrationV2API.md#GetA2AServerAuthorizationServerV2) | **Get** /resource-servers/api/v2/a2a-servers/{a2aServerId}/authorization-servers/{authorizationServerId} | Retrieve an authorization server link for an A2A server
[**GetA2AServerV2**](A2AServerRegistrationV2API.md#GetA2AServerV2) | **Get** /resource-servers/api/v2/a2a-servers/{a2aServerId} | Retrieve an A2A server
[**ListA2AServerAuthorizationServersV2**](A2AServerRegistrationV2API.md#ListA2AServerAuthorizationServersV2) | **Get** /resource-servers/api/v2/a2a-servers/{a2aServerId}/authorization-servers | List all authorization server links for an A2A server
[**ListA2AServersV2**](A2AServerRegistrationV2API.md#ListA2AServersV2) | **Get** /resource-servers/api/v2/a2a-servers | List all A2A servers
[**RemoveA2AServerAuthorizationServerV2**](A2AServerRegistrationV2API.md#RemoveA2AServerAuthorizationServerV2) | **Delete** /resource-servers/api/v2/a2a-servers/{a2aServerId}/authorization-servers/{authorizationServerId} | Remove an authorization server from an A2A server



## AddA2AServerAuthorizationServerV2

> ResourceServerAuthorizationServerLinkV2 AddA2AServerAuthorizationServerV2(ctx, a2aServerId).Body(body).Execute()

Add an authorization server to an A2A server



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
	a2aServerId := "wlpx9jQ16k9V8IFEL0g3" // string | ID of an A2A server
	body := *openapiclient.NewLinkResourceServerAuthorizationServerRequestV2("orn:okta:directory:00o1gjjp4jsdR3Sww4x7:external-authorization-servers:easMa1nU2aL3p0g4zrZb") // LinkResourceServerAuthorizationServerRequestV2 | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.A2AServerRegistrationV2API.AddA2AServerAuthorizationServerV2(context.Background(), a2aServerId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `A2AServerRegistrationV2API.AddA2AServerAuthorizationServerV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddA2AServerAuthorizationServerV2`: ResourceServerAuthorizationServerLinkV2
	fmt.Fprintf(os.Stdout, "Response from `A2AServerRegistrationV2API.AddA2AServerAuthorizationServerV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**a2aServerId** | **string** | ID of an A2A server | 

### Other Parameters

Other parameters are passed through a pointer to a apiAddA2AServerAuthorizationServerV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**LinkResourceServerAuthorizationServerRequestV2**](LinkResourceServerAuthorizationServerRequestV2.md) |  | 

### Return type

[**ResourceServerAuthorizationServerLinkV2**](ResourceServerAuthorizationServerLinkV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetA2AServerAuthorizationServerV2

> ResourceServerAuthorizationServerLinkV2 GetA2AServerAuthorizationServerV2(ctx, a2aServerId, authorizationServerId).Execute()

Retrieve an authorization server link for an A2A server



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
	a2aServerId := "wlpx9jQ16k9V8IFEL0g3" // string | ID of an A2A server
	authorizationServerId := "eas8nUa7p0g4zrZbs2f4" // string | ID of an authorization server

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.A2AServerRegistrationV2API.GetA2AServerAuthorizationServerV2(context.Background(), a2aServerId, authorizationServerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `A2AServerRegistrationV2API.GetA2AServerAuthorizationServerV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetA2AServerAuthorizationServerV2`: ResourceServerAuthorizationServerLinkV2
	fmt.Fprintf(os.Stdout, "Response from `A2AServerRegistrationV2API.GetA2AServerAuthorizationServerV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**a2aServerId** | **string** | ID of an A2A server | 
**authorizationServerId** | **string** | ID of an authorization server | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetA2AServerAuthorizationServerV2Request struct via the builder pattern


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


## GetA2AServerV2

> A2AServerV2 GetA2AServerV2(ctx, a2aServerId).Execute()

Retrieve an A2A server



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
	a2aServerId := "wlpx9jQ16k9V8IFEL0g3" // string | ID of an A2A server

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.A2AServerRegistrationV2API.GetA2AServerV2(context.Background(), a2aServerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `A2AServerRegistrationV2API.GetA2AServerV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetA2AServerV2`: A2AServerV2
	fmt.Fprintf(os.Stdout, "Response from `A2AServerRegistrationV2API.GetA2AServerV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**a2aServerId** | **string** | ID of an A2A server | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetA2AServerV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**A2AServerV2**](A2AServerV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListA2AServerAuthorizationServersV2

> ResourceServerAuthorizationServerLinkListV2 ListA2AServerAuthorizationServersV2(ctx, a2aServerId).After(after).Limit(limit).Filter(filter).Execute()

List all authorization server links for an A2A server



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
	a2aServerId := "wlpx9jQ16k9V8IFEL0g3" // string | ID of an A2A server
	after := "after_example" // string | The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the `Link` response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header). (optional)
	limit := int32(56) // int32 | A limit on the number of objects to return (optional) (default to 20)
	filter := "status eq "ACTIVE"" // string | Filters the results with a filtering expression. This supports the following operators: *  `eq` operator for the `status` property  > **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters). (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.A2AServerRegistrationV2API.ListA2AServerAuthorizationServersV2(context.Background(), a2aServerId).After(after).Limit(limit).Filter(filter).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `A2AServerRegistrationV2API.ListA2AServerAuthorizationServersV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListA2AServerAuthorizationServersV2`: ResourceServerAuthorizationServerLinkListV2
	fmt.Fprintf(os.Stdout, "Response from `A2AServerRegistrationV2API.ListA2AServerAuthorizationServersV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**a2aServerId** | **string** | ID of an A2A server | 

### Other Parameters

Other parameters are passed through a pointer to a apiListA2AServerAuthorizationServersV2Request struct via the builder pattern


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


## ListA2AServersV2

> ListA2AServersV2200Response ListA2AServersV2(ctx).After(after).Limit(limit).Search(search).Execute()

List all A2A servers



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
	search := "resourceUrl eq "https://demo-agent.example.com"" // string | Searches for A2A servers with a filtering expression. This supports the following operators: *  `sw`, `co` and `eq` operator for the `resourceUrl` property  > **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters). (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.A2AServerRegistrationV2API.ListA2AServersV2(context.Background()).After(after).Limit(limit).Search(search).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `A2AServerRegistrationV2API.ListA2AServersV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListA2AServersV2`: ListA2AServersV2200Response
	fmt.Fprintf(os.Stdout, "Response from `A2AServerRegistrationV2API.ListA2AServersV2`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListA2AServersV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **after** | **string** | The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the &#x60;Link&#x60; response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header). | 
 **limit** | **int32** | A limit on the number of objects to return | [default to 20]
 **search** | **string** | Searches for A2A servers with a filtering expression. This supports the following operators: *  &#x60;sw&#x60;, &#x60;co&#x60; and &#x60;eq&#x60; operator for the &#x60;resourceUrl&#x60; property  &gt; **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters). | 

### Return type

[**ListA2AServersV2200Response**](ListA2AServersV2200Response.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RemoveA2AServerAuthorizationServerV2

> RemoveA2AServerAuthorizationServerV2(ctx, a2aServerId, authorizationServerId).Execute()

Remove an authorization server from an A2A server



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
	a2aServerId := "wlpx9jQ16k9V8IFEL0g3" // string | ID of an A2A server
	authorizationServerId := "eas8nUa7p0g4zrZbs2f4" // string | ID of an authorization server

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.A2AServerRegistrationV2API.RemoveA2AServerAuthorizationServerV2(context.Background(), a2aServerId, authorizationServerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `A2AServerRegistrationV2API.RemoveA2AServerAuthorizationServerV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**a2aServerId** | **string** | ID of an A2A server | 
**authorizationServerId** | **string** | ID of an authorization server | 

### Other Parameters

Other parameters are passed through a pointer to a apiRemoveA2AServerAuthorizationServerV2Request struct via the builder pattern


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

