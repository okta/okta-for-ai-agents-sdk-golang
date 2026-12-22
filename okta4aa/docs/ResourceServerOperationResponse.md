# ResourceServerOperationResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Completed** | Pointer to **time.Time** | Timestamp of when the resource server operation completed | [optional] 
**Created** | **time.Time** | Timestamp of when the resource server operation was created | 
**ErrorDetails** | Pointer to [**ResourceServerOperationErrorDetails**](ResourceServerOperationErrorDetails.md) |  | [optional] 
**Id** | **string** | ID of the resource server operation | 
**Resource** | Pointer to [**ResourceServerResource**](ResourceServerResource.md) |  | [optional] 
**Started** | Pointer to **time.Time** | Timestamp of when the resource server operation started | [optional] 
**Status** | **string** | The status of the resource server operation | 
**Type** | **string** | The resource server operation type | 

## Methods

### NewResourceServerOperationResponse

`func NewResourceServerOperationResponse(created time.Time, id string, status string, type_ string, ) *ResourceServerOperationResponse`

NewResourceServerOperationResponse instantiates a new ResourceServerOperationResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceServerOperationResponseWithDefaults

`func NewResourceServerOperationResponseWithDefaults() *ResourceServerOperationResponse`

NewResourceServerOperationResponseWithDefaults instantiates a new ResourceServerOperationResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCompleted

`func (o *ResourceServerOperationResponse) GetCompleted() time.Time`

GetCompleted returns the Completed field if non-nil, zero value otherwise.

### GetCompletedOk

`func (o *ResourceServerOperationResponse) GetCompletedOk() (*time.Time, bool)`

GetCompletedOk returns a tuple with the Completed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompleted

`func (o *ResourceServerOperationResponse) SetCompleted(v time.Time)`

SetCompleted sets Completed field to given value.

### HasCompleted

`func (o *ResourceServerOperationResponse) HasCompleted() bool`

HasCompleted returns a boolean if a field has been set.

### GetCreated

`func (o *ResourceServerOperationResponse) GetCreated() time.Time`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *ResourceServerOperationResponse) GetCreatedOk() (*time.Time, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *ResourceServerOperationResponse) SetCreated(v time.Time)`

SetCreated sets Created field to given value.


### GetErrorDetails

`func (o *ResourceServerOperationResponse) GetErrorDetails() ResourceServerOperationErrorDetails`

GetErrorDetails returns the ErrorDetails field if non-nil, zero value otherwise.

### GetErrorDetailsOk

`func (o *ResourceServerOperationResponse) GetErrorDetailsOk() (*ResourceServerOperationErrorDetails, bool)`

GetErrorDetailsOk returns a tuple with the ErrorDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorDetails

`func (o *ResourceServerOperationResponse) SetErrorDetails(v ResourceServerOperationErrorDetails)`

SetErrorDetails sets ErrorDetails field to given value.

### HasErrorDetails

`func (o *ResourceServerOperationResponse) HasErrorDetails() bool`

HasErrorDetails returns a boolean if a field has been set.

### GetId

`func (o *ResourceServerOperationResponse) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ResourceServerOperationResponse) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ResourceServerOperationResponse) SetId(v string)`

SetId sets Id field to given value.


### GetResource

`func (o *ResourceServerOperationResponse) GetResource() ResourceServerResource`

GetResource returns the Resource field if non-nil, zero value otherwise.

### GetResourceOk

`func (o *ResourceServerOperationResponse) GetResourceOk() (*ResourceServerResource, bool)`

GetResourceOk returns a tuple with the Resource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResource

`func (o *ResourceServerOperationResponse) SetResource(v ResourceServerResource)`

SetResource sets Resource field to given value.

### HasResource

`func (o *ResourceServerOperationResponse) HasResource() bool`

HasResource returns a boolean if a field has been set.

### GetStarted

`func (o *ResourceServerOperationResponse) GetStarted() time.Time`

GetStarted returns the Started field if non-nil, zero value otherwise.

### GetStartedOk

`func (o *ResourceServerOperationResponse) GetStartedOk() (*time.Time, bool)`

GetStartedOk returns a tuple with the Started field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStarted

`func (o *ResourceServerOperationResponse) SetStarted(v time.Time)`

SetStarted sets Started field to given value.

### HasStarted

`func (o *ResourceServerOperationResponse) HasStarted() bool`

HasStarted returns a boolean if a field has been set.

### GetStatus

`func (o *ResourceServerOperationResponse) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ResourceServerOperationResponse) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ResourceServerOperationResponse) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetType

`func (o *ResourceServerOperationResponse) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ResourceServerOperationResponse) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ResourceServerOperationResponse) SetType(v string)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


