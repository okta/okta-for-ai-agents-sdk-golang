# ListAIAgentsV2200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]AIAgentV2**](AIAgentV2.md) |  | 
**Links** | [**LinksSelfAndNext**](LinksSelfAndNext.md) |  | 

## Methods

### NewListAIAgentsV2200Response

`func NewListAIAgentsV2200Response(data []AIAgentV2, links LinksSelfAndNext, ) *ListAIAgentsV2200Response`

NewListAIAgentsV2200Response instantiates a new ListAIAgentsV2200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListAIAgentsV2200ResponseWithDefaults

`func NewListAIAgentsV2200ResponseWithDefaults() *ListAIAgentsV2200Response`

NewListAIAgentsV2200ResponseWithDefaults instantiates a new ListAIAgentsV2200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ListAIAgentsV2200Response) GetData() []AIAgentV2`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ListAIAgentsV2200Response) GetDataOk() (*[]AIAgentV2, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ListAIAgentsV2200Response) SetData(v []AIAgentV2)`

SetData sets Data field to given value.


### GetLinks

`func (o *ListAIAgentsV2200Response) GetLinks() LinksSelfAndNext`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ListAIAgentsV2200Response) GetLinksOk() (*LinksSelfAndNext, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ListAIAgentsV2200Response) SetLinks(v LinksSelfAndNext)`

SetLinks sets Links field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


