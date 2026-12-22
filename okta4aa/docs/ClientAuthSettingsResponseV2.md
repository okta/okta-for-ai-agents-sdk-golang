# ClientAuthSettingsResponseV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthorizationServerConfiguration** | Pointer to [**ClientAuthSettingsAuthorizationServerConfigurationV2**](ClientAuthSettingsAuthorizationServerConfigurationV2.md) |  | [optional] 
**AuthorizationServerOrn** | Pointer to **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of an authorization server associated with the resource. This field is required for resources that may be associated with multiple authorization servers, such as MCP servers. | [optional] 
**Created** | **time.Time** | Timestamp when the client authentication settings were created | [readonly] 
**Id** | **string** | Unique identifier for the client authentication settings | [readonly] 
**LastUpdated** | **time.Time** | Timestamp when the client authentication settings were last updated | [readonly] 
**Name** | Pointer to **string** | A human-readable name for this client authentication settings connection. Once set, the name cannot be cleared or set to null. This is required for MCP server and API server resources. | [optional] 
**OauthClientConfiguration** | Pointer to [**ClientAuthSettingsResponseV2OauthClientConfiguration**](ClientAuthSettingsResponseV2OauthClientConfiguration.md) |  | [optional] 
**Protocol** | [**ClientAuthSettingsProtocol**](ClientAuthSettingsProtocol.md) |  | 
**Purposes** | [**[]ClientAuthSettingsPurposeV2**](ClientAuthSettingsPurposeV2.md) | The purpose of the client authentication settings. Currently constrained to a single value. This field is immutable and cannot be changed after creation. The chosen purpose determines which &#x60;grantTypes&#x60; values are valid in &#x60;oauthClientConfiguration&#x60;. See the &#x60;grantTypes&#x60; field for allowed combinations. | 
**ResourceOrn** | **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the target entity. This entity both provides authorization server resolution information and represents the consumer of the resultant OAuth tokens. Only entities which support STS connections or agent import may be referenced. | 

## Methods

### NewClientAuthSettingsResponseV2

`func NewClientAuthSettingsResponseV2(created time.Time, id string, lastUpdated time.Time, protocol ClientAuthSettingsProtocol, purposes []ClientAuthSettingsPurposeV2, resourceOrn string, ) *ClientAuthSettingsResponseV2`

NewClientAuthSettingsResponseV2 instantiates a new ClientAuthSettingsResponseV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientAuthSettingsResponseV2WithDefaults

`func NewClientAuthSettingsResponseV2WithDefaults() *ClientAuthSettingsResponseV2`

NewClientAuthSettingsResponseV2WithDefaults instantiates a new ClientAuthSettingsResponseV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthorizationServerConfiguration

`func (o *ClientAuthSettingsResponseV2) GetAuthorizationServerConfiguration() ClientAuthSettingsAuthorizationServerConfigurationV2`

GetAuthorizationServerConfiguration returns the AuthorizationServerConfiguration field if non-nil, zero value otherwise.

### GetAuthorizationServerConfigurationOk

`func (o *ClientAuthSettingsResponseV2) GetAuthorizationServerConfigurationOk() (*ClientAuthSettingsAuthorizationServerConfigurationV2, bool)`

GetAuthorizationServerConfigurationOk returns a tuple with the AuthorizationServerConfiguration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorizationServerConfiguration

`func (o *ClientAuthSettingsResponseV2) SetAuthorizationServerConfiguration(v ClientAuthSettingsAuthorizationServerConfigurationV2)`

SetAuthorizationServerConfiguration sets AuthorizationServerConfiguration field to given value.

### HasAuthorizationServerConfiguration

`func (o *ClientAuthSettingsResponseV2) HasAuthorizationServerConfiguration() bool`

HasAuthorizationServerConfiguration returns a boolean if a field has been set.

### GetAuthorizationServerOrn

`func (o *ClientAuthSettingsResponseV2) GetAuthorizationServerOrn() string`

GetAuthorizationServerOrn returns the AuthorizationServerOrn field if non-nil, zero value otherwise.

### GetAuthorizationServerOrnOk

`func (o *ClientAuthSettingsResponseV2) GetAuthorizationServerOrnOk() (*string, bool)`

GetAuthorizationServerOrnOk returns a tuple with the AuthorizationServerOrn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorizationServerOrn

`func (o *ClientAuthSettingsResponseV2) SetAuthorizationServerOrn(v string)`

SetAuthorizationServerOrn sets AuthorizationServerOrn field to given value.

### HasAuthorizationServerOrn

`func (o *ClientAuthSettingsResponseV2) HasAuthorizationServerOrn() bool`

HasAuthorizationServerOrn returns a boolean if a field has been set.

### GetCreated

`func (o *ClientAuthSettingsResponseV2) GetCreated() time.Time`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *ClientAuthSettingsResponseV2) GetCreatedOk() (*time.Time, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *ClientAuthSettingsResponseV2) SetCreated(v time.Time)`

SetCreated sets Created field to given value.


### GetId

`func (o *ClientAuthSettingsResponseV2) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ClientAuthSettingsResponseV2) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ClientAuthSettingsResponseV2) SetId(v string)`

SetId sets Id field to given value.


### GetLastUpdated

`func (o *ClientAuthSettingsResponseV2) GetLastUpdated() time.Time`

GetLastUpdated returns the LastUpdated field if non-nil, zero value otherwise.

### GetLastUpdatedOk

`func (o *ClientAuthSettingsResponseV2) GetLastUpdatedOk() (*time.Time, bool)`

GetLastUpdatedOk returns a tuple with the LastUpdated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdated

`func (o *ClientAuthSettingsResponseV2) SetLastUpdated(v time.Time)`

SetLastUpdated sets LastUpdated field to given value.


### GetName

`func (o *ClientAuthSettingsResponseV2) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ClientAuthSettingsResponseV2) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ClientAuthSettingsResponseV2) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ClientAuthSettingsResponseV2) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOauthClientConfiguration

`func (o *ClientAuthSettingsResponseV2) GetOauthClientConfiguration() ClientAuthSettingsResponseV2OauthClientConfiguration`

GetOauthClientConfiguration returns the OauthClientConfiguration field if non-nil, zero value otherwise.

### GetOauthClientConfigurationOk

`func (o *ClientAuthSettingsResponseV2) GetOauthClientConfigurationOk() (*ClientAuthSettingsResponseV2OauthClientConfiguration, bool)`

GetOauthClientConfigurationOk returns a tuple with the OauthClientConfiguration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOauthClientConfiguration

`func (o *ClientAuthSettingsResponseV2) SetOauthClientConfiguration(v ClientAuthSettingsResponseV2OauthClientConfiguration)`

SetOauthClientConfiguration sets OauthClientConfiguration field to given value.

### HasOauthClientConfiguration

`func (o *ClientAuthSettingsResponseV2) HasOauthClientConfiguration() bool`

HasOauthClientConfiguration returns a boolean if a field has been set.

### GetProtocol

`func (o *ClientAuthSettingsResponseV2) GetProtocol() ClientAuthSettingsProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *ClientAuthSettingsResponseV2) GetProtocolOk() (*ClientAuthSettingsProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *ClientAuthSettingsResponseV2) SetProtocol(v ClientAuthSettingsProtocol)`

SetProtocol sets Protocol field to given value.


### GetPurposes

`func (o *ClientAuthSettingsResponseV2) GetPurposes() []ClientAuthSettingsPurposeV2`

GetPurposes returns the Purposes field if non-nil, zero value otherwise.

### GetPurposesOk

`func (o *ClientAuthSettingsResponseV2) GetPurposesOk() (*[]ClientAuthSettingsPurposeV2, bool)`

GetPurposesOk returns a tuple with the Purposes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPurposes

`func (o *ClientAuthSettingsResponseV2) SetPurposes(v []ClientAuthSettingsPurposeV2)`

SetPurposes sets Purposes field to given value.


### GetResourceOrn

`func (o *ClientAuthSettingsResponseV2) GetResourceOrn() string`

GetResourceOrn returns the ResourceOrn field if non-nil, zero value otherwise.

### GetResourceOrnOk

`func (o *ClientAuthSettingsResponseV2) GetResourceOrnOk() (*string, bool)`

GetResourceOrnOk returns a tuple with the ResourceOrn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceOrn

`func (o *ClientAuthSettingsResponseV2) SetResourceOrn(v string)`

SetResourceOrn sets ResourceOrn field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


