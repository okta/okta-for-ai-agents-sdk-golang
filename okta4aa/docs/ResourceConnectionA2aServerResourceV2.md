# ResourceConnectionA2aServerResourceV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DisplayName** | Pointer to **string** | Display name of the A2A server | [optional] [readonly] 
**Location** | Pointer to **string** | URL of the A2A server. Derived by Okta from the resource server and read-only. | [optional] [readonly] 
**Orn** | **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the A2A server | 
**ResourceType** | [**ResourceConnectionA2aServerResourceTypeV2**](ResourceConnectionA2aServerResourceTypeV2.md) |  | 

## Methods

### NewResourceConnectionA2aServerResourceV2

`func NewResourceConnectionA2aServerResourceV2(orn string, resourceType ResourceConnectionA2aServerResourceTypeV2, ) *ResourceConnectionA2aServerResourceV2`

NewResourceConnectionA2aServerResourceV2 instantiates a new ResourceConnectionA2aServerResourceV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceConnectionA2aServerResourceV2WithDefaults

`func NewResourceConnectionA2aServerResourceV2WithDefaults() *ResourceConnectionA2aServerResourceV2`

NewResourceConnectionA2aServerResourceV2WithDefaults instantiates a new ResourceConnectionA2aServerResourceV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDisplayName

`func (o *ResourceConnectionA2aServerResourceV2) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *ResourceConnectionA2aServerResourceV2) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *ResourceConnectionA2aServerResourceV2) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *ResourceConnectionA2aServerResourceV2) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetLocation

`func (o *ResourceConnectionA2aServerResourceV2) GetLocation() string`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *ResourceConnectionA2aServerResourceV2) GetLocationOk() (*string, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *ResourceConnectionA2aServerResourceV2) SetLocation(v string)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *ResourceConnectionA2aServerResourceV2) HasLocation() bool`

HasLocation returns a boolean if a field has been set.

### GetOrn

`func (o *ResourceConnectionA2aServerResourceV2) GetOrn() string`

GetOrn returns the Orn field if non-nil, zero value otherwise.

### GetOrnOk

`func (o *ResourceConnectionA2aServerResourceV2) GetOrnOk() (*string, bool)`

GetOrnOk returns a tuple with the Orn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrn

`func (o *ResourceConnectionA2aServerResourceV2) SetOrn(v string)`

SetOrn sets Orn field to given value.


### GetResourceType

`func (o *ResourceConnectionA2aServerResourceV2) GetResourceType() ResourceConnectionA2aServerResourceTypeV2`

GetResourceType returns the ResourceType field if non-nil, zero value otherwise.

### GetResourceTypeOk

`func (o *ResourceConnectionA2aServerResourceV2) GetResourceTypeOk() (*ResourceConnectionA2aServerResourceTypeV2, bool)`

GetResourceTypeOk returns a tuple with the ResourceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceType

`func (o *ResourceConnectionA2aServerResourceV2) SetResourceType(v ResourceConnectionA2aServerResourceTypeV2)`

SetResourceType sets ResourceType field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


