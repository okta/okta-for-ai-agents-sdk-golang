# ResourceConnectionProtocolV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClientIdAtResource** | Pointer to **string** | The OAuth client identifier that the actor is registered as at the external authorization server. Written to the &#x60;client_id&#x60; claim of the issued ID-JAG. Required for an &#x60;API_SERVER&#x60; resource. Optional for an &#x60;MCP_SERVER&#x60; resource protected by an external authorization server. Doesn&#39;t apply to an Okta custom authorization server, and is rejected with a &#x60;400&#x60; error for the org authorization server. Can&#39;t be updated. | [optional] 
**ProtocolType** | [**ResourceConnectionStsProtocolTypeV2**](ResourceConnectionStsProtocolTypeV2.md) |  | 
**ScopeCondition** | Pointer to [**ScopeCondition**](ScopeCondition.md) |  | [optional] 
**Scopes** | Pointer to **[]string** | Array of scopes. Required for all &#x60;scopeCondition&#x60; values. | [optional] 
**Credential** | Pointer to [**ResourceConnectionCredentialV2**](ResourceConnectionCredentialV2.md) |  | [optional] 

## Methods

### NewResourceConnectionProtocolV2

`func NewResourceConnectionProtocolV2(protocolType ResourceConnectionStsProtocolTypeV2, ) *ResourceConnectionProtocolV2`

NewResourceConnectionProtocolV2 instantiates a new ResourceConnectionProtocolV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceConnectionProtocolV2WithDefaults

`func NewResourceConnectionProtocolV2WithDefaults() *ResourceConnectionProtocolV2`

NewResourceConnectionProtocolV2WithDefaults instantiates a new ResourceConnectionProtocolV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClientIdAtResource

`func (o *ResourceConnectionProtocolV2) GetClientIdAtResource() string`

GetClientIdAtResource returns the ClientIdAtResource field if non-nil, zero value otherwise.

### GetClientIdAtResourceOk

`func (o *ResourceConnectionProtocolV2) GetClientIdAtResourceOk() (*string, bool)`

GetClientIdAtResourceOk returns a tuple with the ClientIdAtResource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientIdAtResource

`func (o *ResourceConnectionProtocolV2) SetClientIdAtResource(v string)`

SetClientIdAtResource sets ClientIdAtResource field to given value.

### HasClientIdAtResource

`func (o *ResourceConnectionProtocolV2) HasClientIdAtResource() bool`

HasClientIdAtResource returns a boolean if a field has been set.

### GetProtocolType

`func (o *ResourceConnectionProtocolV2) GetProtocolType() ResourceConnectionStsProtocolTypeV2`

GetProtocolType returns the ProtocolType field if non-nil, zero value otherwise.

### GetProtocolTypeOk

`func (o *ResourceConnectionProtocolV2) GetProtocolTypeOk() (*ResourceConnectionStsProtocolTypeV2, bool)`

GetProtocolTypeOk returns a tuple with the ProtocolType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocolType

`func (o *ResourceConnectionProtocolV2) SetProtocolType(v ResourceConnectionStsProtocolTypeV2)`

SetProtocolType sets ProtocolType field to given value.


### GetScopeCondition

`func (o *ResourceConnectionProtocolV2) GetScopeCondition() ScopeCondition`

GetScopeCondition returns the ScopeCondition field if non-nil, zero value otherwise.

### GetScopeConditionOk

`func (o *ResourceConnectionProtocolV2) GetScopeConditionOk() (*ScopeCondition, bool)`

GetScopeConditionOk returns a tuple with the ScopeCondition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScopeCondition

`func (o *ResourceConnectionProtocolV2) SetScopeCondition(v ScopeCondition)`

SetScopeCondition sets ScopeCondition field to given value.

### HasScopeCondition

`func (o *ResourceConnectionProtocolV2) HasScopeCondition() bool`

HasScopeCondition returns a boolean if a field has been set.

### GetScopes

`func (o *ResourceConnectionProtocolV2) GetScopes() []string`

GetScopes returns the Scopes field if non-nil, zero value otherwise.

### GetScopesOk

`func (o *ResourceConnectionProtocolV2) GetScopesOk() (*[]string, bool)`

GetScopesOk returns a tuple with the Scopes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScopes

`func (o *ResourceConnectionProtocolV2) SetScopes(v []string)`

SetScopes sets Scopes field to given value.

### HasScopes

`func (o *ResourceConnectionProtocolV2) HasScopes() bool`

HasScopes returns a boolean if a field has been set.

### GetCredential

`func (o *ResourceConnectionProtocolV2) GetCredential() ResourceConnectionCredentialV2`

GetCredential returns the Credential field if non-nil, zero value otherwise.

### GetCredentialOk

`func (o *ResourceConnectionProtocolV2) GetCredentialOk() (*ResourceConnectionCredentialV2, bool)`

GetCredentialOk returns a tuple with the Credential field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredential

`func (o *ResourceConnectionProtocolV2) SetCredential(v ResourceConnectionCredentialV2)`

SetCredential sets Credential field to given value.

### HasCredential

`func (o *ResourceConnectionProtocolV2) HasCredential() bool`

HasCredential returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


