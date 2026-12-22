# PatchMCPServerRequestV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Metadata** | Pointer to [**PatchMCPServerMetadataRequestV2**](PatchMCPServerMetadataRequestV2.md) |  | [optional] 
**ResourceUrl** | Pointer to **string** | The URL of the MCP server resource. This property can&#39;t be updated for MCP servers that are registered from an Okta Integration Network (OIN) catalog entry.  &gt; **Note:** If you update this property, Okta detects the metadata again asynchronously and overwrites the auto-detected &#x60;metadata&#x60; properties. | [optional] 

## Methods

### NewPatchMCPServerRequestV2

`func NewPatchMCPServerRequestV2() *PatchMCPServerRequestV2`

NewPatchMCPServerRequestV2 instantiates a new PatchMCPServerRequestV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPatchMCPServerRequestV2WithDefaults

`func NewPatchMCPServerRequestV2WithDefaults() *PatchMCPServerRequestV2`

NewPatchMCPServerRequestV2WithDefaults instantiates a new PatchMCPServerRequestV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMetadata

`func (o *PatchMCPServerRequestV2) GetMetadata() PatchMCPServerMetadataRequestV2`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *PatchMCPServerRequestV2) GetMetadataOk() (*PatchMCPServerMetadataRequestV2, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *PatchMCPServerRequestV2) SetMetadata(v PatchMCPServerMetadataRequestV2)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *PatchMCPServerRequestV2) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetResourceUrl

`func (o *PatchMCPServerRequestV2) GetResourceUrl() string`

GetResourceUrl returns the ResourceUrl field if non-nil, zero value otherwise.

### GetResourceUrlOk

`func (o *PatchMCPServerRequestV2) GetResourceUrlOk() (*string, bool)`

GetResourceUrlOk returns a tuple with the ResourceUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceUrl

`func (o *PatchMCPServerRequestV2) SetResourceUrl(v string)`

SetResourceUrl sets ResourceUrl field to given value.

### HasResourceUrl

`func (o *PatchMCPServerRequestV2) HasResourceUrl() bool`

HasResourceUrl returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


