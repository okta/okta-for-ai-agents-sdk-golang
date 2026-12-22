# ApiServerV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Created** | **time.Time** | Timestamp when the API server was created | [readonly] 
**Id** | **string** | Unique identifier for the API server | [readonly] 
**LastUpdated** | **time.Time** | Timestamp when the API server was last updated | [readonly] 
**Metadata** | [**ApiServerMetadataV2**](ApiServerMetadataV2.md) |  | 
**Orn** | **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the API server | [readonly] 
**ResourceUrl** | **string** | The URL of the API server. You can&#39;t change it after registration. | [readonly] 
**Status** | [**ApiServerStatusV2**](ApiServerStatusV2.md) |  | 
**Embedded** | [**ResourceServerEmbeddedV2**](ResourceServerEmbeddedV2.md) |  | 

## Methods

### NewApiServerV2

`func NewApiServerV2(created time.Time, id string, lastUpdated time.Time, metadata ApiServerMetadataV2, orn string, resourceUrl string, status ApiServerStatusV2, embedded ResourceServerEmbeddedV2, ) *ApiServerV2`

NewApiServerV2 instantiates a new ApiServerV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiServerV2WithDefaults

`func NewApiServerV2WithDefaults() *ApiServerV2`

NewApiServerV2WithDefaults instantiates a new ApiServerV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreated

`func (o *ApiServerV2) GetCreated() time.Time`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *ApiServerV2) GetCreatedOk() (*time.Time, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *ApiServerV2) SetCreated(v time.Time)`

SetCreated sets Created field to given value.


### GetId

`func (o *ApiServerV2) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ApiServerV2) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ApiServerV2) SetId(v string)`

SetId sets Id field to given value.


### GetLastUpdated

`func (o *ApiServerV2) GetLastUpdated() time.Time`

GetLastUpdated returns the LastUpdated field if non-nil, zero value otherwise.

### GetLastUpdatedOk

`func (o *ApiServerV2) GetLastUpdatedOk() (*time.Time, bool)`

GetLastUpdatedOk returns a tuple with the LastUpdated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdated

`func (o *ApiServerV2) SetLastUpdated(v time.Time)`

SetLastUpdated sets LastUpdated field to given value.


### GetMetadata

`func (o *ApiServerV2) GetMetadata() ApiServerMetadataV2`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *ApiServerV2) GetMetadataOk() (*ApiServerMetadataV2, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *ApiServerV2) SetMetadata(v ApiServerMetadataV2)`

SetMetadata sets Metadata field to given value.


### GetOrn

`func (o *ApiServerV2) GetOrn() string`

GetOrn returns the Orn field if non-nil, zero value otherwise.

### GetOrnOk

`func (o *ApiServerV2) GetOrnOk() (*string, bool)`

GetOrnOk returns a tuple with the Orn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrn

`func (o *ApiServerV2) SetOrn(v string)`

SetOrn sets Orn field to given value.


### GetResourceUrl

`func (o *ApiServerV2) GetResourceUrl() string`

GetResourceUrl returns the ResourceUrl field if non-nil, zero value otherwise.

### GetResourceUrlOk

`func (o *ApiServerV2) GetResourceUrlOk() (*string, bool)`

GetResourceUrlOk returns a tuple with the ResourceUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceUrl

`func (o *ApiServerV2) SetResourceUrl(v string)`

SetResourceUrl sets ResourceUrl field to given value.


### GetStatus

`func (o *ApiServerV2) GetStatus() ApiServerStatusV2`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ApiServerV2) GetStatusOk() (*ApiServerStatusV2, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ApiServerV2) SetStatus(v ApiServerStatusV2)`

SetStatus sets Status field to given value.


### GetEmbedded

`func (o *ApiServerV2) GetEmbedded() ResourceServerEmbeddedV2`

GetEmbedded returns the Embedded field if non-nil, zero value otherwise.

### GetEmbeddedOk

`func (o *ApiServerV2) GetEmbeddedOk() (*ResourceServerEmbeddedV2, bool)`

GetEmbeddedOk returns a tuple with the Embedded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbedded

`func (o *ApiServerV2) SetEmbedded(v ResourceServerEmbeddedV2)`

SetEmbedded sets Embedded field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


