# DelegationLinkListV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]DelegationLinkV2**](DelegationLinkV2.md) | All configured delegation links | 
**Links** | [**LinksSelfAndNext**](LinksSelfAndNext.md) |  | 

## Methods

### NewDelegationLinkListV2

`func NewDelegationLinkListV2(data []DelegationLinkV2, links LinksSelfAndNext, ) *DelegationLinkListV2`

NewDelegationLinkListV2 instantiates a new DelegationLinkListV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDelegationLinkListV2WithDefaults

`func NewDelegationLinkListV2WithDefaults() *DelegationLinkListV2`

NewDelegationLinkListV2WithDefaults instantiates a new DelegationLinkListV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *DelegationLinkListV2) GetData() []DelegationLinkV2`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *DelegationLinkListV2) GetDataOk() (*[]DelegationLinkV2, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *DelegationLinkListV2) SetData(v []DelegationLinkV2)`

SetData sets Data field to given value.


### GetLinks

`func (o *DelegationLinkListV2) GetLinks() LinksSelfAndNext`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *DelegationLinkListV2) GetLinksOk() (*LinksSelfAndNext, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *DelegationLinkListV2) SetLinks(v LinksSelfAndNext)`

SetLinks sets Links field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


