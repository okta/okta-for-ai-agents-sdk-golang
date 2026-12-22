# AgentGatewayToolProfile

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Alias** | **string** | Admin-defined alias that overrides the tool&#39;s default name when exposed through the agent gateway | 
**Description** | Pointer to **string** | The description of the tool as reported by the upstream MCP server | [optional] 
**Name** | Pointer to **string** | The name of the tool as reported by the upstream MCP server | [optional] 

## Methods

### NewAgentGatewayToolProfile

`func NewAgentGatewayToolProfile(alias string, ) *AgentGatewayToolProfile`

NewAgentGatewayToolProfile instantiates a new AgentGatewayToolProfile object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentGatewayToolProfileWithDefaults

`func NewAgentGatewayToolProfileWithDefaults() *AgentGatewayToolProfile`

NewAgentGatewayToolProfileWithDefaults instantiates a new AgentGatewayToolProfile object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAlias

`func (o *AgentGatewayToolProfile) GetAlias() string`

GetAlias returns the Alias field if non-nil, zero value otherwise.

### GetAliasOk

`func (o *AgentGatewayToolProfile) GetAliasOk() (*string, bool)`

GetAliasOk returns a tuple with the Alias field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlias

`func (o *AgentGatewayToolProfile) SetAlias(v string)`

SetAlias sets Alias field to given value.


### GetDescription

`func (o *AgentGatewayToolProfile) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *AgentGatewayToolProfile) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *AgentGatewayToolProfile) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *AgentGatewayToolProfile) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetName

`func (o *AgentGatewayToolProfile) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *AgentGatewayToolProfile) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *AgentGatewayToolProfile) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *AgentGatewayToolProfile) HasName() bool`

HasName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


