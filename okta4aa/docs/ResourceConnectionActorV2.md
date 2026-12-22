# ResourceConnectionActorV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DisplayName** | Pointer to **string** | Display name of the workload principal | [optional] [readonly] 
**WlpId** | **string** | ID of the workload principal (for example, an AI agent or an MCP server) | 
**WlpType** | Pointer to [**ResourceConnectionActorTypeV2**](ResourceConnectionActorTypeV2.md) |  | [optional] 

## Methods

### NewResourceConnectionActorV2

`func NewResourceConnectionActorV2(wlpId string, ) *ResourceConnectionActorV2`

NewResourceConnectionActorV2 instantiates a new ResourceConnectionActorV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceConnectionActorV2WithDefaults

`func NewResourceConnectionActorV2WithDefaults() *ResourceConnectionActorV2`

NewResourceConnectionActorV2WithDefaults instantiates a new ResourceConnectionActorV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDisplayName

`func (o *ResourceConnectionActorV2) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *ResourceConnectionActorV2) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *ResourceConnectionActorV2) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *ResourceConnectionActorV2) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetWlpId

`func (o *ResourceConnectionActorV2) GetWlpId() string`

GetWlpId returns the WlpId field if non-nil, zero value otherwise.

### GetWlpIdOk

`func (o *ResourceConnectionActorV2) GetWlpIdOk() (*string, bool)`

GetWlpIdOk returns a tuple with the WlpId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWlpId

`func (o *ResourceConnectionActorV2) SetWlpId(v string)`

SetWlpId sets WlpId field to given value.


### GetWlpType

`func (o *ResourceConnectionActorV2) GetWlpType() ResourceConnectionActorTypeV2`

GetWlpType returns the WlpType field if non-nil, zero value otherwise.

### GetWlpTypeOk

`func (o *ResourceConnectionActorV2) GetWlpTypeOk() (*ResourceConnectionActorTypeV2, bool)`

GetWlpTypeOk returns a tuple with the WlpType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWlpType

`func (o *ResourceConnectionActorV2) SetWlpType(v ResourceConnectionActorTypeV2)`

SetWlpType sets WlpType field to given value.

### HasWlpType

`func (o *ResourceConnectionActorV2) HasWlpType() bool`

HasWlpType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


