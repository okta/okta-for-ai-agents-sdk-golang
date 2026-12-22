# \AgentPublicKeyV2API

All URIs are relative to *https://subdomain.okta.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ActivateAgentClientSecretV2**](AgentPublicKeyV2API.md#ActivateAgentClientSecretV2) | **Post** /workload-principals/api/v2/ai-agents/{agentId}/credentials/secrets/{secretId}/lifecycle/activate | Activate an AI agent client secret
[**ActivateAgentJsonWebKeyV2**](AgentPublicKeyV2API.md#ActivateAgentJsonWebKeyV2) | **Post** /workload-principals/api/v2/ai-agents/{agentId}/credentials/jwks/{keyId}/lifecycle/activate | Activate an AI agent JSON Web Key
[**AddAgentJwkV2**](AgentPublicKeyV2API.md#AddAgentJwkV2) | **Post** /workload-principals/api/v2/ai-agents/{agentId}/credentials/jwks | Add a JSON Web Key
[**CreateAgentClientSecretV2**](AgentPublicKeyV2API.md#CreateAgentClientSecretV2) | **Post** /workload-principals/api/v2/ai-agents/{agentId}/credentials/secrets | Create an AI agent client secret
[**DeactivateAgentClientSecretV2**](AgentPublicKeyV2API.md#DeactivateAgentClientSecretV2) | **Post** /workload-principals/api/v2/ai-agents/{agentId}/credentials/secrets/{secretId}/lifecycle/deactivate | Deactivate an AI agent client secret
[**DeactivateAgentJsonWebKeyV2**](AgentPublicKeyV2API.md#DeactivateAgentJsonWebKeyV2) | **Post** /workload-principals/api/v2/ai-agents/{agentId}/credentials/jwks/{keyId}/lifecycle/deactivate | Deactivate an AI agent JSON Web Key
[**DeleteAgentClientSecretV2**](AgentPublicKeyV2API.md#DeleteAgentClientSecretV2) | **Delete** /workload-principals/api/v2/ai-agents/{agentId}/credentials/secrets/{secretId} | Delete an AI agent client secret
[**DeleteAgentJwkV2**](AgentPublicKeyV2API.md#DeleteAgentJwkV2) | **Delete** /workload-principals/api/v2/ai-agents/{agentId}/credentials/jwks/{keyId} | Delete an AI agent JSON Web Key
[**GetAgentClientSecretV2**](AgentPublicKeyV2API.md#GetAgentClientSecretV2) | **Get** /workload-principals/api/v2/ai-agents/{agentId}/credentials/secrets/{secretId} | Retrieve an AI agent client secret
[**GetAgentJwkV2**](AgentPublicKeyV2API.md#GetAgentJwkV2) | **Get** /workload-principals/api/v2/ai-agents/{agentId}/credentials/jwks/{keyId} | Retrieve an AI agent JSON Web Key
[**GetAgentJwksUriV2**](AgentPublicKeyV2API.md#GetAgentJwksUriV2) | **Get** /workload-principals/api/v2/ai-agents/{agentId}/credentials/jwks-uri | Retrieve the JWKS URI for an AI agent
[**GetAgentPublicKeyModeV2**](AgentPublicKeyV2API.md#GetAgentPublicKeyModeV2) | **Get** /workload-principals/api/v2/ai-agents/{agentId}/credentials/public-key-mode | Retrieve the public key mode for an AI agent
[**ListAgentClientSecretsV2**](AgentPublicKeyV2API.md#ListAgentClientSecretsV2) | **Get** /workload-principals/api/v2/ai-agents/{agentId}/credentials/secrets | List all AI agent client secrets
[**ListAgentJwkV2**](AgentPublicKeyV2API.md#ListAgentJwkV2) | **Get** /workload-principals/api/v2/ai-agents/{agentId}/credentials/jwks | List all AI agent JSON Web Keys
[**SetAgentJwksUriV2**](AgentPublicKeyV2API.md#SetAgentJwksUriV2) | **Put** /workload-principals/api/v2/ai-agents/{agentId}/credentials/jwks-uri | Set the JWKS URI for an AI agent
[**SetAgentPublicKeyModeV2**](AgentPublicKeyV2API.md#SetAgentPublicKeyModeV2) | **Put** /workload-principals/api/v2/ai-agents/{agentId}/credentials/public-key-mode | Set the public key mode for an AI agent



## ActivateAgentClientSecretV2

> AgentClientSecretV2 ActivateAgentClientSecretV2(ctx, agentId, secretId).Execute()

Activate an AI agent client secret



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
	secretId := "ocs2f4zrZbs8nUa7p0g4" // string | Unique `id` of the AI agent client secret

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentPublicKeyV2API.ActivateAgentClientSecretV2(context.Background(), agentId, secretId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentPublicKeyV2API.ActivateAgentClientSecretV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ActivateAgentClientSecretV2`: AgentClientSecretV2
	fmt.Fprintf(os.Stdout, "Response from `AgentPublicKeyV2API.ActivateAgentClientSecretV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentId** | **string** | ID of the AI agent in Okta | 
**secretId** | **string** | Unique &#x60;id&#x60; of the AI agent client secret | 

### Other Parameters

Other parameters are passed through a pointer to a apiActivateAgentClientSecretV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**AgentClientSecretV2**](AgentClientSecretV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ActivateAgentJsonWebKeyV2

> AgentJsonSigningKeyResponseV2 ActivateAgentJsonWebKeyV2(ctx, agentId, keyId).Execute()

Activate an AI agent JSON Web Key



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
	keyId := "pks2f4zrZbs8nUa7p0g4" // string | Unique identifier of the AI agent's JSON Web Key

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentPublicKeyV2API.ActivateAgentJsonWebKeyV2(context.Background(), agentId, keyId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentPublicKeyV2API.ActivateAgentJsonWebKeyV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ActivateAgentJsonWebKeyV2`: AgentJsonSigningKeyResponseV2
	fmt.Fprintf(os.Stdout, "Response from `AgentPublicKeyV2API.ActivateAgentJsonWebKeyV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentId** | **string** | ID of the AI agent in Okta | 
**keyId** | **string** | Unique identifier of the AI agent&#39;s JSON Web Key | 

### Other Parameters

Other parameters are passed through a pointer to a apiActivateAgentJsonWebKeyV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**AgentJsonSigningKeyResponseV2**](AgentJsonSigningKeyResponseV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AddAgentJwkV2

> AgentJsonSigningKeyResponseV2 AddAgentJwkV2(ctx, agentId).AgentJsonSigningKeyRequestV2(agentJsonSigningKeyRequestV2).Execute()

Add a JSON Web Key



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
	agentJsonSigningKeyRequestV2 := openapiclient.AgentJsonSigningKeyRequestV2{AgentJsonWebKeyECRequestV2: openapiclient.NewAgentJsonWebKeyECRequestV2("EC")} // AgentJsonSigningKeyRequestV2 | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentPublicKeyV2API.AddAgentJwkV2(context.Background(), agentId).AgentJsonSigningKeyRequestV2(agentJsonSigningKeyRequestV2).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentPublicKeyV2API.AddAgentJwkV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AddAgentJwkV2`: AgentJsonSigningKeyResponseV2
	fmt.Fprintf(os.Stdout, "Response from `AgentPublicKeyV2API.AddAgentJwkV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentId** | **string** | ID of the AI agent in Okta | 

### Other Parameters

Other parameters are passed through a pointer to a apiAddAgentJwkV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **agentJsonSigningKeyRequestV2** | [**AgentJsonSigningKeyRequestV2**](AgentJsonSigningKeyRequestV2.md) |  | 

### Return type

[**AgentJsonSigningKeyResponseV2**](AgentJsonSigningKeyResponseV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateAgentClientSecretV2

> AgentClientSecretV2 CreateAgentClientSecretV2(ctx, agentId).AgentClientSecretRequestBodyV2(agentClientSecretRequestBodyV2).Execute()

Create an AI agent client secret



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
	agentClientSecretRequestBodyV2 := *openapiclient.NewAgentClientSecretRequestBodyV2() // AgentClientSecretRequestBodyV2 |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentPublicKeyV2API.CreateAgentClientSecretV2(context.Background(), agentId).AgentClientSecretRequestBodyV2(agentClientSecretRequestBodyV2).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentPublicKeyV2API.CreateAgentClientSecretV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateAgentClientSecretV2`: AgentClientSecretV2
	fmt.Fprintf(os.Stdout, "Response from `AgentPublicKeyV2API.CreateAgentClientSecretV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentId** | **string** | ID of the AI agent in Okta | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateAgentClientSecretV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **agentClientSecretRequestBodyV2** | [**AgentClientSecretRequestBodyV2**](AgentClientSecretRequestBodyV2.md) |  | 

### Return type

[**AgentClientSecretV2**](AgentClientSecretV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeactivateAgentClientSecretV2

> AgentClientSecretV2 DeactivateAgentClientSecretV2(ctx, agentId, secretId).Execute()

Deactivate an AI agent client secret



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
	secretId := "ocs2f4zrZbs8nUa7p0g4" // string | Unique `id` of the AI agent client secret

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentPublicKeyV2API.DeactivateAgentClientSecretV2(context.Background(), agentId, secretId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentPublicKeyV2API.DeactivateAgentClientSecretV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeactivateAgentClientSecretV2`: AgentClientSecretV2
	fmt.Fprintf(os.Stdout, "Response from `AgentPublicKeyV2API.DeactivateAgentClientSecretV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentId** | **string** | ID of the AI agent in Okta | 
**secretId** | **string** | Unique &#x60;id&#x60; of the AI agent client secret | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeactivateAgentClientSecretV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**AgentClientSecretV2**](AgentClientSecretV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeactivateAgentJsonWebKeyV2

> AgentJsonSigningKeyResponseV2 DeactivateAgentJsonWebKeyV2(ctx, agentId, keyId).Execute()

Deactivate an AI agent JSON Web Key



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
	keyId := "pks2f4zrZbs8nUa7p0g4" // string | Unique identifier of the AI agent's JSON Web Key

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentPublicKeyV2API.DeactivateAgentJsonWebKeyV2(context.Background(), agentId, keyId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentPublicKeyV2API.DeactivateAgentJsonWebKeyV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeactivateAgentJsonWebKeyV2`: AgentJsonSigningKeyResponseV2
	fmt.Fprintf(os.Stdout, "Response from `AgentPublicKeyV2API.DeactivateAgentJsonWebKeyV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentId** | **string** | ID of the AI agent in Okta | 
**keyId** | **string** | Unique identifier of the AI agent&#39;s JSON Web Key | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeactivateAgentJsonWebKeyV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**AgentJsonSigningKeyResponseV2**](AgentJsonSigningKeyResponseV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteAgentClientSecretV2

> DeleteAgentClientSecretV2(ctx, agentId, secretId).Execute()

Delete an AI agent client secret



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
	secretId := "ocs2f4zrZbs8nUa7p0g4" // string | Unique `id` of the AI agent client secret

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.AgentPublicKeyV2API.DeleteAgentClientSecretV2(context.Background(), agentId, secretId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentPublicKeyV2API.DeleteAgentClientSecretV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentId** | **string** | ID of the AI agent in Okta | 
**secretId** | **string** | Unique &#x60;id&#x60; of the AI agent client secret | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteAgentClientSecretV2Request struct via the builder pattern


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


## DeleteAgentJwkV2

> DeleteAgentJwkV2(ctx, agentId, keyId).Execute()

Delete an AI agent JSON Web Key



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
	keyId := "pks2f4zrZbs8nUa7p0g4" // string | Unique identifier of the AI agent's JSON Web Key

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.AgentPublicKeyV2API.DeleteAgentJwkV2(context.Background(), agentId, keyId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentPublicKeyV2API.DeleteAgentJwkV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentId** | **string** | ID of the AI agent in Okta | 
**keyId** | **string** | Unique identifier of the AI agent&#39;s JSON Web Key | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteAgentJwkV2Request struct via the builder pattern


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


## GetAgentClientSecretV2

> AgentClientSecretV2 GetAgentClientSecretV2(ctx, agentId, secretId).Links(links).Execute()

Retrieve an AI agent client secret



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
	secretId := "ocs2f4zrZbs8nUa7p0g4" // string | Unique `id` of the AI agent client secret
	links := "activate,deactivate,delete" // string | Specifies additional metadata to include in the `_links` response object for this credential. `ALL` includes all available links. `activate` includes the `_links.activate` URL. `deactivate` includes the `_links.deactivate` URL. `delete` includes the `_links.delete` URL. Separate values with commas and no spaces. Values are case-sensitive. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentPublicKeyV2API.GetAgentClientSecretV2(context.Background(), agentId, secretId).Links(links).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentPublicKeyV2API.GetAgentClientSecretV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAgentClientSecretV2`: AgentClientSecretV2
	fmt.Fprintf(os.Stdout, "Response from `AgentPublicKeyV2API.GetAgentClientSecretV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentId** | **string** | ID of the AI agent in Okta | 
**secretId** | **string** | Unique &#x60;id&#x60; of the AI agent client secret | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAgentClientSecretV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **links** | **string** | Specifies additional metadata to include in the &#x60;_links&#x60; response object for this credential. &#x60;ALL&#x60; includes all available links. &#x60;activate&#x60; includes the &#x60;_links.activate&#x60; URL. &#x60;deactivate&#x60; includes the &#x60;_links.deactivate&#x60; URL. &#x60;delete&#x60; includes the &#x60;_links.delete&#x60; URL. Separate values with commas and no spaces. Values are case-sensitive. | 

### Return type

[**AgentClientSecretV2**](AgentClientSecretV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAgentJwkV2

> AgentJsonSigningKeyResponseV2 GetAgentJwkV2(ctx, agentId, keyId).Links(links).Execute()

Retrieve an AI agent JSON Web Key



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
	keyId := "pks2f4zrZbs8nUa7p0g4" // string | Unique identifier of the AI agent's JSON Web Key
	links := "activate,deactivate,delete" // string | Specifies additional metadata to include in the `_links` response object for this credential. `ALL` includes all available links. `activate` includes the `_links.activate` URL. `deactivate` includes the `_links.deactivate` URL. `delete` includes the `_links.delete` URL. Separate values with commas and no spaces. Values are case-sensitive. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentPublicKeyV2API.GetAgentJwkV2(context.Background(), agentId, keyId).Links(links).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentPublicKeyV2API.GetAgentJwkV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAgentJwkV2`: AgentJsonSigningKeyResponseV2
	fmt.Fprintf(os.Stdout, "Response from `AgentPublicKeyV2API.GetAgentJwkV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentId** | **string** | ID of the AI agent in Okta | 
**keyId** | **string** | Unique identifier of the AI agent&#39;s JSON Web Key | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAgentJwkV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **links** | **string** | Specifies additional metadata to include in the &#x60;_links&#x60; response object for this credential. &#x60;ALL&#x60; includes all available links. &#x60;activate&#x60; includes the &#x60;_links.activate&#x60; URL. &#x60;deactivate&#x60; includes the &#x60;_links.deactivate&#x60; URL. &#x60;delete&#x60; includes the &#x60;_links.delete&#x60; URL. Separate values with commas and no spaces. Values are case-sensitive. | 

### Return type

[**AgentJsonSigningKeyResponseV2**](AgentJsonSigningKeyResponseV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAgentJwksUriV2

> AgentJwksUriResponseV2 GetAgentJwksUriV2(ctx, agentId).Execute()

Retrieve the JWKS URI for an AI agent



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
	resp, r, err := apiClient.AgentPublicKeyV2API.GetAgentJwksUriV2(context.Background(), agentId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentPublicKeyV2API.GetAgentJwksUriV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAgentJwksUriV2`: AgentJwksUriResponseV2
	fmt.Fprintf(os.Stdout, "Response from `AgentPublicKeyV2API.GetAgentJwksUriV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentId** | **string** | ID of the AI agent in Okta | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAgentJwksUriV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**AgentJwksUriResponseV2**](AgentJwksUriResponseV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetAgentPublicKeyModeV2

> AgentPublicKeyModeResponseV2 GetAgentPublicKeyModeV2(ctx, agentId).Execute()

Retrieve the public key mode for an AI agent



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
	resp, r, err := apiClient.AgentPublicKeyV2API.GetAgentPublicKeyModeV2(context.Background(), agentId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentPublicKeyV2API.GetAgentPublicKeyModeV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAgentPublicKeyModeV2`: AgentPublicKeyModeResponseV2
	fmt.Fprintf(os.Stdout, "Response from `AgentPublicKeyV2API.GetAgentPublicKeyModeV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentId** | **string** | ID of the AI agent in Okta | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAgentPublicKeyModeV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**AgentPublicKeyModeResponseV2**](AgentPublicKeyModeResponseV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListAgentClientSecretsV2

> ListAgentClientSecretsV2200Response ListAgentClientSecretsV2(ctx, agentId).Links(links).Execute()

List all AI agent client secrets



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
	links := "activate,deactivate,delete" // string | Specifies additional metadata to include in the `_links` response object for each credential. `ALL` includes all available links. `activate` includes the `_links.activate` URL. `deactivate` includes the `_links.deactivate` URL. `delete` includes the `_links.delete` URL. Separate values with commas and no spaces. Values are case-sensitive. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentPublicKeyV2API.ListAgentClientSecretsV2(context.Background(), agentId).Links(links).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentPublicKeyV2API.ListAgentClientSecretsV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListAgentClientSecretsV2`: ListAgentClientSecretsV2200Response
	fmt.Fprintf(os.Stdout, "Response from `AgentPublicKeyV2API.ListAgentClientSecretsV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentId** | **string** | ID of the AI agent in Okta | 

### Other Parameters

Other parameters are passed through a pointer to a apiListAgentClientSecretsV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **links** | **string** | Specifies additional metadata to include in the &#x60;_links&#x60; response object for each credential. &#x60;ALL&#x60; includes all available links. &#x60;activate&#x60; includes the &#x60;_links.activate&#x60; URL. &#x60;deactivate&#x60; includes the &#x60;_links.deactivate&#x60; URL. &#x60;delete&#x60; includes the &#x60;_links.delete&#x60; URL. Separate values with commas and no spaces. Values are case-sensitive. | 

### Return type

[**ListAgentClientSecretsV2200Response**](ListAgentClientSecretsV2200Response.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListAgentJwkV2

> ListAgentJwkV2200Response ListAgentJwkV2(ctx, agentId).Links(links).Execute()

List all AI agent JSON Web Keys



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
	links := "activate,deactivate,delete" // string | Specifies additional metadata to include in the `_links` response object for each credential. `ALL` includes all available links. `activate` includes the `_links.activate` URL. `deactivate` includes the `_links.deactivate` URL. `delete` includes the `_links.delete` URL. Separate values with commas and no spaces. Values are case-sensitive. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentPublicKeyV2API.ListAgentJwkV2(context.Background(), agentId).Links(links).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentPublicKeyV2API.ListAgentJwkV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListAgentJwkV2`: ListAgentJwkV2200Response
	fmt.Fprintf(os.Stdout, "Response from `AgentPublicKeyV2API.ListAgentJwkV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentId** | **string** | ID of the AI agent in Okta | 

### Other Parameters

Other parameters are passed through a pointer to a apiListAgentJwkV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **links** | **string** | Specifies additional metadata to include in the &#x60;_links&#x60; response object for each credential. &#x60;ALL&#x60; includes all available links. &#x60;activate&#x60; includes the &#x60;_links.activate&#x60; URL. &#x60;deactivate&#x60; includes the &#x60;_links.deactivate&#x60; URL. &#x60;delete&#x60; includes the &#x60;_links.delete&#x60; URL. Separate values with commas and no spaces. Values are case-sensitive. | 

### Return type

[**ListAgentJwkV2200Response**](ListAgentJwkV2200Response.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetAgentJwksUriV2

> AgentJwksUriResponseV2 SetAgentJwksUriV2(ctx, agentId).AgentJwksUriRequestV2(agentJwksUriRequestV2).Execute()

Set the JWKS URI for an AI agent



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
	agentJwksUriRequestV2 := *openapiclient.NewAgentJwksUriRequestV2("JwksUri_example") // AgentJwksUriRequestV2 | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentPublicKeyV2API.SetAgentJwksUriV2(context.Background(), agentId).AgentJwksUriRequestV2(agentJwksUriRequestV2).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentPublicKeyV2API.SetAgentJwksUriV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetAgentJwksUriV2`: AgentJwksUriResponseV2
	fmt.Fprintf(os.Stdout, "Response from `AgentPublicKeyV2API.SetAgentJwksUriV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentId** | **string** | ID of the AI agent in Okta | 

### Other Parameters

Other parameters are passed through a pointer to a apiSetAgentJwksUriV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **agentJwksUriRequestV2** | [**AgentJwksUriRequestV2**](AgentJwksUriRequestV2.md) |  | 

### Return type

[**AgentJwksUriResponseV2**](AgentJwksUriResponseV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetAgentPublicKeyModeV2

> AgentPublicKeyModeResponseV2 SetAgentPublicKeyModeV2(ctx, agentId).AgentPublicKeyModeRequestV2(agentPublicKeyModeRequestV2).Execute()

Set the public key mode for an AI agent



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
	agentPublicKeyModeRequestV2 := *openapiclient.NewAgentPublicKeyModeRequestV2(openapiclient.secures-ai-workload-principals-v2-components-schemas-agentpublickeymoderequest-type("JWKS")) // AgentPublicKeyModeRequestV2 | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AgentPublicKeyV2API.SetAgentPublicKeyModeV2(context.Background(), agentId).AgentPublicKeyModeRequestV2(agentPublicKeyModeRequestV2).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentPublicKeyV2API.SetAgentPublicKeyModeV2``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetAgentPublicKeyModeV2`: AgentPublicKeyModeResponseV2
	fmt.Fprintf(os.Stdout, "Response from `AgentPublicKeyV2API.SetAgentPublicKeyModeV2`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**agentId** | **string** | ID of the AI agent in Okta | 

### Other Parameters

Other parameters are passed through a pointer to a apiSetAgentPublicKeyModeV2Request struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **agentPublicKeyModeRequestV2** | [**AgentPublicKeyModeRequestV2**](AgentPublicKeyModeRequestV2.md) |  | 

### Return type

[**AgentPublicKeyModeResponseV2**](AgentPublicKeyModeResponseV2.md)

### Authorization

[apiToken](../README.md#apiToken), [oauth2](../README.md#oauth2)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

