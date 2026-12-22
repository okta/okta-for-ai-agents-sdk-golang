# DelegationLinkToV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthorizationServerOrn** | Pointer to **string** | The [Okta Resource Name (ORN)](/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the custom authorization server that protects the target resource. | [optional] [readonly] 
**ResourceOrn** | **string** | The [Okta Resource Name (ORN)](/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the target resource | 

## Methods

### NewDelegationLinkToV2

`func NewDelegationLinkToV2(resourceOrn string, ) *DelegationLinkToV2`

NewDelegationLinkToV2 instantiates a new DelegationLinkToV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDelegationLinkToV2WithDefaults

`func NewDelegationLinkToV2WithDefaults() *DelegationLinkToV2`

NewDelegationLinkToV2WithDefaults instantiates a new DelegationLinkToV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthorizationServerOrn

`func (o *DelegationLinkToV2) GetAuthorizationServerOrn() string`

GetAuthorizationServerOrn returns the AuthorizationServerOrn field if non-nil, zero value otherwise.

### GetAuthorizationServerOrnOk

`func (o *DelegationLinkToV2) GetAuthorizationServerOrnOk() (*string, bool)`

GetAuthorizationServerOrnOk returns a tuple with the AuthorizationServerOrn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorizationServerOrn

`func (o *DelegationLinkToV2) SetAuthorizationServerOrn(v string)`

SetAuthorizationServerOrn sets AuthorizationServerOrn field to given value.

### HasAuthorizationServerOrn

`func (o *DelegationLinkToV2) HasAuthorizationServerOrn() bool`

HasAuthorizationServerOrn returns a boolean if a field has been set.

### GetResourceOrn

`func (o *DelegationLinkToV2) GetResourceOrn() string`

GetResourceOrn returns the ResourceOrn field if non-nil, zero value otherwise.

### GetResourceOrnOk

`func (o *DelegationLinkToV2) GetResourceOrnOk() (*string, bool)`

GetResourceOrnOk returns a tuple with the ResourceOrn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceOrn

`func (o *DelegationLinkToV2) SetResourceOrn(v string)`

SetResourceOrn sets ResourceOrn field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


