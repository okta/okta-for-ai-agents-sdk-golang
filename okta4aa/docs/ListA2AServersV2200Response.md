# ListA2AServersV2200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]A2AServerV2**](A2AServerV2.md) |  | 
**Links** | [**LinksSelfAndNext**](LinksSelfAndNext.md) |  | 

## Methods

### NewListA2AServersV2200Response

`func NewListA2AServersV2200Response(data []A2AServerV2, links LinksSelfAndNext, ) *ListA2AServersV2200Response`

NewListA2AServersV2200Response instantiates a new ListA2AServersV2200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListA2AServersV2200ResponseWithDefaults

`func NewListA2AServersV2200ResponseWithDefaults() *ListA2AServersV2200Response`

NewListA2AServersV2200ResponseWithDefaults instantiates a new ListA2AServersV2200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ListA2AServersV2200Response) GetData() []A2AServerV2`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ListA2AServersV2200Response) GetDataOk() (*[]A2AServerV2, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ListA2AServersV2200Response) SetData(v []A2AServerV2)`

SetData sets Data field to given value.


### GetLinks

`func (o *ListA2AServersV2200Response) GetLinks() LinksSelfAndNext`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ListA2AServersV2200Response) GetLinksOk() (*LinksSelfAndNext, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ListA2AServersV2200Response) SetLinks(v LinksSelfAndNext)`

SetLinks sets Links field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


