# ListAgentGatewaysV2200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]AgentGatewayBase**](AgentGatewayBase.md) |  | 
**Links** | [**LinksSelfAndNext**](LinksSelfAndNext.md) |  | 

## Methods

### NewListAgentGatewaysV2200Response

`func NewListAgentGatewaysV2200Response(data []AgentGatewayBase, links LinksSelfAndNext, ) *ListAgentGatewaysV2200Response`

NewListAgentGatewaysV2200Response instantiates a new ListAgentGatewaysV2200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListAgentGatewaysV2200ResponseWithDefaults

`func NewListAgentGatewaysV2200ResponseWithDefaults() *ListAgentGatewaysV2200Response`

NewListAgentGatewaysV2200ResponseWithDefaults instantiates a new ListAgentGatewaysV2200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ListAgentGatewaysV2200Response) GetData() []AgentGatewayBase`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ListAgentGatewaysV2200Response) GetDataOk() (*[]AgentGatewayBase, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ListAgentGatewaysV2200Response) SetData(v []AgentGatewayBase)`

SetData sets Data field to given value.


### GetLinks

`func (o *ListAgentGatewaysV2200Response) GetLinks() LinksSelfAndNext`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ListAgentGatewaysV2200Response) GetLinksOk() (*LinksSelfAndNext, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ListAgentGatewaysV2200Response) SetLinks(v LinksSelfAndNext)`

SetLinks sets Links field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


