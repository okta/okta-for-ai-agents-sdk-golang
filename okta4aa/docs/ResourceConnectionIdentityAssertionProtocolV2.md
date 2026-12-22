# ResourceConnectionIdentityAssertionProtocolV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClientIdAtResource** | Pointer to **string** | The OAuth client identifier that the actor is registered as at the external authorization server. Written to the &#x60;client_id&#x60; claim of the issued ID-JAG. Required for an &#x60;API_SERVER&#x60; resource. Optional for an &#x60;MCP_SERVER&#x60; resource protected by an external authorization server. Doesn&#39;t apply to an Okta custom authorization server, and is rejected with a &#x60;400&#x60; error for the org authorization server. Can&#39;t be updated. | [optional] 
**ProtocolType** | [**ResourceConnectionIdentityAssertionProtocolTypeV2**](ResourceConnectionIdentityAssertionProtocolTypeV2.md) |  | 
**ScopeCondition** | Pointer to [**ScopeCondition**](ScopeCondition.md) |  | [optional] 
**Scopes** | Pointer to **[]string** | Array of scopes. Required for all &#x60;scopeCondition&#x60; values. | [optional] 

## Methods

### NewResourceConnectionIdentityAssertionProtocolV2

`func NewResourceConnectionIdentityAssertionProtocolV2(protocolType ResourceConnectionIdentityAssertionProtocolTypeV2, ) *ResourceConnectionIdentityAssertionProtocolV2`

NewResourceConnectionIdentityAssertionProtocolV2 instantiates a new ResourceConnectionIdentityAssertionProtocolV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceConnectionIdentityAssertionProtocolV2WithDefaults

`func NewResourceConnectionIdentityAssertionProtocolV2WithDefaults() *ResourceConnectionIdentityAssertionProtocolV2`

NewResourceConnectionIdentityAssertionProtocolV2WithDefaults instantiates a new ResourceConnectionIdentityAssertionProtocolV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClientIdAtResource

`func (o *ResourceConnectionIdentityAssertionProtocolV2) GetClientIdAtResource() string`

GetClientIdAtResource returns the ClientIdAtResource field if non-nil, zero value otherwise.

### GetClientIdAtResourceOk

`func (o *ResourceConnectionIdentityAssertionProtocolV2) GetClientIdAtResourceOk() (*string, bool)`

GetClientIdAtResourceOk returns a tuple with the ClientIdAtResource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientIdAtResource

`func (o *ResourceConnectionIdentityAssertionProtocolV2) SetClientIdAtResource(v string)`

SetClientIdAtResource sets ClientIdAtResource field to given value.

### HasClientIdAtResource

`func (o *ResourceConnectionIdentityAssertionProtocolV2) HasClientIdAtResource() bool`

HasClientIdAtResource returns a boolean if a field has been set.

### GetProtocolType

`func (o *ResourceConnectionIdentityAssertionProtocolV2) GetProtocolType() ResourceConnectionIdentityAssertionProtocolTypeV2`

GetProtocolType returns the ProtocolType field if non-nil, zero value otherwise.

### GetProtocolTypeOk

`func (o *ResourceConnectionIdentityAssertionProtocolV2) GetProtocolTypeOk() (*ResourceConnectionIdentityAssertionProtocolTypeV2, bool)`

GetProtocolTypeOk returns a tuple with the ProtocolType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocolType

`func (o *ResourceConnectionIdentityAssertionProtocolV2) SetProtocolType(v ResourceConnectionIdentityAssertionProtocolTypeV2)`

SetProtocolType sets ProtocolType field to given value.


### GetScopeCondition

`func (o *ResourceConnectionIdentityAssertionProtocolV2) GetScopeCondition() ScopeCondition`

GetScopeCondition returns the ScopeCondition field if non-nil, zero value otherwise.

### GetScopeConditionOk

`func (o *ResourceConnectionIdentityAssertionProtocolV2) GetScopeConditionOk() (*ScopeCondition, bool)`

GetScopeConditionOk returns a tuple with the ScopeCondition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScopeCondition

`func (o *ResourceConnectionIdentityAssertionProtocolV2) SetScopeCondition(v ScopeCondition)`

SetScopeCondition sets ScopeCondition field to given value.

### HasScopeCondition

`func (o *ResourceConnectionIdentityAssertionProtocolV2) HasScopeCondition() bool`

HasScopeCondition returns a boolean if a field has been set.

### GetScopes

`func (o *ResourceConnectionIdentityAssertionProtocolV2) GetScopes() []string`

GetScopes returns the Scopes field if non-nil, zero value otherwise.

### GetScopesOk

`func (o *ResourceConnectionIdentityAssertionProtocolV2) GetScopesOk() (*[]string, bool)`

GetScopesOk returns a tuple with the Scopes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScopes

`func (o *ResourceConnectionIdentityAssertionProtocolV2) SetScopes(v []string)`

SetScopes sets Scopes field to given value.

### HasScopes

`func (o *ResourceConnectionIdentityAssertionProtocolV2) HasScopes() bool`

HasScopes returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


