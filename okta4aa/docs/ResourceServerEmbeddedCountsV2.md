# ResourceServerEmbeddedCountsV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthorizationServers** | **int32** | Number of authorization servers linked to the resource server | [readonly] 
**ClientAuthSettings** | **int32** | Number of client authentication settings whose &#x60;resourceOrn&#x60; is the resource server | [readonly] 

## Methods

### NewResourceServerEmbeddedCountsV2

`func NewResourceServerEmbeddedCountsV2(authorizationServers int32, clientAuthSettings int32, ) *ResourceServerEmbeddedCountsV2`

NewResourceServerEmbeddedCountsV2 instantiates a new ResourceServerEmbeddedCountsV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceServerEmbeddedCountsV2WithDefaults

`func NewResourceServerEmbeddedCountsV2WithDefaults() *ResourceServerEmbeddedCountsV2`

NewResourceServerEmbeddedCountsV2WithDefaults instantiates a new ResourceServerEmbeddedCountsV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthorizationServers

`func (o *ResourceServerEmbeddedCountsV2) GetAuthorizationServers() int32`

GetAuthorizationServers returns the AuthorizationServers field if non-nil, zero value otherwise.

### GetAuthorizationServersOk

`func (o *ResourceServerEmbeddedCountsV2) GetAuthorizationServersOk() (*int32, bool)`

GetAuthorizationServersOk returns a tuple with the AuthorizationServers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorizationServers

`func (o *ResourceServerEmbeddedCountsV2) SetAuthorizationServers(v int32)`

SetAuthorizationServers sets AuthorizationServers field to given value.


### GetClientAuthSettings

`func (o *ResourceServerEmbeddedCountsV2) GetClientAuthSettings() int32`

GetClientAuthSettings returns the ClientAuthSettings field if non-nil, zero value otherwise.

### GetClientAuthSettingsOk

`func (o *ResourceServerEmbeddedCountsV2) GetClientAuthSettingsOk() (*int32, bool)`

GetClientAuthSettingsOk returns a tuple with the ClientAuthSettings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientAuthSettings

`func (o *ResourceServerEmbeddedCountsV2) SetClientAuthSettings(v int32)`

SetClientAuthSettings sets ClientAuthSettings field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


