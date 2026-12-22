# ResourceConnectionListV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]ResourceConnectionV2**](ResourceConnectionV2.md) |  | 
**Links** | [**LinksSelfAndNext**](LinksSelfAndNext.md) |  | 

## Methods

### NewResourceConnectionListV2

`func NewResourceConnectionListV2(data []ResourceConnectionV2, links LinksSelfAndNext, ) *ResourceConnectionListV2`

NewResourceConnectionListV2 instantiates a new ResourceConnectionListV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceConnectionListV2WithDefaults

`func NewResourceConnectionListV2WithDefaults() *ResourceConnectionListV2`

NewResourceConnectionListV2WithDefaults instantiates a new ResourceConnectionListV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ResourceConnectionListV2) GetData() []ResourceConnectionV2`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ResourceConnectionListV2) GetDataOk() (*[]ResourceConnectionV2, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ResourceConnectionListV2) SetData(v []ResourceConnectionV2)`

SetData sets Data field to given value.


### GetLinks

`func (o *ResourceConnectionListV2) GetLinks() LinksSelfAndNext`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ResourceConnectionListV2) GetLinksOk() (*LinksSelfAndNext, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ResourceConnectionListV2) SetLinks(v LinksSelfAndNext)`

SetLinks sets Links field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


