# AIAgentLinksV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Providers** | Pointer to **[]string** | Link to the associated providers | [optional] 
**ResourceServer** | Pointer to **string** | Link to the associated agent-to-agent (A2A) server resource | [optional] 
**DelegationLinks** | Pointer to **string** | Link to delegation links for the AI agent | [optional] 

## Methods

### NewAIAgentLinksV2

`func NewAIAgentLinksV2() *AIAgentLinksV2`

NewAIAgentLinksV2 instantiates a new AIAgentLinksV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAIAgentLinksV2WithDefaults

`func NewAIAgentLinksV2WithDefaults() *AIAgentLinksV2`

NewAIAgentLinksV2WithDefaults instantiates a new AIAgentLinksV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetProviders

`func (o *AIAgentLinksV2) GetProviders() []string`

GetProviders returns the Providers field if non-nil, zero value otherwise.

### GetProvidersOk

`func (o *AIAgentLinksV2) GetProvidersOk() (*[]string, bool)`

GetProvidersOk returns a tuple with the Providers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviders

`func (o *AIAgentLinksV2) SetProviders(v []string)`

SetProviders sets Providers field to given value.

### HasProviders

`func (o *AIAgentLinksV2) HasProviders() bool`

HasProviders returns a boolean if a field has been set.

### GetResourceServer

`func (o *AIAgentLinksV2) GetResourceServer() string`

GetResourceServer returns the ResourceServer field if non-nil, zero value otherwise.

### GetResourceServerOk

`func (o *AIAgentLinksV2) GetResourceServerOk() (*string, bool)`

GetResourceServerOk returns a tuple with the ResourceServer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceServer

`func (o *AIAgentLinksV2) SetResourceServer(v string)`

SetResourceServer sets ResourceServer field to given value.

### HasResourceServer

`func (o *AIAgentLinksV2) HasResourceServer() bool`

HasResourceServer returns a boolean if a field has been set.

### GetDelegationLinks

`func (o *AIAgentLinksV2) GetDelegationLinks() string`

GetDelegationLinks returns the DelegationLinks field if non-nil, zero value otherwise.

### GetDelegationLinksOk

`func (o *AIAgentLinksV2) GetDelegationLinksOk() (*string, bool)`

GetDelegationLinksOk returns a tuple with the DelegationLinks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDelegationLinks

`func (o *AIAgentLinksV2) SetDelegationLinks(v string)`

SetDelegationLinks sets DelegationLinks field to given value.

### HasDelegationLinks

`func (o *AIAgentLinksV2) HasDelegationLinks() bool`

HasDelegationLinks returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


