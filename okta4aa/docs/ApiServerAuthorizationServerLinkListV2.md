# ApiServerAuthorizationServerLinkListV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]ApiServerAuthorizationServerLinkV2**](ApiServerAuthorizationServerLinkV2.md) |  | 
**Links** | [**LinksSelfAndNext**](LinksSelfAndNext.md) |  | 

## Methods

### NewApiServerAuthorizationServerLinkListV2

`func NewApiServerAuthorizationServerLinkListV2(data []ApiServerAuthorizationServerLinkV2, links LinksSelfAndNext, ) *ApiServerAuthorizationServerLinkListV2`

NewApiServerAuthorizationServerLinkListV2 instantiates a new ApiServerAuthorizationServerLinkListV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiServerAuthorizationServerLinkListV2WithDefaults

`func NewApiServerAuthorizationServerLinkListV2WithDefaults() *ApiServerAuthorizationServerLinkListV2`

NewApiServerAuthorizationServerLinkListV2WithDefaults instantiates a new ApiServerAuthorizationServerLinkListV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ApiServerAuthorizationServerLinkListV2) GetData() []ApiServerAuthorizationServerLinkV2`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ApiServerAuthorizationServerLinkListV2) GetDataOk() (*[]ApiServerAuthorizationServerLinkV2, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ApiServerAuthorizationServerLinkListV2) SetData(v []ApiServerAuthorizationServerLinkV2)`

SetData sets Data field to given value.


### GetLinks

`func (o *ApiServerAuthorizationServerLinkListV2) GetLinks() LinksSelfAndNext`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ApiServerAuthorizationServerLinkListV2) GetLinksOk() (*LinksSelfAndNext, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ApiServerAuthorizationServerLinkListV2) SetLinks(v LinksSelfAndNext)`

SetLinks sets Links field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


