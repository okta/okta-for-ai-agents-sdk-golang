# MCPServerAuthorizationServerLinkV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthorizationServer** | [**ResourceServerAuthorizationServerV2**](ResourceServerAuthorizationServerV2.md) |  | 
**Created** | **time.Time** | Timestamp when the authorization server was linked to the resource server | [readonly] 
**LastUpdated** | **time.Time** | Timestamp when the link was last updated | [readonly] 
**ProtocolConfigurations** | Pointer to [**MCPServerAuthorizationServerProtocolConfigurationsV2**](MCPServerAuthorizationServerProtocolConfigurationsV2.md) |  | [optional] 

## Methods

### NewMCPServerAuthorizationServerLinkV2

`func NewMCPServerAuthorizationServerLinkV2(authorizationServer ResourceServerAuthorizationServerV2, created time.Time, lastUpdated time.Time, ) *MCPServerAuthorizationServerLinkV2`

NewMCPServerAuthorizationServerLinkV2 instantiates a new MCPServerAuthorizationServerLinkV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMCPServerAuthorizationServerLinkV2WithDefaults

`func NewMCPServerAuthorizationServerLinkV2WithDefaults() *MCPServerAuthorizationServerLinkV2`

NewMCPServerAuthorizationServerLinkV2WithDefaults instantiates a new MCPServerAuthorizationServerLinkV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthorizationServer

`func (o *MCPServerAuthorizationServerLinkV2) GetAuthorizationServer() ResourceServerAuthorizationServerV2`

GetAuthorizationServer returns the AuthorizationServer field if non-nil, zero value otherwise.

### GetAuthorizationServerOk

`func (o *MCPServerAuthorizationServerLinkV2) GetAuthorizationServerOk() (*ResourceServerAuthorizationServerV2, bool)`

GetAuthorizationServerOk returns a tuple with the AuthorizationServer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorizationServer

`func (o *MCPServerAuthorizationServerLinkV2) SetAuthorizationServer(v ResourceServerAuthorizationServerV2)`

SetAuthorizationServer sets AuthorizationServer field to given value.


### GetCreated

`func (o *MCPServerAuthorizationServerLinkV2) GetCreated() time.Time`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *MCPServerAuthorizationServerLinkV2) GetCreatedOk() (*time.Time, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *MCPServerAuthorizationServerLinkV2) SetCreated(v time.Time)`

SetCreated sets Created field to given value.


### GetLastUpdated

`func (o *MCPServerAuthorizationServerLinkV2) GetLastUpdated() time.Time`

GetLastUpdated returns the LastUpdated field if non-nil, zero value otherwise.

### GetLastUpdatedOk

`func (o *MCPServerAuthorizationServerLinkV2) GetLastUpdatedOk() (*time.Time, bool)`

GetLastUpdatedOk returns a tuple with the LastUpdated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdated

`func (o *MCPServerAuthorizationServerLinkV2) SetLastUpdated(v time.Time)`

SetLastUpdated sets LastUpdated field to given value.


### GetProtocolConfigurations

`func (o *MCPServerAuthorizationServerLinkV2) GetProtocolConfigurations() MCPServerAuthorizationServerProtocolConfigurationsV2`

GetProtocolConfigurations returns the ProtocolConfigurations field if non-nil, zero value otherwise.

### GetProtocolConfigurationsOk

`func (o *MCPServerAuthorizationServerLinkV2) GetProtocolConfigurationsOk() (*MCPServerAuthorizationServerProtocolConfigurationsV2, bool)`

GetProtocolConfigurationsOk returns a tuple with the ProtocolConfigurations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocolConfigurations

`func (o *MCPServerAuthorizationServerLinkV2) SetProtocolConfigurations(v MCPServerAuthorizationServerProtocolConfigurationsV2)`

SetProtocolConfigurations sets ProtocolConfigurations field to given value.

### HasProtocolConfigurations

`func (o *MCPServerAuthorizationServerLinkV2) HasProtocolConfigurations() bool`

HasProtocolConfigurations returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


