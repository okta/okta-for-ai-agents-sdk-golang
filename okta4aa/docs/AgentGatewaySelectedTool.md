# AgentGatewaySelectedTool

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ConnectionOrn** | **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the connection that provides authentication for the resource server this tool is bound to | 
**Id** | **string** | Unique identifier for the selected tool. Use this value in the &#x60;{toolId}&#x60; path parameter. | [readonly] 
**Profile** | Pointer to [**AgentGatewayToolProfile**](AgentGatewayToolProfile.md) |  | [optional] 
**SourceOrn** | **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the source tool on the upstream resource server | 
**Status** | **string** | Validity status of the tool relative to the upstream MCP server | [readonly] 
**Embedded** | Pointer to [**AgentGatewaySelectedToolEmbedded**](AgentGatewaySelectedToolEmbedded.md) |  | [optional] 

## Methods

### NewAgentGatewaySelectedTool

`func NewAgentGatewaySelectedTool(connectionOrn string, id string, sourceOrn string, status string, ) *AgentGatewaySelectedTool`

NewAgentGatewaySelectedTool instantiates a new AgentGatewaySelectedTool object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentGatewaySelectedToolWithDefaults

`func NewAgentGatewaySelectedToolWithDefaults() *AgentGatewaySelectedTool`

NewAgentGatewaySelectedToolWithDefaults instantiates a new AgentGatewaySelectedTool object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConnectionOrn

`func (o *AgentGatewaySelectedTool) GetConnectionOrn() string`

GetConnectionOrn returns the ConnectionOrn field if non-nil, zero value otherwise.

### GetConnectionOrnOk

`func (o *AgentGatewaySelectedTool) GetConnectionOrnOk() (*string, bool)`

GetConnectionOrnOk returns a tuple with the ConnectionOrn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectionOrn

`func (o *AgentGatewaySelectedTool) SetConnectionOrn(v string)`

SetConnectionOrn sets ConnectionOrn field to given value.


### GetId

`func (o *AgentGatewaySelectedTool) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AgentGatewaySelectedTool) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AgentGatewaySelectedTool) SetId(v string)`

SetId sets Id field to given value.


### GetProfile

`func (o *AgentGatewaySelectedTool) GetProfile() AgentGatewayToolProfile`

GetProfile returns the Profile field if non-nil, zero value otherwise.

### GetProfileOk

`func (o *AgentGatewaySelectedTool) GetProfileOk() (*AgentGatewayToolProfile, bool)`

GetProfileOk returns a tuple with the Profile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProfile

`func (o *AgentGatewaySelectedTool) SetProfile(v AgentGatewayToolProfile)`

SetProfile sets Profile field to given value.

### HasProfile

`func (o *AgentGatewaySelectedTool) HasProfile() bool`

HasProfile returns a boolean if a field has been set.

### GetSourceOrn

`func (o *AgentGatewaySelectedTool) GetSourceOrn() string`

GetSourceOrn returns the SourceOrn field if non-nil, zero value otherwise.

### GetSourceOrnOk

`func (o *AgentGatewaySelectedTool) GetSourceOrnOk() (*string, bool)`

GetSourceOrnOk returns a tuple with the SourceOrn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceOrn

`func (o *AgentGatewaySelectedTool) SetSourceOrn(v string)`

SetSourceOrn sets SourceOrn field to given value.


### GetStatus

`func (o *AgentGatewaySelectedTool) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *AgentGatewaySelectedTool) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *AgentGatewaySelectedTool) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetEmbedded

`func (o *AgentGatewaySelectedTool) GetEmbedded() AgentGatewaySelectedToolEmbedded`

GetEmbedded returns the Embedded field if non-nil, zero value otherwise.

### GetEmbeddedOk

`func (o *AgentGatewaySelectedTool) GetEmbeddedOk() (*AgentGatewaySelectedToolEmbedded, bool)`

GetEmbeddedOk returns a tuple with the Embedded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbedded

`func (o *AgentGatewaySelectedTool) SetEmbedded(v AgentGatewaySelectedToolEmbedded)`

SetEmbedded sets Embedded field to given value.

### HasEmbedded

`func (o *AgentGatewaySelectedTool) HasEmbedded() bool`

HasEmbedded returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


