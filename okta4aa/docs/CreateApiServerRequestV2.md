# CreateApiServerRequestV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Metadata** | Pointer to [**CreateApiServerMetadataRequestV2**](CreateApiServerMetadataRequestV2.md) |  | [optional] 
**RegistrationType** | Pointer to **string** | Specify how the API server&#39;s authorization server metadata is sourced. This parameter can&#39;t be modified after registration. | [optional] [default to "MANUAL"]
**ResourceUrl** | **string** | The URL of the API server | 

## Methods

### NewCreateApiServerRequestV2

`func NewCreateApiServerRequestV2(resourceUrl string, ) *CreateApiServerRequestV2`

NewCreateApiServerRequestV2 instantiates a new CreateApiServerRequestV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateApiServerRequestV2WithDefaults

`func NewCreateApiServerRequestV2WithDefaults() *CreateApiServerRequestV2`

NewCreateApiServerRequestV2WithDefaults instantiates a new CreateApiServerRequestV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMetadata

`func (o *CreateApiServerRequestV2) GetMetadata() CreateApiServerMetadataRequestV2`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *CreateApiServerRequestV2) GetMetadataOk() (*CreateApiServerMetadataRequestV2, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *CreateApiServerRequestV2) SetMetadata(v CreateApiServerMetadataRequestV2)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *CreateApiServerRequestV2) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetRegistrationType

`func (o *CreateApiServerRequestV2) GetRegistrationType() string`

GetRegistrationType returns the RegistrationType field if non-nil, zero value otherwise.

### GetRegistrationTypeOk

`func (o *CreateApiServerRequestV2) GetRegistrationTypeOk() (*string, bool)`

GetRegistrationTypeOk returns a tuple with the RegistrationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegistrationType

`func (o *CreateApiServerRequestV2) SetRegistrationType(v string)`

SetRegistrationType sets RegistrationType field to given value.

### HasRegistrationType

`func (o *CreateApiServerRequestV2) HasRegistrationType() bool`

HasRegistrationType returns a boolean if a field has been set.

### GetResourceUrl

`func (o *CreateApiServerRequestV2) GetResourceUrl() string`

GetResourceUrl returns the ResourceUrl field if non-nil, zero value otherwise.

### GetResourceUrlOk

`func (o *CreateApiServerRequestV2) GetResourceUrlOk() (*string, bool)`

GetResourceUrlOk returns a tuple with the ResourceUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceUrl

`func (o *CreateApiServerRequestV2) SetResourceUrl(v string)`

SetResourceUrl sets ResourceUrl field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


