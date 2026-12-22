# ResourceConnectionProtocolPatchV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ScopeCondition** | Pointer to [**ScopeCondition**](ScopeCondition.md) |  | [optional] 
**Scopes** | Pointer to **[]string** | Array of scopes. Required for all &#x60;scopeCondition&#x60; values. | [optional] 

## Methods

### NewResourceConnectionProtocolPatchV2

`func NewResourceConnectionProtocolPatchV2() *ResourceConnectionProtocolPatchV2`

NewResourceConnectionProtocolPatchV2 instantiates a new ResourceConnectionProtocolPatchV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceConnectionProtocolPatchV2WithDefaults

`func NewResourceConnectionProtocolPatchV2WithDefaults() *ResourceConnectionProtocolPatchV2`

NewResourceConnectionProtocolPatchV2WithDefaults instantiates a new ResourceConnectionProtocolPatchV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetScopeCondition

`func (o *ResourceConnectionProtocolPatchV2) GetScopeCondition() ScopeCondition`

GetScopeCondition returns the ScopeCondition field if non-nil, zero value otherwise.

### GetScopeConditionOk

`func (o *ResourceConnectionProtocolPatchV2) GetScopeConditionOk() (*ScopeCondition, bool)`

GetScopeConditionOk returns a tuple with the ScopeCondition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScopeCondition

`func (o *ResourceConnectionProtocolPatchV2) SetScopeCondition(v ScopeCondition)`

SetScopeCondition sets ScopeCondition field to given value.

### HasScopeCondition

`func (o *ResourceConnectionProtocolPatchV2) HasScopeCondition() bool`

HasScopeCondition returns a boolean if a field has been set.

### GetScopes

`func (o *ResourceConnectionProtocolPatchV2) GetScopes() []string`

GetScopes returns the Scopes field if non-nil, zero value otherwise.

### GetScopesOk

`func (o *ResourceConnectionProtocolPatchV2) GetScopesOk() (*[]string, bool)`

GetScopesOk returns a tuple with the Scopes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScopes

`func (o *ResourceConnectionProtocolPatchV2) SetScopes(v []string)`

SetScopes sets Scopes field to given value.

### HasScopes

`func (o *ResourceConnectionProtocolPatchV2) HasScopes() bool`

HasScopes returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


