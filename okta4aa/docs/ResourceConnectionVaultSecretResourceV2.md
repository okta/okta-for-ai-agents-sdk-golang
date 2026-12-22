# ResourceConnectionVaultSecretResourceV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **string** | Description of the vaulted secret | [optional] [readonly] 
**DisplayName** | Pointer to **string** | Display name of the vaulted secret | [optional] [readonly] 
**Location** | Pointer to **string** | Path of the secret in Okta Privileged Access. Derived by Okta from the resource server and read-only. It is different from &#x60;resourceIdentifier&#x60;, which is the token audience that clients can set on create and change with PATCH. | [optional] [readonly] 
**Orn** | **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the vaulted secret | 
**ResourceType** | [**ResourceConnectionVaultSecretResourceTypeV2**](ResourceConnectionVaultSecretResourceTypeV2.md) |  | 
**Links** | Pointer to [**ResourceConnectionWebLinksV2**](ResourceConnectionWebLinksV2.md) |  | [optional] 

## Methods

### NewResourceConnectionVaultSecretResourceV2

`func NewResourceConnectionVaultSecretResourceV2(orn string, resourceType ResourceConnectionVaultSecretResourceTypeV2, ) *ResourceConnectionVaultSecretResourceV2`

NewResourceConnectionVaultSecretResourceV2 instantiates a new ResourceConnectionVaultSecretResourceV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceConnectionVaultSecretResourceV2WithDefaults

`func NewResourceConnectionVaultSecretResourceV2WithDefaults() *ResourceConnectionVaultSecretResourceV2`

NewResourceConnectionVaultSecretResourceV2WithDefaults instantiates a new ResourceConnectionVaultSecretResourceV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *ResourceConnectionVaultSecretResourceV2) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ResourceConnectionVaultSecretResourceV2) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ResourceConnectionVaultSecretResourceV2) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *ResourceConnectionVaultSecretResourceV2) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetDisplayName

`func (o *ResourceConnectionVaultSecretResourceV2) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *ResourceConnectionVaultSecretResourceV2) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *ResourceConnectionVaultSecretResourceV2) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *ResourceConnectionVaultSecretResourceV2) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetLocation

`func (o *ResourceConnectionVaultSecretResourceV2) GetLocation() string`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *ResourceConnectionVaultSecretResourceV2) GetLocationOk() (*string, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *ResourceConnectionVaultSecretResourceV2) SetLocation(v string)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *ResourceConnectionVaultSecretResourceV2) HasLocation() bool`

HasLocation returns a boolean if a field has been set.

### GetOrn

`func (o *ResourceConnectionVaultSecretResourceV2) GetOrn() string`

GetOrn returns the Orn field if non-nil, zero value otherwise.

### GetOrnOk

`func (o *ResourceConnectionVaultSecretResourceV2) GetOrnOk() (*string, bool)`

GetOrnOk returns a tuple with the Orn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrn

`func (o *ResourceConnectionVaultSecretResourceV2) SetOrn(v string)`

SetOrn sets Orn field to given value.


### GetResourceType

`func (o *ResourceConnectionVaultSecretResourceV2) GetResourceType() ResourceConnectionVaultSecretResourceTypeV2`

GetResourceType returns the ResourceType field if non-nil, zero value otherwise.

### GetResourceTypeOk

`func (o *ResourceConnectionVaultSecretResourceV2) GetResourceTypeOk() (*ResourceConnectionVaultSecretResourceTypeV2, bool)`

GetResourceTypeOk returns a tuple with the ResourceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceType

`func (o *ResourceConnectionVaultSecretResourceV2) SetResourceType(v ResourceConnectionVaultSecretResourceTypeV2)`

SetResourceType sets ResourceType field to given value.


### GetLinks

`func (o *ResourceConnectionVaultSecretResourceV2) GetLinks() ResourceConnectionWebLinksV2`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ResourceConnectionVaultSecretResourceV2) GetLinksOk() (*ResourceConnectionWebLinksV2, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ResourceConnectionVaultSecretResourceV2) SetLinks(v ResourceConnectionWebLinksV2)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ResourceConnectionVaultSecretResourceV2) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


