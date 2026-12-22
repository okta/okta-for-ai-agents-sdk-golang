# AIAgentStagingV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ExistingAgent** | Pointer to [**AIAgentV2**](AIAgentV2.md) |  | [optional] 
**Id** | **string** | The ID of the staging item | 
**IncomingAgent** | [**AIAgentV2**](AIAgentV2.md) |  | 
**Type** | [**AIAgentStagingType**](AIAgentStagingType.md) |  | 

## Methods

### NewAIAgentStagingV2

`func NewAIAgentStagingV2(id string, incomingAgent AIAgentV2, type_ AIAgentStagingType, ) *AIAgentStagingV2`

NewAIAgentStagingV2 instantiates a new AIAgentStagingV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAIAgentStagingV2WithDefaults

`func NewAIAgentStagingV2WithDefaults() *AIAgentStagingV2`

NewAIAgentStagingV2WithDefaults instantiates a new AIAgentStagingV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetExistingAgent

`func (o *AIAgentStagingV2) GetExistingAgent() AIAgentV2`

GetExistingAgent returns the ExistingAgent field if non-nil, zero value otherwise.

### GetExistingAgentOk

`func (o *AIAgentStagingV2) GetExistingAgentOk() (*AIAgentV2, bool)`

GetExistingAgentOk returns a tuple with the ExistingAgent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExistingAgent

`func (o *AIAgentStagingV2) SetExistingAgent(v AIAgentV2)`

SetExistingAgent sets ExistingAgent field to given value.

### HasExistingAgent

`func (o *AIAgentStagingV2) HasExistingAgent() bool`

HasExistingAgent returns a boolean if a field has been set.

### GetId

`func (o *AIAgentStagingV2) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AIAgentStagingV2) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AIAgentStagingV2) SetId(v string)`

SetId sets Id field to given value.


### GetIncomingAgent

`func (o *AIAgentStagingV2) GetIncomingAgent() AIAgentV2`

GetIncomingAgent returns the IncomingAgent field if non-nil, zero value otherwise.

### GetIncomingAgentOk

`func (o *AIAgentStagingV2) GetIncomingAgentOk() (*AIAgentV2, bool)`

GetIncomingAgentOk returns a tuple with the IncomingAgent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncomingAgent

`func (o *AIAgentStagingV2) SetIncomingAgent(v AIAgentV2)`

SetIncomingAgent sets IncomingAgent field to given value.


### GetType

`func (o *AIAgentStagingV2) GetType() AIAgentStagingType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AIAgentStagingV2) GetTypeOk() (*AIAgentStagingType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AIAgentStagingV2) SetType(v AIAgentStagingType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


