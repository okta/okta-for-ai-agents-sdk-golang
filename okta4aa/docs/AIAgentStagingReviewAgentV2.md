# AIAgentStagingReviewAgentV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Agent** | [**AIAgentV2**](AIAgentV2.md) |  | 
**SourceId** | Pointer to **string** | The ID of the specific source app instance (for example, Salesforce Production). The value is null for manually registered agents. | [optional] 
**SourcePriority** | Pointer to **int32** | The priority of the source. If merged, the agent from the higher-priority source provides the identity and attributes. A &#x60;null&#x60; value indicates no priority is assigned (typically for manually registered agents). | [optional] 

## Methods

### NewAIAgentStagingReviewAgentV2

`func NewAIAgentStagingReviewAgentV2(agent AIAgentV2, ) *AIAgentStagingReviewAgentV2`

NewAIAgentStagingReviewAgentV2 instantiates a new AIAgentStagingReviewAgentV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAIAgentStagingReviewAgentV2WithDefaults

`func NewAIAgentStagingReviewAgentV2WithDefaults() *AIAgentStagingReviewAgentV2`

NewAIAgentStagingReviewAgentV2WithDefaults instantiates a new AIAgentStagingReviewAgentV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgent

`func (o *AIAgentStagingReviewAgentV2) GetAgent() AIAgentV2`

GetAgent returns the Agent field if non-nil, zero value otherwise.

### GetAgentOk

`func (o *AIAgentStagingReviewAgentV2) GetAgentOk() (*AIAgentV2, bool)`

GetAgentOk returns a tuple with the Agent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgent

`func (o *AIAgentStagingReviewAgentV2) SetAgent(v AIAgentV2)`

SetAgent sets Agent field to given value.


### GetSourceId

`func (o *AIAgentStagingReviewAgentV2) GetSourceId() string`

GetSourceId returns the SourceId field if non-nil, zero value otherwise.

### GetSourceIdOk

`func (o *AIAgentStagingReviewAgentV2) GetSourceIdOk() (*string, bool)`

GetSourceIdOk returns a tuple with the SourceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceId

`func (o *AIAgentStagingReviewAgentV2) SetSourceId(v string)`

SetSourceId sets SourceId field to given value.

### HasSourceId

`func (o *AIAgentStagingReviewAgentV2) HasSourceId() bool`

HasSourceId returns a boolean if a field has been set.

### GetSourcePriority

`func (o *AIAgentStagingReviewAgentV2) GetSourcePriority() int32`

GetSourcePriority returns the SourcePriority field if non-nil, zero value otherwise.

### GetSourcePriorityOk

`func (o *AIAgentStagingReviewAgentV2) GetSourcePriorityOk() (*int32, bool)`

GetSourcePriorityOk returns a tuple with the SourcePriority field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourcePriority

`func (o *AIAgentStagingReviewAgentV2) SetSourcePriority(v int32)`

SetSourcePriority sets SourcePriority field to given value.

### HasSourcePriority

`func (o *AIAgentStagingReviewAgentV2) HasSourcePriority() bool`

HasSourcePriority returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


