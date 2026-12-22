# ClientAuthSettingsPatchableV2OauthClientConfiguration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClientCredentials** | Pointer to [**ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials**](ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials.md) |  | [optional] 
**Scopes** | Pointer to **[]string** | OAuth scopes to request when obtaining tokens. If provided, the array must contain at least one scope. Set to &#x60;null&#x60; to clear scopes (only valid for integrations that don&#39;t require scopes). | [optional] 
**AdditionalRequestParameters** | Pointer to [**NullableClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters**](ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters.md) |  | [optional] 

## Methods

### NewClientAuthSettingsPatchableV2OauthClientConfiguration

`func NewClientAuthSettingsPatchableV2OauthClientConfiguration() *ClientAuthSettingsPatchableV2OauthClientConfiguration`

NewClientAuthSettingsPatchableV2OauthClientConfiguration instantiates a new ClientAuthSettingsPatchableV2OauthClientConfiguration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientAuthSettingsPatchableV2OauthClientConfigurationWithDefaults

`func NewClientAuthSettingsPatchableV2OauthClientConfigurationWithDefaults() *ClientAuthSettingsPatchableV2OauthClientConfiguration`

NewClientAuthSettingsPatchableV2OauthClientConfigurationWithDefaults instantiates a new ClientAuthSettingsPatchableV2OauthClientConfiguration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClientCredentials

`func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) GetClientCredentials() ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials`

GetClientCredentials returns the ClientCredentials field if non-nil, zero value otherwise.

### GetClientCredentialsOk

`func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) GetClientCredentialsOk() (*ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials, bool)`

GetClientCredentialsOk returns a tuple with the ClientCredentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientCredentials

`func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) SetClientCredentials(v ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials)`

SetClientCredentials sets ClientCredentials field to given value.

### HasClientCredentials

`func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) HasClientCredentials() bool`

HasClientCredentials returns a boolean if a field has been set.

### GetScopes

`func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) GetScopes() []string`

GetScopes returns the Scopes field if non-nil, zero value otherwise.

### GetScopesOk

`func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) GetScopesOk() (*[]string, bool)`

GetScopesOk returns a tuple with the Scopes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScopes

`func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) SetScopes(v []string)`

SetScopes sets Scopes field to given value.

### HasScopes

`func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) HasScopes() bool`

HasScopes returns a boolean if a field has been set.

### SetScopesNil

`func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) SetScopesNil(b bool)`

 SetScopesNil sets the value for Scopes to be an explicit nil

### UnsetScopes
`func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) UnsetScopes()`

UnsetScopes ensures that no value is present for Scopes, not even an explicit nil
### GetAdditionalRequestParameters

`func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) GetAdditionalRequestParameters() ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters`

GetAdditionalRequestParameters returns the AdditionalRequestParameters field if non-nil, zero value otherwise.

### GetAdditionalRequestParametersOk

`func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) GetAdditionalRequestParametersOk() (*ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters, bool)`

GetAdditionalRequestParametersOk returns a tuple with the AdditionalRequestParameters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdditionalRequestParameters

`func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) SetAdditionalRequestParameters(v ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParameters)`

SetAdditionalRequestParameters sets AdditionalRequestParameters field to given value.

### HasAdditionalRequestParameters

`func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) HasAdditionalRequestParameters() bool`

HasAdditionalRequestParameters returns a boolean if a field has been set.

### SetAdditionalRequestParametersNil

`func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) SetAdditionalRequestParametersNil(b bool)`

 SetAdditionalRequestParametersNil sets the value for AdditionalRequestParameters to be an explicit nil

### UnsetAdditionalRequestParameters
`func (o *ClientAuthSettingsPatchableV2OauthClientConfiguration) UnsetAdditionalRequestParameters()`

UnsetAdditionalRequestParameters ensures that no value is present for AdditionalRequestParameters, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


