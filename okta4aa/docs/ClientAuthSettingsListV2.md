# ClientAuthSettingsListV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]ClientAuthSettingsResponseV2**](ClientAuthSettingsResponseV2.md) | Array of client authentication settings | 
**Links** | [**LinksSelfAndNext**](LinksSelfAndNext.md) |  | 

## Methods

### NewClientAuthSettingsListV2

`func NewClientAuthSettingsListV2(data []ClientAuthSettingsResponseV2, links LinksSelfAndNext, ) *ClientAuthSettingsListV2`

NewClientAuthSettingsListV2 instantiates a new ClientAuthSettingsListV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientAuthSettingsListV2WithDefaults

`func NewClientAuthSettingsListV2WithDefaults() *ClientAuthSettingsListV2`

NewClientAuthSettingsListV2WithDefaults instantiates a new ClientAuthSettingsListV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ClientAuthSettingsListV2) GetData() []ClientAuthSettingsResponseV2`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ClientAuthSettingsListV2) GetDataOk() (*[]ClientAuthSettingsResponseV2, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ClientAuthSettingsListV2) SetData(v []ClientAuthSettingsResponseV2)`

SetData sets Data field to given value.


### GetLinks

`func (o *ClientAuthSettingsListV2) GetLinks() LinksSelfAndNext`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ClientAuthSettingsListV2) GetLinksOk() (*LinksSelfAndNext, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ClientAuthSettingsListV2) SetLinks(v LinksSelfAndNext)`

SetLinks sets Links field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


