# PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Enabled** | Pointer to **bool** | Whether &#x60;IDENTITY_ASSERTION&#x60; is enabled for this authorization server on this MCP server | [optional] 
**TenantId** | Pointer to **NullableString** | Identifier of the tenant at the authorization server for this MCP server, emitted as the &#x60;aud_tenant&#x60; claim in the ID-JAG token. Only accepted for an external authorization server. Use &#x60;null&#x60; to clear it. | [optional] 

## Methods

### NewPatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2

`func NewPatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2() *PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2`

NewPatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 instantiates a new PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2WithDefaults

`func NewPatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2WithDefaults() *PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2`

NewPatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2WithDefaults instantiates a new PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnabled

`func (o *PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetTenantId

`func (o *PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) GetTenantId() string`

GetTenantId returns the TenantId field if non-nil, zero value otherwise.

### GetTenantIdOk

`func (o *PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) GetTenantIdOk() (*string, bool)`

GetTenantIdOk returns a tuple with the TenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantId

`func (o *PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) SetTenantId(v string)`

SetTenantId sets TenantId field to given value.

### HasTenantId

`func (o *PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) HasTenantId() bool`

HasTenantId returns a boolean if a field has been set.

### SetTenantIdNil

`func (o *PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) SetTenantIdNil(b bool)`

 SetTenantIdNil sets the value for TenantId to be an explicit nil

### UnsetTenantId
`func (o *PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) UnsetTenantId()`

UnsetTenantId ensures that no value is present for TenantId, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


