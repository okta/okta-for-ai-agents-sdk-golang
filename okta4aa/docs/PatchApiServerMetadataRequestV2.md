# PatchApiServerMetadataRequestV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **NullableString** | Description of the API server | [optional] 
**DisplayName** | Pointer to **NullableString** | Human-readable display name for the API server | [optional] 
**ScopesSupported** | Pointer to **[]string** | The OAuth 2.0 scopes that the API server supports. Provide these when you manually register an API server. | [optional] 

## Methods

### NewPatchApiServerMetadataRequestV2

`func NewPatchApiServerMetadataRequestV2() *PatchApiServerMetadataRequestV2`

NewPatchApiServerMetadataRequestV2 instantiates a new PatchApiServerMetadataRequestV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPatchApiServerMetadataRequestV2WithDefaults

`func NewPatchApiServerMetadataRequestV2WithDefaults() *PatchApiServerMetadataRequestV2`

NewPatchApiServerMetadataRequestV2WithDefaults instantiates a new PatchApiServerMetadataRequestV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *PatchApiServerMetadataRequestV2) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *PatchApiServerMetadataRequestV2) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *PatchApiServerMetadataRequestV2) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *PatchApiServerMetadataRequestV2) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### SetDescriptionNil

`func (o *PatchApiServerMetadataRequestV2) SetDescriptionNil(b bool)`

 SetDescriptionNil sets the value for Description to be an explicit nil

### UnsetDescription
`func (o *PatchApiServerMetadataRequestV2) UnsetDescription()`

UnsetDescription ensures that no value is present for Description, not even an explicit nil
### GetDisplayName

`func (o *PatchApiServerMetadataRequestV2) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *PatchApiServerMetadataRequestV2) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *PatchApiServerMetadataRequestV2) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *PatchApiServerMetadataRequestV2) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### SetDisplayNameNil

`func (o *PatchApiServerMetadataRequestV2) SetDisplayNameNil(b bool)`

 SetDisplayNameNil sets the value for DisplayName to be an explicit nil

### UnsetDisplayName
`func (o *PatchApiServerMetadataRequestV2) UnsetDisplayName()`

UnsetDisplayName ensures that no value is present for DisplayName, not even an explicit nil
### GetScopesSupported

`func (o *PatchApiServerMetadataRequestV2) GetScopesSupported() []string`

GetScopesSupported returns the ScopesSupported field if non-nil, zero value otherwise.

### GetScopesSupportedOk

`func (o *PatchApiServerMetadataRequestV2) GetScopesSupportedOk() (*[]string, bool)`

GetScopesSupportedOk returns a tuple with the ScopesSupported field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScopesSupported

`func (o *PatchApiServerMetadataRequestV2) SetScopesSupported(v []string)`

SetScopesSupported sets ScopesSupported field to given value.

### HasScopesSupported

`func (o *PatchApiServerMetadataRequestV2) HasScopesSupported() bool`

HasScopesSupported returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


