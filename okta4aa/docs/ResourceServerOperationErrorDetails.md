# ResourceServerOperationErrorDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Code** | Pointer to **string** | The error code | [optional] 
**Message** | Pointer to **string** | The error message | [optional] 

## Methods

### NewResourceServerOperationErrorDetails

`func NewResourceServerOperationErrorDetails() *ResourceServerOperationErrorDetails`

NewResourceServerOperationErrorDetails instantiates a new ResourceServerOperationErrorDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceServerOperationErrorDetailsWithDefaults

`func NewResourceServerOperationErrorDetailsWithDefaults() *ResourceServerOperationErrorDetails`

NewResourceServerOperationErrorDetailsWithDefaults instantiates a new ResourceServerOperationErrorDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCode

`func (o *ResourceServerOperationErrorDetails) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *ResourceServerOperationErrorDetails) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *ResourceServerOperationErrorDetails) SetCode(v string)`

SetCode sets Code field to given value.

### HasCode

`func (o *ResourceServerOperationErrorDetails) HasCode() bool`

HasCode returns a boolean if a field has been set.

### GetMessage

`func (o *ResourceServerOperationErrorDetails) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *ResourceServerOperationErrorDetails) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *ResourceServerOperationErrorDetails) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *ResourceServerOperationErrorDetails) HasMessage() bool`

HasMessage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


