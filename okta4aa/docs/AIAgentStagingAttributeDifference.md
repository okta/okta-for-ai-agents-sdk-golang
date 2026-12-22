# AIAgentStagingAttributeDifference

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attribute** | **string** | The name of the compared attribute | 
**ExistingValue** | Pointer to **NullableString** | The attribute value from the existing agent | [optional] 
**IncomingValue** | Pointer to **NullableString** | The attribute value from the incoming agent | [optional] 
**Status** | [**AIAgentStagingAttributeDifferenceStatus**](AIAgentStagingAttributeDifferenceStatus.md) |  | 

## Methods

### NewAIAgentStagingAttributeDifference

`func NewAIAgentStagingAttributeDifference(attribute string, status AIAgentStagingAttributeDifferenceStatus, ) *AIAgentStagingAttributeDifference`

NewAIAgentStagingAttributeDifference instantiates a new AIAgentStagingAttributeDifference object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAIAgentStagingAttributeDifferenceWithDefaults

`func NewAIAgentStagingAttributeDifferenceWithDefaults() *AIAgentStagingAttributeDifference`

NewAIAgentStagingAttributeDifferenceWithDefaults instantiates a new AIAgentStagingAttributeDifference object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttribute

`func (o *AIAgentStagingAttributeDifference) GetAttribute() string`

GetAttribute returns the Attribute field if non-nil, zero value otherwise.

### GetAttributeOk

`func (o *AIAgentStagingAttributeDifference) GetAttributeOk() (*string, bool)`

GetAttributeOk returns a tuple with the Attribute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttribute

`func (o *AIAgentStagingAttributeDifference) SetAttribute(v string)`

SetAttribute sets Attribute field to given value.


### GetExistingValue

`func (o *AIAgentStagingAttributeDifference) GetExistingValue() string`

GetExistingValue returns the ExistingValue field if non-nil, zero value otherwise.

### GetExistingValueOk

`func (o *AIAgentStagingAttributeDifference) GetExistingValueOk() (*string, bool)`

GetExistingValueOk returns a tuple with the ExistingValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExistingValue

`func (o *AIAgentStagingAttributeDifference) SetExistingValue(v string)`

SetExistingValue sets ExistingValue field to given value.

### HasExistingValue

`func (o *AIAgentStagingAttributeDifference) HasExistingValue() bool`

HasExistingValue returns a boolean if a field has been set.

### SetExistingValueNil

`func (o *AIAgentStagingAttributeDifference) SetExistingValueNil(b bool)`

 SetExistingValueNil sets the value for ExistingValue to be an explicit nil

### UnsetExistingValue
`func (o *AIAgentStagingAttributeDifference) UnsetExistingValue()`

UnsetExistingValue ensures that no value is present for ExistingValue, not even an explicit nil
### GetIncomingValue

`func (o *AIAgentStagingAttributeDifference) GetIncomingValue() string`

GetIncomingValue returns the IncomingValue field if non-nil, zero value otherwise.

### GetIncomingValueOk

`func (o *AIAgentStagingAttributeDifference) GetIncomingValueOk() (*string, bool)`

GetIncomingValueOk returns a tuple with the IncomingValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncomingValue

`func (o *AIAgentStagingAttributeDifference) SetIncomingValue(v string)`

SetIncomingValue sets IncomingValue field to given value.

### HasIncomingValue

`func (o *AIAgentStagingAttributeDifference) HasIncomingValue() bool`

HasIncomingValue returns a boolean if a field has been set.

### SetIncomingValueNil

`func (o *AIAgentStagingAttributeDifference) SetIncomingValueNil(b bool)`

 SetIncomingValueNil sets the value for IncomingValue to be an explicit nil

### UnsetIncomingValue
`func (o *AIAgentStagingAttributeDifference) UnsetIncomingValue()`

UnsetIncomingValue ensures that no value is present for IncomingValue, not even an explicit nil
### GetStatus

`func (o *AIAgentStagingAttributeDifference) GetStatus() AIAgentStagingAttributeDifferenceStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *AIAgentStagingAttributeDifference) GetStatusOk() (*AIAgentStagingAttributeDifferenceStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *AIAgentStagingAttributeDifference) SetStatus(v AIAgentStagingAttributeDifferenceStatus)`

SetStatus sets Status field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


