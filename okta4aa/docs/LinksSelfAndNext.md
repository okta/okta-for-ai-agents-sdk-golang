# LinksSelfAndNext

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Next** | Pointer to **string** | Specifies link relations (see [Web Linking](https://www.rfc-editor.org/rfc/rfc8288)) available for the current status of an application using the [JSON Hypertext Application Language](https://datatracker.ietf.org/doc/html/draft-kelly-json-hal-06) specification. | [optional] 
**Self** | **string** | Specifies link relations (see [Web Linking](https://www.rfc-editor.org/rfc/rfc8288)) available using the [JSON Hypertext Application Language](https://datatracker.ietf.org/doc/html/draft-kelly-json-hal-06) specification. This object is used for dynamic discovery of related resources and lifecycle operations. | 

## Methods

### NewLinksSelfAndNext

`func NewLinksSelfAndNext(self string, ) *LinksSelfAndNext`

NewLinksSelfAndNext instantiates a new LinksSelfAndNext object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLinksSelfAndNextWithDefaults

`func NewLinksSelfAndNextWithDefaults() *LinksSelfAndNext`

NewLinksSelfAndNextWithDefaults instantiates a new LinksSelfAndNext object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetNext

`func (o *LinksSelfAndNext) GetNext() string`

GetNext returns the Next field if non-nil, zero value otherwise.

### GetNextOk

`func (o *LinksSelfAndNext) GetNextOk() (*string, bool)`

GetNextOk returns a tuple with the Next field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNext

`func (o *LinksSelfAndNext) SetNext(v string)`

SetNext sets Next field to given value.

### HasNext

`func (o *LinksSelfAndNext) HasNext() bool`

HasNext returns a boolean if a field has been set.

### GetSelf

`func (o *LinksSelfAndNext) GetSelf() string`

GetSelf returns the Self field if non-nil, zero value otherwise.

### GetSelfOk

`func (o *LinksSelfAndNext) GetSelfOk() (*string, bool)`

GetSelfOk returns a tuple with the Self field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelf

`func (o *LinksSelfAndNext) SetSelf(v string)`

SetSelf sets Self field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


