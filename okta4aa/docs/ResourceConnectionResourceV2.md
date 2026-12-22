# ResourceConnectionResourceV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AppInstance** | Pointer to [**ResourceConnectionAppInstanceV2**](ResourceConnectionAppInstanceV2.md) |  | [optional] 
**DisplayName** | Pointer to **string** | Display name of the vaulted secret | [optional] [readonly] 
**Location** | Pointer to **string** | Path of the secret in Okta Privileged Access. Derived by Okta from the resource server and read-only. It is different from &#x60;resourceIdentifier&#x60;, which is the token audience that clients can set on create and change with PATCH. | [optional] [readonly] 
**Orn** | **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the vaulted secret | 
**ResourceType** | [**ResourceConnectionVaultSecretResourceTypeV2**](ResourceConnectionVaultSecretResourceTypeV2.md) |  | 
**Links** | Pointer to [**ResourceConnectionWebLinksV2**](ResourceConnectionWebLinksV2.md) |  | [optional] 
**Description** | Pointer to **string** | Description of the vaulted secret | [optional] [readonly] 

## Methods

### NewResourceConnectionResourceV2

`func NewResourceConnectionResourceV2(orn string, resourceType ResourceConnectionVaultSecretResourceTypeV2, ) *ResourceConnectionResourceV2`

NewResourceConnectionResourceV2 instantiates a new ResourceConnectionResourceV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceConnectionResourceV2WithDefaults

`func NewResourceConnectionResourceV2WithDefaults() *ResourceConnectionResourceV2`

NewResourceConnectionResourceV2WithDefaults instantiates a new ResourceConnectionResourceV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAppInstance

`func (o *ResourceConnectionResourceV2) GetAppInstance() ResourceConnectionAppInstanceV2`

GetAppInstance returns the AppInstance field if non-nil, zero value otherwise.

### GetAppInstanceOk

`func (o *ResourceConnectionResourceV2) GetAppInstanceOk() (*ResourceConnectionAppInstanceV2, bool)`

GetAppInstanceOk returns a tuple with the AppInstance field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppInstance

`func (o *ResourceConnectionResourceV2) SetAppInstance(v ResourceConnectionAppInstanceV2)`

SetAppInstance sets AppInstance field to given value.

### HasAppInstance

`func (o *ResourceConnectionResourceV2) HasAppInstance() bool`

HasAppInstance returns a boolean if a field has been set.

### GetDisplayName

`func (o *ResourceConnectionResourceV2) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *ResourceConnectionResourceV2) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *ResourceConnectionResourceV2) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *ResourceConnectionResourceV2) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetLocation

`func (o *ResourceConnectionResourceV2) GetLocation() string`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *ResourceConnectionResourceV2) GetLocationOk() (*string, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *ResourceConnectionResourceV2) SetLocation(v string)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *ResourceConnectionResourceV2) HasLocation() bool`

HasLocation returns a boolean if a field has been set.

### GetOrn

`func (o *ResourceConnectionResourceV2) GetOrn() string`

GetOrn returns the Orn field if non-nil, zero value otherwise.

### GetOrnOk

`func (o *ResourceConnectionResourceV2) GetOrnOk() (*string, bool)`

GetOrnOk returns a tuple with the Orn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrn

`func (o *ResourceConnectionResourceV2) SetOrn(v string)`

SetOrn sets Orn field to given value.


### GetResourceType

`func (o *ResourceConnectionResourceV2) GetResourceType() ResourceConnectionVaultSecretResourceTypeV2`

GetResourceType returns the ResourceType field if non-nil, zero value otherwise.

### GetResourceTypeOk

`func (o *ResourceConnectionResourceV2) GetResourceTypeOk() (*ResourceConnectionVaultSecretResourceTypeV2, bool)`

GetResourceTypeOk returns a tuple with the ResourceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceType

`func (o *ResourceConnectionResourceV2) SetResourceType(v ResourceConnectionVaultSecretResourceTypeV2)`

SetResourceType sets ResourceType field to given value.


### GetLinks

`func (o *ResourceConnectionResourceV2) GetLinks() ResourceConnectionWebLinksV2`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ResourceConnectionResourceV2) GetLinksOk() (*ResourceConnectionWebLinksV2, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ResourceConnectionResourceV2) SetLinks(v ResourceConnectionWebLinksV2)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ResourceConnectionResourceV2) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### GetDescription

`func (o *ResourceConnectionResourceV2) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ResourceConnectionResourceV2) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ResourceConnectionResourceV2) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *ResourceConnectionResourceV2) HasDescription() bool`

HasDescription returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


