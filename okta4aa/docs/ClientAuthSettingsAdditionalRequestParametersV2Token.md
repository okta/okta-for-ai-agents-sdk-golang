# ClientAuthSettingsAdditionalRequestParametersV2Token

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthorizationCode** | Pointer to **map[string]string** | Additional parameters sent with &#x60;grant_type&#x3D;authorization_code&#x60; requests to the &#x60;/token&#x60; endpoint. | [optional] 
**RefreshToken** | Pointer to **map[string]string** | Additional parameters sent with &#x60;grant_type&#x3D;refresh_token&#x60; requests to the &#x60;/token&#x60; endpoint. | [optional] 
**ClientCredentials** | Pointer to **map[string]string** | Additional parameters sent with &#x60;grant_type&#x3D;client_credentials&#x60; requests to the &#x60;/token&#x60; endpoint. | [optional] 
**UrnIetfParamsOauthGrantTypeJwtBearer** | Pointer to **map[string]string** | Additional parameters sent with JWT Bearer assertion grant requests to the &#x60;/token&#x60; endpoint. | [optional] 

## Methods

### NewClientAuthSettingsAdditionalRequestParametersV2Token

`func NewClientAuthSettingsAdditionalRequestParametersV2Token() *ClientAuthSettingsAdditionalRequestParametersV2Token`

NewClientAuthSettingsAdditionalRequestParametersV2Token instantiates a new ClientAuthSettingsAdditionalRequestParametersV2Token object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientAuthSettingsAdditionalRequestParametersV2TokenWithDefaults

`func NewClientAuthSettingsAdditionalRequestParametersV2TokenWithDefaults() *ClientAuthSettingsAdditionalRequestParametersV2Token`

NewClientAuthSettingsAdditionalRequestParametersV2TokenWithDefaults instantiates a new ClientAuthSettingsAdditionalRequestParametersV2Token object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthorizationCode

`func (o *ClientAuthSettingsAdditionalRequestParametersV2Token) GetAuthorizationCode() map[string]string`

GetAuthorizationCode returns the AuthorizationCode field if non-nil, zero value otherwise.

### GetAuthorizationCodeOk

`func (o *ClientAuthSettingsAdditionalRequestParametersV2Token) GetAuthorizationCodeOk() (*map[string]string, bool)`

GetAuthorizationCodeOk returns a tuple with the AuthorizationCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorizationCode

`func (o *ClientAuthSettingsAdditionalRequestParametersV2Token) SetAuthorizationCode(v map[string]string)`

SetAuthorizationCode sets AuthorizationCode field to given value.

### HasAuthorizationCode

`func (o *ClientAuthSettingsAdditionalRequestParametersV2Token) HasAuthorizationCode() bool`

HasAuthorizationCode returns a boolean if a field has been set.

### GetRefreshToken

`func (o *ClientAuthSettingsAdditionalRequestParametersV2Token) GetRefreshToken() map[string]string`

GetRefreshToken returns the RefreshToken field if non-nil, zero value otherwise.

### GetRefreshTokenOk

`func (o *ClientAuthSettingsAdditionalRequestParametersV2Token) GetRefreshTokenOk() (*map[string]string, bool)`

GetRefreshTokenOk returns a tuple with the RefreshToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefreshToken

`func (o *ClientAuthSettingsAdditionalRequestParametersV2Token) SetRefreshToken(v map[string]string)`

SetRefreshToken sets RefreshToken field to given value.

### HasRefreshToken

`func (o *ClientAuthSettingsAdditionalRequestParametersV2Token) HasRefreshToken() bool`

HasRefreshToken returns a boolean if a field has been set.

### GetClientCredentials

`func (o *ClientAuthSettingsAdditionalRequestParametersV2Token) GetClientCredentials() map[string]string`

GetClientCredentials returns the ClientCredentials field if non-nil, zero value otherwise.

### GetClientCredentialsOk

`func (o *ClientAuthSettingsAdditionalRequestParametersV2Token) GetClientCredentialsOk() (*map[string]string, bool)`

GetClientCredentialsOk returns a tuple with the ClientCredentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientCredentials

`func (o *ClientAuthSettingsAdditionalRequestParametersV2Token) SetClientCredentials(v map[string]string)`

SetClientCredentials sets ClientCredentials field to given value.

### HasClientCredentials

`func (o *ClientAuthSettingsAdditionalRequestParametersV2Token) HasClientCredentials() bool`

HasClientCredentials returns a boolean if a field has been set.

### GetUrnIetfParamsOauthGrantTypeJwtBearer

`func (o *ClientAuthSettingsAdditionalRequestParametersV2Token) GetUrnIetfParamsOauthGrantTypeJwtBearer() map[string]string`

GetUrnIetfParamsOauthGrantTypeJwtBearer returns the UrnIetfParamsOauthGrantTypeJwtBearer field if non-nil, zero value otherwise.

### GetUrnIetfParamsOauthGrantTypeJwtBearerOk

`func (o *ClientAuthSettingsAdditionalRequestParametersV2Token) GetUrnIetfParamsOauthGrantTypeJwtBearerOk() (*map[string]string, bool)`

GetUrnIetfParamsOauthGrantTypeJwtBearerOk returns a tuple with the UrnIetfParamsOauthGrantTypeJwtBearer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrnIetfParamsOauthGrantTypeJwtBearer

`func (o *ClientAuthSettingsAdditionalRequestParametersV2Token) SetUrnIetfParamsOauthGrantTypeJwtBearer(v map[string]string)`

SetUrnIetfParamsOauthGrantTypeJwtBearer sets UrnIetfParamsOauthGrantTypeJwtBearer field to given value.

### HasUrnIetfParamsOauthGrantTypeJwtBearer

`func (o *ClientAuthSettingsAdditionalRequestParametersV2Token) HasUrnIetfParamsOauthGrantTypeJwtBearer() bool`

HasUrnIetfParamsOauthGrantTypeJwtBearer returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


