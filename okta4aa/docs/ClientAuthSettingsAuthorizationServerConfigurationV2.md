# ClientAuthSettingsAuthorizationServerConfigurationV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthorizeEndpoint** | Pointer to **string** | The custom &#x60;/authorize&#x60; endpoint URL for the authorization server. | [optional] 
**TokenEndpoint** | Pointer to **string** | The custom &#x60;/token&#x60; endpoint URL for the authorization server. | [optional] 

## Methods

### NewClientAuthSettingsAuthorizationServerConfigurationV2

`func NewClientAuthSettingsAuthorizationServerConfigurationV2() *ClientAuthSettingsAuthorizationServerConfigurationV2`

NewClientAuthSettingsAuthorizationServerConfigurationV2 instantiates a new ClientAuthSettingsAuthorizationServerConfigurationV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientAuthSettingsAuthorizationServerConfigurationV2WithDefaults

`func NewClientAuthSettingsAuthorizationServerConfigurationV2WithDefaults() *ClientAuthSettingsAuthorizationServerConfigurationV2`

NewClientAuthSettingsAuthorizationServerConfigurationV2WithDefaults instantiates a new ClientAuthSettingsAuthorizationServerConfigurationV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthorizeEndpoint

`func (o *ClientAuthSettingsAuthorizationServerConfigurationV2) GetAuthorizeEndpoint() string`

GetAuthorizeEndpoint returns the AuthorizeEndpoint field if non-nil, zero value otherwise.

### GetAuthorizeEndpointOk

`func (o *ClientAuthSettingsAuthorizationServerConfigurationV2) GetAuthorizeEndpointOk() (*string, bool)`

GetAuthorizeEndpointOk returns a tuple with the AuthorizeEndpoint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorizeEndpoint

`func (o *ClientAuthSettingsAuthorizationServerConfigurationV2) SetAuthorizeEndpoint(v string)`

SetAuthorizeEndpoint sets AuthorizeEndpoint field to given value.

### HasAuthorizeEndpoint

`func (o *ClientAuthSettingsAuthorizationServerConfigurationV2) HasAuthorizeEndpoint() bool`

HasAuthorizeEndpoint returns a boolean if a field has been set.

### GetTokenEndpoint

`func (o *ClientAuthSettingsAuthorizationServerConfigurationV2) GetTokenEndpoint() string`

GetTokenEndpoint returns the TokenEndpoint field if non-nil, zero value otherwise.

### GetTokenEndpointOk

`func (o *ClientAuthSettingsAuthorizationServerConfigurationV2) GetTokenEndpointOk() (*string, bool)`

GetTokenEndpointOk returns a tuple with the TokenEndpoint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokenEndpoint

`func (o *ClientAuthSettingsAuthorizationServerConfigurationV2) SetTokenEndpoint(v string)`

SetTokenEndpoint sets TokenEndpoint field to given value.

### HasTokenEndpoint

`func (o *ClientAuthSettingsAuthorizationServerConfigurationV2) HasTokenEndpoint() bool`

HasTokenEndpoint returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


