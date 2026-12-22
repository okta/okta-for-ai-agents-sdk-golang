# \ResourceServerClientAuthSettingsV2API

All URIs are relative to *https://subdomain.okta.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateClientAuthSettingsV2**](ResourceServerClientAuthSettingsV2API.md#CreateClientAuthSettingsV2) | **Post** /resource-servers/api/v2/client-auth-settings | Create a client authentication settings
[**DeleteClientAuthSettingsV2**](ResourceServerClientAuthSettingsV2API.md#DeleteClientAuthSettingsV2) | **Delete** /resource-servers/api/v2/client-auth-settings/{clientAuthSettingsId} | Delete client authentication settings
[**GetClientAuthSettingsV2**](ResourceServerClientAuthSettingsV2API.md#GetClientAuthSettingsV2) | **Get** /resource-servers/api/v2/client-auth-settings/{clientAuthSettingsId} | Get client authentication settings
[**ListClientAuthSettingsV2**](ResourceServerClientAuthSettingsV2API.md#ListClientAuthSettingsV2) | **Get** /resource-servers/api/v2/client-auth-settings | List all client authentication settings
[**UpdateClientAuthSettingsV2**](ResourceServerClientAuthSettingsV2API.md#UpdateClientAuthSettingsV2) | **Patch** /resource-servers/api/v2/client-auth-settings/{clientAuthSettingsId} | Update client authentication settings



## CreateClientAuthSettingsV2

> ClientAuthSettingsResponseV2 CreateClientAuthSettingsV2(ctx).ClientAuthSettingsCreatableV2(clientAuthSettingsCreatableV2).Execute()

Create a client authentication settings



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
	clientAuthSettingsCreatableV2 := *openapiclient.NewClientAuthSettingsCreatableV2(openapiclient.ClientAuthSettingsProtocol("OAUTH2"), []openapiclient.ClientAuthSettingsPurposeV2{openapiclient.ClientAuthSettingsPurposeV2("AGENT_IMPORT")}, "orn:okta:idp:00o3qcb4dpD5lnDql0g7:apps:githubcloud:0oa3qcb4dpD5lVyql0g7") // ClientAuthSettingsCreatableV2 | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ResourceServerClientAuthSettingsV2API.CreateClientAuthSettingsV2(context.Background()).ClientAuthSettingsCreatableV2(clientAuthSettingsCreatableV2).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ResourceServerClientAuthSettingsV2API.CreateClientAuthSettingsV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateClientAuthSettingsV2`: ClientAuthSettingsResponseV2
	fmt.Fprintf(os.Stdout, "Response from `ResourceServerClientAuthSettingsV2API.CreateClientAuthSettingsV2`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateClientAuthSettingsV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **clientAuthSettingsCreatableV2** | [**ClientAuthSettingsCreatableV2**](ClientAuthSettingsCreatableV2.md) |  | 

### Return type

[**ClientAuthSettingsResponseV2**](ClientAuthSettingsResponseV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteClientAuthSettingsV2

> DeleteClientAuthSettingsV2(ctx, clientAuthSettingsId).Execute()

Delete client authentication settings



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
	clientAuthSettingsId := "con1a2b3c4d5e6f7g8h9" // string | ID of the client authentication settings

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.ResourceServerClientAuthSettingsV2API.DeleteClientAuthSettingsV2(context.Background(), clientAuthSettingsId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ResourceServerClientAuthSettingsV2API.DeleteClientAuthSettingsV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**clientAuthSettingsId** | **string** | ID of the client authentication settings | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteClientAuthSettingsV2Request struct via the builder pattern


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


## GetClientAuthSettingsV2

> ClientAuthSettingsResponseV2 GetClientAuthSettingsV2(ctx, clientAuthSettingsId).Execute()

Get client authentication settings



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
	clientAuthSettingsId := "con1a2b3c4d5e6f7g8h9" // string | ID of the client authentication settings

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ResourceServerClientAuthSettingsV2API.GetClientAuthSettingsV2(context.Background(), clientAuthSettingsId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ResourceServerClientAuthSettingsV2API.GetClientAuthSettingsV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetClientAuthSettingsV2`: ClientAuthSettingsResponseV2
	fmt.Fprintf(os.Stdout, "Response from `ResourceServerClientAuthSettingsV2API.GetClientAuthSettingsV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**clientAuthSettingsId** | **string** | ID of the client authentication settings | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetClientAuthSettingsV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**ClientAuthSettingsResponseV2**](ClientAuthSettingsResponseV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListClientAuthSettingsV2

> ClientAuthSettingsListV2 ListClientAuthSettingsV2(ctx).After(after).Limit(limit).Search(search).Execute()

List all client authentication settings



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
	after := "after_example" // string | The cursor to use for pagination. Use the `after` value from the `next` link in the response. (optional)
	limit := int32(56) // int32 | Number of results to return. (optional) (default to 20)
	search := "resourceOrn eq "orn:okta:idp:00o1n8sbwArJ7OQRw406:apps:github:0oa1gjh63g214q0Hq0g4"" // string | Searches for client authentication settings with a filtering expression. This supports the following operator: *  `eq` operator for the `resourceOrn` and `purposes` properties  Filter expressions can be combined using the `and` logical operator.  > **Note:** Query parameter percent encoding is required. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ResourceServerClientAuthSettingsV2API.ListClientAuthSettingsV2(context.Background()).After(after).Limit(limit).Search(search).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ResourceServerClientAuthSettingsV2API.ListClientAuthSettingsV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListClientAuthSettingsV2`: ClientAuthSettingsListV2
	fmt.Fprintf(os.Stdout, "Response from `ResourceServerClientAuthSettingsV2API.ListClientAuthSettingsV2`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListClientAuthSettingsV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **after** | **string** | The cursor to use for pagination. Use the &#x60;after&#x60; value from the &#x60;next&#x60; link in the response. | 
 **limit** | **int32** | Number of results to return. | [default to 20]
 **search** | **string** | Searches for client authentication settings with a filtering expression. This supports the following operator: *  &#x60;eq&#x60; operator for the &#x60;resourceOrn&#x60; and &#x60;purposes&#x60; properties  Filter expressions can be combined using the &#x60;and&#x60; logical operator.  &gt; **Note:** Query parameter percent encoding is required. | 

### Return type

[**ClientAuthSettingsListV2**](ClientAuthSettingsListV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateClientAuthSettingsV2

> ClientAuthSettingsResponseV2 UpdateClientAuthSettingsV2(ctx, clientAuthSettingsId).ClientAuthSettingsPatchableV2(clientAuthSettingsPatchableV2).Execute()

Update client authentication settings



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
	clientAuthSettingsId := "con1a2b3c4d5e6f7g8h9" // string | ID of the client authentication settings
	clientAuthSettingsPatchableV2 := *openapiclient.NewClientAuthSettingsPatchableV2() // ClientAuthSettingsPatchableV2 | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ResourceServerClientAuthSettingsV2API.UpdateClientAuthSettingsV2(context.Background(), clientAuthSettingsId).ClientAuthSettingsPatchableV2(clientAuthSettingsPatchableV2).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ResourceServerClientAuthSettingsV2API.UpdateClientAuthSettingsV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateClientAuthSettingsV2`: ClientAuthSettingsResponseV2
	fmt.Fprintf(os.Stdout, "Response from `ResourceServerClientAuthSettingsV2API.UpdateClientAuthSettingsV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**clientAuthSettingsId** | **string** | ID of the client authentication settings | 

### Other Parameters

Other parameters are passed through a pointer to a apiUpdateClientAuthSettingsV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **clientAuthSettingsPatchableV2** | [**ClientAuthSettingsPatchableV2**](ClientAuthSettingsPatchableV2.md) |  | 

### Return type

[**ClientAuthSettingsResponseV2**](ClientAuthSettingsResponseV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/merge-patch+json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

