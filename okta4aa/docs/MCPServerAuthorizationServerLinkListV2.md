# MCPServerAuthorizationServerLinkListV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]MCPServerAuthorizationServerLinkV2**](MCPServerAuthorizationServerLinkV2.md) |  | 
**Links** | [**LinksSelfAndNext**](LinksSelfAndNext.md) |  | 

## Methods

### NewMCPServerAuthorizationServerLinkListV2

`func NewMCPServerAuthorizationServerLinkListV2(data []MCPServerAuthorizationServerLinkV2, links LinksSelfAndNext, ) *MCPServerAuthorizationServerLinkListV2`

NewMCPServerAuthorizationServerLinkListV2 instantiates a new MCPServerAuthorizationServerLinkListV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMCPServerAuthorizationServerLinkListV2WithDefaults

`func NewMCPServerAuthorizationServerLinkListV2WithDefaults() *MCPServerAuthorizationServerLinkListV2`

NewMCPServerAuthorizationServerLinkListV2WithDefaults instantiates a new MCPServerAuthorizationServerLinkListV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *MCPServerAuthorizationServerLinkListV2) GetData() []MCPServerAuthorizationServerLinkV2`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *MCPServerAuthorizationServerLinkListV2) GetDataOk() (*[]MCPServerAuthorizationServerLinkV2, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *MCPServerAuthorizationServerLinkListV2) SetData(v []MCPServerAuthorizationServerLinkV2)`

SetData sets Data field to given value.


### GetLinks

`func (o *MCPServerAuthorizationServerLinkListV2) GetLinks() LinksSelfAndNext`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *MCPServerAuthorizationServerLinkListV2) GetLinksOk() (*LinksSelfAndNext, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *MCPServerAuthorizationServerLinkListV2) SetLinks(v LinksSelfAndNext)`

SetLinks sets Links field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


