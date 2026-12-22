# ResourceServerResource

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The ID of the resource server resource | 
**Status** | **string** | The status of the resource server resource | 
**Type** | **string** | The type of resource | 
**Links** | [**LinksSelf**](LinksSelf.md) |  | 

## Methods

### NewResourceServerResource

`func NewResourceServerResource(id string, status string, type_ string, links LinksSelf, ) *ResourceServerResource`

NewResourceServerResource instantiates a new ResourceServerResource object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceServerResourceWithDefaults

`func NewResourceServerResourceWithDefaults() *ResourceServerResource`

NewResourceServerResourceWithDefaults instantiates a new ResourceServerResource object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ResourceServerResource) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ResourceServerResource) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ResourceServerResource) SetId(v string)`

SetId sets Id field to given value.


### GetStatus

`func (o *ResourceServerResource) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ResourceServerResource) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ResourceServerResource) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetType

`func (o *ResourceServerResource) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ResourceServerResource) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ResourceServerResource) SetType(v string)`

SetType sets Type field to given value.


### GetLinks

`func (o *ResourceServerResource) GetLinks() LinksSelf`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ResourceServerResource) GetLinksOk() (*LinksSelf, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ResourceServerResource) SetLinks(v LinksSelf)`

SetLinks sets Links field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


