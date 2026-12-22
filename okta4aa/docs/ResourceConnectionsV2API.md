# \ResourceConnectionsV2API

All URIs are relative to *https://subdomain.okta.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ActivateResourceConnectionV2**](ResourceConnectionsV2API.md#ActivateResourceConnectionV2) | **Post** /resource-connections/api/v2/connections/{connectionId}/lifecycle/activate | Activate a resource connection
[**CreateResourceConnectionV2**](ResourceConnectionsV2API.md#CreateResourceConnectionV2) | **Post** /resource-connections/api/v2/connections | Create a resource connection
[**DeactivateResourceConnectionV2**](ResourceConnectionsV2API.md#DeactivateResourceConnectionV2) | **Post** /resource-connections/api/v2/connections/{connectionId}/lifecycle/deactivate | Deactivate a resource connection
[**DeleteResourceConnectionV2**](ResourceConnectionsV2API.md#DeleteResourceConnectionV2) | **Delete** /resource-connections/api/v2/connections/{connectionId} | Delete a resource connection
[**GetResourceConnectionV2**](ResourceConnectionsV2API.md#GetResourceConnectionV2) | **Get** /resource-connections/api/v2/connections/{connectionId} | Retrieve a resource connection
[**ListPotentialConnectionsV2**](ResourceConnectionsV2API.md#ListPotentialConnectionsV2) | **Get** /resource-connections/api/v2/potential-connections | List all potential connections
[**ListResourceConnectionsV2**](ResourceConnectionsV2API.md#ListResourceConnectionsV2) | **Get** /resource-connections/api/v2/connections | List all resource connections
[**UpdateResourceConnectionV2**](ResourceConnectionsV2API.md#UpdateResourceConnectionV2) | **Patch** /resource-connections/api/v2/connections/{connectionId} | Update a resource connection



## ActivateResourceConnectionV2

> ResourceConnectionV2 ActivateResourceConnectionV2(ctx, connectionId).Execute()

Activate a resource connection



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
	connectionId := "rcn1a2b3c4d5e6f7g8h9" // string | ID of the resource connection

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ResourceConnectionsV2API.ActivateResourceConnectionV2(context.Background(), connectionId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ResourceConnectionsV2API.ActivateResourceConnectionV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ActivateResourceConnectionV2`: ResourceConnectionV2
	fmt.Fprintf(os.Stdout, "Response from `ResourceConnectionsV2API.ActivateResourceConnectionV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**connectionId** | **string** | ID of the resource connection | 

### Other Parameters

Other parameters are passed through a pointer to a apiActivateResourceConnectionV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ResourceConnectionV2**](ResourceConnectionV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateResourceConnectionV2

> ResourceConnectionV2 CreateResourceConnectionV2(ctx).Body(body).Execute()

Create a resource connection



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
	body := *openapiclient.NewResourceConnectionV2(*openapiclient.NewResourceConnectionActorV2("wlpkhjm0jnDp8RrUu0g4"), "rcn1a2b3c4d5e6f7g8h9", "orn:okta:idp:00o1n8sbwArJ7OQRw406:connections:rcn1a2b3c4d5e6f7g8h9", openapiclient.ResourceConnectionProtocolV2{ResourceConnectionIdentityAssertionProtocolV2: openapiclient.NewResourceConnectionIdentityAssertionProtocolV2(openapiclient.ResourceConnectionIdentityAssertionProtocolTypeV2("IDENTITY_ASSERTION"))}, openapiclient.ResourceConnectionStatusV2("ACTIVE")) // ResourceConnectionV2 | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ResourceConnectionsV2API.CreateResourceConnectionV2(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ResourceConnectionsV2API.CreateResourceConnectionV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateResourceConnectionV2`: ResourceConnectionV2
	fmt.Fprintf(os.Stdout, "Response from `ResourceConnectionsV2API.CreateResourceConnectionV2`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateResourceConnectionV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**ResourceConnectionV2**](ResourceConnectionV2.md) |  | 

### Return type

[**ResourceConnectionV2**](ResourceConnectionV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeactivateResourceConnectionV2

> ResourceConnectionV2 DeactivateResourceConnectionV2(ctx, connectionId).Execute()

Deactivate a resource connection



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
	connectionId := "rcn1a2b3c4d5e6f7g8h9" // string | ID of the resource connection

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ResourceConnectionsV2API.DeactivateResourceConnectionV2(context.Background(), connectionId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ResourceConnectionsV2API.DeactivateResourceConnectionV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeactivateResourceConnectionV2`: ResourceConnectionV2
	fmt.Fprintf(os.Stdout, "Response from `ResourceConnectionsV2API.DeactivateResourceConnectionV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**connectionId** | **string** | ID of the resource connection | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeactivateResourceConnectionV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ResourceConnectionV2**](ResourceConnectionV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteResourceConnectionV2

> DeleteResourceConnectionV2(ctx, connectionId).Execute()

Delete a resource connection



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
	connectionId := "rcn1a2b3c4d5e6f7g8h9" // string | ID of the resource connection

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.ResourceConnectionsV2API.DeleteResourceConnectionV2(context.Background(), connectionId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ResourceConnectionsV2API.DeleteResourceConnectionV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**connectionId** | **string** | ID of the resource connection | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteResourceConnectionV2Request struct via the builder pattern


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


## GetResourceConnectionV2

> ResourceConnectionV2 GetResourceConnectionV2(ctx, connectionId).Links(links).Execute()

Retrieve a resource connection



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
	connectionId := "rcn1a2b3c4d5e6f7g8h9" // string | ID of the resource connection
	links := "web" // string | Specifies the links to include in the `_links` object of each nested object in the response (`resource`, `resource.appInstance`, and `authorizationServer`). `ALL` includes all available links. `web` includes `_links.web`, the absolute URL of the object's page in the Admin Console or in Okta Privileged Access. Separate values with commas. Values are case-sensitive.  When omitted, the response has no per-object `_links`. The `_links.self` and `_links.next` of a list are always returned. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ResourceConnectionsV2API.GetResourceConnectionV2(context.Background(), connectionId).Links(links).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ResourceConnectionsV2API.GetResourceConnectionV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetResourceConnectionV2`: ResourceConnectionV2
	fmt.Fprintf(os.Stdout, "Response from `ResourceConnectionsV2API.GetResourceConnectionV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**connectionId** | **string** | ID of the resource connection | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetResourceConnectionV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **links** | **string** | Specifies the links to include in the &#x60;_links&#x60; object of each nested object in the response (&#x60;resource&#x60;, &#x60;resource.appInstance&#x60;, and &#x60;authorizationServer&#x60;). &#x60;ALL&#x60; includes all available links. &#x60;web&#x60; includes &#x60;_links.web&#x60;, the absolute URL of the object&#39;s page in the Admin Console or in Okta Privileged Access. Separate values with commas. Values are case-sensitive.  When omitted, the response has no per-object &#x60;_links&#x60;. The &#x60;_links.self&#x60; and &#x60;_links.next&#x60; of a list are always returned. | 

### Return type

[**ResourceConnectionV2**](ResourceConnectionV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListPotentialConnectionsV2

> PotentialConnectionListV2 ListPotentialConnectionsV2(ctx).After(after).Limit(limit).Search(search).Match(match).Execute()

List all potential connections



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
	search := "actor.wlpId eq "wlpkhjm0jnDp8RrUu0g4"" // string | Searches for potential connections with a [filter](/#filter) expression. The expression supports the `eq` operator and the `and` composition with the following properties, unless noted: * `actor.wlpId`: forward query. If `actor.wlpId` doesn't match a known workload principal, the request returns a `400` error. * `resource.orn`: reverse query. Returns one row per (`actor`, `protocol`) pair. If `resource.orn` doesn't match a known resource, the request returns a `400` error. * `resource.appInstance.orn`: candidates for the resources of an app instance. Only `API_SERVER` and `SERVICE_ACCOUNT` resources have an app instance, so rows of other resource types never match. Use `resource.resourceType` or `actor.wlpId` to narrow the results. * `resource.resourceType` * `protocol.protocolType` * `resource`: supports only `resource pr` and `not (resource pr)`. Custom authorization server candidates have no `resource`. To list them, use `not (resource pr)` with `protocol.protocolType eq \"IDENTITY_ASSERTION\"`. Other uses of `not` return a `400` error.  These expressions return a `400` error: * A property that's used more than once * A blank or non-string value * The `or` operator * `resource.appInstance.orn` with `resource.orn`, or a `resource.appInstance.orn` value that isn't an app instance ORN * `resource.resourceType` that differs from the type of the `resource.orn` value * `not (resource pr)` with `resource.orn`, `resource.resourceType`, or `resource.appInstance.orn`  > **Note:** Query parameter percent encoding is required. See [Special characters](https://developer.okta.com/docs/api/#special-characters). (optional)
	match := "prod" // string | A case-insensitive substring for fuzzy-match that's prefix-friendly. Use `match` with forward queries (`actor.wlpId eq`). It doesn't apply to reverse queries (`resource.orn eq`). (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ResourceConnectionsV2API.ListPotentialConnectionsV2(context.Background()).After(after).Limit(limit).Search(search).Match(match).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ResourceConnectionsV2API.ListPotentialConnectionsV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListPotentialConnectionsV2`: PotentialConnectionListV2
	fmt.Fprintf(os.Stdout, "Response from `ResourceConnectionsV2API.ListPotentialConnectionsV2`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListPotentialConnectionsV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **after** | **string** | The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the &#x60;Link&#x60; response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header). | 
 **limit** | **int32** | A limit on the number of objects to return | [default to 20]
 **search** | **string** | Searches for potential connections with a [filter](/#filter) expression. The expression supports the &#x60;eq&#x60; operator and the &#x60;and&#x60; composition with the following properties, unless noted: * &#x60;actor.wlpId&#x60;: forward query. If &#x60;actor.wlpId&#x60; doesn&#39;t match a known workload principal, the request returns a &#x60;400&#x60; error. * &#x60;resource.orn&#x60;: reverse query. Returns one row per (&#x60;actor&#x60;, &#x60;protocol&#x60;) pair. If &#x60;resource.orn&#x60; doesn&#39;t match a known resource, the request returns a &#x60;400&#x60; error. * &#x60;resource.appInstance.orn&#x60;: candidates for the resources of an app instance. Only &#x60;API_SERVER&#x60; and &#x60;SERVICE_ACCOUNT&#x60; resources have an app instance, so rows of other resource types never match. Use &#x60;resource.resourceType&#x60; or &#x60;actor.wlpId&#x60; to narrow the results. * &#x60;resource.resourceType&#x60; * &#x60;protocol.protocolType&#x60; * &#x60;resource&#x60;: supports only &#x60;resource pr&#x60; and &#x60;not (resource pr)&#x60;. Custom authorization server candidates have no &#x60;resource&#x60;. To list them, use &#x60;not (resource pr)&#x60; with &#x60;protocol.protocolType eq \&quot;IDENTITY_ASSERTION\&quot;&#x60;. Other uses of &#x60;not&#x60; return a &#x60;400&#x60; error.  These expressions return a &#x60;400&#x60; error: * A property that&#39;s used more than once * A blank or non-string value * The &#x60;or&#x60; operator * &#x60;resource.appInstance.orn&#x60; with &#x60;resource.orn&#x60;, or a &#x60;resource.appInstance.orn&#x60; value that isn&#39;t an app instance ORN * &#x60;resource.resourceType&#x60; that differs from the type of the &#x60;resource.orn&#x60; value * &#x60;not (resource pr)&#x60; with &#x60;resource.orn&#x60;, &#x60;resource.resourceType&#x60;, or &#x60;resource.appInstance.orn&#x60;  &gt; **Note:** Query parameter percent encoding is required. See [Special characters](https://developer.okta.com/docs/api/#special-characters). | 
 **match** | **string** | A case-insensitive substring for fuzzy-match that&#39;s prefix-friendly. Use &#x60;match&#x60; with forward queries (&#x60;actor.wlpId eq&#x60;). It doesn&#39;t apply to reverse queries (&#x60;resource.orn eq&#x60;). | 

### Return type

[**PotentialConnectionListV2**](PotentialConnectionListV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListResourceConnectionsV2

> ResourceConnectionListV2 ListResourceConnectionsV2(ctx).After(after).Limit(limit).Search(search).Links(links).Execute()

List all resource connections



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
	search := "actor.wlpId eq "wlpkhjm0jnDp8RrUu0g4"" // string | Searches for resource connections with a [filter](/#filter) expression. The expression supports the `eq` operator and the `and` composition with the following properties, unless noted: * `actor.wlpId`: connections of an actor * `resource.orn`: connections to a resource * `resource.appInstance.orn`: connections to the resources of an app instance. Only `API_SERVER` and `SERVICE_ACCOUNT` resources have an app instance, so connections to other resource types never match. Use `resource.resourceType` to narrow the results. * `authorizationServer.orn`: connections that redeem the identity assertion at an authorization server. Only `IDENTITY_ASSERTION` connections have an `authorizationServer`, so `STS` connections never match. The value is an Okta custom authorization server ORN or an external authorization server ORN, as returned in `authorizationServer.orn`. * `resourceIdentifier`: connections to an audience (exact match). Use it to find custom authorization server connections, which have no `resource.orn`. * `resource.resourceType` * `protocol.protocolType` * `status` * `resource`: supports only `resource pr` and `not (resource pr)`. Custom authorization server connections have no `resource`. To list them, use `not (resource pr)` with `protocol.protocolType eq \"IDENTITY_ASSERTION\"`. Other uses of `not` return a `400` error.  These expressions return a `400` error: * A property that's used more than once * A blank or non-string value * The `or` operator * `resource.appInstance.orn` with `resource.orn`, or a `resource.appInstance.orn` value that isn't an app instance ORN * `resource.resourceType` that differs from the type of the `resource.orn` value * `not (resource pr)` with `resource.orn`, `resource.resourceType`, or `resource.appInstance.orn`  When omitted, all resource connections in the org are returned.  > **Note:** Query parameter percent encoding is required. See [Special characters](https://developer.okta.com/docs/api/#special-characters). (optional)
	links := "web" // string | Specifies the links to include in the `_links` object of each nested object in the response (`resource`, `resource.appInstance`, and `authorizationServer`). `ALL` includes all available links. `web` includes `_links.web`, the absolute URL of the object's page in the Admin Console or in Okta Privileged Access. Separate values with commas. Values are case-sensitive.  When omitted, the response has no per-object `_links`. The `_links.self` and `_links.next` of a list are always returned. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ResourceConnectionsV2API.ListResourceConnectionsV2(context.Background()).After(after).Limit(limit).Search(search).Links(links).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ResourceConnectionsV2API.ListResourceConnectionsV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListResourceConnectionsV2`: ResourceConnectionListV2
	fmt.Fprintf(os.Stdout, "Response from `ResourceConnectionsV2API.ListResourceConnectionsV2`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListResourceConnectionsV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **after** | **string** | The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the &#x60;Link&#x60; response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header). | 
 **limit** | **int32** | A limit on the number of objects to return | [default to 20]
 **search** | **string** | Searches for resource connections with a [filter](/#filter) expression. The expression supports the &#x60;eq&#x60; operator and the &#x60;and&#x60; composition with the following properties, unless noted: * &#x60;actor.wlpId&#x60;: connections of an actor * &#x60;resource.orn&#x60;: connections to a resource * &#x60;resource.appInstance.orn&#x60;: connections to the resources of an app instance. Only &#x60;API_SERVER&#x60; and &#x60;SERVICE_ACCOUNT&#x60; resources have an app instance, so connections to other resource types never match. Use &#x60;resource.resourceType&#x60; to narrow the results. * &#x60;authorizationServer.orn&#x60;: connections that redeem the identity assertion at an authorization server. Only &#x60;IDENTITY_ASSERTION&#x60; connections have an &#x60;authorizationServer&#x60;, so &#x60;STS&#x60; connections never match. The value is an Okta custom authorization server ORN or an external authorization server ORN, as returned in &#x60;authorizationServer.orn&#x60;. * &#x60;resourceIdentifier&#x60;: connections to an audience (exact match). Use it to find custom authorization server connections, which have no &#x60;resource.orn&#x60;. * &#x60;resource.resourceType&#x60; * &#x60;protocol.protocolType&#x60; * &#x60;status&#x60; * &#x60;resource&#x60;: supports only &#x60;resource pr&#x60; and &#x60;not (resource pr)&#x60;. Custom authorization server connections have no &#x60;resource&#x60;. To list them, use &#x60;not (resource pr)&#x60; with &#x60;protocol.protocolType eq \&quot;IDENTITY_ASSERTION\&quot;&#x60;. Other uses of &#x60;not&#x60; return a &#x60;400&#x60; error.  These expressions return a &#x60;400&#x60; error: * A property that&#39;s used more than once * A blank or non-string value * The &#x60;or&#x60; operator * &#x60;resource.appInstance.orn&#x60; with &#x60;resource.orn&#x60;, or a &#x60;resource.appInstance.orn&#x60; value that isn&#39;t an app instance ORN * &#x60;resource.resourceType&#x60; that differs from the type of the &#x60;resource.orn&#x60; value * &#x60;not (resource pr)&#x60; with &#x60;resource.orn&#x60;, &#x60;resource.resourceType&#x60;, or &#x60;resource.appInstance.orn&#x60;  When omitted, all resource connections in the org are returned.  &gt; **Note:** Query parameter percent encoding is required. See [Special characters](https://developer.okta.com/docs/api/#special-characters). | 
 **links** | **string** | Specifies the links to include in the &#x60;_links&#x60; object of each nested object in the response (&#x60;resource&#x60;, &#x60;resource.appInstance&#x60;, and &#x60;authorizationServer&#x60;). &#x60;ALL&#x60; includes all available links. &#x60;web&#x60; includes &#x60;_links.web&#x60;, the absolute URL of the object&#39;s page in the Admin Console or in Okta Privileged Access. Separate values with commas. Values are case-sensitive.  When omitted, the response has no per-object &#x60;_links&#x60;. The &#x60;_links.self&#x60; and &#x60;_links.next&#x60; of a list are always returned. | 

### Return type

[**ResourceConnectionListV2**](ResourceConnectionListV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateResourceConnectionV2

> ResourceConnectionV2 UpdateResourceConnectionV2(ctx, connectionId).Body(body).Execute()

Update a resource connection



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
	connectionId := "rcn1a2b3c4d5e6f7g8h9" // string | ID of the resource connection
	body := *openapiclient.NewResourceConnectionPatchV2() // ResourceConnectionPatchV2 | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ResourceConnectionsV2API.UpdateResourceConnectionV2(context.Background(), connectionId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ResourceConnectionsV2API.UpdateResourceConnectionV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateResourceConnectionV2`: ResourceConnectionV2
	fmt.Fprintf(os.Stdout, "Response from `ResourceConnectionsV2API.UpdateResourceConnectionV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**connectionId** | **string** | ID of the resource connection | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateResourceConnectionV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**ResourceConnectionPatchV2**](ResourceConnectionPatchV2.md) |  | 

### Return type

[**ResourceConnectionV2**](ResourceConnectionV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/merge-patch+json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

