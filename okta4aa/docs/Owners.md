# Owners

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**GroupOrn** | Pointer to **string** | The resource-owner group [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) | [optional] 
**UserOrns** | Pointer to **[]string** | List of resource-owner user [ORNs](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) | [optional] 

## Methods

### NewOwners

`func NewOwners() *Owners`

NewOwners instantiates a new Owners object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOwnersWithDefaults

`func NewOwnersWithDefaults() *Owners`

NewOwnersWithDefaults instantiates a new Owners object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetGroupOrn

`func (o *Owners) GetGroupOrn() string`

GetGroupOrn returns the GroupOrn field if non-nil, zero value otherwise.

### GetGroupOrnOk

`func (o *Owners) GetGroupOrnOk() (*string, bool)`

GetGroupOrnOk returns a tuple with the GroupOrn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupOrn

`func (o *Owners) SetGroupOrn(v string)`

SetGroupOrn sets GroupOrn field to given value.

### HasGroupOrn

`func (o *Owners) HasGroupOrn() bool`

HasGroupOrn returns a boolean if a field has been set.

### GetUserOrns

`func (o *Owners) GetUserOrns() []string`

GetUserOrns returns the UserOrns field if non-nil, zero value otherwise.

### GetUserOrnsOk

`func (o *Owners) GetUserOrnsOk() (*[]string, bool)`

GetUserOrnsOk returns a tuple with the UserOrns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserOrns

`func (o *Owners) SetUserOrns(v []string)`

SetUserOrns sets UserOrns field to given value.

### HasUserOrns

`func (o *Owners) HasUserOrns() bool`

HasUserOrns returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


