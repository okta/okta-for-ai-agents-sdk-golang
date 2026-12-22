# ClientAuthSettingsPatchableV2AuthorizationServerConfiguration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthorizeEndpoint** | Pointer to **string** | The custom &#x60;/authorize&#x60; endpoint URL for the authorization server. | [optional] 
**TokenEndpoint** | Pointer to **string** | The custom &#x60;/token&#x60; endpoint URL for the authorization server. | [optional] 

## Methods

### NewClientAuthSettingsPatchableV2AuthorizationServerConfiguration

`func NewClientAuthSettingsPatchableV2AuthorizationServerConfiguration() *ClientAuthSettingsPatchableV2AuthorizationServerConfiguration`

NewClientAuthSettingsPatchableV2AuthorizationServerConfiguration instantiates a new ClientAuthSettingsPatchableV2AuthorizationServerConfiguration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientAuthSettingsPatchableV2AuthorizationServerConfigurationWithDefaults

`func NewClientAuthSettingsPatchableV2AuthorizationServerConfigurationWithDefaults() *ClientAuthSettingsPatchableV2AuthorizationServerConfiguration`

NewClientAuthSettingsPatchableV2AuthorizationServerConfigurationWithDefaults instantiates a new ClientAuthSettingsPatchableV2AuthorizationServerConfiguration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthorizeEndpoint

`func (o *ClientAuthSettingsPatchableV2AuthorizationServerConfiguration) GetAuthorizeEndpoint() string`

GetAuthorizeEndpoint returns the AuthorizeEndpoint field if non-nil, zero value otherwise.

### GetAuthorizeEndpointOk

`func (o *ClientAuthSettingsPatchableV2AuthorizationServerConfiguration) GetAuthorizeEndpointOk() (*string, bool)`

GetAuthorizeEndpointOk returns a tuple with the AuthorizeEndpoint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorizeEndpoint

`func (o *ClientAuthSettingsPatchableV2AuthorizationServerConfiguration) SetAuthorizeEndpoint(v string)`

SetAuthorizeEndpoint sets AuthorizeEndpoint field to given value.

### HasAuthorizeEndpoint

`func (o *ClientAuthSettingsPatchableV2AuthorizationServerConfiguration) HasAuthorizeEndpoint() bool`

HasAuthorizeEndpoint returns a boolean if a field has been set.

### GetTokenEndpoint

`func (o *ClientAuthSettingsPatchableV2AuthorizationServerConfiguration) GetTokenEndpoint() string`

GetTokenEndpoint returns the TokenEndpoint field if non-nil, zero value otherwise.

### GetTokenEndpointOk

`func (o *ClientAuthSettingsPatchableV2AuthorizationServerConfiguration) GetTokenEndpointOk() (*string, bool)`

GetTokenEndpointOk returns a tuple with the TokenEndpoint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokenEndpoint

`func (o *ClientAuthSettingsPatchableV2AuthorizationServerConfiguration) SetTokenEndpoint(v string)`

SetTokenEndpoint sets TokenEndpoint field to given value.

### HasTokenEndpoint

`func (o *ClientAuthSettingsPatchableV2AuthorizationServerConfiguration) HasTokenEndpoint() bool`

HasTokenEndpoint returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


