# LinkMCPServerAuthorizationServerRequestV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Orn** | **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of an existing Okta custom or external authorization server | 
**ProtocolConfigurations** | Pointer to [**MCPServerAuthorizationServerProtocolConfigurationsV2**](MCPServerAuthorizationServerProtocolConfigurationsV2.md) |  | [optional] 

## Methods

### NewLinkMCPServerAuthorizationServerRequestV2

`func NewLinkMCPServerAuthorizationServerRequestV2(orn string, ) *LinkMCPServerAuthorizationServerRequestV2`

NewLinkMCPServerAuthorizationServerRequestV2 instantiates a new LinkMCPServerAuthorizationServerRequestV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLinkMCPServerAuthorizationServerRequestV2WithDefaults

`func NewLinkMCPServerAuthorizationServerRequestV2WithDefaults() *LinkMCPServerAuthorizationServerRequestV2`

NewLinkMCPServerAuthorizationServerRequestV2WithDefaults instantiates a new LinkMCPServerAuthorizationServerRequestV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOrn

`func (o *LinkMCPServerAuthorizationServerRequestV2) GetOrn() string`

GetOrn returns the Orn field if non-nil, zero value otherwise.

### GetOrnOk

`func (o *LinkMCPServerAuthorizationServerRequestV2) GetOrnOk() (*string, bool)`

GetOrnOk returns a tuple with the Orn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrn

`func (o *LinkMCPServerAuthorizationServerRequestV2) SetOrn(v string)`

SetOrn sets Orn field to given value.


### GetProtocolConfigurations

`func (o *LinkMCPServerAuthorizationServerRequestV2) GetProtocolConfigurations() MCPServerAuthorizationServerProtocolConfigurationsV2`

GetProtocolConfigurations returns the ProtocolConfigurations field if non-nil, zero value otherwise.

### GetProtocolConfigurationsOk

`func (o *LinkMCPServerAuthorizationServerRequestV2) GetProtocolConfigurationsOk() (*MCPServerAuthorizationServerProtocolConfigurationsV2, bool)`

GetProtocolConfigurationsOk returns a tuple with the ProtocolConfigurations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocolConfigurations

`func (o *LinkMCPServerAuthorizationServerRequestV2) SetProtocolConfigurations(v MCPServerAuthorizationServerProtocolConfigurationsV2)`

SetProtocolConfigurations sets ProtocolConfigurations field to given value.

### HasProtocolConfigurations

`func (o *LinkMCPServerAuthorizationServerRequestV2) HasProtocolConfigurations() bool`

HasProtocolConfigurations returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


