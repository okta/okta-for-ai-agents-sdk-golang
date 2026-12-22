# MCPServerMetadataV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **string** | Description of the MCP server | [optional] 
**DisplayName** | Pointer to **string** | Human-readable display name for the MCP server | [optional] 
**LastRefreshedAt** | Pointer to **time.Time** | Timestamp when the metadata was last detected from the MCP server. Only present when Okta detects the metadata. | [optional] [readonly] 
**ResourceName** | Pointer to **string** | Canonical resource name of the MCP server as reported by the server itself (auto-detected). This is distinct from the admin-editable &#x60;displayName&#x60; property. | [optional] [readonly] 
**ScopesSupported** | Pointer to **[]string** | List of OAuth scopes supported by the MCP server. Auto-detected when Okta detects the metadata, or supplied by an admin for manually registered MCP servers.  For the Okta MCP Server, Okta sets these from the Okta MCP Server SKUs that your org has, so they&#39;re the scopes you can grant through its org authorization server (&#x60;OKTA_ORG&#x60;). | [optional] 

## Methods

### NewMCPServerMetadataV2

`func NewMCPServerMetadataV2() *MCPServerMetadataV2`

NewMCPServerMetadataV2 instantiates a new MCPServerMetadataV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMCPServerMetadataV2WithDefaults

`func NewMCPServerMetadataV2WithDefaults() *MCPServerMetadataV2`

NewMCPServerMetadataV2WithDefaults instantiates a new MCPServerMetadataV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *MCPServerMetadataV2) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *MCPServerMetadataV2) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *MCPServerMetadataV2) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *MCPServerMetadataV2) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetDisplayName

`func (o *MCPServerMetadataV2) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *MCPServerMetadataV2) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *MCPServerMetadataV2) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *MCPServerMetadataV2) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetLastRefreshedAt

`func (o *MCPServerMetadataV2) GetLastRefreshedAt() time.Time`

GetLastRefreshedAt returns the LastRefreshedAt field if non-nil, zero value otherwise.

### GetLastRefreshedAtOk

`func (o *MCPServerMetadataV2) GetLastRefreshedAtOk() (*time.Time, bool)`

GetLastRefreshedAtOk returns a tuple with the LastRefreshedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastRefreshedAt

`func (o *MCPServerMetadataV2) SetLastRefreshedAt(v time.Time)`

SetLastRefreshedAt sets LastRefreshedAt field to given value.

### HasLastRefreshedAt

`func (o *MCPServerMetadataV2) HasLastRefreshedAt() bool`

HasLastRefreshedAt returns a boolean if a field has been set.

### GetResourceName

`func (o *MCPServerMetadataV2) GetResourceName() string`

GetResourceName returns the ResourceName field if non-nil, zero value otherwise.

### GetResourceNameOk

`func (o *MCPServerMetadataV2) GetResourceNameOk() (*string, bool)`

GetResourceNameOk returns a tuple with the ResourceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceName

`func (o *MCPServerMetadataV2) SetResourceName(v string)`

SetResourceName sets ResourceName field to given value.

### HasResourceName

`func (o *MCPServerMetadataV2) HasResourceName() bool`

HasResourceName returns a boolean if a field has been set.

### GetScopesSupported

`func (o *MCPServerMetadataV2) GetScopesSupported() []string`

GetScopesSupported returns the ScopesSupported field if non-nil, zero value otherwise.

### GetScopesSupportedOk

`func (o *MCPServerMetadataV2) GetScopesSupportedOk() (*[]string, bool)`

GetScopesSupportedOk returns a tuple with the ScopesSupported field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScopesSupported

`func (o *MCPServerMetadataV2) SetScopesSupported(v []string)`

SetScopesSupported sets ScopesSupported field to given value.

### HasScopesSupported

`func (o *MCPServerMetadataV2) HasScopesSupported() bool`

HasScopesSupported returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


