# ResourceServerAuthorizationServerLinkV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthorizationServer** | [**ResourceServerAuthorizationServerV2**](ResourceServerAuthorizationServerV2.md) |  | 
**Created** | **time.Time** | Timestamp when the authorization server was linked to the resource server | [readonly] 
**LastUpdated** | **time.Time** | Timestamp when the link was last updated | [readonly] 

## Methods

### NewResourceServerAuthorizationServerLinkV2

`func NewResourceServerAuthorizationServerLinkV2(authorizationServer ResourceServerAuthorizationServerV2, created time.Time, lastUpdated time.Time, ) *ResourceServerAuthorizationServerLinkV2`

NewResourceServerAuthorizationServerLinkV2 instantiates a new ResourceServerAuthorizationServerLinkV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceServerAuthorizationServerLinkV2WithDefaults

`func NewResourceServerAuthorizationServerLinkV2WithDefaults() *ResourceServerAuthorizationServerLinkV2`

NewResourceServerAuthorizationServerLinkV2WithDefaults instantiates a new ResourceServerAuthorizationServerLinkV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthorizationServer

`func (o *ResourceServerAuthorizationServerLinkV2) GetAuthorizationServer() ResourceServerAuthorizationServerV2`

GetAuthorizationServer returns the AuthorizationServer field if non-nil, zero value otherwise.

### GetAuthorizationServerOk

`func (o *ResourceServerAuthorizationServerLinkV2) GetAuthorizationServerOk() (*ResourceServerAuthorizationServerV2, bool)`

GetAuthorizationServerOk returns a tuple with the AuthorizationServer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorizationServer

`func (o *ResourceServerAuthorizationServerLinkV2) SetAuthorizationServer(v ResourceServerAuthorizationServerV2)`

SetAuthorizationServer sets AuthorizationServer field to given value.


### GetCreated

`func (o *ResourceServerAuthorizationServerLinkV2) GetCreated() time.Time`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *ResourceServerAuthorizationServerLinkV2) GetCreatedOk() (*time.Time, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *ResourceServerAuthorizationServerLinkV2) SetCreated(v time.Time)`

SetCreated sets Created field to given value.


### GetLastUpdated

`func (o *ResourceServerAuthorizationServerLinkV2) GetLastUpdated() time.Time`

GetLastUpdated returns the LastUpdated field if non-nil, zero value otherwise.

### GetLastUpdatedOk

`func (o *ResourceServerAuthorizationServerLinkV2) GetLastUpdatedOk() (*time.Time, bool)`

GetLastUpdatedOk returns a tuple with the LastUpdated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdated

`func (o *ResourceServerAuthorizationServerLinkV2) SetLastUpdated(v time.Time)`

SetLastUpdated sets LastUpdated field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


