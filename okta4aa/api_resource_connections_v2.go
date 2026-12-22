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

type ResourceConnectionsV2API interface {

	/*
	   ActivateResourceConnectionV2 Activate a resource connection

	   Activates a resource connection. Activation follows the same actor rules as [create](#tag/ResourceConnectionsV2/operation/createResourceConnectionV2):
	   * If the actor type can't create the connection's (`protocol.protocolType`, `resource.resourceType`) pair, the request returns a `400` error. For example, an `MCP_SERVER` actor can't activate an `STS` connection.
	   * If the actor is an `MCP_SERVER` that isn't `ACTIVE`, the request returns a `404` error.

	   Activating an `IDENTITY_ASSERTION` connection to an `MCP_SERVER` resource returns a `404` error if the authorization server is no longer linked to the MCP server.

	   The response includes all `_links`.

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @param connectionId ID of the resource connection
	   @return ApiActivateResourceConnectionV2Request

	*/
	ActivateResourceConnectionV2(ctx context.Context, connectionId string) ApiActivateResourceConnectionV2Request

	// ActivateResourceConnectionV2Execute executes the request
	//  @return ResourceConnectionV2
	ActivateResourceConnectionV2Execute(r ApiActivateResourceConnectionV2Request) (*ResourceConnectionV2, *APIResponse, error)

	/*
	   CreateResourceConnectionV2 Create a resource connection

	   Creates a resource connection that binds an actor to a resource through a protocol. See [ResourceConnectionV2](#tag/ResourceConnectionsV2/schema/ResourceConnectionV2) for the supported (`protocol.protocolType`, `resource.resourceType`) combinations.

	   Okta resolves server-derived properties, such as `actor.wlpType`, display names, `resource.appInstance`, and `authorizationServer.issuerUrl`, and returns them in the response.

	   Actor errors:
	   * If `actor.wlpId` doesn't match a workload principal that can act in a connection, the request returns a `400` error.
	   * If the actor is an `MCP_SERVER` that isn't `ACTIVE`, the request returns a `404` error. AI agent and `VIRTUAL_MCP_SERVER` actors can be in any status.
	   * If the actor type doesn't support the (`protocol.protocolType`, `resource.resourceType`) pair, the request returns a `400` error. See [ResourceConnectionV2](#tag/ResourceConnectionsV2/schema/ResourceConnectionV2).

	   The response includes all `_links`.

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @return ApiCreateResourceConnectionV2Request

	*/
	CreateResourceConnectionV2(ctx context.Context) ApiCreateResourceConnectionV2Request

	// CreateResourceConnectionV2Execute executes the request
	//  @return ResourceConnectionV2
	CreateResourceConnectionV2Execute(r ApiCreateResourceConnectionV2Request) (*ResourceConnectionV2, *APIResponse, error)

	/*
	   DeactivateResourceConnectionV2 Deactivate a resource connection

	   Deactivates a resource connection.

	   The response includes all `_links`.

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @param connectionId ID of the resource connection
	   @return ApiDeactivateResourceConnectionV2Request

	*/
	DeactivateResourceConnectionV2(ctx context.Context, connectionId string) ApiDeactivateResourceConnectionV2Request

	// DeactivateResourceConnectionV2Execute executes the request
	//  @return ResourceConnectionV2
	DeactivateResourceConnectionV2Execute(r ApiDeactivateResourceConnectionV2Request) (*ResourceConnectionV2, *APIResponse, error)

	/*
	   DeleteResourceConnectionV2 Delete a resource connection

	   Deletes a resource connection.

	   You can only delete an `INACTIVE` connection. Deleting an `ACTIVE` connection returns a `409` error. [Deactivate the connection](#tag/ResourceConnectionsV2/operation/deactivateResourceConnectionV2) first.

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @param connectionId ID of the resource connection
	   @return ApiDeleteResourceConnectionV2Request

	*/
	DeleteResourceConnectionV2(ctx context.Context, connectionId string) ApiDeleteResourceConnectionV2Request

	// DeleteResourceConnectionV2Execute executes the request
	DeleteResourceConnectionV2Execute(r ApiDeleteResourceConnectionV2Request) (*APIResponse, error)

	/*
	   GetResourceConnectionV2 Retrieve a resource connection

	   Retrieves a resource connection by its ID

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @param connectionId ID of the resource connection
	   @return ApiGetResourceConnectionV2Request

	*/
	GetResourceConnectionV2(ctx context.Context, connectionId string) ApiGetResourceConnectionV2Request

	// GetResourceConnectionV2Execute executes the request
	//  @return ResourceConnectionV2
	GetResourceConnectionV2Execute(r ApiGetResourceConnectionV2Request) (*ResourceConnectionV2, *APIResponse, error)

	/*
	   ListPotentialConnectionsV2 List all potential connections

	   Lists candidate resource connections, one row per (`resource`, `protocol`) pair. Rows use the same property names as the [create request](#tag/ResourceConnectionsV2/operation/createResourceConnectionV2), but a row isn't a complete create request. Combine it with the value that you queried by.

	   Use `search` to narrow the candidates:
	   * Forward (`actor.wlpId eq`): the resources that an actor can connect to. Rows include `resource` but not `actor`. Add `actor.wlpId` to create a connection.
	   * Reverse (`resource.orn eq`): the actors that can connect to a resource. Rows include `actor` but not `resource`. Add `resource` to create a connection.
	     * A row is listed only when the resource is set up for that protocol.
	     * An unknown resource ORN returns a `400` error.
	   * App instance (`resource.appInstance.orn eq`): candidates for the API servers and service accounts of an app instance. Rows include `resource`, and include `actor` unless the query also has `actor.wlpId`.
	   * Type (`protocol.protocolType eq`, `resource.resourceType eq`): candidates of a specific connection type.
	   * Custom authorization server (`protocol.protocolType eq "IDENTITY_ASSERTION" and not (resource pr)`): candidates that have no `resource`.

	   Use `match` to apply fuzzy-matching on forward query results.

	   When `search` is omitted, all candidates in the org are returned.

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @return ApiListPotentialConnectionsV2Request

	*/
	ListPotentialConnectionsV2(ctx context.Context) ApiListPotentialConnectionsV2Request

	// ListPotentialConnectionsV2Execute executes the request
	//  @return PotentialConnectionListV2
	ListPotentialConnectionsV2Execute(r ApiListPotentialConnectionsV2Request) (*PotentialConnectionListV2, *APIResponse, error)

	/*
	   ListResourceConnectionsV2 List all resource connections

	   Lists all resource connections in your org. Use `search` to list the connections of a specific actor (`actor.wlpId`), the connections to a specific resource (`resource.orn`), the connections to the resources of an app instance (`resource.appInstance.orn`), the connections that redeem at an authorization server (`authorizationServer.orn`), or the connections to an audience (`resourceIdentifier`).

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @return ApiListResourceConnectionsV2Request

	*/
	ListResourceConnectionsV2(ctx context.Context) ApiListResourceConnectionsV2Request

	// ListResourceConnectionsV2Execute executes the request
	//  @return ResourceConnectionListV2
	ListResourceConnectionsV2Execute(r ApiListResourceConnectionsV2Request) (*ResourceConnectionListV2, *APIResponse, error)

	/*
	   UpdateResourceConnectionV2 Update a resource connection

	   Updates a resource connection with a [JSON merge patch](https://www.rfc-editor.org/rfc/rfc7396). Omitted properties are left unchanged, and nested objects are merged recursively.

	   Only `resourceIdentifier`, `protocol.scopeCondition`, and `protocol.scopes` can be updated:
	   * `protocol.scopeCondition` and `protocol.scopes` apply only to `IDENTITY_ASSERTION` connections and must be sent together. Sending either for an `STS` connection returns a `400` error.
	   * `resourceIdentifier` applies to `API_SERVER`, `MCP_SERVER` with `STS`, `SERVICE_ACCOUNT`, and `VAULT_SECRET`. For `SERVICE_ACCOUNT` and `VAULT_SECRET`, `null` resets it to `resource.orn`. It's read-only for custom authorization server connections. Sending it, including `null`, returns a `400` error.

	   Changing `actor`, `resource`, `protocol.protocolType`, or `protocol.clientIdAtResource` returns a `400` error. To change these, create a new connection.

	   If the actor is an `MCP_SERVER` that isn't `ACTIVE`, the request returns a `404` error.

	   The response includes all `_links`.

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @param connectionId ID of the resource connection
	   @return ApiUpdateResourceConnectionV2Request

	*/
	UpdateResourceConnectionV2(ctx context.Context, connectionId string) ApiUpdateResourceConnectionV2Request

	// UpdateResourceConnectionV2Execute executes the request
	//  @return ResourceConnectionV2
	UpdateResourceConnectionV2Execute(r ApiUpdateResourceConnectionV2Request) (*ResourceConnectionV2, *APIResponse, error)
}

// ResourceConnectionsV2APIService ResourceConnectionsV2API service
type ResourceConnectionsV2APIService service

type ApiActivateResourceConnectionV2Request struct {
	ctx          context.Context
	ApiService   ResourceConnectionsV2API
	connectionId string
	retryCount   int32
}

func (r ApiActivateResourceConnectionV2Request) Execute() (*ResourceConnectionV2, *APIResponse, error) {
	return r.ApiService.ActivateResourceConnectionV2Execute(r)
}

/*
ActivateResourceConnectionV2 Activate a resource connection

Activates a resource connection. Activation follows the same actor rules as [create](#tag/ResourceConnectionsV2/operation/createResourceConnectionV2):
* If the actor type can't create the connection's (`protocol.protocolType`, `resource.resourceType`) pair, the request returns a `400` error. For example, an `MCP_SERVER` actor can't activate an `STS` connection.
* If the actor is an `MCP_SERVER` that isn't `ACTIVE`, the request returns a `404` error.

Activating an `IDENTITY_ASSERTION` connection to an `MCP_SERVER` resource returns a `404` error if the authorization server is no longer linked to the MCP server.

The response includes all `_links`.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param connectionId ID of the resource connection
	@return ApiActivateResourceConnectionV2Request
*/
func (a *ResourceConnectionsV2APIService) ActivateResourceConnectionV2(ctx context.Context, connectionId string) ApiActivateResourceConnectionV2Request {
	return ApiActivateResourceConnectionV2Request{
		ApiService:   a,
		ctx:          ctx,
		connectionId: connectionId,
		retryCount:   0,
	}
}

// Execute executes the request
//
//	@return ResourceConnectionV2
func (a *ResourceConnectionsV2APIService) ActivateResourceConnectionV2Execute(r ApiActivateResourceConnectionV2Request) (*ResourceConnectionV2, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodPost
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *ResourceConnectionV2
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "ResourceConnectionsV2APIService.ActivateResourceConnectionV2")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-connections/api/v2/connections/{connectionId}/lifecycle/activate"
	localVarPath = strings.Replace(localVarPath, "{"+"connectionId"+"}", url.PathEscape(parameterToString(r.connectionId, "")), -1)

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

type ApiCreateResourceConnectionV2Request struct {
	ctx        context.Context
	ApiService ResourceConnectionsV2API
	body       *ResourceConnectionV2
	retryCount int32
}

func (r ApiCreateResourceConnectionV2Request) Body(body ResourceConnectionV2) ApiCreateResourceConnectionV2Request {
	r.body = &body
	return r
}

func (r ApiCreateResourceConnectionV2Request) Execute() (*ResourceConnectionV2, *APIResponse, error) {
	return r.ApiService.CreateResourceConnectionV2Execute(r)
}

/*
CreateResourceConnectionV2 Create a resource connection

Creates a resource connection that binds an actor to a resource through a protocol. See [ResourceConnectionV2](#tag/ResourceConnectionsV2/schema/ResourceConnectionV2) for the supported (`protocol.protocolType`, `resource.resourceType`) combinations.

Okta resolves server-derived properties, such as `actor.wlpType`, display names, `resource.appInstance`, and `authorizationServer.issuerUrl`, and returns them in the response.

Actor errors:
* If `actor.wlpId` doesn't match a workload principal that can act in a connection, the request returns a `400` error.
* If the actor is an `MCP_SERVER` that isn't `ACTIVE`, the request returns a `404` error. AI agent and `VIRTUAL_MCP_SERVER` actors can be in any status.
* If the actor type doesn't support the (`protocol.protocolType`, `resource.resourceType`) pair, the request returns a `400` error. See [ResourceConnectionV2](#tag/ResourceConnectionsV2/schema/ResourceConnectionV2).

The response includes all `_links`.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@return ApiCreateResourceConnectionV2Request
*/
func (a *ResourceConnectionsV2APIService) CreateResourceConnectionV2(ctx context.Context) ApiCreateResourceConnectionV2Request {
	return ApiCreateResourceConnectionV2Request{
		ApiService: a,
		ctx:        ctx,
		retryCount: 0,
	}
}

// Execute executes the request
//
//	@return ResourceConnectionV2
func (a *ResourceConnectionsV2APIService) CreateResourceConnectionV2Execute(r ApiCreateResourceConnectionV2Request) (*ResourceConnectionV2, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodPost
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *ResourceConnectionV2
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "ResourceConnectionsV2APIService.CreateResourceConnectionV2")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-connections/api/v2/connections"

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}
	if r.body == nil {
		return localVarReturnValue, nil, reportError("body is required and must be specified")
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
	localVarPostBody = r.body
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
		if localVarHTTPResponse.StatusCode == 409 {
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

type ApiDeactivateResourceConnectionV2Request struct {
	ctx          context.Context
	ApiService   ResourceConnectionsV2API
	connectionId string
	retryCount   int32
}

func (r ApiDeactivateResourceConnectionV2Request) Execute() (*ResourceConnectionV2, *APIResponse, error) {
	return r.ApiService.DeactivateResourceConnectionV2Execute(r)
}

/*
DeactivateResourceConnectionV2 Deactivate a resource connection

Deactivates a resource connection.

The response includes all `_links`.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param connectionId ID of the resource connection
	@return ApiDeactivateResourceConnectionV2Request
*/
func (a *ResourceConnectionsV2APIService) DeactivateResourceConnectionV2(ctx context.Context, connectionId string) ApiDeactivateResourceConnectionV2Request {
	return ApiDeactivateResourceConnectionV2Request{
		ApiService:   a,
		ctx:          ctx,
		connectionId: connectionId,
		retryCount:   0,
	}
}

// Execute executes the request
//
//	@return ResourceConnectionV2
func (a *ResourceConnectionsV2APIService) DeactivateResourceConnectionV2Execute(r ApiDeactivateResourceConnectionV2Request) (*ResourceConnectionV2, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodPost
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *ResourceConnectionV2
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "ResourceConnectionsV2APIService.DeactivateResourceConnectionV2")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-connections/api/v2/connections/{connectionId}/lifecycle/deactivate"
	localVarPath = strings.Replace(localVarPath, "{"+"connectionId"+"}", url.PathEscape(parameterToString(r.connectionId, "")), -1)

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

type ApiDeleteResourceConnectionV2Request struct {
	ctx          context.Context
	ApiService   ResourceConnectionsV2API
	connectionId string
	retryCount   int32
}

func (r ApiDeleteResourceConnectionV2Request) Execute() (*APIResponse, error) {
	return r.ApiService.DeleteResourceConnectionV2Execute(r)
}

/*
DeleteResourceConnectionV2 Delete a resource connection

Deletes a resource connection.

You can only delete an `INACTIVE` connection. Deleting an `ACTIVE` connection returns a `409` error. [Deactivate the connection](#tag/ResourceConnectionsV2/operation/deactivateResourceConnectionV2) first.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param connectionId ID of the resource connection
	@return ApiDeleteResourceConnectionV2Request
*/
func (a *ResourceConnectionsV2APIService) DeleteResourceConnectionV2(ctx context.Context, connectionId string) ApiDeleteResourceConnectionV2Request {
	return ApiDeleteResourceConnectionV2Request{
		ApiService:   a,
		ctx:          ctx,
		connectionId: connectionId,
		retryCount:   0,
	}
}

// Execute executes the request
func (a *ResourceConnectionsV2APIService) DeleteResourceConnectionV2Execute(r ApiDeleteResourceConnectionV2Request) (*APIResponse, error) {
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
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "ResourceConnectionsV2APIService.DeleteResourceConnectionV2")
	if err != nil {
		return nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-connections/api/v2/connections/{connectionId}"
	localVarPath = strings.Replace(localVarPath, "{"+"connectionId"+"}", url.PathEscape(parameterToString(r.connectionId, "")), -1)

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
		if localVarHTTPResponse.StatusCode == 409 {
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

type ApiGetResourceConnectionV2Request struct {
	ctx          context.Context
	ApiService   ResourceConnectionsV2API
	connectionId string
	links        *string
	retryCount   int32
}

// Specifies the links to include in the &#x60;_links&#x60; object of each nested object in the response (&#x60;resource&#x60;, &#x60;resource.appInstance&#x60;, and &#x60;authorizationServer&#x60;). &#x60;ALL&#x60; includes all available links. &#x60;web&#x60; includes &#x60;_links.web&#x60;, the absolute URL of the object&#39;s page in the Admin Console or in Okta Privileged Access. Separate values with commas. Values are case-sensitive.  When omitted, the response has no per-object &#x60;_links&#x60;. The &#x60;_links.self&#x60; and &#x60;_links.next&#x60; of a list are always returned.
func (r ApiGetResourceConnectionV2Request) Links(links string) ApiGetResourceConnectionV2Request {
	r.links = &links
	return r
}

func (r ApiGetResourceConnectionV2Request) Execute() (*ResourceConnectionV2, *APIResponse, error) {
	return r.ApiService.GetResourceConnectionV2Execute(r)
}

/*
GetResourceConnectionV2 Retrieve a resource connection

Retrieves a resource connection by its ID

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param connectionId ID of the resource connection
	@return ApiGetResourceConnectionV2Request
*/
func (a *ResourceConnectionsV2APIService) GetResourceConnectionV2(ctx context.Context, connectionId string) ApiGetResourceConnectionV2Request {
	return ApiGetResourceConnectionV2Request{
		ApiService:   a,
		ctx:          ctx,
		connectionId: connectionId,
		retryCount:   0,
	}
}

// Execute executes the request
//
//	@return ResourceConnectionV2
func (a *ResourceConnectionsV2APIService) GetResourceConnectionV2Execute(r ApiGetResourceConnectionV2Request) (*ResourceConnectionV2, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodGet
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *ResourceConnectionV2
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "ResourceConnectionsV2APIService.GetResourceConnectionV2")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-connections/api/v2/connections/{connectionId}"
	localVarPath = strings.Replace(localVarPath, "{"+"connectionId"+"}", url.PathEscape(parameterToString(r.connectionId, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}

	if r.links != nil {
		localVarQueryParams.Add("links", parameterToString(*r.links, ""))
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

type ApiListPotentialConnectionsV2Request struct {
	ctx        context.Context
	ApiService ResourceConnectionsV2API
	after      *string
	limit      *int32
	search     *string
	match      *string
	retryCount int32
}

// The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the &#x60;Link&#x60; response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header).
func (r ApiListPotentialConnectionsV2Request) After(after string) ApiListPotentialConnectionsV2Request {
	r.after = &after
	return r
}

// A limit on the number of objects to return
func (r ApiListPotentialConnectionsV2Request) Limit(limit int32) ApiListPotentialConnectionsV2Request {
	r.limit = &limit
	return r
}

// Searches for potential connections with a [filter](/#filter) expression. The expression supports the &#x60;eq&#x60; operator and the &#x60;and&#x60; composition with the following properties, unless noted: * &#x60;actor.wlpId&#x60;: forward query. If &#x60;actor.wlpId&#x60; doesn&#39;t match a known workload principal, the request returns a &#x60;400&#x60; error. * &#x60;resource.orn&#x60;: reverse query. Returns one row per (&#x60;actor&#x60;, &#x60;protocol&#x60;) pair. If &#x60;resource.orn&#x60; doesn&#39;t match a known resource, the request returns a &#x60;400&#x60; error. * &#x60;resource.appInstance.orn&#x60;: candidates for the resources of an app instance. Only &#x60;API_SERVER&#x60; and &#x60;SERVICE_ACCOUNT&#x60; resources have an app instance, so rows of other resource types never match. Use &#x60;resource.resourceType&#x60; or &#x60;actor.wlpId&#x60; to narrow the results. * &#x60;resource.resourceType&#x60; * &#x60;protocol.protocolType&#x60; * &#x60;resource&#x60;: supports only &#x60;resource pr&#x60; and &#x60;not (resource pr)&#x60;. Custom authorization server candidates have no &#x60;resource&#x60;. To list them, use &#x60;not (resource pr)&#x60; with &#x60;protocol.protocolType eq \&quot;IDENTITY_ASSERTION\&quot;&#x60;. Other uses of &#x60;not&#x60; return a &#x60;400&#x60; error.  These expressions return a &#x60;400&#x60; error: * A property that&#39;s used more than once * A blank or non-string value * The &#x60;or&#x60; operator * &#x60;resource.appInstance.orn&#x60; with &#x60;resource.orn&#x60;, or a &#x60;resource.appInstance.orn&#x60; value that isn&#39;t an app instance ORN * &#x60;resource.resourceType&#x60; that differs from the type of the &#x60;resource.orn&#x60; value * &#x60;not (resource pr)&#x60; with &#x60;resource.orn&#x60;, &#x60;resource.resourceType&#x60;, or &#x60;resource.appInstance.orn&#x60;  &gt; **Note:** Query parameter percent encoding is required. See [Special characters](https://developer.okta.com/docs/api/#special-characters).
func (r ApiListPotentialConnectionsV2Request) Search(search string) ApiListPotentialConnectionsV2Request {
	r.search = &search
	return r
}

// A case-insensitive substring for fuzzy-match that&#39;s prefix-friendly. Use &#x60;match&#x60; with forward queries (&#x60;actor.wlpId eq&#x60;). It doesn&#39;t apply to reverse queries (&#x60;resource.orn eq&#x60;).
func (r ApiListPotentialConnectionsV2Request) Match(match string) ApiListPotentialConnectionsV2Request {
	r.match = &match
	return r
}

func (r ApiListPotentialConnectionsV2Request) Execute() (*PotentialConnectionListV2, *APIResponse, error) {
	return r.ApiService.ListPotentialConnectionsV2Execute(r)
}

/*
ListPotentialConnectionsV2 List all potential connections

Lists candidate resource connections, one row per (`resource`, `protocol`) pair. Rows use the same property names as the [create request](#tag/ResourceConnectionsV2/operation/createResourceConnectionV2), but a row isn't a complete create request. Combine it with the value that you queried by.

Use `search` to narrow the candidates:
* Forward (`actor.wlpId eq`): the resources that an actor can connect to. Rows include `resource` but not `actor`. Add `actor.wlpId` to create a connection.
* Reverse (`resource.orn eq`): the actors that can connect to a resource. Rows include `actor` but not `resource`. Add `resource` to create a connection.
  - A row is listed only when the resource is set up for that protocol.
  - An unknown resource ORN returns a `400` error.

* App instance (`resource.appInstance.orn eq`): candidates for the API servers and service accounts of an app instance. Rows include `resource`, and include `actor` unless the query also has `actor.wlpId`.
* Type (`protocol.protocolType eq`, `resource.resourceType eq`): candidates of a specific connection type.
* Custom authorization server (`protocol.protocolType eq "IDENTITY_ASSERTION" and not (resource pr)`): candidates that have no `resource`.

Use `match` to apply fuzzy-matching on forward query results.

When `search` is omitted, all candidates in the org are returned.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@return ApiListPotentialConnectionsV2Request
*/
func (a *ResourceConnectionsV2APIService) ListPotentialConnectionsV2(ctx context.Context) ApiListPotentialConnectionsV2Request {
	return ApiListPotentialConnectionsV2Request{
		ApiService: a,
		ctx:        ctx,
		retryCount: 0,
	}
}

// Execute executes the request
//
//	@return PotentialConnectionListV2
func (a *ResourceConnectionsV2APIService) ListPotentialConnectionsV2Execute(r ApiListPotentialConnectionsV2Request) (*PotentialConnectionListV2, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodGet
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *PotentialConnectionListV2
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "ResourceConnectionsV2APIService.ListPotentialConnectionsV2")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-connections/api/v2/potential-connections"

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
	if r.match != nil {
		localVarQueryParams.Add("match", parameterToString(*r.match, ""))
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

type ApiListResourceConnectionsV2Request struct {
	ctx        context.Context
	ApiService ResourceConnectionsV2API
	after      *string
	limit      *int32
	search     *string
	links      *string
	retryCount int32
}

// The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the &#x60;Link&#x60; response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header).
func (r ApiListResourceConnectionsV2Request) After(after string) ApiListResourceConnectionsV2Request {
	r.after = &after
	return r
}

// A limit on the number of objects to return
func (r ApiListResourceConnectionsV2Request) Limit(limit int32) ApiListResourceConnectionsV2Request {
	r.limit = &limit
	return r
}

// Searches for resource connections with a [filter](/#filter) expression. The expression supports the &#x60;eq&#x60; operator and the &#x60;and&#x60; composition with the following properties, unless noted: * &#x60;actor.wlpId&#x60;: connections of an actor * &#x60;resource.orn&#x60;: connections to a resource * &#x60;resource.appInstance.orn&#x60;: connections to the resources of an app instance. Only &#x60;API_SERVER&#x60; and &#x60;SERVICE_ACCOUNT&#x60; resources have an app instance, so connections to other resource types never match. Use &#x60;resource.resourceType&#x60; to narrow the results. * &#x60;authorizationServer.orn&#x60;: connections that redeem the identity assertion at an authorization server. Only &#x60;IDENTITY_ASSERTION&#x60; connections have an &#x60;authorizationServer&#x60;, so &#x60;STS&#x60; connections never match. The value is an Okta custom authorization server ORN or an external authorization server ORN, as returned in &#x60;authorizationServer.orn&#x60;. * &#x60;resourceIdentifier&#x60;: connections to an audience (exact match). Use it to find custom authorization server connections, which have no &#x60;resource.orn&#x60;. * &#x60;resource.resourceType&#x60; * &#x60;protocol.protocolType&#x60; * &#x60;status&#x60; * &#x60;resource&#x60;: supports only &#x60;resource pr&#x60; and &#x60;not (resource pr)&#x60;. Custom authorization server connections have no &#x60;resource&#x60;. To list them, use &#x60;not (resource pr)&#x60; with &#x60;protocol.protocolType eq \&quot;IDENTITY_ASSERTION\&quot;&#x60;. Other uses of &#x60;not&#x60; return a &#x60;400&#x60; error.  These expressions return a &#x60;400&#x60; error: * A property that&#39;s used more than once * A blank or non-string value * The &#x60;or&#x60; operator * &#x60;resource.appInstance.orn&#x60; with &#x60;resource.orn&#x60;, or a &#x60;resource.appInstance.orn&#x60; value that isn&#39;t an app instance ORN * &#x60;resource.resourceType&#x60; that differs from the type of the &#x60;resource.orn&#x60; value * &#x60;not (resource pr)&#x60; with &#x60;resource.orn&#x60;, &#x60;resource.resourceType&#x60;, or &#x60;resource.appInstance.orn&#x60;  When omitted, all resource connections in the org are returned.  &gt; **Note:** Query parameter percent encoding is required. See [Special characters](https://developer.okta.com/docs/api/#special-characters).
func (r ApiListResourceConnectionsV2Request) Search(search string) ApiListResourceConnectionsV2Request {
	r.search = &search
	return r
}

// Specifies the links to include in the &#x60;_links&#x60; object of each nested object in the response (&#x60;resource&#x60;, &#x60;resource.appInstance&#x60;, and &#x60;authorizationServer&#x60;). &#x60;ALL&#x60; includes all available links. &#x60;web&#x60; includes &#x60;_links.web&#x60;, the absolute URL of the object&#39;s page in the Admin Console or in Okta Privileged Access. Separate values with commas. Values are case-sensitive.  When omitted, the response has no per-object &#x60;_links&#x60;. The &#x60;_links.self&#x60; and &#x60;_links.next&#x60; of a list are always returned.
func (r ApiListResourceConnectionsV2Request) Links(links string) ApiListResourceConnectionsV2Request {
	r.links = &links
	return r
}

func (r ApiListResourceConnectionsV2Request) Execute() (*ResourceConnectionListV2, *APIResponse, error) {
	return r.ApiService.ListResourceConnectionsV2Execute(r)
}

/*
ListResourceConnectionsV2 List all resource connections

Lists all resource connections in your org. Use `search` to list the connections of a specific actor (`actor.wlpId`), the connections to a specific resource (`resource.orn`), the connections to the resources of an app instance (`resource.appInstance.orn`), the connections that redeem at an authorization server (`authorizationServer.orn`), or the connections to an audience (`resourceIdentifier`).

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@return ApiListResourceConnectionsV2Request
*/
func (a *ResourceConnectionsV2APIService) ListResourceConnectionsV2(ctx context.Context) ApiListResourceConnectionsV2Request {
	return ApiListResourceConnectionsV2Request{
		ApiService: a,
		ctx:        ctx,
		retryCount: 0,
	}
}

// Execute executes the request
//
//	@return ResourceConnectionListV2
func (a *ResourceConnectionsV2APIService) ListResourceConnectionsV2Execute(r ApiListResourceConnectionsV2Request) (*ResourceConnectionListV2, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodGet
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *ResourceConnectionListV2
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "ResourceConnectionsV2APIService.ListResourceConnectionsV2")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-connections/api/v2/connections"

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
	if r.links != nil {
		localVarQueryParams.Add("links", parameterToString(*r.links, ""))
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

type ApiUpdateResourceConnectionV2Request struct {
	ctx          context.Context
	ApiService   ResourceConnectionsV2API
	connectionId string
	body         *ResourceConnectionPatchV2
	retryCount   int32
}

func (r ApiUpdateResourceConnectionV2Request) Body(body ResourceConnectionPatchV2) ApiUpdateResourceConnectionV2Request {
	r.body = &body
	return r
}

func (r ApiUpdateResourceConnectionV2Request) Execute() (*ResourceConnectionV2, *APIResponse, error) {
	return r.ApiService.UpdateResourceConnectionV2Execute(r)
}

/*
UpdateResourceConnectionV2 Update a resource connection

Updates a resource connection with a [JSON merge patch](https://www.rfc-editor.org/rfc/rfc7396). Omitted properties are left unchanged, and nested objects are merged recursively.

Only `resourceIdentifier`, `protocol.scopeCondition`, and `protocol.scopes` can be updated:
* `protocol.scopeCondition` and `protocol.scopes` apply only to `IDENTITY_ASSERTION` connections and must be sent together. Sending either for an `STS` connection returns a `400` error.
* `resourceIdentifier` applies to `API_SERVER`, `MCP_SERVER` with `STS`, `SERVICE_ACCOUNT`, and `VAULT_SECRET`. For `SERVICE_ACCOUNT` and `VAULT_SECRET`, `null` resets it to `resource.orn`. It's read-only for custom authorization server connections. Sending it, including `null`, returns a `400` error.

Changing `actor`, `resource`, `protocol.protocolType`, or `protocol.clientIdAtResource` returns a `400` error. To change these, create a new connection.

If the actor is an `MCP_SERVER` that isn't `ACTIVE`, the request returns a `404` error.

The response includes all `_links`.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param connectionId ID of the resource connection
	@return ApiUpdateResourceConnectionV2Request
*/
func (a *ResourceConnectionsV2APIService) UpdateResourceConnectionV2(ctx context.Context, connectionId string) ApiUpdateResourceConnectionV2Request {
	return ApiUpdateResourceConnectionV2Request{
		ApiService:   a,
		ctx:          ctx,
		connectionId: connectionId,
		retryCount:   0,
	}
}

// Execute executes the request
//
//	@return ResourceConnectionV2
func (a *ResourceConnectionsV2APIService) UpdateResourceConnectionV2Execute(r ApiUpdateResourceConnectionV2Request) (*ResourceConnectionV2, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodPatch
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *ResourceConnectionV2
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "ResourceConnectionsV2APIService.UpdateResourceConnectionV2")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-connections/api/v2/connections/{connectionId}"
	localVarPath = strings.Replace(localVarPath, "{"+"connectionId"+"}", url.PathEscape(parameterToString(r.connectionId, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}
	if r.body == nil {
		return localVarReturnValue, nil, reportError("body is required and must be specified")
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
	localVarPostBody = r.body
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
