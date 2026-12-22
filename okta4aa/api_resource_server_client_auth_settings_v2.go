/*
Okta for AI Agents

APIs for registering, managing, and securing AI agents and their connections to resources in your Okta org.

Copyright 2026 Okta, Inc.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.

API version: 2025.08.0
Contact: devex-public@okta.com
*/

package okta4aa

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type ResourceServerClientAuthSettingsV2API interface {

	/*
	   CreateClientAuthSettingsV2 Create a client authentication settings

	   Creates client authentication settings for a resource server. The `resourceOrn` must reference an entity that supports client authentication settings. After it's created, you can modify the name, client credentials, OAuth scopes, additional request parameters, and authorization server configuration.

	   The `registrationMethod` determines how the OAuth client credentials are obtained:
	   * `STATIC` (default): You supply the `clientCredentials`. The settings are created synchronously and the response is `201`.
	   * `DCR`: Okta registers the client with the resource's authorization server on your behalf through [Dynamic Client Registration](https://datatracker.ietf.org/doc/html/rfc7591). Creation runs asynchronously: the response is `202` with a `Location` header referencing an operation to poll for completion.

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @return ApiCreateClientAuthSettingsV2Request

	*/
	CreateClientAuthSettingsV2(ctx context.Context) ApiCreateClientAuthSettingsV2Request

	// CreateClientAuthSettingsV2Execute executes the request
	//  @return ClientAuthSettingsResponseV2
	CreateClientAuthSettingsV2Execute(r ApiCreateClientAuthSettingsV2Request) (*ClientAuthSettingsResponseV2, *APIResponse, error)

	/*
	   DeleteClientAuthSettingsV2 Delete client authentication settings

	   Deletes client authentication settings for a resource server

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @param clientAuthSettingsId ID of the client authentication settings
	   @return ApiDeleteClientAuthSettingsV2Request

	*/
	DeleteClientAuthSettingsV2(ctx context.Context, clientAuthSettingsId string) ApiDeleteClientAuthSettingsV2Request

	// DeleteClientAuthSettingsV2Execute executes the request
	DeleteClientAuthSettingsV2Execute(r ApiDeleteClientAuthSettingsV2Request) (*APIResponse, error)

	/*
	   GetClientAuthSettingsV2 Get client authentication settings

	   Retrieves client authentication settings for a resource server. The response will include everything except secrets.

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @param clientAuthSettingsId ID of the client authentication settings
	   @return ApiGetClientAuthSettingsV2Request

	*/
	GetClientAuthSettingsV2(ctx context.Context, clientAuthSettingsId string) ApiGetClientAuthSettingsV2Request

	// GetClientAuthSettingsV2Execute executes the request
	//  @return ClientAuthSettingsResponseV2
	GetClientAuthSettingsV2Execute(r ApiGetClientAuthSettingsV2Request) (*ClientAuthSettingsResponseV2, *APIResponse, error)

	/*
	   ListClientAuthSettingsV2 List all client authentication settings

	   Lists all configured client authentication settings. Each entry includes the purposes array, protocol, and configuration details. Optionally, you can filter by `resourceOrn` and/or `purposes` using a SCIM filter expression.

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @return ApiListClientAuthSettingsV2Request

	*/
	ListClientAuthSettingsV2(ctx context.Context) ApiListClientAuthSettingsV2Request

	// ListClientAuthSettingsV2Execute executes the request
	//  @return ClientAuthSettingsListV2
	ListClientAuthSettingsV2Execute(r ApiListClientAuthSettingsV2Request) (*ClientAuthSettingsListV2, *APIResponse, error)

	/*
	   UpdateClientAuthSettingsV2 Update client authentication settings

	   Updates mutable fields of the client authentication settings. Currently supports updating the name, client credentials, and the OAuth protocol configuration.

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @param clientAuthSettingsId ID of the client authentication settings
	   @return ApiUpdateClientAuthSettingsV2Request

	*/
	UpdateClientAuthSettingsV2(ctx context.Context, clientAuthSettingsId string) ApiUpdateClientAuthSettingsV2Request

	// UpdateClientAuthSettingsV2Execute executes the request
	//  @return ClientAuthSettingsResponseV2
	UpdateClientAuthSettingsV2Execute(r ApiUpdateClientAuthSettingsV2Request) (*ClientAuthSettingsResponseV2, *APIResponse, error)
}

// ResourceServerClientAuthSettingsV2APIService ResourceServerClientAuthSettingsV2API service
type ResourceServerClientAuthSettingsV2APIService service

type ApiCreateClientAuthSettingsV2Request struct {
	ctx                           context.Context
	ApiService                    ResourceServerClientAuthSettingsV2API
	clientAuthSettingsCreatableV2 *ClientAuthSettingsCreatableV2
	retryCount                    int32
}

func (r ApiCreateClientAuthSettingsV2Request) ClientAuthSettingsCreatableV2(clientAuthSettingsCreatableV2 ClientAuthSettingsCreatableV2) ApiCreateClientAuthSettingsV2Request {
	r.clientAuthSettingsCreatableV2 = &clientAuthSettingsCreatableV2
	return r
}

func (r ApiCreateClientAuthSettingsV2Request) Execute() (*ClientAuthSettingsResponseV2, *APIResponse, error) {
	return r.ApiService.CreateClientAuthSettingsV2Execute(r)
}

/*
CreateClientAuthSettingsV2 Create a client authentication settings

Creates client authentication settings for a resource server. The `resourceOrn` must reference an entity that supports client authentication settings. After it's created, you can modify the name, client credentials, OAuth scopes, additional request parameters, and authorization server configuration.

The `registrationMethod` determines how the OAuth client credentials are obtained:
* `STATIC` (default): You supply the `clientCredentials`. The settings are created synchronously and the response is `201`.
* `DCR`: Okta registers the client with the resource's authorization server on your behalf through [Dynamic Client Registration](https://datatracker.ietf.org/doc/html/rfc7591). Creation runs asynchronously: the response is `202` with a `Location` header referencing an operation to poll for completion.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@return ApiCreateClientAuthSettingsV2Request
*/
func (a *ResourceServerClientAuthSettingsV2APIService) CreateClientAuthSettingsV2(ctx context.Context) ApiCreateClientAuthSettingsV2Request {
	return ApiCreateClientAuthSettingsV2Request{
		ApiService: a,
		ctx:        ctx,
		retryCount: 0,
	}
}

// Execute executes the request
//
//	@return ClientAuthSettingsResponseV2
func (a *ResourceServerClientAuthSettingsV2APIService) CreateClientAuthSettingsV2Execute(r ApiCreateClientAuthSettingsV2Request) (*ClientAuthSettingsResponseV2, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodPost
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *ClientAuthSettingsResponseV2
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "ResourceServerClientAuthSettingsV2APIService.CreateClientAuthSettingsV2")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-servers/api/v2/client-auth-settings"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}
	if r.clientAuthSettingsCreatableV2 == nil {
		return localVarReturnValue, nil, reportError("clientAuthSettingsCreatableV2 is required and must be specified")
	}

	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{"application/json"}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header
	localVarHTTPHeaderAccepts := []string{"application/json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	// body params
	localVarPostBody = r.clientAuthSettingsCreatableV2
	if r.ctx != nil {
		// API Key Authentication
		if auth, ok := r.ctx.Value(ContextAPIKeys).(map[string]APIKey); ok {
			if apiKey, ok := auth["apiToken"]; ok {
				var key string
				if apiKey.Prefix != "" {
					key = apiKey.Prefix + " " + apiKey.Key
				} else {
					key = apiKey.Key
				}
				localVarHeaderParams["Authorization"] = key
			}
		}
	}
	req, err := a.client.prepareRequest(r.ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, formFiles)
	if err != nil {
		return localVarReturnValue, nil, err
	}
	localVarHTTPResponse, err = a.client.do(r.ctx, req)
	if err != nil {
		localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
		return localVarReturnValue, localAPIResponse, &GenericOpenAPIError{error: err.Error()}
	}

	localVarBody, err := io.ReadAll(localVarHTTPResponse.Body)
	localVarHTTPResponse.Body.Close()
	localVarHTTPResponse.Body = io.NopCloser(bytes.NewBuffer(localVarBody))
	if err != nil {
		localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
		return localVarReturnValue, localAPIResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := &GenericOpenAPIError{
			body:  localVarBody,
			error: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 {
			var v Error
			err = a.client.decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				newErr.error = err.Error()
				localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
				return localVarReturnValue, localAPIResponse, newErr
			}
			newErr.model = v
			localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
			return localVarReturnValue, localAPIResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 403 {
			var v Error
			err = a.client.decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				newErr.error = err.Error()
				localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
				return localVarReturnValue, localAPIResponse, newErr
			}
			newErr.model = v
			localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
			return localVarReturnValue, localAPIResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 429 {
			var v Error
			err = a.client.decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				newErr.error = err.Error()
				localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
				return localVarReturnValue, localAPIResponse, newErr
			}
			newErr.model = v
		}
		localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
		return localVarReturnValue, localAPIResponse, newErr
	}

	err = a.client.decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := &GenericOpenAPIError{
			body:  localVarBody,
			error: err.Error(),
		}
		localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
		return localVarReturnValue, localAPIResponse, newErr
	}

	localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
	return localVarReturnValue, localAPIResponse, nil
}

type ApiDeleteClientAuthSettingsV2Request struct {
	ctx                  context.Context
	ApiService           ResourceServerClientAuthSettingsV2API
	clientAuthSettingsId string
	retryCount           int32
}

func (r ApiDeleteClientAuthSettingsV2Request) Execute() (*APIResponse, error) {
	return r.ApiService.DeleteClientAuthSettingsV2Execute(r)
}

/*
DeleteClientAuthSettingsV2 Delete client authentication settings

Deletes client authentication settings for a resource server

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param clientAuthSettingsId ID of the client authentication settings
	@return ApiDeleteClientAuthSettingsV2Request
*/
func (a *ResourceServerClientAuthSettingsV2APIService) DeleteClientAuthSettingsV2(ctx context.Context, clientAuthSettingsId string) ApiDeleteClientAuthSettingsV2Request {
	return ApiDeleteClientAuthSettingsV2Request{
		ApiService:           a,
		ctx:                  ctx,
		clientAuthSettingsId: clientAuthSettingsId,
		retryCount:           0,
	}
}

// Execute executes the request
func (a *ResourceServerClientAuthSettingsV2APIService) DeleteClientAuthSettingsV2Execute(r ApiDeleteClientAuthSettingsV2Request) (*APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodDelete
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "ResourceServerClientAuthSettingsV2APIService.DeleteClientAuthSettingsV2")
	if err != nil {
		return nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-servers/api/v2/client-auth-settings/{clientAuthSettingsId}"
	localVarPath = strings.Replace(localVarPath, "{"+"clientAuthSettingsId"+"}", url.PathEscape(parameterToString(r.clientAuthSettingsId, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}

	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header
	localVarHTTPHeaderAccepts := []string{"application/json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	if r.ctx != nil {
		// API Key Authentication
		if auth, ok := r.ctx.Value(ContextAPIKeys).(map[string]APIKey); ok {
			if apiKey, ok := auth["apiToken"]; ok {
				var key string
				if apiKey.Prefix != "" {
					key = apiKey.Prefix + " " + apiKey.Key
				} else {
					key = apiKey.Key
				}
				localVarHeaderParams["Authorization"] = key
			}
		}
	}
	req, err := a.client.prepareRequest(r.ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, formFiles)
	if err != nil {
		return nil, err
	}
	localVarHTTPResponse, err = a.client.do(r.ctx, req)
	if err != nil {
		localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, nil)
		return localAPIResponse, &GenericOpenAPIError{error: err.Error()}
	}

	localVarBody, err := io.ReadAll(localVarHTTPResponse.Body)
	localVarHTTPResponse.Body.Close()
	localVarHTTPResponse.Body = io.NopCloser(bytes.NewBuffer(localVarBody))
	if err != nil {
		localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, nil)
		return localAPIResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := &GenericOpenAPIError{
			body:  localVarBody,
			error: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 403 {
			var v Error
			err = a.client.decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				newErr.error = err.Error()
				localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, nil)
				return localAPIResponse, newErr
			}
			newErr.model = v
			localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, nil)
			return localAPIResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 404 {
			var v Error
			err = a.client.decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				newErr.error = err.Error()
				localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, nil)
				return localAPIResponse, newErr
			}
			newErr.model = v
			localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, nil)
			return localAPIResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 429 {
			var v Error
			err = a.client.decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				newErr.error = err.Error()
				localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, nil)
				return localAPIResponse, newErr
			}
			newErr.model = v
		}
		localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, nil)
		return localAPIResponse, newErr
	}

	localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, nil)
	return localAPIResponse, nil
}

type ApiGetClientAuthSettingsV2Request struct {
	ctx                  context.Context
	ApiService           ResourceServerClientAuthSettingsV2API
	clientAuthSettingsId string
	retryCount           int32
}

func (r ApiGetClientAuthSettingsV2Request) Execute() (*ClientAuthSettingsResponseV2, *APIResponse, error) {
	return r.ApiService.GetClientAuthSettingsV2Execute(r)
}

/*
GetClientAuthSettingsV2 Get client authentication settings

Retrieves client authentication settings for a resource server. The response will include everything except secrets.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param clientAuthSettingsId ID of the client authentication settings
	@return ApiGetClientAuthSettingsV2Request
*/
func (a *ResourceServerClientAuthSettingsV2APIService) GetClientAuthSettingsV2(ctx context.Context, clientAuthSettingsId string) ApiGetClientAuthSettingsV2Request {
	return ApiGetClientAuthSettingsV2Request{
		ApiService:           a,
		ctx:                  ctx,
		clientAuthSettingsId: clientAuthSettingsId,
		retryCount:           0,
	}
}

// Execute executes the request
//
//	@return ClientAuthSettingsResponseV2
func (a *ResourceServerClientAuthSettingsV2APIService) GetClientAuthSettingsV2Execute(r ApiGetClientAuthSettingsV2Request) (*ClientAuthSettingsResponseV2, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodGet
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *ClientAuthSettingsResponseV2
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "ResourceServerClientAuthSettingsV2APIService.GetClientAuthSettingsV2")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-servers/api/v2/client-auth-settings/{clientAuthSettingsId}"
	localVarPath = strings.Replace(localVarPath, "{"+"clientAuthSettingsId"+"}", url.PathEscape(parameterToString(r.clientAuthSettingsId, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}

	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header
	localVarHTTPHeaderAccepts := []string{"application/json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	if r.ctx != nil {
		// API Key Authentication
		if auth, ok := r.ctx.Value(ContextAPIKeys).(map[string]APIKey); ok {
			if apiKey, ok := auth["apiToken"]; ok {
				var key string
				if apiKey.Prefix != "" {
					key = apiKey.Prefix + " " + apiKey.Key
				} else {
					key = apiKey.Key
				}
				localVarHeaderParams["Authorization"] = key
			}
		}
	}
	req, err := a.client.prepareRequest(r.ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, formFiles)
	if err != nil {
		return localVarReturnValue, nil, err
	}
	localVarHTTPResponse, err = a.client.do(r.ctx, req)
	if err != nil {
		localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
		return localVarReturnValue, localAPIResponse, &GenericOpenAPIError{error: err.Error()}
	}

	localVarBody, err := io.ReadAll(localVarHTTPResponse.Body)
	localVarHTTPResponse.Body.Close()
	localVarHTTPResponse.Body = io.NopCloser(bytes.NewBuffer(localVarBody))
	if err != nil {
		localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
		return localVarReturnValue, localAPIResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := &GenericOpenAPIError{
			body:  localVarBody,
			error: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 403 {
			var v Error
			err = a.client.decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				newErr.error = err.Error()
				localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
				return localVarReturnValue, localAPIResponse, newErr
			}
			newErr.model = v
			localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
			return localVarReturnValue, localAPIResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 404 {
			var v Error
			err = a.client.decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				newErr.error = err.Error()
				localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
				return localVarReturnValue, localAPIResponse, newErr
			}
			newErr.model = v
			localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
			return localVarReturnValue, localAPIResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 429 {
			var v Error
			err = a.client.decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				newErr.error = err.Error()
				localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
				return localVarReturnValue, localAPIResponse, newErr
			}
			newErr.model = v
		}
		localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
		return localVarReturnValue, localAPIResponse, newErr
	}

	err = a.client.decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := &GenericOpenAPIError{
			body:  localVarBody,
			error: err.Error(),
		}
		localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
		return localVarReturnValue, localAPIResponse, newErr
	}

	localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
	return localVarReturnValue, localAPIResponse, nil
}

type ApiListClientAuthSettingsV2Request struct {
	ctx        context.Context
	ApiService ResourceServerClientAuthSettingsV2API
	after      *string
	limit      *int32
	search     *string
	retryCount int32
}

// The cursor to use for pagination. Use the &#x60;after&#x60; value from the &#x60;next&#x60; link in the response.
func (r ApiListClientAuthSettingsV2Request) After(after string) ApiListClientAuthSettingsV2Request {
	r.after = &after
	return r
}

// Number of results to return.
func (r ApiListClientAuthSettingsV2Request) Limit(limit int32) ApiListClientAuthSettingsV2Request {
	r.limit = &limit
	return r
}

// Searches for client authentication settings with a filtering expression. This supports the following operator: *  &#x60;eq&#x60; operator for the &#x60;resourceOrn&#x60; and &#x60;purposes&#x60; properties  Filter expressions can be combined using the &#x60;and&#x60; logical operator.  &gt; **Note:** Query parameter percent encoding is required.
func (r ApiListClientAuthSettingsV2Request) Search(search string) ApiListClientAuthSettingsV2Request {
	r.search = &search
	return r
}

func (r ApiListClientAuthSettingsV2Request) Execute() (*ClientAuthSettingsListV2, *APIResponse, error) {
	return r.ApiService.ListClientAuthSettingsV2Execute(r)
}

/*
ListClientAuthSettingsV2 List all client authentication settings

Lists all configured client authentication settings. Each entry includes the purposes array, protocol, and configuration details. Optionally, you can filter by `resourceOrn` and/or `purposes` using a SCIM filter expression.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@return ApiListClientAuthSettingsV2Request
*/
func (a *ResourceServerClientAuthSettingsV2APIService) ListClientAuthSettingsV2(ctx context.Context) ApiListClientAuthSettingsV2Request {
	return ApiListClientAuthSettingsV2Request{
		ApiService: a,
		ctx:        ctx,
		retryCount: 0,
	}
}

// Execute executes the request
//
//	@return ClientAuthSettingsListV2
func (a *ResourceServerClientAuthSettingsV2APIService) ListClientAuthSettingsV2Execute(r ApiListClientAuthSettingsV2Request) (*ClientAuthSettingsListV2, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodGet
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *ClientAuthSettingsListV2
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "ResourceServerClientAuthSettingsV2APIService.ListClientAuthSettingsV2")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-servers/api/v2/client-auth-settings"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}

	if r.after != nil {
		localVarQueryParams.Add("after", parameterToString(*r.after, ""))
	}
	if r.limit != nil {
		localVarQueryParams.Add("limit", parameterToString(*r.limit, ""))
	}
	if r.search != nil {
		localVarQueryParams.Add("search", parameterToString(*r.search, ""))
	}
	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header
	localVarHTTPHeaderAccepts := []string{"application/json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	if r.ctx != nil {
		// API Key Authentication
		if auth, ok := r.ctx.Value(ContextAPIKeys).(map[string]APIKey); ok {
			if apiKey, ok := auth["apiToken"]; ok {
				var key string
				if apiKey.Prefix != "" {
					key = apiKey.Prefix + " " + apiKey.Key
				} else {
					key = apiKey.Key
				}
				localVarHeaderParams["Authorization"] = key
			}
		}
	}
	req, err := a.client.prepareRequest(r.ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, formFiles)
	if err != nil {
		return localVarReturnValue, nil, err
	}
	localVarHTTPResponse, err = a.client.do(r.ctx, req)
	if err != nil {
		localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
		return localVarReturnValue, localAPIResponse, &GenericOpenAPIError{error: err.Error()}
	}

	localVarBody, err := io.ReadAll(localVarHTTPResponse.Body)
	localVarHTTPResponse.Body.Close()
	localVarHTTPResponse.Body = io.NopCloser(bytes.NewBuffer(localVarBody))
	if err != nil {
		localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
		return localVarReturnValue, localAPIResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := &GenericOpenAPIError{
			body:  localVarBody,
			error: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 403 {
			var v Error
			err = a.client.decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				newErr.error = err.Error()
				localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
				return localVarReturnValue, localAPIResponse, newErr
			}
			newErr.model = v
			localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
			return localVarReturnValue, localAPIResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 429 {
			var v Error
			err = a.client.decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				newErr.error = err.Error()
				localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
				return localVarReturnValue, localAPIResponse, newErr
			}
			newErr.model = v
		}
		localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
		return localVarReturnValue, localAPIResponse, newErr
	}

	err = a.client.decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := &GenericOpenAPIError{
			body:  localVarBody,
			error: err.Error(),
		}
		localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
		return localVarReturnValue, localAPIResponse, newErr
	}

	localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
	return localVarReturnValue, localAPIResponse, nil
}

type ApiUpdateClientAuthSettingsV2Request struct {
	ctx                           context.Context
	ApiService                    ResourceServerClientAuthSettingsV2API
	clientAuthSettingsId          string
	clientAuthSettingsPatchableV2 *ClientAuthSettingsPatchableV2
	retryCount                    int32
}

func (r ApiUpdateClientAuthSettingsV2Request) ClientAuthSettingsPatchableV2(clientAuthSettingsPatchableV2 ClientAuthSettingsPatchableV2) ApiUpdateClientAuthSettingsV2Request {
	r.clientAuthSettingsPatchableV2 = &clientAuthSettingsPatchableV2
	return r
}

func (r ApiUpdateClientAuthSettingsV2Request) Execute() (*ClientAuthSettingsResponseV2, *APIResponse, error) {
	return r.ApiService.UpdateClientAuthSettingsV2Execute(r)
}

/*
UpdateClientAuthSettingsV2 Update client authentication settings

Updates mutable fields of the client authentication settings. Currently supports updating the name, client credentials, and the OAuth protocol configuration.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param clientAuthSettingsId ID of the client authentication settings
	@return ApiUpdateClientAuthSettingsV2Request
*/
func (a *ResourceServerClientAuthSettingsV2APIService) UpdateClientAuthSettingsV2(ctx context.Context, clientAuthSettingsId string) ApiUpdateClientAuthSettingsV2Request {
	return ApiUpdateClientAuthSettingsV2Request{
		ApiService:           a,
		ctx:                  ctx,
		clientAuthSettingsId: clientAuthSettingsId,
		retryCount:           0,
	}
}

// Execute executes the request
//
//	@return ClientAuthSettingsResponseV2
func (a *ResourceServerClientAuthSettingsV2APIService) UpdateClientAuthSettingsV2Execute(r ApiUpdateClientAuthSettingsV2Request) (*ClientAuthSettingsResponseV2, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodPatch
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *ClientAuthSettingsResponseV2
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "ResourceServerClientAuthSettingsV2APIService.UpdateClientAuthSettingsV2")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-servers/api/v2/client-auth-settings/{clientAuthSettingsId}"
	localVarPath = strings.Replace(localVarPath, "{"+"clientAuthSettingsId"+"}", url.PathEscape(parameterToString(r.clientAuthSettingsId, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}
	if r.clientAuthSettingsPatchableV2 == nil {
		return localVarReturnValue, nil, reportError("clientAuthSettingsPatchableV2 is required and must be specified")
	}

	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{"application/merge-patch+json"}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header
	localVarHTTPHeaderAccepts := []string{"application/json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	// body params
	localVarPostBody = r.clientAuthSettingsPatchableV2
	if r.ctx != nil {
		// API Key Authentication
		if auth, ok := r.ctx.Value(ContextAPIKeys).(map[string]APIKey); ok {
			if apiKey, ok := auth["apiToken"]; ok {
				var key string
				if apiKey.Prefix != "" {
					key = apiKey.Prefix + " " + apiKey.Key
				} else {
					key = apiKey.Key
				}
				localVarHeaderParams["Authorization"] = key
			}
		}
	}
	req, err := a.client.prepareRequest(r.ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, formFiles)
	if err != nil {
		return localVarReturnValue, nil, err
	}
	localVarHTTPResponse, err = a.client.do(r.ctx, req)
	if err != nil {
		localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
		return localVarReturnValue, localAPIResponse, &GenericOpenAPIError{error: err.Error()}
	}

	localVarBody, err := io.ReadAll(localVarHTTPResponse.Body)
	localVarHTTPResponse.Body.Close()
	localVarHTTPResponse.Body = io.NopCloser(bytes.NewBuffer(localVarBody))
	if err != nil {
		localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
		return localVarReturnValue, localAPIResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := &GenericOpenAPIError{
			body:  localVarBody,
			error: localVarHTTPResponse.Status,
		}
		if localVarHTTPResponse.StatusCode == 400 {
			var v Error
			err = a.client.decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				newErr.error = err.Error()
				localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
				return localVarReturnValue, localAPIResponse, newErr
			}
			newErr.model = v
			localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
			return localVarReturnValue, localAPIResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 403 {
			var v Error
			err = a.client.decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				newErr.error = err.Error()
				localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
				return localVarReturnValue, localAPIResponse, newErr
			}
			newErr.model = v
			localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
			return localVarReturnValue, localAPIResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 404 {
			var v Error
			err = a.client.decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				newErr.error = err.Error()
				localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
				return localVarReturnValue, localAPIResponse, newErr
			}
			newErr.model = v
			localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
			return localVarReturnValue, localAPIResponse, newErr
		}
		if localVarHTTPResponse.StatusCode == 429 {
			var v Error
			err = a.client.decode(&v, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
			if err != nil {
				newErr.error = err.Error()
				localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
				return localVarReturnValue, localAPIResponse, newErr
			}
			newErr.model = v
		}
		localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
		return localVarReturnValue, localAPIResponse, newErr
	}

	err = a.client.decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		newErr := &GenericOpenAPIError{
			body:  localVarBody,
			error: err.Error(),
		}
		localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
		return localVarReturnValue, localAPIResponse, newErr
	}

	localAPIResponse = newAPIResponse(localVarHTTPResponse, a.client, localVarReturnValue)
	return localVarReturnValue, localAPIResponse, nil
}
