# ResourceServerAuthorizationServerLinkListV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]ResourceServerAuthorizationServerLinkV2**](ResourceServerAuthorizationServerLinkV2.md) |  | 
**Links** | [**LinksSelfAndNext**](LinksSelfAndNext.md) |  | 

## Methods

### NewResourceServerAuthorizationServerLinkListV2

`func NewResourceServerAuthorizationServerLinkListV2(data []ResourceServerAuthorizationServerLinkV2, links LinksSelfAndNext, ) *ResourceServerAuthorizationServerLinkListV2`

NewResourceServerAuthorizationServerLinkListV2 instantiates a new ResourceServerAuthorizationServerLinkListV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceServerAuthorizationServerLinkListV2WithDefaults

`func NewResourceServerAuthorizationServerLinkListV2WithDefaults() *ResourceServerAuthorizationServerLinkListV2`

NewResourceServerAuthorizationServerLinkListV2WithDefaults instantiates a new ResourceServerAuthorizationServerLinkListV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ResourceServerAuthorizationServerLinkListV2) GetData() []ResourceServerAuthorizationServerLinkV2`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ResourceServerAuthorizationServerLinkListV2) GetDataOk() (*[]ResourceServerAuthorizationServerLinkV2, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ResourceServerAuthorizationServerLinkListV2) SetData(v []ResourceServerAuthorizationServerLinkV2)`

SetData sets Data field to given value.


### GetLinks

`func (o *ResourceServerAuthorizationServerLinkListV2) GetLinks() LinksSelfAndNext`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ResourceServerAuthorizationServerLinkListV2) GetLinksOk() (*LinksSelfAndNext, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ResourceServerAuthorizationServerLinkListV2) SetLinks(v LinksSelfAndNext)`

SetLinks sets Links field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


