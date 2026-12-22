# ResourceConnectionServiceAccountResourceV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AppInstance** | Pointer to [**ResourceConnectionAppInstanceV2**](ResourceConnectionAppInstanceV2.md) |  | [optional] 
**DisplayName** | Pointer to **string** | Display name of the service account | [optional] [readonly] 
**Orn** | **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the service account | 
**ResourceType** | [**ResourceConnectionServiceAccountResourceTypeV2**](ResourceConnectionServiceAccountResourceTypeV2.md) |  | 
**Links** | Pointer to [**ResourceConnectionWebLinksV2**](ResourceConnectionWebLinksV2.md) |  | [optional] 

## Methods

### NewResourceConnectionServiceAccountResourceV2

`func NewResourceConnectionServiceAccountResourceV2(orn string, resourceType ResourceConnectionServiceAccountResourceTypeV2, ) *ResourceConnectionServiceAccountResourceV2`

NewResourceConnectionServiceAccountResourceV2 instantiates a new ResourceConnectionServiceAccountResourceV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceConnectionServiceAccountResourceV2WithDefaults

`func NewResourceConnectionServiceAccountResourceV2WithDefaults() *ResourceConnectionServiceAccountResourceV2`

NewResourceConnectionServiceAccountResourceV2WithDefaults instantiates a new ResourceConnectionServiceAccountResourceV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAppInstance

`func (o *ResourceConnectionServiceAccountResourceV2) GetAppInstance() ResourceConnectionAppInstanceV2`

GetAppInstance returns the AppInstance field if non-nil, zero value otherwise.

### GetAppInstanceOk

`func (o *ResourceConnectionServiceAccountResourceV2) GetAppInstanceOk() (*ResourceConnectionAppInstanceV2, bool)`

GetAppInstanceOk returns a tuple with the AppInstance field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppInstance

`func (o *ResourceConnectionServiceAccountResourceV2) SetAppInstance(v ResourceConnectionAppInstanceV2)`

SetAppInstance sets AppInstance field to given value.

### HasAppInstance

`func (o *ResourceConnectionServiceAccountResourceV2) HasAppInstance() bool`

HasAppInstance returns a boolean if a field has been set.

### GetDisplayName

`func (o *ResourceConnectionServiceAccountResourceV2) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *ResourceConnectionServiceAccountResourceV2) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *ResourceConnectionServiceAccountResourceV2) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *ResourceConnectionServiceAccountResourceV2) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetOrn

`func (o *ResourceConnectionServiceAccountResourceV2) GetOrn() string`

GetOrn returns the Orn field if non-nil, zero value otherwise.

### GetOrnOk

`func (o *ResourceConnectionServiceAccountResourceV2) GetOrnOk() (*string, bool)`

GetOrnOk returns a tuple with the Orn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrn

`func (o *ResourceConnectionServiceAccountResourceV2) SetOrn(v string)`

SetOrn sets Orn field to given value.


### GetResourceType

`func (o *ResourceConnectionServiceAccountResourceV2) GetResourceType() ResourceConnectionServiceAccountResourceTypeV2`

GetResourceType returns the ResourceType field if non-nil, zero value otherwise.

### GetResourceTypeOk

`func (o *ResourceConnectionServiceAccountResourceV2) GetResourceTypeOk() (*ResourceConnectionServiceAccountResourceTypeV2, bool)`

GetResourceTypeOk returns a tuple with the ResourceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceType

`func (o *ResourceConnectionServiceAccountResourceV2) SetResourceType(v ResourceConnectionServiceAccountResourceTypeV2)`

SetResourceType sets ResourceType field to given value.


### GetLinks

`func (o *ResourceConnectionServiceAccountResourceV2) GetLinks() ResourceConnectionWebLinksV2`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ResourceConnectionServiceAccountResourceV2) GetLinksOk() (*ResourceConnectionWebLinksV2, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ResourceConnectionServiceAccountResourceV2) SetLinks(v ResourceConnectionWebLinksV2)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ResourceConnectionServiceAccountResourceV2) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


