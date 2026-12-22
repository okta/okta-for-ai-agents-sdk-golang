# AIAgentProviderSourcePriorityListV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]AIAgentProviderSourcePriorityV2**](AIAgentProviderSourcePriorityV2.md) | A list of integration sources in the current priority order, highest priority first | 
**ReconciliationInProgress** | Pointer to **bool** | Whether a priority reconciliation job is currently scheduled or running. When &#x60;true&#x60;, a priority order update may be scheduled or currently updating and the UI should prevent further reordering until the operation completes. | [optional] 
**Links** | [**LinksSelfAndNext**](LinksSelfAndNext.md) |  | 

## Methods

### NewAIAgentProviderSourcePriorityListV2

`func NewAIAgentProviderSourcePriorityListV2(data []AIAgentProviderSourcePriorityV2, links LinksSelfAndNext, ) *AIAgentProviderSourcePriorityListV2`

NewAIAgentProviderSourcePriorityListV2 instantiates a new AIAgentProviderSourcePriorityListV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAIAgentProviderSourcePriorityListV2WithDefaults

`func NewAIAgentProviderSourcePriorityListV2WithDefaults() *AIAgentProviderSourcePriorityListV2`

NewAIAgentProviderSourcePriorityListV2WithDefaults instantiates a new AIAgentProviderSourcePriorityListV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *AIAgentProviderSourcePriorityListV2) GetData() []AIAgentProviderSourcePriorityV2`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *AIAgentProviderSourcePriorityListV2) GetDataOk() (*[]AIAgentProviderSourcePriorityV2, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *AIAgentProviderSourcePriorityListV2) SetData(v []AIAgentProviderSourcePriorityV2)`

SetData sets Data field to given value.


### GetReconciliationInProgress

`func (o *AIAgentProviderSourcePriorityListV2) GetReconciliationInProgress() bool`

GetReconciliationInProgress returns the ReconciliationInProgress field if non-nil, zero value otherwise.

### GetReconciliationInProgressOk

`func (o *AIAgentProviderSourcePriorityListV2) GetReconciliationInProgressOk() (*bool, bool)`

GetReconciliationInProgressOk returns a tuple with the ReconciliationInProgress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReconciliationInProgress

`func (o *AIAgentProviderSourcePriorityListV2) SetReconciliationInProgress(v bool)`

SetReconciliationInProgress sets ReconciliationInProgress field to given value.

### HasReconciliationInProgress

`func (o *AIAgentProviderSourcePriorityListV2) HasReconciliationInProgress() bool`

HasReconciliationInProgress returns a boolean if a field has been set.

### GetLinks

`func (o *AIAgentProviderSourcePriorityListV2) GetLinks() LinksSelfAndNext`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *AIAgentProviderSourcePriorityListV2) GetLinksOk() (*LinksSelfAndNext, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *AIAgentProviderSourcePriorityListV2) SetLinks(v LinksSelfAndNext)`

SetLinks sets Links field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


