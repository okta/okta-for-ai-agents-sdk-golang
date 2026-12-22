# ClientAuthSettingsResponseV2OauthClientConfiguration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RegistrationMethod** | Pointer to [**ClientAuthSettingsRegistrationMethod**](ClientAuthSettingsRegistrationMethod.md) |  | [optional] [default to CLIENTAUTHSETTINGSREGISTRATIONMETHOD_STATIC]
**ClientCredentials** | Pointer to [**ClientAuthSettingsClientCredentialsV2**](ClientAuthSettingsClientCredentialsV2.md) |  | [optional] 
**GrantTypes** | [**[]ClientAuthSettingsGrantTypeV2**](ClientAuthSettingsGrantTypeV2.md) | The OAuth 2.0 grant types used for this connection. Currently constrained to a single value.  **Valid grant types by purpose:** * &#x60;AGENT_IMPORT&#x60;: &#x60;authorization_code&#x60; or &#x60;client_credentials&#x60; * &#x60;STS&#x60;: &#x60;authorization_code&#x60; only (brokered consent requires user involvement) * &#x60;XAA&#x60;: &#x60;urn:ietf:params:oauth:grant-type:jwt-bearer&#x60; only | 
**Scopes** | Pointer to **[]string** | OAuth scopes to request when obtaining tokens. Required if the integration supports scopes. | [optional] 
**AdditionalRequestParameters** | Pointer to [**ClientAuthSettingsAdditionalRequestParametersV2**](ClientAuthSettingsAdditionalRequestParametersV2.md) |  | [optional] 

## Methods

### NewClientAuthSettingsResponseV2OauthClientConfiguration

`func NewClientAuthSettingsResponseV2OauthClientConfiguration(grantTypes []ClientAuthSettingsGrantTypeV2, ) *ClientAuthSettingsResponseV2OauthClientConfiguration`

NewClientAuthSettingsResponseV2OauthClientConfiguration instantiates a new ClientAuthSettingsResponseV2OauthClientConfiguration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientAuthSettingsResponseV2OauthClientConfigurationWithDefaults

`func NewClientAuthSettingsResponseV2OauthClientConfigurationWithDefaults() *ClientAuthSettingsResponseV2OauthClientConfiguration`

NewClientAuthSettingsResponseV2OauthClientConfigurationWithDefaults instantiates a new ClientAuthSettingsResponseV2OauthClientConfiguration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRegistrationMethod

`func (o *ClientAuthSettingsResponseV2OauthClientConfiguration) GetRegistrationMethod() ClientAuthSettingsRegistrationMethod`

GetRegistrationMethod returns the RegistrationMethod field if non-nil, zero value otherwise.

### GetRegistrationMethodOk

`func (o *ClientAuthSettingsResponseV2OauthClientConfiguration) GetRegistrationMethodOk() (*ClientAuthSettingsRegistrationMethod, bool)`

GetRegistrationMethodOk returns a tuple with the RegistrationMethod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegistrationMethod

`func (o *ClientAuthSettingsResponseV2OauthClientConfiguration) SetRegistrationMethod(v ClientAuthSettingsRegistrationMethod)`

SetRegistrationMethod sets RegistrationMethod field to given value.

### HasRegistrationMethod

`func (o *ClientAuthSettingsResponseV2OauthClientConfiguration) HasRegistrationMethod() bool`

HasRegistrationMethod returns a boolean if a field has been set.

### GetClientCredentials

`func (o *ClientAuthSettingsResponseV2OauthClientConfiguration) GetClientCredentials() ClientAuthSettingsClientCredentialsV2`

GetClientCredentials returns the ClientCredentials field if non-nil, zero value otherwise.

### GetClientCredentialsOk

`func (o *ClientAuthSettingsResponseV2OauthClientConfiguration) GetClientCredentialsOk() (*ClientAuthSettingsClientCredentialsV2, bool)`

GetClientCredentialsOk returns a tuple with the ClientCredentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientCredentials

`func (o *ClientAuthSettingsResponseV2OauthClientConfiguration) SetClientCredentials(v ClientAuthSettingsClientCredentialsV2)`

SetClientCredentials sets ClientCredentials field to given value.

### HasClientCredentials

`func (o *ClientAuthSettingsResponseV2OauthClientConfiguration) HasClientCredentials() bool`

HasClientCredentials returns a boolean if a field has been set.

### GetGrantTypes

`func (o *ClientAuthSettingsResponseV2OauthClientConfiguration) GetGrantTypes() []ClientAuthSettingsGrantTypeV2`

GetGrantTypes returns the GrantTypes field if non-nil, zero value otherwise.

### GetGrantTypesOk

`func (o *ClientAuthSettingsResponseV2OauthClientConfiguration) GetGrantTypesOk() (*[]ClientAuthSettingsGrantTypeV2, bool)`

GetGrantTypesOk returns a tuple with the GrantTypes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrantTypes

`func (o *ClientAuthSettingsResponseV2OauthClientConfiguration) SetGrantTypes(v []ClientAuthSettingsGrantTypeV2)`

SetGrantTypes sets GrantTypes field to given value.


### GetScopes

`func (o *ClientAuthSettingsResponseV2OauthClientConfiguration) GetScopes() []string`

GetScopes returns the Scopes field if non-nil, zero value otherwise.

### GetScopesOk

`func (o *ClientAuthSettingsResponseV2OauthClientConfiguration) GetScopesOk() (*[]string, bool)`

GetScopesOk returns a tuple with the Scopes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScopes

`func (o *ClientAuthSettingsResponseV2OauthClientConfiguration) SetScopes(v []string)`

SetScopes sets Scopes field to given value.

### HasScopes

`func (o *ClientAuthSettingsResponseV2OauthClientConfiguration) HasScopes() bool`

HasScopes returns a boolean if a field has been set.

### GetAdditionalRequestParameters

`func (o *ClientAuthSettingsResponseV2OauthClientConfiguration) GetAdditionalRequestParameters() ClientAuthSettingsAdditionalRequestParametersV2`

GetAdditionalRequestParameters returns the AdditionalRequestParameters field if non-nil, zero value otherwise.

### GetAdditionalRequestParametersOk

`func (o *ClientAuthSettingsResponseV2OauthClientConfiguration) GetAdditionalRequestParametersOk() (*ClientAuthSettingsAdditionalRequestParametersV2, bool)`

GetAdditionalRequestParametersOk returns a tuple with the AdditionalRequestParameters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdditionalRequestParameters

`func (o *ClientAuthSettingsResponseV2OauthClientConfiguration) SetAdditionalRequestParameters(v ClientAuthSettingsAdditionalRequestParametersV2)`

SetAdditionalRequestParameters sets AdditionalRequestParameters field to given value.

### HasAdditionalRequestParameters

`func (o *ClientAuthSettingsResponseV2OauthClientConfiguration) HasAdditionalRequestParameters() bool`

HasAdditionalRequestParameters returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


