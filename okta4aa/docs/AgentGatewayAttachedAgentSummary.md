# AgentGatewayAttachedAgentSummary

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | Unique identifier for the AI agent. | 
**Orn** | **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the AI agent. | 
**Profile** | Pointer to [**AgentGatewayAttachedAgentSummaryProfile**](AgentGatewayAttachedAgentSummaryProfile.md) |  | [optional] 

## Methods

### NewAgentGatewayAttachedAgentSummary

`func NewAgentGatewayAttachedAgentSummary(id string, orn string, ) *AgentGatewayAttachedAgentSummary`

NewAgentGatewayAttachedAgentSummary instantiates a new AgentGatewayAttachedAgentSummary object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentGatewayAttachedAgentSummaryWithDefaults

`func NewAgentGatewayAttachedAgentSummaryWithDefaults() *AgentGatewayAttachedAgentSummary`

NewAgentGatewayAttachedAgentSummaryWithDefaults instantiates a new AgentGatewayAttachedAgentSummary object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *AgentGatewayAttachedAgentSummary) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AgentGatewayAttachedAgentSummary) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AgentGatewayAttachedAgentSummary) SetId(v string)`

SetId sets Id field to given value.


### GetOrn

`func (o *AgentGatewayAttachedAgentSummary) GetOrn() string`

GetOrn returns the Orn field if non-nil, zero value otherwise.

### GetOrnOk

`func (o *AgentGatewayAttachedAgentSummary) GetOrnOk() (*string, bool)`

GetOrnOk returns a tuple with the Orn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrn

`func (o *AgentGatewayAttachedAgentSummary) SetOrn(v string)`

SetOrn sets Orn field to given value.


### GetProfile

`func (o *AgentGatewayAttachedAgentSummary) GetProfile() AgentGatewayAttachedAgentSummaryProfile`

GetProfile returns the Profile field if non-nil, zero value otherwise.

### GetProfileOk

`func (o *AgentGatewayAttachedAgentSummary) GetProfileOk() (*AgentGatewayAttachedAgentSummaryProfile, bool)`

GetProfileOk returns a tuple with the Profile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProfile

`func (o *AgentGatewayAttachedAgentSummary) SetProfile(v AgentGatewayAttachedAgentSummaryProfile)`

SetProfile sets Profile field to given value.

### HasProfile

`func (o *AgentGatewayAttachedAgentSummary) HasProfile() bool`

HasProfile returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


