# ClientAuthSettingsCreatableV2OauthClientConfiguration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RegistrationMethod** | Pointer to [**ClientAuthSettingsRegistrationMethod**](ClientAuthSettingsRegistrationMethod.md) |  | [optional] [default to CLIENTAUTHSETTINGSREGISTRATIONMETHOD_STATIC]
**ClientCredentials** | Pointer to [**ClientAuthSettingsClientCredentialsWriteV2**](ClientAuthSettingsClientCredentialsWriteV2.md) |  | [optional] 
**GrantTypes** | [**[]ClientAuthSettingsGrantTypeV2**](ClientAuthSettingsGrantTypeV2.md) | The OAuth 2.0 grant types used for this connection. Currently constrained to a single value.  **Valid grant types by purpose:** * &#x60;AGENT_IMPORT&#x60;: &#x60;authorization_code&#x60; or &#x60;client_credentials&#x60; * &#x60;STS&#x60;: &#x60;authorization_code&#x60; only (brokered consent requires user involvement) * &#x60;XAA&#x60;: &#x60;urn:ietf:params:oauth:grant-type:jwt-bearer&#x60; only | 
**Scopes** | Pointer to **[]string** | OAuth scopes to request when obtaining tokens. If provided, the array must contain at least one scope. Set to &#x60;null&#x60; to clear scopes (only valid for integrations that don&#39;t require scopes). | [optional] 
**AdditionalRequestParameters** | Pointer to [**ClientAuthSettingsAdditionalRequestParametersV2**](ClientAuthSettingsAdditionalRequestParametersV2.md) |  | [optional] 

## Methods

### NewClientAuthSettingsCreatableV2OauthClientConfiguration

`func NewClientAuthSettingsCreatableV2OauthClientConfiguration(grantTypes []ClientAuthSettingsGrantTypeV2, ) *ClientAuthSettingsCreatableV2OauthClientConfiguration`

NewClientAuthSettingsCreatableV2OauthClientConfiguration instantiates a new ClientAuthSettingsCreatableV2OauthClientConfiguration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientAuthSettingsCreatableV2OauthClientConfigurationWithDefaults

`func NewClientAuthSettingsCreatableV2OauthClientConfigurationWithDefaults() *ClientAuthSettingsCreatableV2OauthClientConfiguration`

NewClientAuthSettingsCreatableV2OauthClientConfigurationWithDefaults instantiates a new ClientAuthSettingsCreatableV2OauthClientConfiguration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRegistrationMethod

`func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) GetRegistrationMethod() ClientAuthSettingsRegistrationMethod`

GetRegistrationMethod returns the RegistrationMethod field if non-nil, zero value otherwise.

### GetRegistrationMethodOk

`func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) GetRegistrationMethodOk() (*ClientAuthSettingsRegistrationMethod, bool)`

GetRegistrationMethodOk returns a tuple with the RegistrationMethod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegistrationMethod

`func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) SetRegistrationMethod(v ClientAuthSettingsRegistrationMethod)`

SetRegistrationMethod sets RegistrationMethod field to given value.

### HasRegistrationMethod

`func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) HasRegistrationMethod() bool`

HasRegistrationMethod returns a boolean if a field has been set.

### GetClientCredentials

`func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) GetClientCredentials() ClientAuthSettingsClientCredentialsWriteV2`

GetClientCredentials returns the ClientCredentials field if non-nil, zero value otherwise.

### GetClientCredentialsOk

`func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) GetClientCredentialsOk() (*ClientAuthSettingsClientCredentialsWriteV2, bool)`

GetClientCredentialsOk returns a tuple with the ClientCredentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientCredentials

`func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) SetClientCredentials(v ClientAuthSettingsClientCredentialsWriteV2)`

SetClientCredentials sets ClientCredentials field to given value.

### HasClientCredentials

`func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) HasClientCredentials() bool`

HasClientCredentials returns a boolean if a field has been set.

### GetGrantTypes

`func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) GetGrantTypes() []ClientAuthSettingsGrantTypeV2`

GetGrantTypes returns the GrantTypes field if non-nil, zero value otherwise.

### GetGrantTypesOk

`func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) GetGrantTypesOk() (*[]ClientAuthSettingsGrantTypeV2, bool)`

GetGrantTypesOk returns a tuple with the GrantTypes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrantTypes

`func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) SetGrantTypes(v []ClientAuthSettingsGrantTypeV2)`

SetGrantTypes sets GrantTypes field to given value.


### GetScopes

`func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) GetScopes() []string`

GetScopes returns the Scopes field if non-nil, zero value otherwise.

### GetScopesOk

`func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) GetScopesOk() (*[]string, bool)`

GetScopesOk returns a tuple with the Scopes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScopes

`func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) SetScopes(v []string)`

SetScopes sets Scopes field to given value.

### HasScopes

`func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) HasScopes() bool`

HasScopes returns a boolean if a field has been set.

### SetScopesNil

`func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) SetScopesNil(b bool)`

 SetScopesNil sets the value for Scopes to be an explicit nil

### UnsetScopes
`func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) UnsetScopes()`

UnsetScopes ensures that no value is present for Scopes, not even an explicit nil
### GetAdditionalRequestParameters

`func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) GetAdditionalRequestParameters() ClientAuthSettingsAdditionalRequestParametersV2`

GetAdditionalRequestParameters returns the AdditionalRequestParameters field if non-nil, zero value otherwise.

### GetAdditionalRequestParametersOk

`func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) GetAdditionalRequestParametersOk() (*ClientAuthSettingsAdditionalRequestParametersV2, bool)`

GetAdditionalRequestParametersOk returns a tuple with the AdditionalRequestParameters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdditionalRequestParameters

`func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) SetAdditionalRequestParameters(v ClientAuthSettingsAdditionalRequestParametersV2)`

SetAdditionalRequestParameters sets AdditionalRequestParameters field to given value.

### HasAdditionalRequestParameters

`func (o *ClientAuthSettingsCreatableV2OauthClientConfiguration) HasAdditionalRequestParameters() bool`

HasAdditionalRequestParameters returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


