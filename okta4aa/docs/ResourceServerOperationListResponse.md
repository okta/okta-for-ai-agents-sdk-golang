# ResourceServerOperationListResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]ResourceServerOperationResponse**](ResourceServerOperationResponse.md) |  | [optional] 
**Links** | Pointer to [**ResourceServerOperationListResponseLinks**](ResourceServerOperationListResponseLinks.md) |  | [optional] 

## Methods

### NewResourceServerOperationListResponse

`func NewResourceServerOperationListResponse() *ResourceServerOperationListResponse`

NewResourceServerOperationListResponse instantiates a new ResourceServerOperationListResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceServerOperationListResponseWithDefaults

`func NewResourceServerOperationListResponseWithDefaults() *ResourceServerOperationListResponse`

NewResourceServerOperationListResponseWithDefaults instantiates a new ResourceServerOperationListResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ResourceServerOperationListResponse) GetData() []ResourceServerOperationResponse`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ResourceServerOperationListResponse) GetDataOk() (*[]ResourceServerOperationResponse, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ResourceServerOperationListResponse) SetData(v []ResourceServerOperationResponse)`

SetData sets Data field to given value.

### HasData

`func (o *ResourceServerOperationListResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetLinks

`func (o *ResourceServerOperationListResponse) GetLinks() ResourceServerOperationListResponseLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ResourceServerOperationListResponse) GetLinksOk() (*ResourceServerOperationListResponseLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ResourceServerOperationListResponse) SetLinks(v ResourceServerOperationListResponseLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ResourceServerOperationListResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


