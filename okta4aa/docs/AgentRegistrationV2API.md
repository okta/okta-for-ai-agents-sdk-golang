# \AgentRegistrationV2API

All URIs are relative to *https://subdomain.okta.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ActivateAIAgentV2**](AgentRegistrationV2API.md#ActivateAIAgentV2) | **Post** /workload-principals/api/v2/ai-agents/{agentId}/lifecycle/activate | Activate an AI agent
[**DeactivateAIAgentV2**](AgentRegistrationV2API.md#DeactivateAIAgentV2) | **Post** /workload-principals/api/v2/ai-agents/{agentId}/lifecycle/deactivate | Deactivate an AI agent
[**DeleteAIAgentV2**](AgentRegistrationV2API.md#DeleteAIAgentV2) | **Delete** /workload-principals/api/v2/ai-agents/{agentId} | Delete an AI agent
[**GetAIAgentV2**](AgentRegistrationV2API.md#GetAIAgentV2) | **Get** /workload-principals/api/v2/ai-agents/{agentId} | Retrieve an AI agent
[**ListAIAgentsV2**](AgentRegistrationV2API.md#ListAIAgentsV2) | **Get** /workload-principals/api/v2/ai-agents | List all AI agents
[**RegisterAIAgentV2**](AgentRegistrationV2API.md#RegisterAIAgentV2) | **Post** /workload-principals/api/v2/ai-agents | Register an AI agent
[**ReplaceAIAgentV2**](AgentRegistrationV2API.md#ReplaceAIAgentV2) | **Put** /workload-principals/api/v2/ai-agents/{agentId} | Replace an AI agent
[**UpdateAIAgentV2**](AgentRegistrationV2API.md#UpdateAIAgentV2) | **Patch** /workload-principals/api/v2/ai-agents/{agentId} | Update an AI agent



## ActivateAIAgentV2

> ActivateAIAgentV2(ctx, agentId).Execute()

Activate an AI agent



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
	agentId := "wlpcFogtKCrK9aYq3fgV" // string | ID of the AI agent in Okta

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.AgentRegistrationV2API.ActivateAIAgentV2(context.Background(), agentId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentRegistrationV2API.ActivateAIAgentV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentId** | **string** | ID of the AI agent in Okta | 

### Other Parameters

Other parameters are passed through a pointer to a apiActivateAIAgentV2Request struct via the builder pattern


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


## DeactivateAIAgentV2

> DeactivateAIAgentV2(ctx, agentId).Execute()

Deactivate an AI agent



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
	agentId := "wlpcFogtKCrK9aYq3fgV" // string | ID of the AI agent in Okta

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.AgentRegistrationV2API.DeactivateAIAgentV2(context.Background(), agentId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentRegistrationV2API.DeactivateAIAgentV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentId** | **string** | ID of the AI agent in Okta | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeactivateAIAgentV2Request struct via the builder pattern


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


## DeleteAIAgentV2

> DeleteAIAgentV2(ctx, agentId).Execute()

Delete an AI agent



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
	agentId := "wlpcFogtKCrK9aYq3fgV" // string | ID of the AI agent in Okta

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.AgentRegistrationV2API.DeleteAIAgentV2(context.Background(), agentId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentRegistrationV2API.DeleteAIAgentV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentId** | **string** | ID of the AI agent in Okta | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteAIAgentV2Request struct via the builder pattern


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


## GetAIAgentV2

> AIAgentV2 GetAIAgentV2(ctx, agentId).Expand(expand).Links(links).Execute()

Retrieve an AI agent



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
	agentId := "wlpcFogtKCrK9aYq3fgV" // string | ID of the AI agent in Okta
	expand := "sources" // string | Specifies additional metadata to include in the `_embedded` response object. `sources` includes the `_embedded.sources` object with associated sources. (optional)
	links := "resourceServer,delegationLinks,providers or ALL" // string | Specifies additional metadata to include in the `_links` response object. `ALL` includes all available links. `resourceServer` includes the `_links.resourceServer` object with associated A2A server. `delegationLinks` includes the `_links.delegationLinks` object with associated delegation links. `providers` includes the `_links.providers` object with associated providers. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentRegistrationV2API.GetAIAgentV2(context.Background(), agentId).Expand(expand).Links(links).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentRegistrationV2API.GetAIAgentV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAIAgentV2`: AIAgentV2
	fmt.Fprintf(os.Stdout, "Response from `AgentRegistrationV2API.GetAIAgentV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentId** | **string** | ID of the AI agent in Okta | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAIAgentV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **expand** | **string** | Specifies additional metadata to include in the &#x60;_embedded&#x60; response object. &#x60;sources&#x60; includes the &#x60;_embedded.sources&#x60; object with associated sources. | 
 **links** | **string** | Specifies additional metadata to include in the &#x60;_links&#x60; response object. &#x60;ALL&#x60; includes all available links. &#x60;resourceServer&#x60; includes the &#x60;_links.resourceServer&#x60; object with associated A2A server. &#x60;delegationLinks&#x60; includes the &#x60;_links.delegationLinks&#x60; object with associated delegation links. &#x60;providers&#x60; includes the &#x60;_links.providers&#x60; object with associated providers. | 

### Return type

[**AIAgentV2**](AIAgentV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListAIAgentsV2

> ListAIAgentsV2200Response ListAIAgentsV2(ctx).After(after).Limit(limit).Search(search).Expand(expand).Links(links).ProviderId(providerId).SpiffeTrustDomainId(spiffeTrustDomainId).OwnerOrn(ownerOrn).OrderBy(orderBy).SortOrder(sortOrder).Execute()

List all AI agents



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
	search := "profile.name sw "Demo Agent" and status eq "ACTIVE"" // string | Searches for AI agents with a filtering expression. This supports the following operators: *  `eq` operator for the `id`, `status`, `signOnProvider.appInstanceId` and `oauthClient.type` properties *  `sw`, `co`, and `eq` operators for the `profile.name` and `profile.platform` properties *  `eq`, `gt`, `ge`, `lt`, and `le` operators for the `createdDate` and `lastUpdate` properties  > **Note:** Query parameter percent encoding is required. See [Special characters](https://developer.okta.com/docs/api/#special-characters). (optional)
	expand := "sources" // string | Specifies additional metadata to include in the `_embedded` response object. `sources` includes the `_embedded.sources` object with associated sources. (optional)
	links := "resourceServer,delegationLinks,providers" // string | Specifies additional metadata to include in the `_links` response object. `ALL` includes all available links. `resourceServer` includes the `_links.resourceServer` object with associated A2A server. `delegationLinks` includes the `_links.delegationLinks` object with associated delegation links. `providers` includes the `_links.providers` object with associated providers. (optional)
	providerId := "providerId_example" // string | Searches for AI agents where the provider ID matches the specified value (optional)
	spiffeTrustDomainId := "spiffeTrustDomainId_example" // string | Searches for AI agents where the SPIFFE trust domain ID matches the specified value (optional)
	ownerOrn := []string{"Inner_example"} // []string | Comma-separated list of owner ORNs (user or group) to search for AI agents. An agent is included if it's owned by any of the specified principals. Maximum of 10 ORNs per request. (optional)
	orderBy := "orderBy_example" // string | Specifies the sort field for the returned list. If not specified, results are sorted by descending creation date. (optional)
	sortOrder := "sortOrder_example" // string | Specifies the sort direction when `orderBy` is set (optional) (default to "desc")

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentRegistrationV2API.ListAIAgentsV2(context.Background()).After(after).Limit(limit).Search(search).Expand(expand).Links(links).ProviderId(providerId).SpiffeTrustDomainId(spiffeTrustDomainId).OwnerOrn(ownerOrn).OrderBy(orderBy).SortOrder(sortOrder).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentRegistrationV2API.ListAIAgentsV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListAIAgentsV2`: ListAIAgentsV2200Response
	fmt.Fprintf(os.Stdout, "Response from `AgentRegistrationV2API.ListAIAgentsV2`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListAIAgentsV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **after** | **string** | The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the &#x60;Link&#x60; response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header). | 
 **limit** | **int32** | A limit on the number of objects to return | [default to 20]
 **search** | **string** | Searches for AI agents with a filtering expression. This supports the following operators: *  &#x60;eq&#x60; operator for the &#x60;id&#x60;, &#x60;status&#x60;, &#x60;signOnProvider.appInstanceId&#x60; and &#x60;oauthClient.type&#x60; properties *  &#x60;sw&#x60;, &#x60;co&#x60;, and &#x60;eq&#x60; operators for the &#x60;profile.name&#x60; and &#x60;profile.platform&#x60; properties *  &#x60;eq&#x60;, &#x60;gt&#x60;, &#x60;ge&#x60;, &#x60;lt&#x60;, and &#x60;le&#x60; operators for the &#x60;createdDate&#x60; and &#x60;lastUpdate&#x60; properties  &gt; **Note:** Query parameter percent encoding is required. See [Special characters](https://developer.okta.com/docs/api/#special-characters). | 
 **expand** | **string** | Specifies additional metadata to include in the &#x60;_embedded&#x60; response object. &#x60;sources&#x60; includes the &#x60;_embedded.sources&#x60; object with associated sources. | 
 **links** | **string** | Specifies additional metadata to include in the &#x60;_links&#x60; response object. &#x60;ALL&#x60; includes all available links. &#x60;resourceServer&#x60; includes the &#x60;_links.resourceServer&#x60; object with associated A2A server. &#x60;delegationLinks&#x60; includes the &#x60;_links.delegationLinks&#x60; object with associated delegation links. &#x60;providers&#x60; includes the &#x60;_links.providers&#x60; object with associated providers. | 
 **providerId** | **string** | Searches for AI agents where the provider ID matches the specified value | 
 **spiffeTrustDomainId** | **string** | Searches for AI agents where the SPIFFE trust domain ID matches the specified value | 
 **ownerOrn** | **[]string** | Comma-separated list of owner ORNs (user or group) to search for AI agents. An agent is included if it&#39;s owned by any of the specified principals. Maximum of 10 ORNs per request. | 
 **orderBy** | **string** | Specifies the sort field for the returned list. If not specified, results are sorted by descending creation date. | 
 **sortOrder** | **string** | Specifies the sort direction when &#x60;orderBy&#x60; is set | [default to &quot;desc&quot;]

### Return type

[**ListAIAgentsV2200Response**](ListAIAgentsV2200Response.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RegisterAIAgentV2

> AIAgentV2 RegisterAIAgentV2(ctx).Body(body).Execute()

Register an AI agent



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
	body := *openapiclient.NewCreateAIAgentRequestV2(*openapiclient.NewAIAgentProfile("Name_example")) // CreateAIAgentRequestV2 | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentRegistrationV2API.RegisterAIAgentV2(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentRegistrationV2API.RegisterAIAgentV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RegisterAIAgentV2`: AIAgentV2
	fmt.Fprintf(os.Stdout, "Response from `AgentRegistrationV2API.RegisterAIAgentV2`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiRegisterAIAgentV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**CreateAIAgentRequestV2**](CreateAIAgentRequestV2.md) |  | 

### Return type

[**AIAgentV2**](AIAgentV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ReplaceAIAgentV2

> AIAgentV2 ReplaceAIAgentV2(ctx, agentId).Body(body).Execute()

Replace an AI agent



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
	agentId := "wlpcFogtKCrK9aYq3fgV" // string | ID of the AI agent in Okta
	body := *openapiclient.NewUpdateAIAgentRequestV2(*openapiclient.NewAIAgentProfile("Name_example")) // UpdateAIAgentRequestV2 | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentRegistrationV2API.ReplaceAIAgentV2(context.Background(), agentId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentRegistrationV2API.ReplaceAIAgentV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ReplaceAIAgentV2`: AIAgentV2
	fmt.Fprintf(os.Stdout, "Response from `AgentRegistrationV2API.ReplaceAIAgentV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentId** | **string** | ID of the AI agent in Okta | 

### Other Parameters

Other parameters are passed through a pointer to a apiReplaceAIAgentV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**UpdateAIAgentRequestV2**](UpdateAIAgentRequestV2.md) |  | 

### Return type

[**AIAgentV2**](AIAgentV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateAIAgentV2

> AIAgentV2 UpdateAIAgentV2(ctx, agentId).Body(body).Execute()

Update an AI agent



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
	agentId := "wlpcFogtKCrK9aYq3fgV" // string | ID of the AI agent in Okta
	body := *openapiclient.NewPatchAIAgentRequestV2() // PatchAIAgentRequestV2 | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentRegistrationV2API.UpdateAIAgentV2(context.Background(), agentId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentRegistrationV2API.UpdateAIAgentV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateAIAgentV2`: AIAgentV2
	fmt.Fprintf(os.Stdout, "Response from `AgentRegistrationV2API.UpdateAIAgentV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentId** | **string** | ID of the AI agent in Okta | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateAIAgentV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**PatchAIAgentRequestV2**](PatchAIAgentRequestV2.md) |  | 

### Return type

[**AIAgentV2**](AIAgentV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/merge-patch+json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

