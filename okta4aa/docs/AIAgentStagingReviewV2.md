# AIAgentStagingReviewV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AttributeDifferences** | [**[]AIAgentStagingAttributeDifference**](AIAgentStagingAttributeDifference.md) | Field-level comparison between the incoming and existing agents | 
**ExistingAgent** | [**AIAgentStagingReviewAgentV2**](AIAgentStagingReviewAgentV2.md) |  | 
**IncomingAgent** | [**AIAgentStagingReviewAgentV2**](AIAgentStagingReviewAgentV2.md) |  | 
**MatchingCriteria** | **string** | The evaluated result of the provider&#39;s deduplication expression that caused this duplicate match | 
**Type** | **string** | The type of the staging item. Always &#x60;DUPLICATE&#x60; for a staging review. | 

## Methods

### NewAIAgentStagingReviewV2

`func NewAIAgentStagingReviewV2(attributeDifferences []AIAgentStagingAttributeDifference, existingAgent AIAgentStagingReviewAgentV2, incomingAgent AIAgentStagingReviewAgentV2, matchingCriteria string, type_ string, ) *AIAgentStagingReviewV2`

NewAIAgentStagingReviewV2 instantiates a new AIAgentStagingReviewV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAIAgentStagingReviewV2WithDefaults

`func NewAIAgentStagingReviewV2WithDefaults() *AIAgentStagingReviewV2`

NewAIAgentStagingReviewV2WithDefaults instantiates a new AIAgentStagingReviewV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributeDifferences

`func (o *AIAgentStagingReviewV2) GetAttributeDifferences() []AIAgentStagingAttributeDifference`

GetAttributeDifferences returns the AttributeDifferences field if non-nil, zero value otherwise.

### GetAttributeDifferencesOk

`func (o *AIAgentStagingReviewV2) GetAttributeDifferencesOk() (*[]AIAgentStagingAttributeDifference, bool)`

GetAttributeDifferencesOk returns a tuple with the AttributeDifferences field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributeDifferences

`func (o *AIAgentStagingReviewV2) SetAttributeDifferences(v []AIAgentStagingAttributeDifference)`

SetAttributeDifferences sets AttributeDifferences field to given value.


### GetExistingAgent

`func (o *AIAgentStagingReviewV2) GetExistingAgent() AIAgentStagingReviewAgentV2`

GetExistingAgent returns the ExistingAgent field if non-nil, zero value otherwise.

### GetExistingAgentOk

`func (o *AIAgentStagingReviewV2) GetExistingAgentOk() (*AIAgentStagingReviewAgentV2, bool)`

GetExistingAgentOk returns a tuple with the ExistingAgent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExistingAgent

`func (o *AIAgentStagingReviewV2) SetExistingAgent(v AIAgentStagingReviewAgentV2)`

SetExistingAgent sets ExistingAgent field to given value.


### GetIncomingAgent

`func (o *AIAgentStagingReviewV2) GetIncomingAgent() AIAgentStagingReviewAgentV2`

GetIncomingAgent returns the IncomingAgent field if non-nil, zero value otherwise.

### GetIncomingAgentOk

`func (o *AIAgentStagingReviewV2) GetIncomingAgentOk() (*AIAgentStagingReviewAgentV2, bool)`

GetIncomingAgentOk returns a tuple with the IncomingAgent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncomingAgent

`func (o *AIAgentStagingReviewV2) SetIncomingAgent(v AIAgentStagingReviewAgentV2)`

SetIncomingAgent sets IncomingAgent field to given value.


### GetMatchingCriteria

`func (o *AIAgentStagingReviewV2) GetMatchingCriteria() string`

GetMatchingCriteria returns the MatchingCriteria field if non-nil, zero value otherwise.

### GetMatchingCriteriaOk

`func (o *AIAgentStagingReviewV2) GetMatchingCriteriaOk() (*string, bool)`

GetMatchingCriteriaOk returns a tuple with the MatchingCriteria field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMatchingCriteria

`func (o *AIAgentStagingReviewV2) SetMatchingCriteria(v string)`

SetMatchingCriteria sets MatchingCriteria field to given value.


### GetType

`func (o *AIAgentStagingReviewV2) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AIAgentStagingReviewV2) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AIAgentStagingReviewV2) SetType(v string)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


