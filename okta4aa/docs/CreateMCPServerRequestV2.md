# CreateMCPServerRequestV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Metadata** | [**CreateMCPServerMetadataRequestV2**](CreateMCPServerMetadataRequestV2.md) |  | 
**RegistrationType** | Pointer to **string** | How the MCP server&#39;s metadata is sourced. &#x60;DISCOVERABLE&#x60; (default) auto-detects metadata from the server&#39;s &#x60;.well-known&#x60; endpoints. &#x60;MANUAL&#x60; requires the metadata to be supplied directly in this request and skips discovery. Immutable after creation. | [optional] [default to "DISCOVERABLE"]
**ResourceUrl** | **string** | The URL of the MCP server resource | 

## Methods

### NewCreateMCPServerRequestV2

`func NewCreateMCPServerRequestV2(metadata CreateMCPServerMetadataRequestV2, resourceUrl string, ) *CreateMCPServerRequestV2`

NewCreateMCPServerRequestV2 instantiates a new CreateMCPServerRequestV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateMCPServerRequestV2WithDefaults

`func NewCreateMCPServerRequestV2WithDefaults() *CreateMCPServerRequestV2`

NewCreateMCPServerRequestV2WithDefaults instantiates a new CreateMCPServerRequestV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMetadata

`func (o *CreateMCPServerRequestV2) GetMetadata() CreateMCPServerMetadataRequestV2`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *CreateMCPServerRequestV2) GetMetadataOk() (*CreateMCPServerMetadataRequestV2, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *CreateMCPServerRequestV2) SetMetadata(v CreateMCPServerMetadataRequestV2)`

SetMetadata sets Metadata field to given value.


### GetRegistrationType

`func (o *CreateMCPServerRequestV2) GetRegistrationType() string`

GetRegistrationType returns the RegistrationType field if non-nil, zero value otherwise.

### GetRegistrationTypeOk

`func (o *CreateMCPServerRequestV2) GetRegistrationTypeOk() (*string, bool)`

GetRegistrationTypeOk returns a tuple with the RegistrationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegistrationType

`func (o *CreateMCPServerRequestV2) SetRegistrationType(v string)`

SetRegistrationType sets RegistrationType field to given value.

### HasRegistrationType

`func (o *CreateMCPServerRequestV2) HasRegistrationType() bool`

HasRegistrationType returns a boolean if a field has been set.

### GetResourceUrl

`func (o *CreateMCPServerRequestV2) GetResourceUrl() string`

GetResourceUrl returns the ResourceUrl field if non-nil, zero value otherwise.

### GetResourceUrlOk

`func (o *CreateMCPServerRequestV2) GetResourceUrlOk() (*string, bool)`

GetResourceUrlOk returns a tuple with the ResourceUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceUrl

`func (o *CreateMCPServerRequestV2) SetResourceUrl(v string)`

SetResourceUrl sets ResourceUrl field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


