# AgentGatewayResourceConnectionSummary

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | Unique identifier for the resource connection. | 
**Orn** | **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the resource connection. | 
**Resource** | Pointer to [**AgentGatewayResourceConnectionSummaryResource**](AgentGatewayResourceConnectionSummaryResource.md) |  | [optional] 
**Status** | **string** | Status of the resource connection. | 

## Methods

### NewAgentGatewayResourceConnectionSummary

`func NewAgentGatewayResourceConnectionSummary(id string, orn string, status string, ) *AgentGatewayResourceConnectionSummary`

NewAgentGatewayResourceConnectionSummary instantiates a new AgentGatewayResourceConnectionSummary object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentGatewayResourceConnectionSummaryWithDefaults

`func NewAgentGatewayResourceConnectionSummaryWithDefaults() *AgentGatewayResourceConnectionSummary`

NewAgentGatewayResourceConnectionSummaryWithDefaults instantiates a new AgentGatewayResourceConnectionSummary object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *AgentGatewayResourceConnectionSummary) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AgentGatewayResourceConnectionSummary) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AgentGatewayResourceConnectionSummary) SetId(v string)`

SetId sets Id field to given value.


### GetOrn

`func (o *AgentGatewayResourceConnectionSummary) GetOrn() string`

GetOrn returns the Orn field if non-nil, zero value otherwise.

### GetOrnOk

`func (o *AgentGatewayResourceConnectionSummary) GetOrnOk() (*string, bool)`

GetOrnOk returns a tuple with the Orn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrn

`func (o *AgentGatewayResourceConnectionSummary) SetOrn(v string)`

SetOrn sets Orn field to given value.


### GetResource

`func (o *AgentGatewayResourceConnectionSummary) GetResource() AgentGatewayResourceConnectionSummaryResource`

GetResource returns the Resource field if non-nil, zero value otherwise.

### GetResourceOk

`func (o *AgentGatewayResourceConnectionSummary) GetResourceOk() (*AgentGatewayResourceConnectionSummaryResource, bool)`

GetResourceOk returns a tuple with the Resource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResource

`func (o *AgentGatewayResourceConnectionSummary) SetResource(v AgentGatewayResourceConnectionSummaryResource)`

SetResource sets Resource field to given value.

### HasResource

`func (o *AgentGatewayResourceConnectionSummary) HasResource() bool`

HasResource returns a boolean if a field has been set.

### GetStatus

`func (o *AgentGatewayResourceConnectionSummary) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *AgentGatewayResourceConnectionSummary) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *AgentGatewayResourceConnectionSummary) SetStatus(v string)`

SetStatus sets Status field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


