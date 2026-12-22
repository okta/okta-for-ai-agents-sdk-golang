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

type MCPServerRegistrationV2API interface {

	/*
	   ActivateMCPServerV2 Activate an MCP server

	   Activates a third-party Model Context Protocol (MCP) server, transitioning it from the `INACTIVE` status to the `ACTIVE` status.
	   The MCP server must be in the `INACTIVE` status to be activated.

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @param mcpServerId ID of an MCP server
	   @return ApiActivateMCPServerV2Request

	*/
	ActivateMCPServerV2(ctx context.Context, mcpServerId string) ApiActivateMCPServerV2Request

	// ActivateMCPServerV2Execute executes the request
	//  @return MCPServerV2
	ActivateMCPServerV2Execute(r ApiActivateMCPServerV2Request) (*MCPServerV2, *APIResponse, error)

	/*
	   AddMCPServerAuthorizationServerV2 Add an authorization server to an MCP server

	   Adds an existing Okta custom or external authorization server to a third-party Model Context Protocol (MCP) server by its `orn`.
	   An MCP server can have multiple authorization servers, including a mix of discovered and linked
	   ones.

	   Use `protocolConfigurations` to choose which protocols are enabled for this authorization server on this MCP server:
	   * If you omit `protocolConfigurations`, or a protocol in it, Okta uses a default that depends on the authorization server type.
	   * Some authorization servers support only some protocols (see `metadata.protocolSupported`). Enabling a protocol that the authorization server doesn't support returns a `400` error.
	   * At least one protocol must be enabled. Otherwise, the request returns a `400` error.
	   * `identityAssertion.tenantId` is only accepted for an external authorization server. Otherwise, the request returns a `400` error.

	   You can't add the org authorization server (`OKTA_ORG`) by its ORN, and you can't add an authorization
	   server to the Okta MCP Server. Okta links the org authorization server when you register the Okta MCP
	   Server from its OIN catalog entry, and it's the server's only authorization server. Both requests
	   return a `400` error.

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @param mcpServerId ID of an MCP server
	   @return ApiAddMCPServerAuthorizationServerV2Request

	*/
	AddMCPServerAuthorizationServerV2(ctx context.Context, mcpServerId string) ApiAddMCPServerAuthorizationServerV2Request

	// AddMCPServerAuthorizationServerV2Execute executes the request
	//  @return MCPServerAuthorizationServerLinkV2
	AddMCPServerAuthorizationServerV2Execute(r ApiAddMCPServerAuthorizationServerV2Request) (*MCPServerAuthorizationServerLinkV2, *APIResponse, error)

	/*
	   DeactivateMCPServerV2 Deactivate an MCP server

	   Deactivates a third-party Model Context Protocol (MCP) server, transitioning it from the `ACTIVE` status to the `INACTIVE` status.
	   The MCP server must be in the `ACTIVE` status to be deactivated.

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @param mcpServerId ID of an MCP server
	   @return ApiDeactivateMCPServerV2Request

	*/
	DeactivateMCPServerV2(ctx context.Context, mcpServerId string) ApiDeactivateMCPServerV2Request

	// DeactivateMCPServerV2Execute executes the request
	//  @return MCPServerV2
	DeactivateMCPServerV2Execute(r ApiDeactivateMCPServerV2Request) (*MCPServerV2, *APIResponse, error)

	/*
	   DeleteMCPServerV2 Delete an MCP server

	   Deletes a registered third-party Model Context Protocol (MCP) server. The MCP server can't be in the `ACTIVE` status to be deleted.

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @param mcpServerId ID of an MCP server
	   @return ApiDeleteMCPServerV2Request

	*/
	DeleteMCPServerV2(ctx context.Context, mcpServerId string) ApiDeleteMCPServerV2Request

	// DeleteMCPServerV2Execute executes the request
	DeleteMCPServerV2Execute(r ApiDeleteMCPServerV2Request) (*APIResponse, error)

	/*
	   GetMCPServerAuthorizationServerV2 Retrieve an authorization server link for an MCP server

	   Retrieves the link between a third-party Model Context Protocol (MCP) server and an authorization server, by the authorization server's ID

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @param mcpServerId ID of an MCP server
	   @param authorizationServerId ID of an authorization server
	   @return ApiGetMCPServerAuthorizationServerV2Request

	*/
	GetMCPServerAuthorizationServerV2(ctx context.Context, mcpServerId string, authorizationServerId string) ApiGetMCPServerAuthorizationServerV2Request

	// GetMCPServerAuthorizationServerV2Execute executes the request
	//  @return MCPServerAuthorizationServerLinkV2
	GetMCPServerAuthorizationServerV2Execute(r ApiGetMCPServerAuthorizationServerV2Request) (*MCPServerAuthorizationServerLinkV2, *APIResponse, error)

	/*
	   GetMCPServerDiscoveryV2 Retrieve the discovery metadata for a discovered MCP server toolset

	   Retrieves the discovery metadata for a third-party Model Context Protocol (MCP) server

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @param mcpServerId ID of an MCP server
	   @param discoveryId The ID of the MCP server discovery
	   @return ApiGetMCPServerDiscoveryV2Request

	*/
	GetMCPServerDiscoveryV2(ctx context.Context, mcpServerId string, discoveryId string) ApiGetMCPServerDiscoveryV2Request

	// GetMCPServerDiscoveryV2Execute executes the request
	//  @return MCPServerToolDiscoveryV2
	GetMCPServerDiscoveryV2Execute(r ApiGetMCPServerDiscoveryV2Request) (*MCPServerToolDiscoveryV2, *APIResponse, error)

	/*
	   GetMCPServerToolV2 Retrieve an MCP server tool

	   Retrieves a specific tool discovered from a third-party Model Context Protocol (MCP) server

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @param mcpServerId ID of an MCP server
	   @param toolId The ID of the MCP server tool
	   @return ApiGetMCPServerToolV2Request

	*/
	GetMCPServerToolV2(ctx context.Context, mcpServerId string, toolId string) ApiGetMCPServerToolV2Request

	// GetMCPServerToolV2Execute executes the request
	//  @return MCPServerDiscoveredToolV2
	GetMCPServerToolV2Execute(r ApiGetMCPServerToolV2Request) (*MCPServerDiscoveredToolV2, *APIResponse, error)

	/*
	   GetMCPServerV2 Retrieve an MCP server

	   Retrieves a third-party Model Context Protocol (MCP) server by ID

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @param mcpServerId ID of an MCP server
	   @return ApiGetMCPServerV2Request

	*/
	GetMCPServerV2(ctx context.Context, mcpServerId string) ApiGetMCPServerV2Request

	// GetMCPServerV2Execute executes the request
	//  @return MCPServerV2
	GetMCPServerV2Execute(r ApiGetMCPServerV2Request) (*MCPServerV2, *APIResponse, error)

	/*
	   ListMCPServerAuthorizationServersV2 List all authorization server links for an MCP server

	   Lists the authorization servers linked to a third-party Model Context Protocol (MCP) server. Each
	   item is a link: the linked authorization server is embedded in `authorizationServer`, and the
	   top-level `created` and `lastUpdated` describe the link. See the embedded authorization server's
	   `type` property for how its metadata is sourced.

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @param mcpServerId ID of an MCP server
	   @return ApiListMCPServerAuthorizationServersV2Request

	*/
	ListMCPServerAuthorizationServersV2(ctx context.Context, mcpServerId string) ApiListMCPServerAuthorizationServersV2Request

	// ListMCPServerAuthorizationServersV2Execute executes the request
	//  @return MCPServerAuthorizationServerLinkListV2
	ListMCPServerAuthorizationServersV2Execute(r ApiListMCPServerAuthorizationServersV2Request) (*MCPServerAuthorizationServerLinkListV2, *APIResponse, error)

	/*
	   ListMCPServerDiscoveriesV2 List the discovery metadata for all of the discovered MCP server toolsets

	   Lists the discovery metadata for a third-party Model Context Protocol (MCP) server. Each entry corresponds to a unique credential used to discover tools.

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @param mcpServerId ID of an MCP server
	   @return ApiListMCPServerDiscoveriesV2Request

	*/
	ListMCPServerDiscoveriesV2(ctx context.Context, mcpServerId string) ApiListMCPServerDiscoveriesV2Request

	// ListMCPServerDiscoveriesV2Execute executes the request
	//  @return MCPServerToolDiscoveryListV2
	ListMCPServerDiscoveriesV2Execute(r ApiListMCPServerDiscoveriesV2Request) (*MCPServerToolDiscoveryListV2, *APIResponse, error)

	/*
	   ListMCPServerToolsV2 List all MCP server tools

	   Lists all tools discovered from a third-party Model Context Protocol (MCP) server

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @param mcpServerId ID of an MCP server
	   @return ApiListMCPServerToolsV2Request

	*/
	ListMCPServerToolsV2(ctx context.Context, mcpServerId string) ApiListMCPServerToolsV2Request

	// ListMCPServerToolsV2Execute executes the request
	//  @return MCPServerDiscoveredToolsListV2
	ListMCPServerToolsV2Execute(r ApiListMCPServerToolsV2Request) (*MCPServerDiscoveredToolsListV2, *APIResponse, error)

	/*
	   ListMCPServersV2 List all MCP servers

	   Lists all registered third-party Model Context Protocol (MCP) servers

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @return ApiListMCPServersV2Request

	*/
	ListMCPServersV2(ctx context.Context) ApiListMCPServersV2Request

	// ListMCPServersV2Execute executes the request
	//  @return ListMCPServersV2200Response
	ListMCPServersV2Execute(r ApiListMCPServersV2Request) (*ListMCPServersV2200Response, *APIResponse, error)

	/*
	   RegisterMCPServerV2 Register an MCP server

	   Registers a third-party Model Context Protocol (MCP) server. Supply `resourceUrl` to register
	   an MCP server that you configure yourself, or use the `OIN` registration type to register one
	   from an Okta Integration Network (OIN) catalog entry.

	   `MANUAL` and `OIN` registrations complete synchronously and return `201`. `DISCOVERABLE` registrations detect the metadata asynchronously and return `202` with a `Location` header that references an [operation](/secures-ai/openapi/secures-ai-resource-servers/tags/resourceserveroperationsv2) to poll for completion.

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @return ApiRegisterMCPServerV2Request

	*/
	RegisterMCPServerV2(ctx context.Context) ApiRegisterMCPServerV2Request

	// RegisterMCPServerV2Execute executes the request
	//  @return MCPServerV2
	RegisterMCPServerV2Execute(r ApiRegisterMCPServerV2Request) (*MCPServerV2, *APIResponse, error)

	/*
	   RemoveMCPServerAuthorizationServerV2 Remove an authorization server from an MCP server

	   Removes an authorization server from a third-party Model Context Protocol (MCP) server.
	   The authorization server itself isn't deleted.

	   You can't remove the org authorization server (`OKTA_ORG`) from the Okta MCP Server. The request
	   returns a `400` error.

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @param mcpServerId ID of an MCP server
	   @param authorizationServerId ID of an authorization server
	   @return ApiRemoveMCPServerAuthorizationServerV2Request

	*/
	RemoveMCPServerAuthorizationServerV2(ctx context.Context, mcpServerId string, authorizationServerId string) ApiRemoveMCPServerAuthorizationServerV2Request

	// RemoveMCPServerAuthorizationServerV2Execute executes the request
	RemoveMCPServerAuthorizationServerV2Execute(r ApiRemoveMCPServerAuthorizationServerV2Request) (*APIResponse, error)

	/*
	   StartMCPServerDiscoveryV2 Start the MCP server discovery

	   Starts discovery for a third-party Model Context Protocol (MCP) server. Okta connects to the MCP server as an MCP client and discovers the capabilities available on the server.

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @param mcpServerId ID of an MCP server
	   @return ApiStartMCPServerDiscoveryV2Request

	*/
	StartMCPServerDiscoveryV2(ctx context.Context, mcpServerId string) ApiStartMCPServerDiscoveryV2Request

	// StartMCPServerDiscoveryV2Execute executes the request
	StartMCPServerDiscoveryV2Execute(r ApiStartMCPServerDiscoveryV2Request) (*APIResponse, error)

	/*
	   UpdateMCPServerAuthorizationServerV2 Update an authorization server link for an MCP server

	   Updates the `protocolConfigurations` of the link between a third-party Model Context Protocol (MCP) server and an authorization server.
	   The authorization server itself isn't changed. To change the authorization server, use the [External Authorization Servers API](/secures-ai/openapi/secures-ai-resource-servers/tags/externalauthorizationserver).

	   This is a JSON Merge Patch:
	   * Omitted properties are unchanged. For example, you can change `identityAssertion.tenantId` without sending `identityAssertion.enabled`.
	   * Set `identityAssertion.tenantId` to `null` to clear it.
	   * Some authorization servers support only some protocols (see `metadata.protocolSupported`). Enabling a protocol that the authorization server doesn't support returns a `400` error.
	   * At least one protocol must remain enabled. Otherwise, the request returns a `400` error.
	   * `identityAssertion.tenantId` is only accepted for an external authorization server. Otherwise, the request returns a `400` error.
	   * Disabling a protocol that an active resource connection uses through this authorization server on this MCP server returns a `409` error.

	   A request that changes nothing returns `200` with the unchanged link.

	   You can't update the link to the org authorization server (`OKTA_ORG`) of the Okta MCP Server. Okta
	   turns on both `sts` and `identityAssertion` for it, and the request returns a `400` error.

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @param mcpServerId ID of an MCP server
	   @param authorizationServerId ID of an authorization server
	   @return ApiUpdateMCPServerAuthorizationServerV2Request

	*/
	UpdateMCPServerAuthorizationServerV2(ctx context.Context, mcpServerId string, authorizationServerId string) ApiUpdateMCPServerAuthorizationServerV2Request

	// UpdateMCPServerAuthorizationServerV2Execute executes the request
	//  @return MCPServerAuthorizationServerLinkV2
	UpdateMCPServerAuthorizationServerV2Execute(r ApiUpdateMCPServerAuthorizationServerV2Request) (*MCPServerAuthorizationServerLinkV2, *APIResponse, error)

	/*
	   UpdateMCPServerV2 Update an MCP server

	   Updates a third-party Model Context Protocol (MCP) server. Use this request to perform partial updates on MCP server properties.

	   If the request changes `resourceUrl`, Okta detects the metadata again asynchronously and returns `202` with a `Location` header that references an [operation](/secures-ai/openapi/secures-ai-resource-servers/tags/resourceserveroperationsv2) to poll for completion. Otherwise, the update is synchronous and returns `200`, or `204` if the request body is empty.

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @param mcpServerId ID of an MCP server
	   @return ApiUpdateMCPServerV2Request

	*/
	UpdateMCPServerV2(ctx context.Context, mcpServerId string) ApiUpdateMCPServerV2Request

	// UpdateMCPServerV2Execute executes the request
	//  @return MCPServerV2
	UpdateMCPServerV2Execute(r ApiUpdateMCPServerV2Request) (*MCPServerV2, *APIResponse, error)
}

// MCPServerRegistrationV2APIService MCPServerRegistrationV2API service
type MCPServerRegistrationV2APIService service

type ApiActivateMCPServerV2Request struct {
	ctx         context.Context
	ApiService  MCPServerRegistrationV2API
	mcpServerId string
	retryCount  int32
}

func (r ApiActivateMCPServerV2Request) Execute() (*MCPServerV2, *APIResponse, error) {
	return r.ApiService.ActivateMCPServerV2Execute(r)
}

/*
ActivateMCPServerV2 Activate an MCP server

Activates a third-party Model Context Protocol (MCP) server, transitioning it from the `INACTIVE` status to the `ACTIVE` status.
The MCP server must be in the `INACTIVE` status to be activated.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param mcpServerId ID of an MCP server
	@return ApiActivateMCPServerV2Request
*/
func (a *MCPServerRegistrationV2APIService) ActivateMCPServerV2(ctx context.Context, mcpServerId string) ApiActivateMCPServerV2Request {
	return ApiActivateMCPServerV2Request{
		ApiService:  a,
		ctx:         ctx,
		mcpServerId: mcpServerId,
		retryCount:  0,
	}
}

// Execute executes the request
//
//	@return MCPServerV2
func (a *MCPServerRegistrationV2APIService) ActivateMCPServerV2Execute(r ApiActivateMCPServerV2Request) (*MCPServerV2, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodPost
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *MCPServerV2
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "MCPServerRegistrationV2APIService.ActivateMCPServerV2")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-servers/api/v2/mcp-servers/{mcpServerId}/lifecycle/activate"
	localVarPath = strings.Replace(localVarPath, "{"+"mcpServerId"+"}", url.PathEscape(parameterToString(r.mcpServerId, "")), -1)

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

type ApiAddMCPServerAuthorizationServerV2Request struct {
	ctx         context.Context
	ApiService  MCPServerRegistrationV2API
	mcpServerId string
	body        *LinkMCPServerAuthorizationServerRequestV2
	retryCount  int32
}

func (r ApiAddMCPServerAuthorizationServerV2Request) Body(body LinkMCPServerAuthorizationServerRequestV2) ApiAddMCPServerAuthorizationServerV2Request {
	r.body = &body
	return r
}

func (r ApiAddMCPServerAuthorizationServerV2Request) Execute() (*MCPServerAuthorizationServerLinkV2, *APIResponse, error) {
	return r.ApiService.AddMCPServerAuthorizationServerV2Execute(r)
}

/*
AddMCPServerAuthorizationServerV2 Add an authorization server to an MCP server

Adds an existing Okta custom or external authorization server to a third-party Model Context Protocol (MCP) server by its `orn`.
An MCP server can have multiple authorization servers, including a mix of discovered and linked
ones.

Use `protocolConfigurations` to choose which protocols are enabled for this authorization server on this MCP server:
* If you omit `protocolConfigurations`, or a protocol in it, Okta uses a default that depends on the authorization server type.
* Some authorization servers support only some protocols (see `metadata.protocolSupported`). Enabling a protocol that the authorization server doesn't support returns a `400` error.
* At least one protocol must be enabled. Otherwise, the request returns a `400` error.
* `identityAssertion.tenantId` is only accepted for an external authorization server. Otherwise, the request returns a `400` error.

You can't add the org authorization server (`OKTA_ORG`) by its ORN, and you can't add an authorization
server to the Okta MCP Server. Okta links the org authorization server when you register the Okta MCP
Server from its OIN catalog entry, and it's the server's only authorization server. Both requests
return a `400` error.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param mcpServerId ID of an MCP server
	@return ApiAddMCPServerAuthorizationServerV2Request
*/
func (a *MCPServerRegistrationV2APIService) AddMCPServerAuthorizationServerV2(ctx context.Context, mcpServerId string) ApiAddMCPServerAuthorizationServerV2Request {
	return ApiAddMCPServerAuthorizationServerV2Request{
		ApiService:  a,
		ctx:         ctx,
		mcpServerId: mcpServerId,
		retryCount:  0,
	}
}

// Execute executes the request
//
//	@return MCPServerAuthorizationServerLinkV2
func (a *MCPServerRegistrationV2APIService) AddMCPServerAuthorizationServerV2Execute(r ApiAddMCPServerAuthorizationServerV2Request) (*MCPServerAuthorizationServerLinkV2, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodPost
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *MCPServerAuthorizationServerLinkV2
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "MCPServerRegistrationV2APIService.AddMCPServerAuthorizationServerV2")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-servers/api/v2/mcp-servers/{mcpServerId}/authorization-servers"
	localVarPath = strings.Replace(localVarPath, "{"+"mcpServerId"+"}", url.PathEscape(parameterToString(r.mcpServerId, "")), -1)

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

type ApiDeactivateMCPServerV2Request struct {
	ctx         context.Context
	ApiService  MCPServerRegistrationV2API
	mcpServerId string
	retryCount  int32
}

func (r ApiDeactivateMCPServerV2Request) Execute() (*MCPServerV2, *APIResponse, error) {
	return r.ApiService.DeactivateMCPServerV2Execute(r)
}

/*
DeactivateMCPServerV2 Deactivate an MCP server

Deactivates a third-party Model Context Protocol (MCP) server, transitioning it from the `ACTIVE` status to the `INACTIVE` status.
The MCP server must be in the `ACTIVE` status to be deactivated.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param mcpServerId ID of an MCP server
	@return ApiDeactivateMCPServerV2Request
*/
func (a *MCPServerRegistrationV2APIService) DeactivateMCPServerV2(ctx context.Context, mcpServerId string) ApiDeactivateMCPServerV2Request {
	return ApiDeactivateMCPServerV2Request{
		ApiService:  a,
		ctx:         ctx,
		mcpServerId: mcpServerId,
		retryCount:  0,
	}
}

// Execute executes the request
//
//	@return MCPServerV2
func (a *MCPServerRegistrationV2APIService) DeactivateMCPServerV2Execute(r ApiDeactivateMCPServerV2Request) (*MCPServerV2, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodPost
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *MCPServerV2
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "MCPServerRegistrationV2APIService.DeactivateMCPServerV2")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-servers/api/v2/mcp-servers/{mcpServerId}/lifecycle/deactivate"
	localVarPath = strings.Replace(localVarPath, "{"+"mcpServerId"+"}", url.PathEscape(parameterToString(r.mcpServerId, "")), -1)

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

type ApiDeleteMCPServerV2Request struct {
	ctx         context.Context
	ApiService  MCPServerRegistrationV2API
	mcpServerId string
	retryCount  int32
}

func (r ApiDeleteMCPServerV2Request) Execute() (*APIResponse, error) {
	return r.ApiService.DeleteMCPServerV2Execute(r)
}

/*
DeleteMCPServerV2 Delete an MCP server

Deletes a registered third-party Model Context Protocol (MCP) server. The MCP server can't be in the `ACTIVE` status to be deleted.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param mcpServerId ID of an MCP server
	@return ApiDeleteMCPServerV2Request
*/
func (a *MCPServerRegistrationV2APIService) DeleteMCPServerV2(ctx context.Context, mcpServerId string) ApiDeleteMCPServerV2Request {
	return ApiDeleteMCPServerV2Request{
		ApiService:  a,
		ctx:         ctx,
		mcpServerId: mcpServerId,
		retryCount:  0,
	}
}

// Execute executes the request
func (a *MCPServerRegistrationV2APIService) DeleteMCPServerV2Execute(r ApiDeleteMCPServerV2Request) (*APIResponse, error) {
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
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "MCPServerRegistrationV2APIService.DeleteMCPServerV2")
	if err != nil {
		return nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-servers/api/v2/mcp-servers/{mcpServerId}"
	localVarPath = strings.Replace(localVarPath, "{"+"mcpServerId"+"}", url.PathEscape(parameterToString(r.mcpServerId, "")), -1)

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
		if localVarHTTPResponse.StatusCode == 400 {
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

type ApiGetMCPServerAuthorizationServerV2Request struct {
	ctx                   context.Context
	ApiService            MCPServerRegistrationV2API
	mcpServerId           string
	authorizationServerId string
	retryCount            int32
}

func (r ApiGetMCPServerAuthorizationServerV2Request) Execute() (*MCPServerAuthorizationServerLinkV2, *APIResponse, error) {
	return r.ApiService.GetMCPServerAuthorizationServerV2Execute(r)
}

/*
GetMCPServerAuthorizationServerV2 Retrieve an authorization server link for an MCP server

Retrieves the link between a third-party Model Context Protocol (MCP) server and an authorization server, by the authorization server's ID

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param mcpServerId ID of an MCP server
	@param authorizationServerId ID of an authorization server
	@return ApiGetMCPServerAuthorizationServerV2Request
*/
func (a *MCPServerRegistrationV2APIService) GetMCPServerAuthorizationServerV2(ctx context.Context, mcpServerId string, authorizationServerId string) ApiGetMCPServerAuthorizationServerV2Request {
	return ApiGetMCPServerAuthorizationServerV2Request{
		ApiService:            a,
		ctx:                   ctx,
		mcpServerId:           mcpServerId,
		authorizationServerId: authorizationServerId,
		retryCount:            0,
	}
}

// Execute executes the request
//
//	@return MCPServerAuthorizationServerLinkV2
func (a *MCPServerRegistrationV2APIService) GetMCPServerAuthorizationServerV2Execute(r ApiGetMCPServerAuthorizationServerV2Request) (*MCPServerAuthorizationServerLinkV2, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodGet
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *MCPServerAuthorizationServerLinkV2
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "MCPServerRegistrationV2APIService.GetMCPServerAuthorizationServerV2")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-servers/api/v2/mcp-servers/{mcpServerId}/authorization-servers/{authorizationServerId}"
	localVarPath = strings.Replace(localVarPath, "{"+"mcpServerId"+"}", url.PathEscape(parameterToString(r.mcpServerId, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"authorizationServerId"+"}", url.PathEscape(parameterToString(r.authorizationServerId, "")), -1)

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

type ApiGetMCPServerDiscoveryV2Request struct {
	ctx         context.Context
	ApiService  MCPServerRegistrationV2API
	mcpServerId string
	discoveryId string
	retryCount  int32
}

func (r ApiGetMCPServerDiscoveryV2Request) Execute() (*MCPServerToolDiscoveryV2, *APIResponse, error) {
	return r.ApiService.GetMCPServerDiscoveryV2Execute(r)
}

/*
GetMCPServerDiscoveryV2 Retrieve the discovery metadata for a discovered MCP server toolset

Retrieves the discovery metadata for a third-party Model Context Protocol (MCP) server

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param mcpServerId ID of an MCP server
	@param discoveryId The ID of the MCP server discovery
	@return ApiGetMCPServerDiscoveryV2Request
*/
func (a *MCPServerRegistrationV2APIService) GetMCPServerDiscoveryV2(ctx context.Context, mcpServerId string, discoveryId string) ApiGetMCPServerDiscoveryV2Request {
	return ApiGetMCPServerDiscoveryV2Request{
		ApiService:  a,
		ctx:         ctx,
		mcpServerId: mcpServerId,
		discoveryId: discoveryId,
		retryCount:  0,
	}
}

// Execute executes the request
//
//	@return MCPServerToolDiscoveryV2
func (a *MCPServerRegistrationV2APIService) GetMCPServerDiscoveryV2Execute(r ApiGetMCPServerDiscoveryV2Request) (*MCPServerToolDiscoveryV2, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodGet
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *MCPServerToolDiscoveryV2
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "MCPServerRegistrationV2APIService.GetMCPServerDiscoveryV2")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-servers/api/v2/mcp-servers/{mcpServerId}/metadata/discovery/{discoveryId}"
	localVarPath = strings.Replace(localVarPath, "{"+"mcpServerId"+"}", url.PathEscape(parameterToString(r.mcpServerId, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"discoveryId"+"}", url.PathEscape(parameterToString(r.discoveryId, "")), -1)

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

type ApiGetMCPServerToolV2Request struct {
	ctx         context.Context
	ApiService  MCPServerRegistrationV2API
	mcpServerId string
	toolId      string
	retryCount  int32
}

func (r ApiGetMCPServerToolV2Request) Execute() (*MCPServerDiscoveredToolV2, *APIResponse, error) {
	return r.ApiService.GetMCPServerToolV2Execute(r)
}

/*
GetMCPServerToolV2 Retrieve an MCP server tool

Retrieves a specific tool discovered from a third-party Model Context Protocol (MCP) server

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param mcpServerId ID of an MCP server
	@param toolId The ID of the MCP server tool
	@return ApiGetMCPServerToolV2Request
*/
func (a *MCPServerRegistrationV2APIService) GetMCPServerToolV2(ctx context.Context, mcpServerId string, toolId string) ApiGetMCPServerToolV2Request {
	return ApiGetMCPServerToolV2Request{
		ApiService:  a,
		ctx:         ctx,
		mcpServerId: mcpServerId,
		toolId:      toolId,
		retryCount:  0,
	}
}

// Execute executes the request
//
//	@return MCPServerDiscoveredToolV2
func (a *MCPServerRegistrationV2APIService) GetMCPServerToolV2Execute(r ApiGetMCPServerToolV2Request) (*MCPServerDiscoveredToolV2, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodGet
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *MCPServerDiscoveredToolV2
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "MCPServerRegistrationV2APIService.GetMCPServerToolV2")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-servers/api/v2/mcp-servers/{mcpServerId}/tools/{toolId}"
	localVarPath = strings.Replace(localVarPath, "{"+"mcpServerId"+"}", url.PathEscape(parameterToString(r.mcpServerId, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"toolId"+"}", url.PathEscape(parameterToString(r.toolId, "")), -1)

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

type ApiGetMCPServerV2Request struct {
	ctx         context.Context
	ApiService  MCPServerRegistrationV2API
	mcpServerId string
	retryCount  int32
}

func (r ApiGetMCPServerV2Request) Execute() (*MCPServerV2, *APIResponse, error) {
	return r.ApiService.GetMCPServerV2Execute(r)
}

/*
GetMCPServerV2 Retrieve an MCP server

Retrieves a third-party Model Context Protocol (MCP) server by ID

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param mcpServerId ID of an MCP server
	@return ApiGetMCPServerV2Request
*/
func (a *MCPServerRegistrationV2APIService) GetMCPServerV2(ctx context.Context, mcpServerId string) ApiGetMCPServerV2Request {
	return ApiGetMCPServerV2Request{
		ApiService:  a,
		ctx:         ctx,
		mcpServerId: mcpServerId,
		retryCount:  0,
	}
}

// Execute executes the request
//
//	@return MCPServerV2
func (a *MCPServerRegistrationV2APIService) GetMCPServerV2Execute(r ApiGetMCPServerV2Request) (*MCPServerV2, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodGet
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *MCPServerV2
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "MCPServerRegistrationV2APIService.GetMCPServerV2")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-servers/api/v2/mcp-servers/{mcpServerId}"
	localVarPath = strings.Replace(localVarPath, "{"+"mcpServerId"+"}", url.PathEscape(parameterToString(r.mcpServerId, "")), -1)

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

type ApiListMCPServerAuthorizationServersV2Request struct {
	ctx         context.Context
	ApiService  MCPServerRegistrationV2API
	mcpServerId string
	after       *string
	limit       *int32
	filter      *string
	retryCount  int32
}

// The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the &#x60;Link&#x60; response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header).
func (r ApiListMCPServerAuthorizationServersV2Request) After(after string) ApiListMCPServerAuthorizationServersV2Request {
	r.after = &after
	return r
}

// A limit on the number of objects to return
func (r ApiListMCPServerAuthorizationServersV2Request) Limit(limit int32) ApiListMCPServerAuthorizationServersV2Request {
	r.limit = &limit
	return r
}

// Filters the results with a filtering expression. This supports the following operators: *  &#x60;eq&#x60; operator for the &#x60;status&#x60; property  &gt; **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters).
func (r ApiListMCPServerAuthorizationServersV2Request) Filter(filter string) ApiListMCPServerAuthorizationServersV2Request {
	r.filter = &filter
	return r
}

func (r ApiListMCPServerAuthorizationServersV2Request) Execute() (*MCPServerAuthorizationServerLinkListV2, *APIResponse, error) {
	return r.ApiService.ListMCPServerAuthorizationServersV2Execute(r)
}

/*
ListMCPServerAuthorizationServersV2 List all authorization server links for an MCP server

Lists the authorization servers linked to a third-party Model Context Protocol (MCP) server. Each
item is a link: the linked authorization server is embedded in `authorizationServer`, and the
top-level `created` and `lastUpdated` describe the link. See the embedded authorization server's
`type` property for how its metadata is sourced.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param mcpServerId ID of an MCP server
	@return ApiListMCPServerAuthorizationServersV2Request
*/
func (a *MCPServerRegistrationV2APIService) ListMCPServerAuthorizationServersV2(ctx context.Context, mcpServerId string) ApiListMCPServerAuthorizationServersV2Request {
	return ApiListMCPServerAuthorizationServersV2Request{
		ApiService:  a,
		ctx:         ctx,
		mcpServerId: mcpServerId,
		retryCount:  0,
	}
}

// Execute executes the request
//
//	@return MCPServerAuthorizationServerLinkListV2
func (a *MCPServerRegistrationV2APIService) ListMCPServerAuthorizationServersV2Execute(r ApiListMCPServerAuthorizationServersV2Request) (*MCPServerAuthorizationServerLinkListV2, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodGet
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *MCPServerAuthorizationServerLinkListV2
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "MCPServerRegistrationV2APIService.ListMCPServerAuthorizationServersV2")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-servers/api/v2/mcp-servers/{mcpServerId}/authorization-servers"
	localVarPath = strings.Replace(localVarPath, "{"+"mcpServerId"+"}", url.PathEscape(parameterToString(r.mcpServerId, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}

	if r.after != nil {
		localVarQueryParams.Add("after", parameterToString(*r.after, ""))
	}
	if r.limit != nil {
		localVarQueryParams.Add("limit", parameterToString(*r.limit, ""))
	}
	if r.filter != nil {
		localVarQueryParams.Add("filter", parameterToString(*r.filter, ""))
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

type ApiListMCPServerDiscoveriesV2Request struct {
	ctx         context.Context
	ApiService  MCPServerRegistrationV2API
	mcpServerId string
	after       *string
	limit       *int32
	search      *string
	retryCount  int32
}

// The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the &#x60;Link&#x60; response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header).
func (r ApiListMCPServerDiscoveriesV2Request) After(after string) ApiListMCPServerDiscoveriesV2Request {
	r.after = &after
	return r
}

// A limit on the number of objects to return
func (r ApiListMCPServerDiscoveriesV2Request) Limit(limit int32) ApiListMCPServerDiscoveriesV2Request {
	r.limit = &limit
	return r
}

// Filters discovery records by credential. Supports: * &#x60;eq&#x60; on &#x60;credential.authType&#x60; (&#x60;BROKERED_CONSENT&#x60; or &#x60;IDENTITY_ASSERTION&#x60;) * &#x60;eq&#x60; on &#x60;credential.clientAuthSettingsId&#x60; * &#x60;eq&#x60; on &#x60;credential.tokenRequestSettingsId&#x60;  &gt; **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters).
func (r ApiListMCPServerDiscoveriesV2Request) Search(search string) ApiListMCPServerDiscoveriesV2Request {
	r.search = &search
	return r
}

func (r ApiListMCPServerDiscoveriesV2Request) Execute() (*MCPServerToolDiscoveryListV2, *APIResponse, error) {
	return r.ApiService.ListMCPServerDiscoveriesV2Execute(r)
}

/*
ListMCPServerDiscoveriesV2 List the discovery metadata for all of the discovered MCP server toolsets

Lists the discovery metadata for a third-party Model Context Protocol (MCP) server. Each entry corresponds to a unique credential used to discover tools.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param mcpServerId ID of an MCP server
	@return ApiListMCPServerDiscoveriesV2Request
*/
func (a *MCPServerRegistrationV2APIService) ListMCPServerDiscoveriesV2(ctx context.Context, mcpServerId string) ApiListMCPServerDiscoveriesV2Request {
	return ApiListMCPServerDiscoveriesV2Request{
		ApiService:  a,
		ctx:         ctx,
		mcpServerId: mcpServerId,
		retryCount:  0,
	}
}

// Execute executes the request
//
//	@return MCPServerToolDiscoveryListV2
func (a *MCPServerRegistrationV2APIService) ListMCPServerDiscoveriesV2Execute(r ApiListMCPServerDiscoveriesV2Request) (*MCPServerToolDiscoveryListV2, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodGet
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *MCPServerToolDiscoveryListV2
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "MCPServerRegistrationV2APIService.ListMCPServerDiscoveriesV2")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-servers/api/v2/mcp-servers/{mcpServerId}/metadata/discovery"
	localVarPath = strings.Replace(localVarPath, "{"+"mcpServerId"+"}", url.PathEscape(parameterToString(r.mcpServerId, "")), -1)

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

type ApiListMCPServerToolsV2Request struct {
	ctx         context.Context
	ApiService  MCPServerRegistrationV2API
	mcpServerId string
	search      *string
	after       *string
	limit       *int32
	retryCount  int32
}

// Filters tools by the credential used for discovery. Supports: * &#x60;eq&#x60; on &#x60;credential.authType&#x60; (&#x60;BROKERED_CONSENT&#x60; or &#x60;IDENTITY_ASSERTION&#x60;) * &#x60;eq&#x60; on &#x60;credential.clientAuthSettingsId&#x60; * &#x60;eq&#x60; on &#x60;credential.tokenRequestSettingsId&#x60;  &gt; **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters).
func (r ApiListMCPServerToolsV2Request) Search(search string) ApiListMCPServerToolsV2Request {
	r.search = &search
	return r
}

// The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the &#x60;Link&#x60; response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header).
func (r ApiListMCPServerToolsV2Request) After(after string) ApiListMCPServerToolsV2Request {
	r.after = &after
	return r
}

// A limit on the number of objects to return
func (r ApiListMCPServerToolsV2Request) Limit(limit int32) ApiListMCPServerToolsV2Request {
	r.limit = &limit
	return r
}

func (r ApiListMCPServerToolsV2Request) Execute() (*MCPServerDiscoveredToolsListV2, *APIResponse, error) {
	return r.ApiService.ListMCPServerToolsV2Execute(r)
}

/*
ListMCPServerToolsV2 List all MCP server tools

Lists all tools discovered from a third-party Model Context Protocol (MCP) server

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param mcpServerId ID of an MCP server
	@return ApiListMCPServerToolsV2Request
*/
func (a *MCPServerRegistrationV2APIService) ListMCPServerToolsV2(ctx context.Context, mcpServerId string) ApiListMCPServerToolsV2Request {
	return ApiListMCPServerToolsV2Request{
		ApiService:  a,
		ctx:         ctx,
		mcpServerId: mcpServerId,
		retryCount:  0,
	}
}

// Execute executes the request
//
//	@return MCPServerDiscoveredToolsListV2
func (a *MCPServerRegistrationV2APIService) ListMCPServerToolsV2Execute(r ApiListMCPServerToolsV2Request) (*MCPServerDiscoveredToolsListV2, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodGet
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *MCPServerDiscoveredToolsListV2
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "MCPServerRegistrationV2APIService.ListMCPServerToolsV2")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-servers/api/v2/mcp-servers/{mcpServerId}/tools"
	localVarPath = strings.Replace(localVarPath, "{"+"mcpServerId"+"}", url.PathEscape(parameterToString(r.mcpServerId, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}
	if r.search == nil {
		return localVarReturnValue, nil, reportError("search is required and must be specified")
	}

	if r.after != nil {
		localVarQueryParams.Add("after", parameterToString(*r.after, ""))
	}
	if r.limit != nil {
		localVarQueryParams.Add("limit", parameterToString(*r.limit, ""))
	}
	localVarQueryParams.Add("search", parameterToString(*r.search, ""))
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

type ApiListMCPServersV2Request struct {
	ctx        context.Context
	ApiService MCPServerRegistrationV2API
	after      *string
	limit      *int32
	search     *string
	retryCount int32
}

// The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the &#x60;Link&#x60; response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header).
func (r ApiListMCPServersV2Request) After(after string) ApiListMCPServersV2Request {
	r.after = &after
	return r
}

// A limit on the number of objects to return
func (r ApiListMCPServersV2Request) Limit(limit int32) ApiListMCPServersV2Request {
	r.limit = &limit
	return r
}

// Searches for MCP servers with a filtering expression. The following operators and properties are supported in the expression: *  &#x60;eq&#x60; operator for the &#x60;status&#x60; property *  &#x60;sw&#x60;, &#x60;co&#x60;, and &#x60;eq&#x60; operators for the &#x60;metadata.displayName&#x60; property *  &#x60;sw&#x60;, &#x60;co&#x60;, and &#x60;eq&#x60; operators for the &#x60;metadata.resourceName&#x60; *  &#x60;eq&#x60; operator on &#x60;authorizationServerId&#x60; to return MCP servers associated with that authorization server  &gt; **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters).
func (r ApiListMCPServersV2Request) Search(search string) ApiListMCPServersV2Request {
	r.search = &search
	return r
}

func (r ApiListMCPServersV2Request) Execute() (*ListMCPServersV2200Response, *APIResponse, error) {
	return r.ApiService.ListMCPServersV2Execute(r)
}

/*
ListMCPServersV2 List all MCP servers

Lists all registered third-party Model Context Protocol (MCP) servers

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@return ApiListMCPServersV2Request
*/
func (a *MCPServerRegistrationV2APIService) ListMCPServersV2(ctx context.Context) ApiListMCPServersV2Request {
	return ApiListMCPServersV2Request{
		ApiService: a,
		ctx:        ctx,
		retryCount: 0,
	}
}

// Execute executes the request
//
//	@return ListMCPServersV2200Response
func (a *MCPServerRegistrationV2APIService) ListMCPServersV2Execute(r ApiListMCPServersV2Request) (*ListMCPServersV2200Response, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodGet
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *ListMCPServersV2200Response
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "MCPServerRegistrationV2APIService.ListMCPServersV2")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-servers/api/v2/mcp-servers"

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

type ApiRegisterMCPServerV2Request struct {
	ctx        context.Context
	ApiService MCPServerRegistrationV2API
	body       *RegisterMCPServerRequestV2
	retryCount int32
}

func (r ApiRegisterMCPServerV2Request) Body(body RegisterMCPServerRequestV2) ApiRegisterMCPServerV2Request {
	r.body = &body
	return r
}

func (r ApiRegisterMCPServerV2Request) Execute() (*MCPServerV2, *APIResponse, error) {
	return r.ApiService.RegisterMCPServerV2Execute(r)
}

/*
RegisterMCPServerV2 Register an MCP server

Registers a third-party Model Context Protocol (MCP) server. Supply `resourceUrl` to register
an MCP server that you configure yourself, or use the `OIN` registration type to register one
from an Okta Integration Network (OIN) catalog entry.

`MANUAL` and `OIN` registrations complete synchronously and return `201`. `DISCOVERABLE` registrations detect the metadata asynchronously and return `202` with a `Location` header that references an [operation](/secures-ai/openapi/secures-ai-resource-servers/tags/resourceserveroperationsv2) to poll for completion.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@return ApiRegisterMCPServerV2Request
*/
func (a *MCPServerRegistrationV2APIService) RegisterMCPServerV2(ctx context.Context) ApiRegisterMCPServerV2Request {
	return ApiRegisterMCPServerV2Request{
		ApiService: a,
		ctx:        ctx,
		retryCount: 0,
	}
}

// Execute executes the request
//
//	@return MCPServerV2
func (a *MCPServerRegistrationV2APIService) RegisterMCPServerV2Execute(r ApiRegisterMCPServerV2Request) (*MCPServerV2, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodPost
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *MCPServerV2
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "MCPServerRegistrationV2APIService.RegisterMCPServerV2")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-servers/api/v2/mcp-servers"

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

type ApiRemoveMCPServerAuthorizationServerV2Request struct {
	ctx                   context.Context
	ApiService            MCPServerRegistrationV2API
	mcpServerId           string
	authorizationServerId string
	retryCount            int32
}

func (r ApiRemoveMCPServerAuthorizationServerV2Request) Execute() (*APIResponse, error) {
	return r.ApiService.RemoveMCPServerAuthorizationServerV2Execute(r)
}

/*
RemoveMCPServerAuthorizationServerV2 Remove an authorization server from an MCP server

Removes an authorization server from a third-party Model Context Protocol (MCP) server.
The authorization server itself isn't deleted.

You can't remove the org authorization server (`OKTA_ORG`) from the Okta MCP Server. The request
returns a `400` error.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param mcpServerId ID of an MCP server
	@param authorizationServerId ID of an authorization server
	@return ApiRemoveMCPServerAuthorizationServerV2Request
*/
func (a *MCPServerRegistrationV2APIService) RemoveMCPServerAuthorizationServerV2(ctx context.Context, mcpServerId string, authorizationServerId string) ApiRemoveMCPServerAuthorizationServerV2Request {
	return ApiRemoveMCPServerAuthorizationServerV2Request{
		ApiService:            a,
		ctx:                   ctx,
		mcpServerId:           mcpServerId,
		authorizationServerId: authorizationServerId,
		retryCount:            0,
	}
}

// Execute executes the request
func (a *MCPServerRegistrationV2APIService) RemoveMCPServerAuthorizationServerV2Execute(r ApiRemoveMCPServerAuthorizationServerV2Request) (*APIResponse, error) {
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
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "MCPServerRegistrationV2APIService.RemoveMCPServerAuthorizationServerV2")
	if err != nil {
		return nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-servers/api/v2/mcp-servers/{mcpServerId}/authorization-servers/{authorizationServerId}"
	localVarPath = strings.Replace(localVarPath, "{"+"mcpServerId"+"}", url.PathEscape(parameterToString(r.mcpServerId, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"authorizationServerId"+"}", url.PathEscape(parameterToString(r.authorizationServerId, "")), -1)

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
		if localVarHTTPResponse.StatusCode == 400 {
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

type ApiStartMCPServerDiscoveryV2Request struct {
	ctx                        context.Context
	ApiService                 MCPServerRegistrationV2API
	mcpServerId                string
	discoverMCPServerRequestV2 *DiscoverMCPServerRequestV2
	retryCount                 int32
}

func (r ApiStartMCPServerDiscoveryV2Request) DiscoverMCPServerRequestV2(discoverMCPServerRequestV2 DiscoverMCPServerRequestV2) ApiStartMCPServerDiscoveryV2Request {
	r.discoverMCPServerRequestV2 = &discoverMCPServerRequestV2
	return r
}

func (r ApiStartMCPServerDiscoveryV2Request) Execute() (*APIResponse, error) {
	return r.ApiService.StartMCPServerDiscoveryV2Execute(r)
}

/*
StartMCPServerDiscoveryV2 Start the MCP server discovery

Starts discovery for a third-party Model Context Protocol (MCP) server. Okta connects to the MCP server as an MCP client and discovers the capabilities available on the server.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param mcpServerId ID of an MCP server
	@return ApiStartMCPServerDiscoveryV2Request
*/
func (a *MCPServerRegistrationV2APIService) StartMCPServerDiscoveryV2(ctx context.Context, mcpServerId string) ApiStartMCPServerDiscoveryV2Request {
	return ApiStartMCPServerDiscoveryV2Request{
		ApiService:  a,
		ctx:         ctx,
		mcpServerId: mcpServerId,
		retryCount:  0,
	}
}

// Execute executes the request
func (a *MCPServerRegistrationV2APIService) StartMCPServerDiscoveryV2Execute(r ApiStartMCPServerDiscoveryV2Request) (*APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodPost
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
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "MCPServerRegistrationV2APIService.StartMCPServerDiscoveryV2")
	if err != nil {
		return nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-servers/api/v2/mcp-servers/{mcpServerId}/metadata/discover"
	localVarPath = strings.Replace(localVarPath, "{"+"mcpServerId"+"}", url.PathEscape(parameterToString(r.mcpServerId, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}
	if r.discoverMCPServerRequestV2 == nil {
		return nil, reportError("discoverMCPServerRequestV2 is required and must be specified")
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
	localVarPostBody = r.discoverMCPServerRequestV2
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
		if localVarHTTPResponse.StatusCode == 400 {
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

type ApiUpdateMCPServerAuthorizationServerV2Request struct {
	ctx                   context.Context
	ApiService            MCPServerRegistrationV2API
	mcpServerId           string
	authorizationServerId string
	body                  *PatchMCPServerAuthorizationServerRequestV2
	retryCount            int32
}

func (r ApiUpdateMCPServerAuthorizationServerV2Request) Body(body PatchMCPServerAuthorizationServerRequestV2) ApiUpdateMCPServerAuthorizationServerV2Request {
	r.body = &body
	return r
}

func (r ApiUpdateMCPServerAuthorizationServerV2Request) Execute() (*MCPServerAuthorizationServerLinkV2, *APIResponse, error) {
	return r.ApiService.UpdateMCPServerAuthorizationServerV2Execute(r)
}

/*
UpdateMCPServerAuthorizationServerV2 Update an authorization server link for an MCP server

Updates the `protocolConfigurations` of the link between a third-party Model Context Protocol (MCP) server and an authorization server.
The authorization server itself isn't changed. To change the authorization server, use the [External Authorization Servers API](/secures-ai/openapi/secures-ai-resource-servers/tags/externalauthorizationserver).

This is a JSON Merge Patch:
* Omitted properties are unchanged. For example, you can change `identityAssertion.tenantId` without sending `identityAssertion.enabled`.
* Set `identityAssertion.tenantId` to `null` to clear it.
* Some authorization servers support only some protocols (see `metadata.protocolSupported`). Enabling a protocol that the authorization server doesn't support returns a `400` error.
* At least one protocol must remain enabled. Otherwise, the request returns a `400` error.
* `identityAssertion.tenantId` is only accepted for an external authorization server. Otherwise, the request returns a `400` error.
* Disabling a protocol that an active resource connection uses through this authorization server on this MCP server returns a `409` error.

A request that changes nothing returns `200` with the unchanged link.

You can't update the link to the org authorization server (`OKTA_ORG`) of the Okta MCP Server. Okta
turns on both `sts` and `identityAssertion` for it, and the request returns a `400` error.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param mcpServerId ID of an MCP server
	@param authorizationServerId ID of an authorization server
	@return ApiUpdateMCPServerAuthorizationServerV2Request
*/
func (a *MCPServerRegistrationV2APIService) UpdateMCPServerAuthorizationServerV2(ctx context.Context, mcpServerId string, authorizationServerId string) ApiUpdateMCPServerAuthorizationServerV2Request {
	return ApiUpdateMCPServerAuthorizationServerV2Request{
		ApiService:            a,
		ctx:                   ctx,
		mcpServerId:           mcpServerId,
		authorizationServerId: authorizationServerId,
		retryCount:            0,
	}
}

// Execute executes the request
//
//	@return MCPServerAuthorizationServerLinkV2
func (a *MCPServerRegistrationV2APIService) UpdateMCPServerAuthorizationServerV2Execute(r ApiUpdateMCPServerAuthorizationServerV2Request) (*MCPServerAuthorizationServerLinkV2, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodPatch
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *MCPServerAuthorizationServerLinkV2
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "MCPServerRegistrationV2APIService.UpdateMCPServerAuthorizationServerV2")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-servers/api/v2/mcp-servers/{mcpServerId}/authorization-servers/{authorizationServerId}"
	localVarPath = strings.Replace(localVarPath, "{"+"mcpServerId"+"}", url.PathEscape(parameterToString(r.mcpServerId, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"authorizationServerId"+"}", url.PathEscape(parameterToString(r.authorizationServerId, "")), -1)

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

type ApiUpdateMCPServerV2Request struct {
	ctx         context.Context
	ApiService  MCPServerRegistrationV2API
	mcpServerId string
	body        *PatchMCPServerRequestV2
	retryCount  int32
}

func (r ApiUpdateMCPServerV2Request) Body(body PatchMCPServerRequestV2) ApiUpdateMCPServerV2Request {
	r.body = &body
	return r
}

func (r ApiUpdateMCPServerV2Request) Execute() (*MCPServerV2, *APIResponse, error) {
	return r.ApiService.UpdateMCPServerV2Execute(r)
}

/*
UpdateMCPServerV2 Update an MCP server

Updates a third-party Model Context Protocol (MCP) server. Use this request to perform partial updates on MCP server properties.

If the request changes `resourceUrl`, Okta detects the metadata again asynchronously and returns `202` with a `Location` header that references an [operation](/secures-ai/openapi/secures-ai-resource-servers/tags/resourceserveroperationsv2) to poll for completion. Otherwise, the update is synchronous and returns `200`, or `204` if the request body is empty.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param mcpServerId ID of an MCP server
	@return ApiUpdateMCPServerV2Request
*/
func (a *MCPServerRegistrationV2APIService) UpdateMCPServerV2(ctx context.Context, mcpServerId string) ApiUpdateMCPServerV2Request {
	return ApiUpdateMCPServerV2Request{
		ApiService:  a,
		ctx:         ctx,
		mcpServerId: mcpServerId,
		retryCount:  0,
	}
}

// Execute executes the request
//
//	@return MCPServerV2
func (a *MCPServerRegistrationV2APIService) UpdateMCPServerV2Execute(r ApiUpdateMCPServerV2Request) (*MCPServerV2, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodPatch
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *MCPServerV2
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "MCPServerRegistrationV2APIService.UpdateMCPServerV2")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-servers/api/v2/mcp-servers/{mcpServerId}"
	localVarPath = strings.Replace(localVarPath, "{"+"mcpServerId"+"}", url.PathEscape(parameterToString(r.mcpServerId, "")), -1)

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
