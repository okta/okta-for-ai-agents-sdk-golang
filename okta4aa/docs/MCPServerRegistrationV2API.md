# \MCPServerRegistrationV2API

All URIs are relative to *https://subdomain.okta.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ActivateMCPServerV2**](MCPServerRegistrationV2API.md#ActivateMCPServerV2) | **Post** /resource-servers/api/v2/mcp-servers/{mcpServerId}/lifecycle/activate | Activate an MCP server
[**AddMCPServerAuthorizationServerV2**](MCPServerRegistrationV2API.md#AddMCPServerAuthorizationServerV2) | **Post** /resource-servers/api/v2/mcp-servers/{mcpServerId}/authorization-servers | Add an authorization server to an MCP server
[**DeactivateMCPServerV2**](MCPServerRegistrationV2API.md#DeactivateMCPServerV2) | **Post** /resource-servers/api/v2/mcp-servers/{mcpServerId}/lifecycle/deactivate | Deactivate an MCP server
[**DeleteMCPServerV2**](MCPServerRegistrationV2API.md#DeleteMCPServerV2) | **Delete** /resource-servers/api/v2/mcp-servers/{mcpServerId} | Delete an MCP server
[**GetMCPServerAuthorizationServerV2**](MCPServerRegistrationV2API.md#GetMCPServerAuthorizationServerV2) | **Get** /resource-servers/api/v2/mcp-servers/{mcpServerId}/authorization-servers/{authorizationServerId} | Retrieve an authorization server link for an MCP server
[**GetMCPServerDiscoveryV2**](MCPServerRegistrationV2API.md#GetMCPServerDiscoveryV2) | **Get** /resource-servers/api/v2/mcp-servers/{mcpServerId}/metadata/discovery/{discoveryId} | Retrieve the discovery metadata for a discovered MCP server toolset
[**GetMCPServerToolV2**](MCPServerRegistrationV2API.md#GetMCPServerToolV2) | **Get** /resource-servers/api/v2/mcp-servers/{mcpServerId}/tools/{toolId} | Retrieve an MCP server tool
[**GetMCPServerV2**](MCPServerRegistrationV2API.md#GetMCPServerV2) | **Get** /resource-servers/api/v2/mcp-servers/{mcpServerId} | Retrieve an MCP server
[**ListMCPServerAuthorizationServersV2**](MCPServerRegistrationV2API.md#ListMCPServerAuthorizationServersV2) | **Get** /resource-servers/api/v2/mcp-servers/{mcpServerId}/authorization-servers | List all authorization server links for an MCP server
[**ListMCPServerDiscoveriesV2**](MCPServerRegistrationV2API.md#ListMCPServerDiscoveriesV2) | **Get** /resource-servers/api/v2/mcp-servers/{mcpServerId}/metadata/discovery | List the discovery metadata for all of the discovered MCP server toolsets
[**ListMCPServerToolsV2**](MCPServerRegistrationV2API.md#ListMCPServerToolsV2) | **Get** /resource-servers/api/v2/mcp-servers/{mcpServerId}/tools | List all MCP server tools
[**ListMCPServersV2**](MCPServerRegistrationV2API.md#ListMCPServersV2) | **Get** /resource-servers/api/v2/mcp-servers | List all MCP servers
[**RegisterMCPServerV2**](MCPServerRegistrationV2API.md#RegisterMCPServerV2) | **Post** /resource-servers/api/v2/mcp-servers | Register an MCP server
[**RemoveMCPServerAuthorizationServerV2**](MCPServerRegistrationV2API.md#RemoveMCPServerAuthorizationServerV2) | **Delete** /resource-servers/api/v2/mcp-servers/{mcpServerId}/authorization-servers/{authorizationServerId} | Remove an authorization server from an MCP server
[**StartMCPServerDiscoveryV2**](MCPServerRegistrationV2API.md#StartMCPServerDiscoveryV2) | **Post** /resource-servers/api/v2/mcp-servers/{mcpServerId}/metadata/discover | Start the MCP server discovery
[**UpdateMCPServerAuthorizationServerV2**](MCPServerRegistrationV2API.md#UpdateMCPServerAuthorizationServerV2) | **Patch** /resource-servers/api/v2/mcp-servers/{mcpServerId}/authorization-servers/{authorizationServerId} | Update an authorization server link for an MCP server
[**UpdateMCPServerV2**](MCPServerRegistrationV2API.md#UpdateMCPServerV2) | **Patch** /resource-servers/api/v2/mcp-servers/{mcpServerId} | Update an MCP server



## ActivateMCPServerV2

> MCPServerV2 ActivateMCPServerV2(ctx, mcpServerId).Execute()

Activate an MCP server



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
	mcpServerId := "ems8nUa7p0g4zrZbs2f4" // string | ID of an MCP server

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MCPServerRegistrationV2API.ActivateMCPServerV2(context.Background(), mcpServerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MCPServerRegistrationV2API.ActivateMCPServerV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ActivateMCPServerV2`: MCPServerV2
	fmt.Fprintf(os.Stdout, "Response from `MCPServerRegistrationV2API.ActivateMCPServerV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**mcpServerId** | **string** | ID of an MCP server | 

### Other Parameters

Other parameters are passed through a pointer to a apiActivateMCPServerV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**MCPServerV2**](MCPServerV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AddMCPServerAuthorizationServerV2

> MCPServerAuthorizationServerLinkV2 AddMCPServerAuthorizationServerV2(ctx, mcpServerId).Body(body).Execute()

Add an authorization server to an MCP server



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
	mcpServerId := "ems8nUa7p0g4zrZbs2f4" // string | ID of an MCP server
	body := *openapiclient.NewLinkMCPServerAuthorizationServerRequestV2("orn:okta:directory:00o1gjjp4jsdR3Sww4x7:external-authorization-servers:easMa1nU2aL3p0g4zrZb") // LinkMCPServerAuthorizationServerRequestV2 | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MCPServerRegistrationV2API.AddMCPServerAuthorizationServerV2(context.Background(), mcpServerId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MCPServerRegistrationV2API.AddMCPServerAuthorizationServerV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddMCPServerAuthorizationServerV2`: MCPServerAuthorizationServerLinkV2
	fmt.Fprintf(os.Stdout, "Response from `MCPServerRegistrationV2API.AddMCPServerAuthorizationServerV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**mcpServerId** | **string** | ID of an MCP server | 

### Other Parameters

Other parameters are passed through a pointer to a apiAddMCPServerAuthorizationServerV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**LinkMCPServerAuthorizationServerRequestV2**](LinkMCPServerAuthorizationServerRequestV2.md) |  | 

### Return type

[**MCPServerAuthorizationServerLinkV2**](MCPServerAuthorizationServerLinkV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeactivateMCPServerV2

> MCPServerV2 DeactivateMCPServerV2(ctx, mcpServerId).Execute()

Deactivate an MCP server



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
	mcpServerId := "ems8nUa7p0g4zrZbs2f4" // string | ID of an MCP server

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MCPServerRegistrationV2API.DeactivateMCPServerV2(context.Background(), mcpServerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MCPServerRegistrationV2API.DeactivateMCPServerV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeactivateMCPServerV2`: MCPServerV2
	fmt.Fprintf(os.Stdout, "Response from `MCPServerRegistrationV2API.DeactivateMCPServerV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**mcpServerId** | **string** | ID of an MCP server | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeactivateMCPServerV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**MCPServerV2**](MCPServerV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteMCPServerV2

> DeleteMCPServerV2(ctx, mcpServerId).Execute()

Delete an MCP server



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
	mcpServerId := "ems8nUa7p0g4zrZbs2f4" // string | ID of an MCP server

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.MCPServerRegistrationV2API.DeleteMCPServerV2(context.Background(), mcpServerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MCPServerRegistrationV2API.DeleteMCPServerV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**mcpServerId** | **string** | ID of an MCP server | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteMCPServerV2Request struct via the builder pattern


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


## GetMCPServerAuthorizationServerV2

> MCPServerAuthorizationServerLinkV2 GetMCPServerAuthorizationServerV2(ctx, mcpServerId, authorizationServerId).Execute()

Retrieve an authorization server link for an MCP server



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
	mcpServerId := "ems8nUa7p0g4zrZbs2f4" // string | ID of an MCP server
	authorizationServerId := "eas8nUa7p0g4zrZbs2f4" // string | ID of an authorization server

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MCPServerRegistrationV2API.GetMCPServerAuthorizationServerV2(context.Background(), mcpServerId, authorizationServerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MCPServerRegistrationV2API.GetMCPServerAuthorizationServerV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetMCPServerAuthorizationServerV2`: MCPServerAuthorizationServerLinkV2
	fmt.Fprintf(os.Stdout, "Response from `MCPServerRegistrationV2API.GetMCPServerAuthorizationServerV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**mcpServerId** | **string** | ID of an MCP server | 
**authorizationServerId** | **string** | ID of an authorization server | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetMCPServerAuthorizationServerV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**MCPServerAuthorizationServerLinkV2**](MCPServerAuthorizationServerLinkV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetMCPServerDiscoveryV2

> MCPServerToolDiscoveryV2 GetMCPServerDiscoveryV2(ctx, mcpServerId, discoveryId).Execute()

Retrieve the discovery metadata for a discovered MCP server toolset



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
	mcpServerId := "ems8nUa7p0g4zrZbs2f4" // string | ID of an MCP server
	discoveryId := "emd1a2b3c4d5e6f7g8h9" // string | The ID of the MCP server discovery

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MCPServerRegistrationV2API.GetMCPServerDiscoveryV2(context.Background(), mcpServerId, discoveryId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MCPServerRegistrationV2API.GetMCPServerDiscoveryV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetMCPServerDiscoveryV2`: MCPServerToolDiscoveryV2
	fmt.Fprintf(os.Stdout, "Response from `MCPServerRegistrationV2API.GetMCPServerDiscoveryV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**mcpServerId** | **string** | ID of an MCP server | 
**discoveryId** | **string** | The ID of the MCP server discovery | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetMCPServerDiscoveryV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**MCPServerToolDiscoveryV2**](MCPServerToolDiscoveryV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetMCPServerToolV2

> MCPServerDiscoveredToolV2 GetMCPServerToolV2(ctx, mcpServerId, toolId).Execute()

Retrieve an MCP server tool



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
	mcpServerId := "ems8nUa7p0g4zrZbs2f4" // string | ID of an MCP server
	toolId := "emt1a2b3c4d5e6f7g8h9" // string | The ID of the MCP server tool

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MCPServerRegistrationV2API.GetMCPServerToolV2(context.Background(), mcpServerId, toolId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MCPServerRegistrationV2API.GetMCPServerToolV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetMCPServerToolV2`: MCPServerDiscoveredToolV2
	fmt.Fprintf(os.Stdout, "Response from `MCPServerRegistrationV2API.GetMCPServerToolV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**mcpServerId** | **string** | ID of an MCP server | 
**toolId** | **string** | The ID of the MCP server tool | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetMCPServerToolV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**MCPServerDiscoveredToolV2**](MCPServerDiscoveredToolV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetMCPServerV2

> MCPServerV2 GetMCPServerV2(ctx, mcpServerId).Execute()

Retrieve an MCP server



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
	mcpServerId := "ems8nUa7p0g4zrZbs2f4" // string | ID of an MCP server

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MCPServerRegistrationV2API.GetMCPServerV2(context.Background(), mcpServerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MCPServerRegistrationV2API.GetMCPServerV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetMCPServerV2`: MCPServerV2
	fmt.Fprintf(os.Stdout, "Response from `MCPServerRegistrationV2API.GetMCPServerV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**mcpServerId** | **string** | ID of an MCP server | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetMCPServerV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**MCPServerV2**](MCPServerV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListMCPServerAuthorizationServersV2

> MCPServerAuthorizationServerLinkListV2 ListMCPServerAuthorizationServersV2(ctx, mcpServerId).After(after).Limit(limit).Filter(filter).Execute()

List all authorization server links for an MCP server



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
	mcpServerId := "ems8nUa7p0g4zrZbs2f4" // string | ID of an MCP server
	after := "after_example" // string | The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the `Link` response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header). (optional)
	limit := int32(56) // int32 | A limit on the number of objects to return (optional) (default to 20)
	filter := "status eq "ACTIVE"" // string | Filters the results with a filtering expression. This supports the following operators: *  `eq` operator for the `status` property  > **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters). (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MCPServerRegistrationV2API.ListMCPServerAuthorizationServersV2(context.Background(), mcpServerId).After(after).Limit(limit).Filter(filter).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MCPServerRegistrationV2API.ListMCPServerAuthorizationServersV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListMCPServerAuthorizationServersV2`: MCPServerAuthorizationServerLinkListV2
	fmt.Fprintf(os.Stdout, "Response from `MCPServerRegistrationV2API.ListMCPServerAuthorizationServersV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**mcpServerId** | **string** | ID of an MCP server | 

### Other Parameters

Other parameters are passed through a pointer to a apiListMCPServerAuthorizationServersV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **after** | **string** | The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the &#x60;Link&#x60; response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header). | 
 **limit** | **int32** | A limit on the number of objects to return | [default to 20]
 **filter** | **string** | Filters the results with a filtering expression. This supports the following operators: *  &#x60;eq&#x60; operator for the &#x60;status&#x60; property  &gt; **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters). | 

### Return type

[**MCPServerAuthorizationServerLinkListV2**](MCPServerAuthorizationServerLinkListV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListMCPServerDiscoveriesV2

> MCPServerToolDiscoveryListV2 ListMCPServerDiscoveriesV2(ctx, mcpServerId).After(after).Limit(limit).Search(search).Execute()

List the discovery metadata for all of the discovered MCP server toolsets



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
	mcpServerId := "ems8nUa7p0g4zrZbs2f4" // string | ID of an MCP server
	after := "after_example" // string | The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the `Link` response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header). (optional)
	limit := int32(56) // int32 | A limit on the number of objects to return (optional) (default to 20)
	search := "credential.authType eq "BROKERED_CONSENT"" // string | Filters discovery records by credential. Supports: * `eq` on `credential.authType` (`BROKERED_CONSENT` or `IDENTITY_ASSERTION`) * `eq` on `credential.clientAuthSettingsId` * `eq` on `credential.tokenRequestSettingsId`  > **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters). (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MCPServerRegistrationV2API.ListMCPServerDiscoveriesV2(context.Background(), mcpServerId).After(after).Limit(limit).Search(search).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MCPServerRegistrationV2API.ListMCPServerDiscoveriesV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListMCPServerDiscoveriesV2`: MCPServerToolDiscoveryListV2
	fmt.Fprintf(os.Stdout, "Response from `MCPServerRegistrationV2API.ListMCPServerDiscoveriesV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**mcpServerId** | **string** | ID of an MCP server | 

### Other Parameters

Other parameters are passed through a pointer to a apiListMCPServerDiscoveriesV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **after** | **string** | The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the &#x60;Link&#x60; response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header). | 
 **limit** | **int32** | A limit on the number of objects to return | [default to 20]
 **search** | **string** | Filters discovery records by credential. Supports: * &#x60;eq&#x60; on &#x60;credential.authType&#x60; (&#x60;BROKERED_CONSENT&#x60; or &#x60;IDENTITY_ASSERTION&#x60;) * &#x60;eq&#x60; on &#x60;credential.clientAuthSettingsId&#x60; * &#x60;eq&#x60; on &#x60;credential.tokenRequestSettingsId&#x60;  &gt; **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters). | 

### Return type

[**MCPServerToolDiscoveryListV2**](MCPServerToolDiscoveryListV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListMCPServerToolsV2

> MCPServerDiscoveredToolsListV2 ListMCPServerToolsV2(ctx, mcpServerId).Search(search).After(after).Limit(limit).Execute()

List all MCP server tools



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
	mcpServerId := "ems8nUa7p0g4zrZbs2f4" // string | ID of an MCP server
	search := "credential.authType eq "BROKERED_CONSENT"" // string | Filters tools by the credential used for discovery. Supports: * `eq` on `credential.authType` (`BROKERED_CONSENT` or `IDENTITY_ASSERTION`) * `eq` on `credential.clientAuthSettingsId` * `eq` on `credential.tokenRequestSettingsId`  > **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters).
	after := "after_example" // string | The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the `Link` response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header). (optional)
	limit := int32(56) // int32 | A limit on the number of objects to return (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MCPServerRegistrationV2API.ListMCPServerToolsV2(context.Background(), mcpServerId).Search(search).After(after).Limit(limit).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MCPServerRegistrationV2API.ListMCPServerToolsV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListMCPServerToolsV2`: MCPServerDiscoveredToolsListV2
	fmt.Fprintf(os.Stdout, "Response from `MCPServerRegistrationV2API.ListMCPServerToolsV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**mcpServerId** | **string** | ID of an MCP server | 

### Other Parameters

Other parameters are passed through a pointer to a apiListMCPServerToolsV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **search** | **string** | Filters tools by the credential used for discovery. Supports: * &#x60;eq&#x60; on &#x60;credential.authType&#x60; (&#x60;BROKERED_CONSENT&#x60; or &#x60;IDENTITY_ASSERTION&#x60;) * &#x60;eq&#x60; on &#x60;credential.clientAuthSettingsId&#x60; * &#x60;eq&#x60; on &#x60;credential.tokenRequestSettingsId&#x60;  &gt; **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters). | 
 **after** | **string** | The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the &#x60;Link&#x60; response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header). | 
 **limit** | **int32** | A limit on the number of objects to return | [default to 20]

### Return type

[**MCPServerDiscoveredToolsListV2**](MCPServerDiscoveredToolsListV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListMCPServersV2

> ListMCPServersV2200Response ListMCPServersV2(ctx).After(after).Limit(limit).Search(search).Execute()

List all MCP servers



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
	search := "metadata.displayName sw "Example MCP" and status eq "ACTIVE"" // string | Searches for MCP servers with a filtering expression. The following operators and properties are supported in the expression: *  `eq` operator for the `status` property *  `sw`, `co`, and `eq` operators for the `metadata.displayName` property *  `sw`, `co`, and `eq` operators for the `metadata.resourceName` *  `eq` operator on `authorizationServerId` to return MCP servers associated with that authorization server  > **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters). (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MCPServerRegistrationV2API.ListMCPServersV2(context.Background()).After(after).Limit(limit).Search(search).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MCPServerRegistrationV2API.ListMCPServersV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListMCPServersV2`: ListMCPServersV2200Response
	fmt.Fprintf(os.Stdout, "Response from `MCPServerRegistrationV2API.ListMCPServersV2`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListMCPServersV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **after** | **string** | The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the &#x60;Link&#x60; response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header). | 
 **limit** | **int32** | A limit on the number of objects to return | [default to 20]
 **search** | **string** | Searches for MCP servers with a filtering expression. The following operators and properties are supported in the expression: *  &#x60;eq&#x60; operator for the &#x60;status&#x60; property *  &#x60;sw&#x60;, &#x60;co&#x60;, and &#x60;eq&#x60; operators for the &#x60;metadata.displayName&#x60; property *  &#x60;sw&#x60;, &#x60;co&#x60;, and &#x60;eq&#x60; operators for the &#x60;metadata.resourceName&#x60; *  &#x60;eq&#x60; operator on &#x60;authorizationServerId&#x60; to return MCP servers associated with that authorization server  &gt; **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters). | 

### Return type

[**ListMCPServersV2200Response**](ListMCPServersV2200Response.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RegisterMCPServerV2

> MCPServerV2 RegisterMCPServerV2(ctx).Body(body).Execute()

Register an MCP server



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
	body := openapiclient.RegisterMCPServerRequestV2{CreateMCPServerRequestV2: openapiclient.NewCreateMCPServerRequestV2(*openapiclient.NewCreateMCPServerMetadataRequestV2("Example MCP"), "https://api.example.com/mcp")} // RegisterMCPServerRequestV2 | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MCPServerRegistrationV2API.RegisterMCPServerV2(context.Background()).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MCPServerRegistrationV2API.RegisterMCPServerV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RegisterMCPServerV2`: MCPServerV2
	fmt.Fprintf(os.Stdout, "Response from `MCPServerRegistrationV2API.RegisterMCPServerV2`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiRegisterMCPServerV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **body** | [**RegisterMCPServerRequestV2**](RegisterMCPServerRequestV2.md) |  | 

### Return type

[**MCPServerV2**](MCPServerV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RemoveMCPServerAuthorizationServerV2

> RemoveMCPServerAuthorizationServerV2(ctx, mcpServerId, authorizationServerId).Execute()

Remove an authorization server from an MCP server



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
	mcpServerId := "ems8nUa7p0g4zrZbs2f4" // string | ID of an MCP server
	authorizationServerId := "eas8nUa7p0g4zrZbs2f4" // string | ID of an authorization server

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.MCPServerRegistrationV2API.RemoveMCPServerAuthorizationServerV2(context.Background(), mcpServerId, authorizationServerId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MCPServerRegistrationV2API.RemoveMCPServerAuthorizationServerV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**mcpServerId** | **string** | ID of an MCP server | 
**authorizationServerId** | **string** | ID of an authorization server | 

### Other Parameters

Other parameters are passed through a pointer to a apiRemoveMCPServerAuthorizationServerV2Request struct via the builder pattern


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


## StartMCPServerDiscoveryV2

> StartMCPServerDiscoveryV2(ctx, mcpServerId).DiscoverMCPServerRequestV2(discoverMCPServerRequestV2).Execute()

Start the MCP server discovery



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
	mcpServerId := "ems8nUa7p0g4zrZbs2f4" // string | ID of an MCP server
	discoverMCPServerRequestV2 := *openapiclient.NewDiscoverMCPServerRequestV2(openapiclient.MCPServerDiscoveryCredentialInputV2{MCPServerDiscoveryCredentialClientAuthInputV2: openapiclient.NewMCPServerDiscoveryCredentialClientAuthInputV2("BROKERED_CONSENT", "orn:okta:idp:00o1n8sbwArJ7OQRw406:client_auth_settings:rsc2c8xwvBn4h2Ry50g7")}) // DiscoverMCPServerRequestV2 | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.MCPServerRegistrationV2API.StartMCPServerDiscoveryV2(context.Background(), mcpServerId).DiscoverMCPServerRequestV2(discoverMCPServerRequestV2).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MCPServerRegistrationV2API.StartMCPServerDiscoveryV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**mcpServerId** | **string** | ID of an MCP server | 

### Other Parameters

Other parameters are passed through a pointer to a apiStartMCPServerDiscoveryV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **discoverMCPServerRequestV2** | [**DiscoverMCPServerRequestV2**](DiscoverMCPServerRequestV2.md) |  | 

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


## UpdateMCPServerAuthorizationServerV2

> MCPServerAuthorizationServerLinkV2 UpdateMCPServerAuthorizationServerV2(ctx, mcpServerId, authorizationServerId).Body(body).Execute()

Update an authorization server link for an MCP server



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
	mcpServerId := "ems8nUa7p0g4zrZbs2f4" // string | ID of an MCP server
	authorizationServerId := "eas8nUa7p0g4zrZbs2f4" // string | ID of an authorization server
	body := *openapiclient.NewPatchMCPServerAuthorizationServerRequestV2() // PatchMCPServerAuthorizationServerRequestV2 | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MCPServerRegistrationV2API.UpdateMCPServerAuthorizationServerV2(context.Background(), mcpServerId, authorizationServerId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MCPServerRegistrationV2API.UpdateMCPServerAuthorizationServerV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateMCPServerAuthorizationServerV2`: MCPServerAuthorizationServerLinkV2
	fmt.Fprintf(os.Stdout, "Response from `MCPServerRegistrationV2API.UpdateMCPServerAuthorizationServerV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**mcpServerId** | **string** | ID of an MCP server | 
**authorizationServerId** | **string** | ID of an authorization server | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateMCPServerAuthorizationServerV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **body** | [**PatchMCPServerAuthorizationServerRequestV2**](PatchMCPServerAuthorizationServerRequestV2.md) |  | 

### Return type

[**MCPServerAuthorizationServerLinkV2**](MCPServerAuthorizationServerLinkV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/merge-patch+json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateMCPServerV2

> MCPServerV2 UpdateMCPServerV2(ctx, mcpServerId).Body(body).Execute()

Update an MCP server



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
	mcpServerId := "ems8nUa7p0g4zrZbs2f4" // string | ID of an MCP server
	body := *openapiclient.NewPatchMCPServerRequestV2() // PatchMCPServerRequestV2 | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MCPServerRegistrationV2API.UpdateMCPServerV2(context.Background(), mcpServerId).Body(body).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MCPServerRegistrationV2API.UpdateMCPServerV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateMCPServerV2`: MCPServerV2
	fmt.Fprintf(os.Stdout, "Response from `MCPServerRegistrationV2API.UpdateMCPServerV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**mcpServerId** | **string** | ID of an MCP server | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateMCPServerV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**PatchMCPServerRequestV2**](PatchMCPServerRequestV2.md) |  | 

### Return type

[**MCPServerV2**](MCPServerV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/merge-patch+json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

