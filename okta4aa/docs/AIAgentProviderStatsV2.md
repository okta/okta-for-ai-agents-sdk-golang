# AIAgentProviderStatsV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AgentCount** | **int32** | The number of imported AI agents currently associated with this provider | 
**ProviderId** | **string** | The ID of the AI agent provider | 
**StagedAgentCount** | Pointer to **int32** | The number of unconfirmed (staged) agents pending conflict resolution for this provider | [optional] 
**MappedAttributeCount** | Pointer to **int32** | The number of attribute mappings configured for this provider&#39;s app instance | [optional] 

## Methods

### NewAIAgentProviderStatsV2

`func NewAIAgentProviderStatsV2(agentCount int32, providerId string, ) *AIAgentProviderStatsV2`

NewAIAgentProviderStatsV2 instantiates a new AIAgentProviderStatsV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAIAgentProviderStatsV2WithDefaults

`func NewAIAgentProviderStatsV2WithDefaults() *AIAgentProviderStatsV2`

NewAIAgentProviderStatsV2WithDefaults instantiates a new AIAgentProviderStatsV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentCount

`func (o *AIAgentProviderStatsV2) GetAgentCount() int32`

GetAgentCount returns the AgentCount field if non-nil, zero value otherwise.

### GetAgentCountOk

`func (o *AIAgentProviderStatsV2) GetAgentCountOk() (*int32, bool)`

GetAgentCountOk returns a tuple with the AgentCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentCount

`func (o *AIAgentProviderStatsV2) SetAgentCount(v int32)`

SetAgentCount sets AgentCount field to given value.


### GetProviderId

`func (o *AIAgentProviderStatsV2) GetProviderId() string`

GetProviderId returns the ProviderId field if non-nil, zero value otherwise.

### GetProviderIdOk

`func (o *AIAgentProviderStatsV2) GetProviderIdOk() (*string, bool)`

GetProviderIdOk returns a tuple with the ProviderId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderId

`func (o *AIAgentProviderStatsV2) SetProviderId(v string)`

SetProviderId sets ProviderId field to given value.


### GetStagedAgentCount

`func (o *AIAgentProviderStatsV2) GetStagedAgentCount() int32`

GetStagedAgentCount returns the StagedAgentCount field if non-nil, zero value otherwise.

### GetStagedAgentCountOk

`func (o *AIAgentProviderStatsV2) GetStagedAgentCountOk() (*int32, bool)`

GetStagedAgentCountOk returns a tuple with the StagedAgentCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStagedAgentCount

`func (o *AIAgentProviderStatsV2) SetStagedAgentCount(v int32)`

SetStagedAgentCount sets StagedAgentCount field to given value.

### HasStagedAgentCount

`func (o *AIAgentProviderStatsV2) HasStagedAgentCount() bool`

HasStagedAgentCount returns a boolean if a field has been set.

### GetMappedAttributeCount

`func (o *AIAgentProviderStatsV2) GetMappedAttributeCount() int32`

GetMappedAttributeCount returns the MappedAttributeCount field if non-nil, zero value otherwise.

### GetMappedAttributeCountOk

`func (o *AIAgentProviderStatsV2) GetMappedAttributeCountOk() (*int32, bool)`

GetMappedAttributeCountOk returns a tuple with the MappedAttributeCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMappedAttributeCount

`func (o *AIAgentProviderStatsV2) SetMappedAttributeCount(v int32)`

SetMappedAttributeCount sets MappedAttributeCount field to given value.

### HasMappedAttributeCount

`func (o *AIAgentProviderStatsV2) HasMappedAttributeCount() bool`

HasMappedAttributeCount returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


