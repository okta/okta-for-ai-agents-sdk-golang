# PatchMCPServerMetadataRequestV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **NullableString** | Description of the MCP server | [optional] 
**DisplayName** | Pointer to **NullableString** | Human-readable display name for the MCP server | [optional] 
**ScopesSupported** | Pointer to **[]string** | OAuth scopes supported by the MCP server. Only accepted for &#x60;MANUAL&#x60; registrations. | [optional] 

## Methods

### NewPatchMCPServerMetadataRequestV2

`func NewPatchMCPServerMetadataRequestV2() *PatchMCPServerMetadataRequestV2`

NewPatchMCPServerMetadataRequestV2 instantiates a new PatchMCPServerMetadataRequestV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPatchMCPServerMetadataRequestV2WithDefaults

`func NewPatchMCPServerMetadataRequestV2WithDefaults() *PatchMCPServerMetadataRequestV2`

NewPatchMCPServerMetadataRequestV2WithDefaults instantiates a new PatchMCPServerMetadataRequestV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *PatchMCPServerMetadataRequestV2) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *PatchMCPServerMetadataRequestV2) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *PatchMCPServerMetadataRequestV2) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *PatchMCPServerMetadataRequestV2) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### SetDescriptionNil

`func (o *PatchMCPServerMetadataRequestV2) SetDescriptionNil(b bool)`

 SetDescriptionNil sets the value for Description to be an explicit nil

### UnsetDescription
`func (o *PatchMCPServerMetadataRequestV2) UnsetDescription()`

UnsetDescription ensures that no value is present for Description, not even an explicit nil
### GetDisplayName

`func (o *PatchMCPServerMetadataRequestV2) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *PatchMCPServerMetadataRequestV2) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *PatchMCPServerMetadataRequestV2) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *PatchMCPServerMetadataRequestV2) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### SetDisplayNameNil

`func (o *PatchMCPServerMetadataRequestV2) SetDisplayNameNil(b bool)`

 SetDisplayNameNil sets the value for DisplayName to be an explicit nil

### UnsetDisplayName
`func (o *PatchMCPServerMetadataRequestV2) UnsetDisplayName()`

UnsetDisplayName ensures that no value is present for DisplayName, not even an explicit nil
### GetScopesSupported

`func (o *PatchMCPServerMetadataRequestV2) GetScopesSupported() []string`

GetScopesSupported returns the ScopesSupported field if non-nil, zero value otherwise.

### GetScopesSupportedOk

`func (o *PatchMCPServerMetadataRequestV2) GetScopesSupportedOk() (*[]string, bool)`

GetScopesSupportedOk returns a tuple with the ScopesSupported field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScopesSupported

`func (o *PatchMCPServerMetadataRequestV2) SetScopesSupported(v []string)`

SetScopesSupported sets ScopesSupported field to given value.

### HasScopesSupported

`func (o *PatchMCPServerMetadataRequestV2) HasScopesSupported() bool`

HasScopesSupported returns a boolean if a field has been set.

### SetScopesSupportedNil

`func (o *PatchMCPServerMetadataRequestV2) SetScopesSupportedNil(b bool)`

 SetScopesSupportedNil sets the value for ScopesSupported to be an explicit nil

### UnsetScopesSupported
`func (o *PatchMCPServerMetadataRequestV2) UnsetScopesSupported()`

UnsetScopesSupported ensures that no value is present for ScopesSupported, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


