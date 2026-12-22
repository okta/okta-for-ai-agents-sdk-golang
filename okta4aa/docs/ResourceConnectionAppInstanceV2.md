# ResourceConnectionAppInstanceV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DisplayName** | Pointer to **string** | Display name of the app instance | [optional] 
**Logo** | Pointer to **string** | Image URL for the app logo | [optional] 
**Orn** | **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the app instance | 
**Links** | Pointer to [**ResourceConnectionWebLinksV2**](ResourceConnectionWebLinksV2.md) |  | [optional] 

## Methods

### NewResourceConnectionAppInstanceV2

`func NewResourceConnectionAppInstanceV2(orn string, ) *ResourceConnectionAppInstanceV2`

NewResourceConnectionAppInstanceV2 instantiates a new ResourceConnectionAppInstanceV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceConnectionAppInstanceV2WithDefaults

`func NewResourceConnectionAppInstanceV2WithDefaults() *ResourceConnectionAppInstanceV2`

NewResourceConnectionAppInstanceV2WithDefaults instantiates a new ResourceConnectionAppInstanceV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDisplayName

`func (o *ResourceConnectionAppInstanceV2) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *ResourceConnectionAppInstanceV2) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *ResourceConnectionAppInstanceV2) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *ResourceConnectionAppInstanceV2) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetLogo

`func (o *ResourceConnectionAppInstanceV2) GetLogo() string`

GetLogo returns the Logo field if non-nil, zero value otherwise.

### GetLogoOk

`func (o *ResourceConnectionAppInstanceV2) GetLogoOk() (*string, bool)`

GetLogoOk returns a tuple with the Logo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLogo

`func (o *ResourceConnectionAppInstanceV2) SetLogo(v string)`

SetLogo sets Logo field to given value.

### HasLogo

`func (o *ResourceConnectionAppInstanceV2) HasLogo() bool`

HasLogo returns a boolean if a field has been set.

### GetOrn

`func (o *ResourceConnectionAppInstanceV2) GetOrn() string`

GetOrn returns the Orn field if non-nil, zero value otherwise.

### GetOrnOk

`func (o *ResourceConnectionAppInstanceV2) GetOrnOk() (*string, bool)`

GetOrnOk returns a tuple with the Orn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrn

`func (o *ResourceConnectionAppInstanceV2) SetOrn(v string)`

SetOrn sets Orn field to given value.


### GetLinks

`func (o *ResourceConnectionAppInstanceV2) GetLinks() ResourceConnectionWebLinksV2`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ResourceConnectionAppInstanceV2) GetLinksOk() (*ResourceConnectionWebLinksV2, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ResourceConnectionAppInstanceV2) SetLinks(v ResourceConnectionWebLinksV2)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ResourceConnectionAppInstanceV2) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


