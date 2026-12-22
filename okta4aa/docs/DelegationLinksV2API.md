# \DelegationLinksV2API

All URIs are relative to *https://subdomain.okta.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateDelegationLinkV2**](DelegationLinksV2API.md#CreateDelegationLinkV2) | **Post** /workload-principals/api/v2/delegation-links | Create a delegation link
[**DeleteDelegationLinkV2**](DelegationLinksV2API.md#DeleteDelegationLinkV2) | **Delete** /workload-principals/api/v2/delegation-links/{delegationLinkId} | Delete a delegation link
[**GetDelegationLinkV2**](DelegationLinksV2API.md#GetDelegationLinkV2) | **Get** /workload-principals/api/v2/delegation-links/{delegationLinkId} | Retrieve a delegation link
[**ListDelegationLinksV2**](DelegationLinksV2API.md#ListDelegationLinksV2) | **Get** /workload-principals/api/v2/delegation-links | List all delegation links



## CreateDelegationLinkV2

> DelegationLinkV2 CreateDelegationLinkV2(ctx).DelegationLinkCreatableV2(delegationLinkCreatableV2).Execute()

Create a delegation link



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
	delegationLinkCreatableV2 := *openapiclient.NewDelegationLinkCreatableV2(openapiclient.DelegationLinkFromCreatableV2{OktaAuthorizationServerDelegationLinkFromCreatableV2: openapiclient.NewOktaAuthorizationServerDelegationLinkFromCreatableV2("orn:okta:idp:00o11edPwGqbUrsDm0g4:apps:oidc_client:0oafxqCAJWWGELFTYASJ", openapiclient.DelegationLinkTokenTypeV2("ACCESS_TOKEN"), "Type_example")}, *openapiclient.NewDelegationLinkToCreatableV2("orn:okta:directory:00o4p0z0f8s5rNkEJ8g6:workload-principals:ai-agents:wlp25spbxqmZzyS4f0h8")) // DelegationLinkCreatableV2 | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DelegationLinksV2API.CreateDelegationLinkV2(context.Background()).DelegationLinkCreatableV2(delegationLinkCreatableV2).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DelegationLinksV2API.CreateDelegationLinkV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateDelegationLinkV2`: DelegationLinkV2
	fmt.Fprintf(os.Stdout, "Response from `DelegationLinksV2API.CreateDelegationLinkV2`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateDelegationLinkV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **delegationLinkCreatableV2** | [**DelegationLinkCreatableV2**](DelegationLinkCreatableV2.md) |  | 

### Return type

[**DelegationLinkV2**](DelegationLinkV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteDelegationLinkV2

> DeleteDelegationLinkV2(ctx, delegationLinkId).Execute()

Delete a delegation link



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
	delegationLinkId := "dlk1a2b3c4d5e6f7g8h9" // string | ID of the delegation link

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.DelegationLinksV2API.DeleteDelegationLinkV2(context.Background(), delegationLinkId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DelegationLinksV2API.DeleteDelegationLinkV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**delegationLinkId** | **string** | ID of the delegation link | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteDelegationLinkV2Request struct via the builder pattern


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


## GetDelegationLinkV2

> DelegationLinkV2 GetDelegationLinkV2(ctx, delegationLinkId).Execute()

Retrieve a delegation link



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
	delegationLinkId := "dlk1a2b3c4d5e6f7g8h9" // string | ID of the delegation link

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DelegationLinksV2API.GetDelegationLinkV2(context.Background(), delegationLinkId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DelegationLinksV2API.GetDelegationLinkV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDelegationLinkV2`: DelegationLinkV2
	fmt.Fprintf(os.Stdout, "Response from `DelegationLinksV2API.GetDelegationLinkV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**delegationLinkId** | **string** | ID of the delegation link | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetDelegationLinkV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**DelegationLinkV2**](DelegationLinkV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListDelegationLinksV2

> DelegationLinkListV2 ListDelegationLinksV2(ctx).Filter(filter).After(after).Limit(limit).Expand(expand).Execute()

List all delegation links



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
	filter := "to.resourceOrn eq "orn:okta:directory:00o4p0z0f8s5rNkEJ8g6:workload-principals:ai-agents:wlp25spbxqmZzyS4f0h8"" // string | A required [filter](/#filter) expression to return delegation links. The expression supports the `eq` [operator](/#operators) and the following properties. At least one of these properties must be present in the filter:  * `to.resourceOrn`: The ORN of the target resource (supports `eq`). Use the `OR` operator to specify multiple values. * `from.clientOrn`: The ORN of the source client (supports `eq`). Use the `OR` operator to specify multiple values. * `from.clientType`: The type of the source client (supports `eq`). The only currently supported value is `apps`, which restricts results to delegation links whose source is an OAuth 2.0 application.  The `AND` and `OR` logical operators are supported for combining expressions. Use parentheses to control precedence when combining `OR` with `AND`.  > **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters). 
	after := "after_example" // string | The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the `Link` response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header). (optional)
	limit := int32(56) // int32 | A limit on the number of objects to return (optional) (default to 20)
	expand := []string{"Expand_example"} // []string | If specified, additional data is included on each item under an `_embedded` attribute. The parameter accepts multiple values; repeat the parameter to request more than one (e.g. `?expand=appMetadata&expand=customAuthorizationServerMetadata`).  Supported values: * `appMetadata`: Adds `_embedded.appMetadata` with metadata about the OAuth 2.0 client referenced by `from.clientOrn`. Omitted when `from.clientOrn` references an AI agent. * `agentMetadata`: Adds `_embedded.agentMetadata` with metadata about the AI agent referenced by `from.clientOrn`. Omitted when `from.clientOrn` references an OAuth 2.0 client. * `customAuthorizationServerMetadata`: Adds `_embedded.customAuthorizationServerMetadata` with metadata about the custom authorization server referenced by `to.authorizationServerOrn`. Skipped when the link uses the org authorization server. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DelegationLinksV2API.ListDelegationLinksV2(context.Background()).Filter(filter).After(after).Limit(limit).Expand(expand).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DelegationLinksV2API.ListDelegationLinksV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListDelegationLinksV2`: DelegationLinkListV2
	fmt.Fprintf(os.Stdout, "Response from `DelegationLinksV2API.ListDelegationLinksV2`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListDelegationLinksV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **filter** | **string** | A required [filter](/#filter) expression to return delegation links. The expression supports the &#x60;eq&#x60; [operator](/#operators) and the following properties. At least one of these properties must be present in the filter:  * &#x60;to.resourceOrn&#x60;: The ORN of the target resource (supports &#x60;eq&#x60;). Use the &#x60;OR&#x60; operator to specify multiple values. * &#x60;from.clientOrn&#x60;: The ORN of the source client (supports &#x60;eq&#x60;). Use the &#x60;OR&#x60; operator to specify multiple values. * &#x60;from.clientType&#x60;: The type of the source client (supports &#x60;eq&#x60;). The only currently supported value is &#x60;apps&#x60;, which restricts results to delegation links whose source is an OAuth 2.0 application.  The &#x60;AND&#x60; and &#x60;OR&#x60; logical operators are supported for combining expressions. Use parentheses to control precedence when combining &#x60;OR&#x60; with &#x60;AND&#x60;.  &gt; **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters).  | 
 **after** | **string** | The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the &#x60;Link&#x60; response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header). | 
 **limit** | **int32** | A limit on the number of objects to return | [default to 20]
 **expand** | **[]string** | If specified, additional data is included on each item under an &#x60;_embedded&#x60; attribute. The parameter accepts multiple values; repeat the parameter to request more than one (e.g. &#x60;?expand&#x3D;appMetadata&amp;expand&#x3D;customAuthorizationServerMetadata&#x60;).  Supported values: * &#x60;appMetadata&#x60;: Adds &#x60;_embedded.appMetadata&#x60; with metadata about the OAuth 2.0 client referenced by &#x60;from.clientOrn&#x60;. Omitted when &#x60;from.clientOrn&#x60; references an AI agent. * &#x60;agentMetadata&#x60;: Adds &#x60;_embedded.agentMetadata&#x60; with metadata about the AI agent referenced by &#x60;from.clientOrn&#x60;. Omitted when &#x60;from.clientOrn&#x60; references an OAuth 2.0 client. * &#x60;customAuthorizationServerMetadata&#x60;: Adds &#x60;_embedded.customAuthorizationServerMetadata&#x60; with metadata about the custom authorization server referenced by &#x60;to.authorizationServerOrn&#x60;. Skipped when the link uses the org authorization server. | 

### Return type

[**DelegationLinkListV2**](DelegationLinkListV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

