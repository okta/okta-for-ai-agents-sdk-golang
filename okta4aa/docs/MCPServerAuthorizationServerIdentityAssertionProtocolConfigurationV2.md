# MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Enabled** | Pointer to **bool** | Whether &#x60;IDENTITY_ASSERTION&#x60; is enabled for this authorization server on this MCP server | [optional] 
**TenantId** | Pointer to **string** | Identifier of the tenant at the authorization server for this MCP server (for example, a Slack workspace ID). When set, Okta emits it as the &#x60;aud_tenant&#x60; claim in the ID-JAG token minted for this MCP server. It&#39;s set per link, so MCP servers that share an authorization server can use different tenants. Only accepted for an external authorization server. Not returned when unset. | [optional] 

## Methods

### NewMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2

`func NewMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2() *MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2`

NewMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 instantiates a new MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2WithDefaults

`func NewMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2WithDefaults() *MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2`

NewMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2WithDefaults instantiates a new MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnabled

`func (o *MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetTenantId

`func (o *MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) GetTenantId() string`

GetTenantId returns the TenantId field if non-nil, zero value otherwise.

### GetTenantIdOk

`func (o *MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) GetTenantIdOk() (*string, bool)`

GetTenantIdOk returns a tuple with the TenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantId

`func (o *MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) SetTenantId(v string)`

SetTenantId sets TenantId field to given value.

### HasTenantId

`func (o *MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2) HasTenantId() bool`

HasTenantId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


