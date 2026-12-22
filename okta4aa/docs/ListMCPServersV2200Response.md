# ListMCPServersV2200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]MCPServerV2**](MCPServerV2.md) |  | 
**Links** | [**LinksSelfAndNext**](LinksSelfAndNext.md) |  | 

## Methods

### NewListMCPServersV2200Response

`func NewListMCPServersV2200Response(data []MCPServerV2, links LinksSelfAndNext, ) *ListMCPServersV2200Response`

NewListMCPServersV2200Response instantiates a new ListMCPServersV2200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListMCPServersV2200ResponseWithDefaults

`func NewListMCPServersV2200ResponseWithDefaults() *ListMCPServersV2200Response`

NewListMCPServersV2200ResponseWithDefaults instantiates a new ListMCPServersV2200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ListMCPServersV2200Response) GetData() []MCPServerV2`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ListMCPServersV2200Response) GetDataOk() (*[]MCPServerV2, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ListMCPServersV2200Response) SetData(v []MCPServerV2)`

SetData sets Data field to given value.


### GetLinks

`func (o *ListMCPServersV2200Response) GetLinks() LinksSelfAndNext`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ListMCPServersV2200Response) GetLinksOk() (*LinksSelfAndNext, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ListMCPServersV2200Response) SetLinks(v LinksSelfAndNext)`

SetLinks sets Links field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


