# ClientAuthSettingsCreatableV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthorizationServerConfiguration** | Pointer to [**ClientAuthSettingsAuthorizationServerConfigurationV2**](ClientAuthSettingsAuthorizationServerConfigurationV2.md) |  | [optional] 
**AuthorizationServerOrn** | Pointer to **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of an authorization server associated with the resource. This field is required for resources that may be associated with multiple authorization servers, such as MCP servers. | [optional] 
**Name** | Pointer to **string** | A human-readable name for this client authentication settings connection. Once set, the name cannot be cleared or set to null. This is required for MCP server and API server resources. | [optional] 
**OauthClientConfiguration** | Pointer to [**ClientAuthSettingsCreatableV2OauthClientConfiguration**](ClientAuthSettingsCreatableV2OauthClientConfiguration.md) |  | [optional] 
**Protocol** | [**ClientAuthSettingsProtocol**](ClientAuthSettingsProtocol.md) |  | 
**Purposes** | [**[]ClientAuthSettingsPurposeV2**](ClientAuthSettingsPurposeV2.md) | The purpose of the client authentication settings. Currently constrained to a single value. This field is immutable and cannot be changed after creation. The chosen purpose determines which &#x60;grantTypes&#x60; values are valid in &#x60;oauthClientConfiguration&#x60;. See the &#x60;grantTypes&#x60; field for allowed combinations. | 
**ResourceOrn** | **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the target entity. This entity both provides authorization server resolution information and represents the consumer of the resultant OAuth tokens. Only entities which support STS connections or agent import may be referenced. | 

## Methods

### NewClientAuthSettingsCreatableV2

`func NewClientAuthSettingsCreatableV2(protocol ClientAuthSettingsProtocol, purposes []ClientAuthSettingsPurposeV2, resourceOrn string, ) *ClientAuthSettingsCreatableV2`

NewClientAuthSettingsCreatableV2 instantiates a new ClientAuthSettingsCreatableV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientAuthSettingsCreatableV2WithDefaults

`func NewClientAuthSettingsCreatableV2WithDefaults() *ClientAuthSettingsCreatableV2`

NewClientAuthSettingsCreatableV2WithDefaults instantiates a new ClientAuthSettingsCreatableV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthorizationServerConfiguration

`func (o *ClientAuthSettingsCreatableV2) GetAuthorizationServerConfiguration() ClientAuthSettingsAuthorizationServerConfigurationV2`

GetAuthorizationServerConfiguration returns the AuthorizationServerConfiguration field if non-nil, zero value otherwise.

### GetAuthorizationServerConfigurationOk

`func (o *ClientAuthSettingsCreatableV2) GetAuthorizationServerConfigurationOk() (*ClientAuthSettingsAuthorizationServerConfigurationV2, bool)`

GetAuthorizationServerConfigurationOk returns a tuple with the AuthorizationServerConfiguration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorizationServerConfiguration

`func (o *ClientAuthSettingsCreatableV2) SetAuthorizationServerConfiguration(v ClientAuthSettingsAuthorizationServerConfigurationV2)`

SetAuthorizationServerConfiguration sets AuthorizationServerConfiguration field to given value.

### HasAuthorizationServerConfiguration

`func (o *ClientAuthSettingsCreatableV2) HasAuthorizationServerConfiguration() bool`

HasAuthorizationServerConfiguration returns a boolean if a field has been set.

### GetAuthorizationServerOrn

`func (o *ClientAuthSettingsCreatableV2) GetAuthorizationServerOrn() string`

GetAuthorizationServerOrn returns the AuthorizationServerOrn field if non-nil, zero value otherwise.

### GetAuthorizationServerOrnOk

`func (o *ClientAuthSettingsCreatableV2) GetAuthorizationServerOrnOk() (*string, bool)`

GetAuthorizationServerOrnOk returns a tuple with the AuthorizationServerOrn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorizationServerOrn

`func (o *ClientAuthSettingsCreatableV2) SetAuthorizationServerOrn(v string)`

SetAuthorizationServerOrn sets AuthorizationServerOrn field to given value.

### HasAuthorizationServerOrn

`func (o *ClientAuthSettingsCreatableV2) HasAuthorizationServerOrn() bool`

HasAuthorizationServerOrn returns a boolean if a field has been set.

### GetName

`func (o *ClientAuthSettingsCreatableV2) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ClientAuthSettingsCreatableV2) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ClientAuthSettingsCreatableV2) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ClientAuthSettingsCreatableV2) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOauthClientConfiguration

`func (o *ClientAuthSettingsCreatableV2) GetOauthClientConfiguration() ClientAuthSettingsCreatableV2OauthClientConfiguration`

GetOauthClientConfiguration returns the OauthClientConfiguration field if non-nil, zero value otherwise.

### GetOauthClientConfigurationOk

`func (o *ClientAuthSettingsCreatableV2) GetOauthClientConfigurationOk() (*ClientAuthSettingsCreatableV2OauthClientConfiguration, bool)`

GetOauthClientConfigurationOk returns a tuple with the OauthClientConfiguration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOauthClientConfiguration

`func (o *ClientAuthSettingsCreatableV2) SetOauthClientConfiguration(v ClientAuthSettingsCreatableV2OauthClientConfiguration)`

SetOauthClientConfiguration sets OauthClientConfiguration field to given value.

### HasOauthClientConfiguration

`func (o *ClientAuthSettingsCreatableV2) HasOauthClientConfiguration() bool`

HasOauthClientConfiguration returns a boolean if a field has been set.

### GetProtocol

`func (o *ClientAuthSettingsCreatableV2) GetProtocol() ClientAuthSettingsProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *ClientAuthSettingsCreatableV2) GetProtocolOk() (*ClientAuthSettingsProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *ClientAuthSettingsCreatableV2) SetProtocol(v ClientAuthSettingsProtocol)`

SetProtocol sets Protocol field to given value.


### GetPurposes

`func (o *ClientAuthSettingsCreatableV2) GetPurposes() []ClientAuthSettingsPurposeV2`

GetPurposes returns the Purposes field if non-nil, zero value otherwise.

### GetPurposesOk

`func (o *ClientAuthSettingsCreatableV2) GetPurposesOk() (*[]ClientAuthSettingsPurposeV2, bool)`

GetPurposesOk returns a tuple with the Purposes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPurposes

`func (o *ClientAuthSettingsCreatableV2) SetPurposes(v []ClientAuthSettingsPurposeV2)`

SetPurposes sets Purposes field to given value.


### GetResourceOrn

`func (o *ClientAuthSettingsCreatableV2) GetResourceOrn() string`

GetResourceOrn returns the ResourceOrn field if non-nil, zero value otherwise.

### GetResourceOrnOk

`func (o *ClientAuthSettingsCreatableV2) GetResourceOrnOk() (*string, bool)`

GetResourceOrnOk returns a tuple with the ResourceOrn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceOrn

`func (o *ClientAuthSettingsCreatableV2) SetResourceOrn(v string)`

SetResourceOrn sets ResourceOrn field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


