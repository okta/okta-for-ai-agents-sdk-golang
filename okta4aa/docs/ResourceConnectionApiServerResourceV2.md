# ResourceConnectionApiServerResourceV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AppInstance** | Pointer to [**ResourceConnectionAppInstanceV2**](ResourceConnectionAppInstanceV2.md) |  | [optional] 
**DisplayName** | Pointer to **string** | Display name of the API server | [optional] [readonly] 
**Location** | Pointer to **string** | URL of the API server. Derived by Okta from the resource server and read-only. It is different from &#x60;resourceIdentifier&#x60;, which is the token audience that clients can set on create and change with PATCH. Omitted for an API server that&#39;s registered for an app instance (when &#x60;appInstance&#x60; is returned). | [optional] [readonly] 
**Orn** | **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the third-party API server | 
**ResourceType** | [**ResourceConnectionApiServerResourceTypeV2**](ResourceConnectionApiServerResourceTypeV2.md) |  | 

## Methods

### NewResourceConnectionApiServerResourceV2

`func NewResourceConnectionApiServerResourceV2(orn string, resourceType ResourceConnectionApiServerResourceTypeV2, ) *ResourceConnectionApiServerResourceV2`

NewResourceConnectionApiServerResourceV2 instantiates a new ResourceConnectionApiServerResourceV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceConnectionApiServerResourceV2WithDefaults

`func NewResourceConnectionApiServerResourceV2WithDefaults() *ResourceConnectionApiServerResourceV2`

NewResourceConnectionApiServerResourceV2WithDefaults instantiates a new ResourceConnectionApiServerResourceV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAppInstance

`func (o *ResourceConnectionApiServerResourceV2) GetAppInstance() ResourceConnectionAppInstanceV2`

GetAppInstance returns the AppInstance field if non-nil, zero value otherwise.

### GetAppInstanceOk

`func (o *ResourceConnectionApiServerResourceV2) GetAppInstanceOk() (*ResourceConnectionAppInstanceV2, bool)`

GetAppInstanceOk returns a tuple with the AppInstance field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppInstance

`func (o *ResourceConnectionApiServerResourceV2) SetAppInstance(v ResourceConnectionAppInstanceV2)`

SetAppInstance sets AppInstance field to given value.

### HasAppInstance

`func (o *ResourceConnectionApiServerResourceV2) HasAppInstance() bool`

HasAppInstance returns a boolean if a field has been set.

### GetDisplayName

`func (o *ResourceConnectionApiServerResourceV2) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *ResourceConnectionApiServerResourceV2) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *ResourceConnectionApiServerResourceV2) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *ResourceConnectionApiServerResourceV2) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetLocation

`func (o *ResourceConnectionApiServerResourceV2) GetLocation() string`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *ResourceConnectionApiServerResourceV2) GetLocationOk() (*string, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *ResourceConnectionApiServerResourceV2) SetLocation(v string)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *ResourceConnectionApiServerResourceV2) HasLocation() bool`

HasLocation returns a boolean if a field has been set.

### GetOrn

`func (o *ResourceConnectionApiServerResourceV2) GetOrn() string`

GetOrn returns the Orn field if non-nil, zero value otherwise.

### GetOrnOk

`func (o *ResourceConnectionApiServerResourceV2) GetOrnOk() (*string, bool)`

GetOrnOk returns a tuple with the Orn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrn

`func (o *ResourceConnectionApiServerResourceV2) SetOrn(v string)`

SetOrn sets Orn field to given value.


### GetResourceType

`func (o *ResourceConnectionApiServerResourceV2) GetResourceType() ResourceConnectionApiServerResourceTypeV2`

GetResourceType returns the ResourceType field if non-nil, zero value otherwise.

### GetResourceTypeOk

`func (o *ResourceConnectionApiServerResourceV2) GetResourceTypeOk() (*ResourceConnectionApiServerResourceTypeV2, bool)`

GetResourceTypeOk returns a tuple with the ResourceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceType

`func (o *ResourceConnectionApiServerResourceV2) SetResourceType(v ResourceConnectionApiServerResourceTypeV2)`

SetResourceType sets ResourceType field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


