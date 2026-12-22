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
	"reflect"
	"strings"
	"time"
)

type AgentGatewayServerResourceAPI interface {

	/*
	   GetAgentGatewayAuthorizationServer Retrieve an authorization server link for an agent gateway

	   Retrieves the link between the agent gateway and an authorization server, by the authorization server's ID.

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @param agentGatewayId ID of an agent gateway
	   @param authorizationServerId ID of an authorization server
	   @return ApiGetAgentGatewayAuthorizationServerRequest

	*/
	GetAgentGatewayAuthorizationServer(ctx context.Context, agentGatewayId string, authorizationServerId string) ApiGetAgentGatewayAuthorizationServerRequest

	// GetAgentGatewayAuthorizationServerExecute executes the request
	//  @return ResourceServerAuthorizationServerLinkV2
	GetAgentGatewayAuthorizationServerExecute(r ApiGetAgentGatewayAuthorizationServerRequest) (*ResourceServerAuthorizationServerLinkV2, *APIResponse, error)

	/*
	   GetAgentGatewayServerResource Retrieve an agent gateway

	   Retrieves an agent gateway by ID.

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @param agentGatewayId ID of an agent gateway
	   @return ApiGetAgentGatewayServerResourceRequest

	*/
	GetAgentGatewayServerResource(ctx context.Context, agentGatewayId string) ApiGetAgentGatewayServerResourceRequest

	// GetAgentGatewayServerResourceExecute executes the request
	//  @return AgentGatewayServerResource
	GetAgentGatewayServerResourceExecute(r ApiGetAgentGatewayServerResourceRequest) (*AgentGatewayServerResource, *APIResponse, error)

	/*
	   GetAgentGatewayTool Retrieve a tool for an agent gateway

	   Retrieves a selected tool for the agent gateway by ID. Use `?expand=inputSchema` to embed the tool's input schema inline.

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @param agentGatewayId ID of an agent gateway
	   @param toolId ID of a specific tool selected for the agent gateway
	   @return ApiGetAgentGatewayToolRequest

	*/
	GetAgentGatewayTool(ctx context.Context, agentGatewayId string, toolId string) ApiGetAgentGatewayToolRequest

	// GetAgentGatewayToolExecute executes the request
	//  @return AgentGatewaySelectedTool
	GetAgentGatewayToolExecute(r ApiGetAgentGatewayToolRequest) (*AgentGatewaySelectedTool, *APIResponse, error)

	/*
	   ListAgentGatewayAuthorizationServers List all authorization server links for an agent gateway

	   Lists the authorization servers linked to the specified agent gateway. Each item is a link: the linked
	   authorization server is embedded in `authorizationServer`, and the top-level `created` and `lastUpdated`
	   describe the link.

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @param agentGatewayId ID of an agent gateway
	   @return ApiListAgentGatewayAuthorizationServersRequest

	*/
	ListAgentGatewayAuthorizationServers(ctx context.Context, agentGatewayId string) ApiListAgentGatewayAuthorizationServersRequest

	// ListAgentGatewayAuthorizationServersExecute executes the request
	//  @return ResourceServerAuthorizationServerLinkListV2
	ListAgentGatewayAuthorizationServersExecute(r ApiListAgentGatewayAuthorizationServersRequest) (*ResourceServerAuthorizationServerLinkListV2, *APIResponse, error)

	/*
	   ListAgentGatewayTools List all tools for an agent gateway

	   Lists the tools the admin has selected for exposure through the agent gateway. Each entry carries the ORN of the source tool and the resource connection that surfaced it. Use `?expand=inputSchema` to embed each tool's input schema inline.

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @param agentGatewayId ID of an agent gateway
	   @return ApiListAgentGatewayToolsRequest

	*/
	ListAgentGatewayTools(ctx context.Context, agentGatewayId string) ApiListAgentGatewayToolsRequest

	// ListAgentGatewayToolsExecute executes the request
	//  @return ListAgentGatewayTools200Response
	ListAgentGatewayToolsExecute(r ApiListAgentGatewayToolsRequest) (*ListAgentGatewayTools200Response, *APIResponse, error)

	/*
	   ListAgentGateways List all agent gateways

	   Lists all agent gateways registered as resource servers.

	   @param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	   @return ApiListAgentGatewaysRequest

	*/
	ListAgentGateways(ctx context.Context) ApiListAgentGatewaysRequest

	// ListAgentGatewaysExecute executes the request
	//  @return ListAgentGateways200Response
	ListAgentGatewaysExecute(r ApiListAgentGatewaysRequest) (*ListAgentGateways200Response, *APIResponse, error)
}

// AgentGatewayServerResourceAPIService AgentGatewayServerResourceAPI service
type AgentGatewayServerResourceAPIService service

type ApiGetAgentGatewayAuthorizationServerRequest struct {
	ctx                   context.Context
	ApiService            AgentGatewayServerResourceAPI
	agentGatewayId        string
	authorizationServerId string
	retryCount            int32
}

func (r ApiGetAgentGatewayAuthorizationServerRequest) Execute() (*ResourceServerAuthorizationServerLinkV2, *APIResponse, error) {
	return r.ApiService.GetAgentGatewayAuthorizationServerExecute(r)
}

/*
GetAgentGatewayAuthorizationServer Retrieve an authorization server link for an agent gateway

Retrieves the link between the agent gateway and an authorization server, by the authorization server's ID.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param agentGatewayId ID of an agent gateway
	@param authorizationServerId ID of an authorization server
	@return ApiGetAgentGatewayAuthorizationServerRequest
*/
func (a *AgentGatewayServerResourceAPIService) GetAgentGatewayAuthorizationServer(ctx context.Context, agentGatewayId string, authorizationServerId string) ApiGetAgentGatewayAuthorizationServerRequest {
	return ApiGetAgentGatewayAuthorizationServerRequest{
		ApiService:            a,
		ctx:                   ctx,
		agentGatewayId:        agentGatewayId,
		authorizationServerId: authorizationServerId,
		retryCount:            0,
	}
}

// Execute executes the request
//
//	@return ResourceServerAuthorizationServerLinkV2
func (a *AgentGatewayServerResourceAPIService) GetAgentGatewayAuthorizationServerExecute(r ApiGetAgentGatewayAuthorizationServerRequest) (*ResourceServerAuthorizationServerLinkV2, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodGet
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *ResourceServerAuthorizationServerLinkV2
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "AgentGatewayServerResourceAPIService.GetAgentGatewayAuthorizationServer")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-servers/api/v2/agent-gateways/{agentGatewayId}/authorization-servers/{authorizationServerId}"
	localVarPath = strings.Replace(localVarPath, "{"+"agentGatewayId"+"}", url.PathEscape(parameterToString(r.agentGatewayId, "")), -1)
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

type ApiGetAgentGatewayServerResourceRequest struct {
	ctx            context.Context
	ApiService     AgentGatewayServerResourceAPI
	agentGatewayId string
	retryCount     int32
}

func (r ApiGetAgentGatewayServerResourceRequest) Execute() (*AgentGatewayServerResource, *APIResponse, error) {
	return r.ApiService.GetAgentGatewayServerResourceExecute(r)
}

/*
GetAgentGatewayServerResource Retrieve an agent gateway

Retrieves an agent gateway by ID.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param agentGatewayId ID of an agent gateway
	@return ApiGetAgentGatewayServerResourceRequest
*/
func (a *AgentGatewayServerResourceAPIService) GetAgentGatewayServerResource(ctx context.Context, agentGatewayId string) ApiGetAgentGatewayServerResourceRequest {
	return ApiGetAgentGatewayServerResourceRequest{
		ApiService:     a,
		ctx:            ctx,
		agentGatewayId: agentGatewayId,
		retryCount:     0,
	}
}

// Execute executes the request
//
//	@return AgentGatewayServerResource
func (a *AgentGatewayServerResourceAPIService) GetAgentGatewayServerResourceExecute(r ApiGetAgentGatewayServerResourceRequest) (*AgentGatewayServerResource, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodGet
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *AgentGatewayServerResource
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "AgentGatewayServerResourceAPIService.GetAgentGatewayServerResource")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-servers/api/v2/agent-gateways/{agentGatewayId}"
	localVarPath = strings.Replace(localVarPath, "{"+"agentGatewayId"+"}", url.PathEscape(parameterToString(r.agentGatewayId, "")), -1)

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

type ApiGetAgentGatewayToolRequest struct {
	ctx            context.Context
	ApiService     AgentGatewayServerResourceAPI
	agentGatewayId string
	toolId         string
	expand         *string
	retryCount     int32
}

// Use &#x60;inputSchema&#x60; to embed each tool&#39;s input schema inline under &#x60;_embedded&#x60;.
func (r ApiGetAgentGatewayToolRequest) Expand(expand string) ApiGetAgentGatewayToolRequest {
	r.expand = &expand
	return r
}

func (r ApiGetAgentGatewayToolRequest) Execute() (*AgentGatewaySelectedTool, *APIResponse, error) {
	return r.ApiService.GetAgentGatewayToolExecute(r)
}

/*
GetAgentGatewayTool Retrieve a tool for an agent gateway

Retrieves a selected tool for the agent gateway by ID. Use `?expand=inputSchema` to embed the tool's input schema inline.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param agentGatewayId ID of an agent gateway
	@param toolId ID of a specific tool selected for the agent gateway
	@return ApiGetAgentGatewayToolRequest
*/
func (a *AgentGatewayServerResourceAPIService) GetAgentGatewayTool(ctx context.Context, agentGatewayId string, toolId string) ApiGetAgentGatewayToolRequest {
	return ApiGetAgentGatewayToolRequest{
		ApiService:     a,
		ctx:            ctx,
		agentGatewayId: agentGatewayId,
		toolId:         toolId,
		retryCount:     0,
	}
}

// Execute executes the request
//
//	@return AgentGatewaySelectedTool
func (a *AgentGatewayServerResourceAPIService) GetAgentGatewayToolExecute(r ApiGetAgentGatewayToolRequest) (*AgentGatewaySelectedTool, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodGet
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *AgentGatewaySelectedTool
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "AgentGatewayServerResourceAPIService.GetAgentGatewayTool")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-servers/api/v2/agent-gateways/{agentGatewayId}/tools/{toolId}"
	localVarPath = strings.Replace(localVarPath, "{"+"agentGatewayId"+"}", url.PathEscape(parameterToString(r.agentGatewayId, "")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"toolId"+"}", url.PathEscape(parameterToString(r.toolId, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}

	if r.expand != nil {
		localVarQueryParams.Add("expand", parameterToString(*r.expand, ""))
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

type ApiListAgentGatewayAuthorizationServersRequest struct {
	ctx            context.Context
	ApiService     AgentGatewayServerResourceAPI
	agentGatewayId string
	after          *string
	limit          *int32
	filter         *string
	retryCount     int32
}

// The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the &#x60;Link&#x60; response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header).
func (r ApiListAgentGatewayAuthorizationServersRequest) After(after string) ApiListAgentGatewayAuthorizationServersRequest {
	r.after = &after
	return r
}

// A limit on the number of objects to return
func (r ApiListAgentGatewayAuthorizationServersRequest) Limit(limit int32) ApiListAgentGatewayAuthorizationServersRequest {
	r.limit = &limit
	return r
}

// Filters the results with a filtering expression. This supports the following operators: *  &#x60;eq&#x60; operator for the &#x60;status&#x60; property  &gt; **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters).
func (r ApiListAgentGatewayAuthorizationServersRequest) Filter(filter string) ApiListAgentGatewayAuthorizationServersRequest {
	r.filter = &filter
	return r
}

func (r ApiListAgentGatewayAuthorizationServersRequest) Execute() (*ResourceServerAuthorizationServerLinkListV2, *APIResponse, error) {
	return r.ApiService.ListAgentGatewayAuthorizationServersExecute(r)
}

/*
ListAgentGatewayAuthorizationServers List all authorization server links for an agent gateway

Lists the authorization servers linked to the specified agent gateway. Each item is a link: the linked
authorization server is embedded in `authorizationServer`, and the top-level `created` and `lastUpdated`
describe the link.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param agentGatewayId ID of an agent gateway
	@return ApiListAgentGatewayAuthorizationServersRequest
*/
func (a *AgentGatewayServerResourceAPIService) ListAgentGatewayAuthorizationServers(ctx context.Context, agentGatewayId string) ApiListAgentGatewayAuthorizationServersRequest {
	return ApiListAgentGatewayAuthorizationServersRequest{
		ApiService:     a,
		ctx:            ctx,
		agentGatewayId: agentGatewayId,
		retryCount:     0,
	}
}

// Execute executes the request
//
//	@return ResourceServerAuthorizationServerLinkListV2
func (a *AgentGatewayServerResourceAPIService) ListAgentGatewayAuthorizationServersExecute(r ApiListAgentGatewayAuthorizationServersRequest) (*ResourceServerAuthorizationServerLinkListV2, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodGet
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *ResourceServerAuthorizationServerLinkListV2
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "AgentGatewayServerResourceAPIService.ListAgentGatewayAuthorizationServers")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-servers/api/v2/agent-gateways/{agentGatewayId}/authorization-servers"
	localVarPath = strings.Replace(localVarPath, "{"+"agentGatewayId"+"}", url.PathEscape(parameterToString(r.agentGatewayId, "")), -1)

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

type ApiListAgentGatewayToolsRequest struct {
	ctx            context.Context
	ApiService     AgentGatewayServerResourceAPI
	agentGatewayId string
	after          *string
	limit          *int32
	expand         *string
	retryCount     int32
}

// The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the &#x60;Link&#x60; response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header).
func (r ApiListAgentGatewayToolsRequest) After(after string) ApiListAgentGatewayToolsRequest {
	r.after = &after
	return r
}

// A limit on the number of objects to return
func (r ApiListAgentGatewayToolsRequest) Limit(limit int32) ApiListAgentGatewayToolsRequest {
	r.limit = &limit
	return r
}

// Use &#x60;inputSchema&#x60; to embed each tool&#39;s input schema inline under &#x60;_embedded&#x60;.
func (r ApiListAgentGatewayToolsRequest) Expand(expand string) ApiListAgentGatewayToolsRequest {
	r.expand = &expand
	return r
}

func (r ApiListAgentGatewayToolsRequest) Execute() (*ListAgentGatewayTools200Response, *APIResponse, error) {
	return r.ApiService.ListAgentGatewayToolsExecute(r)
}

/*
ListAgentGatewayTools List all tools for an agent gateway

Lists the tools the admin has selected for exposure through the agent gateway. Each entry carries the ORN of the source tool and the resource connection that surfaced it. Use `?expand=inputSchema` to embed each tool's input schema inline.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param agentGatewayId ID of an agent gateway
	@return ApiListAgentGatewayToolsRequest
*/
func (a *AgentGatewayServerResourceAPIService) ListAgentGatewayTools(ctx context.Context, agentGatewayId string) ApiListAgentGatewayToolsRequest {
	return ApiListAgentGatewayToolsRequest{
		ApiService:     a,
		ctx:            ctx,
		agentGatewayId: agentGatewayId,
		retryCount:     0,
	}
}

// Execute executes the request
//
//	@return ListAgentGatewayTools200Response
func (a *AgentGatewayServerResourceAPIService) ListAgentGatewayToolsExecute(r ApiListAgentGatewayToolsRequest) (*ListAgentGatewayTools200Response, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodGet
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *ListAgentGatewayTools200Response
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "AgentGatewayServerResourceAPIService.ListAgentGatewayTools")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-servers/api/v2/agent-gateways/{agentGatewayId}/tools"
	localVarPath = strings.Replace(localVarPath, "{"+"agentGatewayId"+"}", url.PathEscape(parameterToString(r.agentGatewayId, "")), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}

	if r.after != nil {
		localVarQueryParams.Add("after", parameterToString(*r.after, ""))
	}
	if r.limit != nil {
		localVarQueryParams.Add("limit", parameterToString(*r.limit, ""))
	}
	if r.expand != nil {
		localVarQueryParams.Add("expand", parameterToString(*r.expand, ""))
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

type ApiListAgentGatewaysRequest struct {
	ctx        context.Context
	ApiService AgentGatewayServerResourceAPI
	after      *string
	limit      *int32
	filter     *string
	expand     *[]string
	retryCount int32
}

// The cursor to use for pagination. It is an opaque string that specifies your current location in the list and is obtained from the &#x60;Link&#x60; response header. See [Pagination](https://developer.okta.com/docs/api/#pagination) and [Link header](https://developer.okta.com/docs/api/#link-header).
func (r ApiListAgentGatewaysRequest) After(after string) ApiListAgentGatewaysRequest {
	r.after = &after
	return r
}

// A limit on the number of objects to return
func (r ApiListAgentGatewaysRequest) Limit(limit int32) ApiListAgentGatewaysRequest {
	r.limit = &limit
	return r
}

// Filters agent gateways with a filtering expression. Supports the following operators: * &#x60;eq&#x60; operator for the &#x60;status&#x60; property * &#x60;sw&#x60;, &#x60;co&#x60;, and &#x60;eq&#x60; operators for the &#x60;profile.displayName&#x60; property  &gt; **Note:** This operation requires [URL encoding](https://developer.mozilla.org/en-US/docs/Glossary/Percent-encoding). See [Special characters](https://developer.okta.com/docs/api/#special-characters).
func (r ApiListAgentGatewaysRequest) Filter(filter string) ApiListAgentGatewaysRequest {
	r.filter = &filter
	return r
}

// Adds data to each item under &#x60;_embedded&#x60;. Repeat the parameter to request multiple values (e.g. &#x60;?expand&#x3D;connectedResources&amp;expand&#x3D;attachedAgents&#x60;).  Supported values: * &#x60;connectedResources&#x60;: Adds &#x60;_embedded.connectedResources&#x60; with a summary of the resource connections currently bound to the agent gateway. Full details live at the [connections list endpoint](#tag/VirtualMCPConnections/operation/listVirtualMCPConnections). * &#x60;attachedAgents&#x60;: Adds &#x60;_embedded.attachedAgents&#x60; with a summary of the AI agents allow-listed to call the agent gateway. Full agent details live at the [AI agent get endpoint](#tag/AgentRegistration/operation/getAIAgent).
func (r ApiListAgentGatewaysRequest) Expand(expand []string) ApiListAgentGatewaysRequest {
	r.expand = &expand
	return r
}

func (r ApiListAgentGatewaysRequest) Execute() (*ListAgentGateways200Response, *APIResponse, error) {
	return r.ApiService.ListAgentGatewaysExecute(r)
}

/*
ListAgentGateways List all agent gateways

Lists all agent gateways registered as resource servers.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@return ApiListAgentGatewaysRequest
*/
func (a *AgentGatewayServerResourceAPIService) ListAgentGateways(ctx context.Context) ApiListAgentGatewaysRequest {
	return ApiListAgentGatewaysRequest{
		ApiService: a,
		ctx:        ctx,
		retryCount: 0,
	}
}

// Execute executes the request
//
//	@return ListAgentGateways200Response
func (a *AgentGatewayServerResourceAPIService) ListAgentGatewaysExecute(r ApiListAgentGatewaysRequest) (*ListAgentGateways200Response, *APIResponse, error) {
	var (
		localVarHTTPMethod   = http.MethodGet
		localVarPostBody     interface{}
		formFiles            []formFile
		localVarReturnValue  *ListAgentGateways200Response
		localVarHTTPResponse *http.Response
		localAPIResponse     *APIResponse
		err                  error
	)

	if a.client.cfg.Okta.Client.RequestTimeout > 0 {
		localctx, cancel := context.WithTimeout(r.ctx, time.Second*time.Duration(a.client.cfg.Okta.Client.RequestTimeout))
		r.ctx = localctx
		defer cancel()
	}
	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "AgentGatewayServerResourceAPIService.ListAgentGateways")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/resource-servers/api/v2/agent-gateways"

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
	if r.expand != nil {
		t := *r.expand
		if reflect.TypeOf(t).Kind() == reflect.Slice {
			s := reflect.ValueOf(t)
			for i := 0; i < s.Len(); i++ {
				localVarQueryParams.Add("expand", parameterToString(s.Index(i), "multi"))
			}
		} else {
			localVarQueryParams.Add("expand", parameterToString(t, "multi"))
		}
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
