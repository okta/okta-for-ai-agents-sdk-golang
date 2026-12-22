# ListApiServersV2200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]ApiServerV2**](ApiServerV2.md) |  | 
**Links** | [**LinksSelfAndNext**](LinksSelfAndNext.md) |  | 

## Methods

### NewListApiServersV2200Response

`func NewListApiServersV2200Response(data []ApiServerV2, links LinksSelfAndNext, ) *ListApiServersV2200Response`

NewListApiServersV2200Response instantiates a new ListApiServersV2200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListApiServersV2200ResponseWithDefaults

`func NewListApiServersV2200ResponseWithDefaults() *ListApiServersV2200Response`

NewListApiServersV2200ResponseWithDefaults instantiates a new ListApiServersV2200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ListApiServersV2200Response) GetData() []ApiServerV2`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ListApiServersV2200Response) GetDataOk() (*[]ApiServerV2, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ListApiServersV2200Response) SetData(v []ApiServerV2)`

SetData sets Data field to given value.


### GetLinks

`func (o *ListApiServersV2200Response) GetLinks() LinksSelfAndNext`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ListApiServersV2200Response) GetLinksOk() (*LinksSelfAndNext, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ListApiServersV2200Response) SetLinks(v LinksSelfAndNext)`

SetLinks sets Links field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


