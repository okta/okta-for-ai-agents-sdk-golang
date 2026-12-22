# ClientAuthSettingsAdditionalRequestParametersV2Authorize

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthorizationCode** | Pointer to **map[string]string** | Additional parameters sent with &#x60;grant_type&#x3D;authorization_code&#x60; requests to the &#x60;/authorize&#x60; endpoint. | [optional] 

## Methods

### NewClientAuthSettingsAdditionalRequestParametersV2Authorize

`func NewClientAuthSettingsAdditionalRequestParametersV2Authorize() *ClientAuthSettingsAdditionalRequestParametersV2Authorize`

NewClientAuthSettingsAdditionalRequestParametersV2Authorize instantiates a new ClientAuthSettingsAdditionalRequestParametersV2Authorize object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientAuthSettingsAdditionalRequestParametersV2AuthorizeWithDefaults

`func NewClientAuthSettingsAdditionalRequestParametersV2AuthorizeWithDefaults() *ClientAuthSettingsAdditionalRequestParametersV2Authorize`

NewClientAuthSettingsAdditionalRequestParametersV2AuthorizeWithDefaults instantiates a new ClientAuthSettingsAdditionalRequestParametersV2Authorize object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthorizationCode

`func (o *ClientAuthSettingsAdditionalRequestParametersV2Authorize) GetAuthorizationCode() map[string]string`

GetAuthorizationCode returns the AuthorizationCode field if non-nil, zero value otherwise.

### GetAuthorizationCodeOk

`func (o *ClientAuthSettingsAdditionalRequestParametersV2Authorize) GetAuthorizationCodeOk() (*map[string]string, bool)`

GetAuthorizationCodeOk returns a tuple with the AuthorizationCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorizationCode

`func (o *ClientAuthSettingsAdditionalRequestParametersV2Authorize) SetAuthorizationCode(v map[string]string)`

SetAuthorizationCode sets AuthorizationCode field to given value.

### HasAuthorizationCode

`func (o *ClientAuthSettingsAdditionalRequestParametersV2Authorize) HasAuthorizationCode() bool`

HasAuthorizationCode returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


