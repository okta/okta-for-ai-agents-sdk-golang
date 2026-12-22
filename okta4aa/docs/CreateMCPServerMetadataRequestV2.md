# CreateMCPServerMetadataRequestV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **string** | Description of the MCP server | [optional] 
**DisplayName** | **string** | Human-readable display name for the MCP server | 
**ScopesSupported** | Pointer to **[]string** | OAuth scopes supported by the MCP server. Only accepted for &#x60;MANUAL&#x60; registrations. | [optional] 

## Methods

### NewCreateMCPServerMetadataRequestV2

`func NewCreateMCPServerMetadataRequestV2(displayName string, ) *CreateMCPServerMetadataRequestV2`

NewCreateMCPServerMetadataRequestV2 instantiates a new CreateMCPServerMetadataRequestV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateMCPServerMetadataRequestV2WithDefaults

`func NewCreateMCPServerMetadataRequestV2WithDefaults() *CreateMCPServerMetadataRequestV2`

NewCreateMCPServerMetadataRequestV2WithDefaults instantiates a new CreateMCPServerMetadataRequestV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *CreateMCPServerMetadataRequestV2) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *CreateMCPServerMetadataRequestV2) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *CreateMCPServerMetadataRequestV2) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *CreateMCPServerMetadataRequestV2) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetDisplayName

`func (o *CreateMCPServerMetadataRequestV2) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *CreateMCPServerMetadataRequestV2) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *CreateMCPServerMetadataRequestV2) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.


### GetScopesSupported

`func (o *CreateMCPServerMetadataRequestV2) GetScopesSupported() []string`

GetScopesSupported returns the ScopesSupported field if non-nil, zero value otherwise.

### GetScopesSupportedOk

`func (o *CreateMCPServerMetadataRequestV2) GetScopesSupportedOk() (*[]string, bool)`

GetScopesSupportedOk returns a tuple with the ScopesSupported field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScopesSupported

`func (o *CreateMCPServerMetadataRequestV2) SetScopesSupported(v []string)`

SetScopesSupported sets ScopesSupported field to given value.

### HasScopesSupported

`func (o *CreateMCPServerMetadataRequestV2) HasScopesSupported() bool`

HasScopesSupported returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


