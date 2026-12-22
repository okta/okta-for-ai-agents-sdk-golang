# ListAgentGateways200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]AgentGatewayServerResource**](AgentGatewayServerResource.md) |  | 
**Links** | [**LinksSelfAndNext**](LinksSelfAndNext.md) |  | 

## Methods

### NewListAgentGateways200Response

`func NewListAgentGateways200Response(data []AgentGatewayServerResource, links LinksSelfAndNext, ) *ListAgentGateways200Response`

NewListAgentGateways200Response instantiates a new ListAgentGateways200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListAgentGateways200ResponseWithDefaults

`func NewListAgentGateways200ResponseWithDefaults() *ListAgentGateways200Response`

NewListAgentGateways200ResponseWithDefaults instantiates a new ListAgentGateways200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ListAgentGateways200Response) GetData() []AgentGatewayServerResource`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ListAgentGateways200Response) GetDataOk() (*[]AgentGatewayServerResource, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ListAgentGateways200Response) SetData(v []AgentGatewayServerResource)`

SetData sets Data field to given value.


### GetLinks

`func (o *ListAgentGateways200Response) GetLinks() LinksSelfAndNext`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ListAgentGateways200Response) GetLinksOk() (*LinksSelfAndNext, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ListAgentGateways200Response) SetLinks(v LinksSelfAndNext)`

SetLinks sets Links field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


