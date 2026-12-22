# A2AServerV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**A2aServerId** | **string** | Unique ID for the A2A server. This is the same as the associated AI agent ID. | [readonly] 
**Created** | **time.Time** | Timestamp when the A2A server was created | [readonly] 
**LastUpdated** | **time.Time** | Timestamp when the A2A server was last updated | [readonly] 
**Orn** | **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the A2A server. The A2A server shares the same primary key as its associated AI agent. | [readonly] 
**ResourceUrl** | **string** | The resource URL for the A2A server | [readonly] 

## Methods

### NewA2AServerV2

`func NewA2AServerV2(a2aServerId string, created time.Time, lastUpdated time.Time, orn string, resourceUrl string, ) *A2AServerV2`

NewA2AServerV2 instantiates a new A2AServerV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewA2AServerV2WithDefaults

`func NewA2AServerV2WithDefaults() *A2AServerV2`

NewA2AServerV2WithDefaults instantiates a new A2AServerV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetA2aServerId

`func (o *A2AServerV2) GetA2aServerId() string`

GetA2aServerId returns the A2aServerId field if non-nil, zero value otherwise.

### GetA2aServerIdOk

`func (o *A2AServerV2) GetA2aServerIdOk() (*string, bool)`

GetA2aServerIdOk returns a tuple with the A2aServerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetA2aServerId

`func (o *A2AServerV2) SetA2aServerId(v string)`

SetA2aServerId sets A2aServerId field to given value.


### GetCreated

`func (o *A2AServerV2) GetCreated() time.Time`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *A2AServerV2) GetCreatedOk() (*time.Time, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *A2AServerV2) SetCreated(v time.Time)`

SetCreated sets Created field to given value.


### GetLastUpdated

`func (o *A2AServerV2) GetLastUpdated() time.Time`

GetLastUpdated returns the LastUpdated field if non-nil, zero value otherwise.

### GetLastUpdatedOk

`func (o *A2AServerV2) GetLastUpdatedOk() (*time.Time, bool)`

GetLastUpdatedOk returns a tuple with the LastUpdated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdated

`func (o *A2AServerV2) SetLastUpdated(v time.Time)`

SetLastUpdated sets LastUpdated field to given value.


### GetOrn

`func (o *A2AServerV2) GetOrn() string`

GetOrn returns the Orn field if non-nil, zero value otherwise.

### GetOrnOk

`func (o *A2AServerV2) GetOrnOk() (*string, bool)`

GetOrnOk returns a tuple with the Orn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrn

`func (o *A2AServerV2) SetOrn(v string)`

SetOrn sets Orn field to given value.


### GetResourceUrl

`func (o *A2AServerV2) GetResourceUrl() string`

GetResourceUrl returns the ResourceUrl field if non-nil, zero value otherwise.

### GetResourceUrlOk

`func (o *A2AServerV2) GetResourceUrlOk() (*string, bool)`

GetResourceUrlOk returns a tuple with the ResourceUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceUrl

`func (o *A2AServerV2) SetResourceUrl(v string)`

SetResourceUrl sets ResourceUrl field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


