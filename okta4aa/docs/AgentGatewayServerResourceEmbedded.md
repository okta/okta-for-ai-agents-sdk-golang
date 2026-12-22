# AgentGatewayServerResourceEmbedded

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AttachedAgents** | Pointer to [**[]AgentGatewayAttachedAgentSummary**](AgentGatewayAttachedAgentSummary.md) | Summary of AI agents allow-listed to call this agent gateway. Present only when &#x60;?expand&#x3D;attachedAgents&#x60; is passed. Full agent details live at the [AI agent get endpoint](#tag/AgentRegistration/operation/getAIAgent). | [optional] 
**ConnectedResources** | Pointer to [**[]AgentGatewayResourceConnectionSummary**](AgentGatewayResourceConnectionSummary.md) | Summary of resource connections currently bound to this agent gateway. Present only when &#x60;?expand&#x3D;connectedResources&#x60; is passed. Full connection details live at the [connections list endpoint](#tag/VirtualMCPConnections/operation/listVirtualMCPConnections). | [optional] 

## Methods

### NewAgentGatewayServerResourceEmbedded

`func NewAgentGatewayServerResourceEmbedded() *AgentGatewayServerResourceEmbedded`

NewAgentGatewayServerResourceEmbedded instantiates a new AgentGatewayServerResourceEmbedded object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentGatewayServerResourceEmbeddedWithDefaults

`func NewAgentGatewayServerResourceEmbeddedWithDefaults() *AgentGatewayServerResourceEmbedded`

NewAgentGatewayServerResourceEmbeddedWithDefaults instantiates a new AgentGatewayServerResourceEmbedded object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttachedAgents

`func (o *AgentGatewayServerResourceEmbedded) GetAttachedAgents() []AgentGatewayAttachedAgentSummary`

GetAttachedAgents returns the AttachedAgents field if non-nil, zero value otherwise.

### GetAttachedAgentsOk

`func (o *AgentGatewayServerResourceEmbedded) GetAttachedAgentsOk() (*[]AgentGatewayAttachedAgentSummary, bool)`

GetAttachedAgentsOk returns a tuple with the AttachedAgents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttachedAgents

`func (o *AgentGatewayServerResourceEmbedded) SetAttachedAgents(v []AgentGatewayAttachedAgentSummary)`

SetAttachedAgents sets AttachedAgents field to given value.

### HasAttachedAgents

`func (o *AgentGatewayServerResourceEmbedded) HasAttachedAgents() bool`

HasAttachedAgents returns a boolean if a field has been set.

### GetConnectedResources

`func (o *AgentGatewayServerResourceEmbedded) GetConnectedResources() []AgentGatewayResourceConnectionSummary`

GetConnectedResources returns the ConnectedResources field if non-nil, zero value otherwise.

### GetConnectedResourcesOk

`func (o *AgentGatewayServerResourceEmbedded) GetConnectedResourcesOk() (*[]AgentGatewayResourceConnectionSummary, bool)`

GetConnectedResourcesOk returns a tuple with the ConnectedResources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectedResources

`func (o *AgentGatewayServerResourceEmbedded) SetConnectedResources(v []AgentGatewayResourceConnectionSummary)`

SetConnectedResources sets ConnectedResources field to given value.

### HasConnectedResources

`func (o *AgentGatewayServerResourceEmbedded) HasConnectedResources() bool`

HasConnectedResources returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


