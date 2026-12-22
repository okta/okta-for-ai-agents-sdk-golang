# MCPServerClientV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClientId** | **string** | The OAuth client ID that Okta uses when issuing downstream tokens for this MCP server. It&#39;s the same as the MCP server&#39;s principal ID. | [readonly] 
**ConnectionCount** | Pointer to **int32** | Number of resource connections defined on the MCP server&#39;s client identity | [optional] [readonly] 
**GrantTypes** | Pointer to **[]string** | The OAuth 2.0 grant types that the MCP server&#39;s client identity can use at the Okta token endpoint.  Fixed by Okta and not configurable. The client only exchanges a token that it was given for a downstream token. It never performs a browser-based flow. It has no &#x60;redirect_uris&#x60; and no &#x60;response_types&#x60;. | [optional] [readonly] 
**Orn** | **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the MCP server&#39;s workload principal. | [readonly] 
**Status** | **string** | Status of the MCP server&#39;s client identity | [readonly] 
**TokenEndpointAuthMethod** | Pointer to **string** | The client authentication method that the MCP server uses at the Okta token endpoint. | [optional] [readonly] 

## Methods

### NewMCPServerClientV2

`func NewMCPServerClientV2(clientId string, orn string, status string, ) *MCPServerClientV2`

NewMCPServerClientV2 instantiates a new MCPServerClientV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMCPServerClientV2WithDefaults

`func NewMCPServerClientV2WithDefaults() *MCPServerClientV2`

NewMCPServerClientV2WithDefaults instantiates a new MCPServerClientV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClientId

`func (o *MCPServerClientV2) GetClientId() string`

GetClientId returns the ClientId field if non-nil, zero value otherwise.

### GetClientIdOk

`func (o *MCPServerClientV2) GetClientIdOk() (*string, bool)`

GetClientIdOk returns a tuple with the ClientId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientId

`func (o *MCPServerClientV2) SetClientId(v string)`

SetClientId sets ClientId field to given value.


### GetConnectionCount

`func (o *MCPServerClientV2) GetConnectionCount() int32`

GetConnectionCount returns the ConnectionCount field if non-nil, zero value otherwise.

### GetConnectionCountOk

`func (o *MCPServerClientV2) GetConnectionCountOk() (*int32, bool)`

GetConnectionCountOk returns a tuple with the ConnectionCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectionCount

`func (o *MCPServerClientV2) SetConnectionCount(v int32)`

SetConnectionCount sets ConnectionCount field to given value.

### HasConnectionCount

`func (o *MCPServerClientV2) HasConnectionCount() bool`

HasConnectionCount returns a boolean if a field has been set.

### GetGrantTypes

`func (o *MCPServerClientV2) GetGrantTypes() []string`

GetGrantTypes returns the GrantTypes field if non-nil, zero value otherwise.

### GetGrantTypesOk

`func (o *MCPServerClientV2) GetGrantTypesOk() (*[]string, bool)`

GetGrantTypesOk returns a tuple with the GrantTypes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrantTypes

`func (o *MCPServerClientV2) SetGrantTypes(v []string)`

SetGrantTypes sets GrantTypes field to given value.

### HasGrantTypes

`func (o *MCPServerClientV2) HasGrantTypes() bool`

HasGrantTypes returns a boolean if a field has been set.

### GetOrn

`func (o *MCPServerClientV2) GetOrn() string`

GetOrn returns the Orn field if non-nil, zero value otherwise.

### GetOrnOk

`func (o *MCPServerClientV2) GetOrnOk() (*string, bool)`

GetOrnOk returns a tuple with the Orn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrn

`func (o *MCPServerClientV2) SetOrn(v string)`

SetOrn sets Orn field to given value.


### GetStatus

`func (o *MCPServerClientV2) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *MCPServerClientV2) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *MCPServerClientV2) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetTokenEndpointAuthMethod

`func (o *MCPServerClientV2) GetTokenEndpointAuthMethod() string`

GetTokenEndpointAuthMethod returns the TokenEndpointAuthMethod field if non-nil, zero value otherwise.

### GetTokenEndpointAuthMethodOk

`func (o *MCPServerClientV2) GetTokenEndpointAuthMethodOk() (*string, bool)`

GetTokenEndpointAuthMethodOk returns a tuple with the TokenEndpointAuthMethod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokenEndpointAuthMethod

`func (o *MCPServerClientV2) SetTokenEndpointAuthMethod(v string)`

SetTokenEndpointAuthMethod sets TokenEndpointAuthMethod field to given value.

### HasTokenEndpointAuthMethod

`func (o *MCPServerClientV2) HasTokenEndpointAuthMethod() bool`

HasTokenEndpointAuthMethod returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


