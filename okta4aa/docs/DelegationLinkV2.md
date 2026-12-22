# DelegationLinkV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**From** | [**DelegationLinkFromV2**](DelegationLinkFromV2.md) |  | 
**Id** | **string** | Unique ID for the delegation link | [readonly] 
**To** | [**DelegationLinkToV2**](DelegationLinkToV2.md) |  | 
**Embedded** | Pointer to [**DelegationLinkEmbeddedV2**](DelegationLinkEmbeddedV2.md) |  | [optional] 

## Methods

### NewDelegationLinkV2

`func NewDelegationLinkV2(from DelegationLinkFromV2, id string, to DelegationLinkToV2, ) *DelegationLinkV2`

NewDelegationLinkV2 instantiates a new DelegationLinkV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDelegationLinkV2WithDefaults

`func NewDelegationLinkV2WithDefaults() *DelegationLinkV2`

NewDelegationLinkV2WithDefaults instantiates a new DelegationLinkV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFrom

`func (o *DelegationLinkV2) GetFrom() DelegationLinkFromV2`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *DelegationLinkV2) GetFromOk() (*DelegationLinkFromV2, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *DelegationLinkV2) SetFrom(v DelegationLinkFromV2)`

SetFrom sets From field to given value.


### GetId

`func (o *DelegationLinkV2) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DelegationLinkV2) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DelegationLinkV2) SetId(v string)`

SetId sets Id field to given value.


### GetTo

`func (o *DelegationLinkV2) GetTo() DelegationLinkToV2`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *DelegationLinkV2) GetToOk() (*DelegationLinkToV2, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *DelegationLinkV2) SetTo(v DelegationLinkToV2)`

SetTo sets To field to given value.


### GetEmbedded

`func (o *DelegationLinkV2) GetEmbedded() DelegationLinkEmbeddedV2`

GetEmbedded returns the Embedded field if non-nil, zero value otherwise.

### GetEmbeddedOk

`func (o *DelegationLinkV2) GetEmbeddedOk() (*DelegationLinkEmbeddedV2, bool)`

GetEmbeddedOk returns a tuple with the Embedded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbedded

`func (o *DelegationLinkV2) SetEmbedded(v DelegationLinkEmbeddedV2)`

SetEmbedded sets Embedded field to given value.

### HasEmbedded

`func (o *DelegationLinkV2) HasEmbedded() bool`

HasEmbedded returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


