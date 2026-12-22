# ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthorizationCode** | Pointer to **map[string]string** | Additional parameters sent with &#x60;grant_type&#x3D;authorization_code&#x60; requests to the &#x60;/token&#x60; endpoint. | [optional] 
**RefreshToken** | Pointer to **map[string]string** | Additional parameters sent with &#x60;grant_type&#x3D;refresh_token&#x60; requests to the &#x60;/token&#x60; endpoint. | [optional] 
**ClientCredentials** | Pointer to **map[string]string** | Additional parameters sent with &#x60;grant_type&#x3D;client_credentials&#x60; requests to the &#x60;/token&#x60; endpoint. | [optional] 
**UrnIetfParamsOauthGrantTypeJwtBearer** | Pointer to **map[string]string** | Additional parameters sent with JWT Bearer assertion grant requests to the &#x60;/token&#x60; endpoint. | [optional] 

## Methods

### NewClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken

`func NewClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken() *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken`

NewClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken instantiates a new ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersTokenWithDefaults

`func NewClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersTokenWithDefaults() *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken`

NewClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersTokenWithDefaults instantiates a new ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthorizationCode

`func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) GetAuthorizationCode() map[string]string`

GetAuthorizationCode returns the AuthorizationCode field if non-nil, zero value otherwise.

### GetAuthorizationCodeOk

`func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) GetAuthorizationCodeOk() (*map[string]string, bool)`

GetAuthorizationCodeOk returns a tuple with the AuthorizationCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorizationCode

`func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) SetAuthorizationCode(v map[string]string)`

SetAuthorizationCode sets AuthorizationCode field to given value.

### HasAuthorizationCode

`func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) HasAuthorizationCode() bool`

HasAuthorizationCode returns a boolean if a field has been set.

### GetRefreshToken

`func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) GetRefreshToken() map[string]string`

GetRefreshToken returns the RefreshToken field if non-nil, zero value otherwise.

### GetRefreshTokenOk

`func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) GetRefreshTokenOk() (*map[string]string, bool)`

GetRefreshTokenOk returns a tuple with the RefreshToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefreshToken

`func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) SetRefreshToken(v map[string]string)`

SetRefreshToken sets RefreshToken field to given value.

### HasRefreshToken

`func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) HasRefreshToken() bool`

HasRefreshToken returns a boolean if a field has been set.

### GetClientCredentials

`func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) GetClientCredentials() map[string]string`

GetClientCredentials returns the ClientCredentials field if non-nil, zero value otherwise.

### GetClientCredentialsOk

`func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) GetClientCredentialsOk() (*map[string]string, bool)`

GetClientCredentialsOk returns a tuple with the ClientCredentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientCredentials

`func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) SetClientCredentials(v map[string]string)`

SetClientCredentials sets ClientCredentials field to given value.

### HasClientCredentials

`func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) HasClientCredentials() bool`

HasClientCredentials returns a boolean if a field has been set.

### GetUrnIetfParamsOauthGrantTypeJwtBearer

`func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) GetUrnIetfParamsOauthGrantTypeJwtBearer() map[string]string`

GetUrnIetfParamsOauthGrantTypeJwtBearer returns the UrnIetfParamsOauthGrantTypeJwtBearer field if non-nil, zero value otherwise.

### GetUrnIetfParamsOauthGrantTypeJwtBearerOk

`func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) GetUrnIetfParamsOauthGrantTypeJwtBearerOk() (*map[string]string, bool)`

GetUrnIetfParamsOauthGrantTypeJwtBearerOk returns a tuple with the UrnIetfParamsOauthGrantTypeJwtBearer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrnIetfParamsOauthGrantTypeJwtBearer

`func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) SetUrnIetfParamsOauthGrantTypeJwtBearer(v map[string]string)`

SetUrnIetfParamsOauthGrantTypeJwtBearer sets UrnIetfParamsOauthGrantTypeJwtBearer field to given value.

### HasUrnIetfParamsOauthGrantTypeJwtBearer

`func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationAdditionalRequestParametersToken) HasUrnIetfParamsOauthGrantTypeJwtBearer() bool`

HasUrnIetfParamsOauthGrantTypeJwtBearer returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


