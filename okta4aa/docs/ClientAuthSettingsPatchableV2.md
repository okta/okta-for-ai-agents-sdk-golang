# ClientAuthSettingsPatchableV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthorizationServerConfiguration** | Pointer to [**NullableClientAuthSettingsPatchableV2AuthorizationServerConfiguration**](ClientAuthSettingsPatchableV2AuthorizationServerConfiguration.md) |  | [optional] 
**Name** | Pointer to **string** | A human-readable name for this client authentication settings connection. Once set, the name cannot be cleared or set to null. This is required for MCP server and API server resources. | [optional] 
**OauthClientConfiguration** | Pointer to [**NullableClientAuthSettingsPatchableV2OauthClientConfiguration**](ClientAuthSettingsPatchableV2OauthClientConfiguration.md) |  | [optional] 

## Methods

### NewClientAuthSettingsPatchableV2

`func NewClientAuthSettingsPatchableV2() *ClientAuthSettingsPatchableV2`

NewClientAuthSettingsPatchableV2 instantiates a new ClientAuthSettingsPatchableV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientAuthSettingsPatchableV2WithDefaults

`func NewClientAuthSettingsPatchableV2WithDefaults() *ClientAuthSettingsPatchableV2`

NewClientAuthSettingsPatchableV2WithDefaults instantiates a new ClientAuthSettingsPatchableV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthorizationServerConfiguration

`func (o *ClientAuthSettingsPatchableV2) GetAuthorizationServerConfiguration() ClientAuthSettingsPatchableV2AuthorizationServerConfiguration`

GetAuthorizationServerConfiguration returns the AuthorizationServerConfiguration field if non-nil, zero value otherwise.

### GetAuthorizationServerConfigurationOk

`func (o *ClientAuthSettingsPatchableV2) GetAuthorizationServerConfigurationOk() (*ClientAuthSettingsPatchableV2AuthorizationServerConfiguration, bool)`

GetAuthorizationServerConfigurationOk returns a tuple with the AuthorizationServerConfiguration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorizationServerConfiguration

`func (o *ClientAuthSettingsPatchableV2) SetAuthorizationServerConfiguration(v ClientAuthSettingsPatchableV2AuthorizationServerConfiguration)`

SetAuthorizationServerConfiguration sets AuthorizationServerConfiguration field to given value.

### HasAuthorizationServerConfiguration

`func (o *ClientAuthSettingsPatchableV2) HasAuthorizationServerConfiguration() bool`

HasAuthorizationServerConfiguration returns a boolean if a field has been set.

### SetAuthorizationServerConfigurationNil

`func (o *ClientAuthSettingsPatchableV2) SetAuthorizationServerConfigurationNil(b bool)`

 SetAuthorizationServerConfigurationNil sets the value for AuthorizationServerConfiguration to be an explicit nil

### UnsetAuthorizationServerConfiguration
`func (o *ClientAuthSettingsPatchableV2) UnsetAuthorizationServerConfiguration()`

UnsetAuthorizationServerConfiguration ensures that no value is present for AuthorizationServerConfiguration, not even an explicit nil
### GetName

`func (o *ClientAuthSettingsPatchableV2) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ClientAuthSettingsPatchableV2) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ClientAuthSettingsPatchableV2) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ClientAuthSettingsPatchableV2) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOauthClientConfiguration

`func (o *ClientAuthSettingsPatchableV2) GetOauthClientConfiguration() ClientAuthSettingsPatchableV2OauthClientConfiguration`

GetOauthClientConfiguration returns the OauthClientConfiguration field if non-nil, zero value otherwise.

### GetOauthClientConfigurationOk

`func (o *ClientAuthSettingsPatchableV2) GetOauthClientConfigurationOk() (*ClientAuthSettingsPatchableV2OauthClientConfiguration, bool)`

GetOauthClientConfigurationOk returns a tuple with the OauthClientConfiguration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOauthClientConfiguration

`func (o *ClientAuthSettingsPatchableV2) SetOauthClientConfiguration(v ClientAuthSettingsPatchableV2OauthClientConfiguration)`

SetOauthClientConfiguration sets OauthClientConfiguration field to given value.

### HasOauthClientConfiguration

`func (o *ClientAuthSettingsPatchableV2) HasOauthClientConfiguration() bool`

HasOauthClientConfiguration returns a boolean if a field has been set.

### SetOauthClientConfigurationNil

`func (o *ClientAuthSettingsPatchableV2) SetOauthClientConfigurationNil(b bool)`

 SetOauthClientConfigurationNil sets the value for OauthClientConfiguration to be an explicit nil

### UnsetOauthClientConfiguration
`func (o *ClientAuthSettingsPatchableV2) UnsetOauthClientConfiguration()`

UnsetOauthClientConfiguration ensures that no value is present for OauthClientConfiguration, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


