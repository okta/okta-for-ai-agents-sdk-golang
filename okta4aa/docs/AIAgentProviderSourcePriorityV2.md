# AIAgentProviderSourcePriorityV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EnabledPlatforms** | Pointer to **[]string** | The AI agent platform identifiers enabled for this integration source | [optional] 
**Id** | **string** | The ID of the app instance that acts as the integration source for this provider | 
**Priority** | **int32** | The relative priority of this integration source. Lower values indicate higher priority. Values are assigned in multiples of 10 (10, 20, 30, ...) to leave space for future insertions. | 
**ProviderId** | Pointer to **string** | The ID of the AI agent provider that manages this integration source | [optional] 

## Methods

### NewAIAgentProviderSourcePriorityV2

`func NewAIAgentProviderSourcePriorityV2(id string, priority int32, ) *AIAgentProviderSourcePriorityV2`

NewAIAgentProviderSourcePriorityV2 instantiates a new AIAgentProviderSourcePriorityV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAIAgentProviderSourcePriorityV2WithDefaults

`func NewAIAgentProviderSourcePriorityV2WithDefaults() *AIAgentProviderSourcePriorityV2`

NewAIAgentProviderSourcePriorityV2WithDefaults instantiates a new AIAgentProviderSourcePriorityV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnabledPlatforms

`func (o *AIAgentProviderSourcePriorityV2) GetEnabledPlatforms() []string`

GetEnabledPlatforms returns the EnabledPlatforms field if non-nil, zero value otherwise.

### GetEnabledPlatformsOk

`func (o *AIAgentProviderSourcePriorityV2) GetEnabledPlatformsOk() (*[]string, bool)`

GetEnabledPlatformsOk returns a tuple with the EnabledPlatforms field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabledPlatforms

`func (o *AIAgentProviderSourcePriorityV2) SetEnabledPlatforms(v []string)`

SetEnabledPlatforms sets EnabledPlatforms field to given value.

### HasEnabledPlatforms

`func (o *AIAgentProviderSourcePriorityV2) HasEnabledPlatforms() bool`

HasEnabledPlatforms returns a boolean if a field has been set.

### GetId

`func (o *AIAgentProviderSourcePriorityV2) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AIAgentProviderSourcePriorityV2) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AIAgentProviderSourcePriorityV2) SetId(v string)`

SetId sets Id field to given value.


### GetPriority

`func (o *AIAgentProviderSourcePriorityV2) GetPriority() int32`

GetPriority returns the Priority field if non-nil, zero value otherwise.

### GetPriorityOk

`func (o *AIAgentProviderSourcePriorityV2) GetPriorityOk() (*int32, bool)`

GetPriorityOk returns a tuple with the Priority field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriority

`func (o *AIAgentProviderSourcePriorityV2) SetPriority(v int32)`

SetPriority sets Priority field to given value.


### GetProviderId

`func (o *AIAgentProviderSourcePriorityV2) GetProviderId() string`

GetProviderId returns the ProviderId field if non-nil, zero value otherwise.

### GetProviderIdOk

`func (o *AIAgentProviderSourcePriorityV2) GetProviderIdOk() (*string, bool)`

GetProviderIdOk returns a tuple with the ProviderId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderId

`func (o *AIAgentProviderSourcePriorityV2) SetProviderId(v string)`

SetProviderId sets ProviderId field to given value.

### HasProviderId

`func (o *AIAgentProviderSourcePriorityV2) HasProviderId() bool`

HasProviderId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


