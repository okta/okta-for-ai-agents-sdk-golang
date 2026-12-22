# MCPServerDiscoveryCredentialInputV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthType** | **string** | Authentication type discriminator | 
**ClientAuthSettingsOrn** | **string** | ORN of the &#x60;ClientAuthSettings&#x60; to use when the MCP server is protected by an external authorization server where Okta holds a client registration. Supply this or &#x60;tokenRequestSettingsOrn&#x60;, not both. | 
**TokenRequestSettingsOrn** | Pointer to **string** | ORN of the &#x60;TokenRequestSettings&#x60; to use when the MCP server is protected by an Okta authorization server. Supply this or &#x60;clientAuthSettingsOrn&#x60;, not both. | [optional] 

## Methods

### NewMCPServerDiscoveryCredentialInputV2

`func NewMCPServerDiscoveryCredentialInputV2(authType string, clientAuthSettingsOrn string, ) *MCPServerDiscoveryCredentialInputV2`

NewMCPServerDiscoveryCredentialInputV2 instantiates a new MCPServerDiscoveryCredentialInputV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMCPServerDiscoveryCredentialInputV2WithDefaults

`func NewMCPServerDiscoveryCredentialInputV2WithDefaults() *MCPServerDiscoveryCredentialInputV2`

NewMCPServerDiscoveryCredentialInputV2WithDefaults instantiates a new MCPServerDiscoveryCredentialInputV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthType

`func (o *MCPServerDiscoveryCredentialInputV2) GetAuthType() string`

GetAuthType returns the AuthType field if non-nil, zero value otherwise.

### GetAuthTypeOk

`func (o *MCPServerDiscoveryCredentialInputV2) GetAuthTypeOk() (*string, bool)`

GetAuthTypeOk returns a tuple with the AuthType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthType

`func (o *MCPServerDiscoveryCredentialInputV2) SetAuthType(v string)`

SetAuthType sets AuthType field to given value.


### GetClientAuthSettingsOrn

`func (o *MCPServerDiscoveryCredentialInputV2) GetClientAuthSettingsOrn() string`

GetClientAuthSettingsOrn returns the ClientAuthSettingsOrn field if non-nil, zero value otherwise.

### GetClientAuthSettingsOrnOk

`func (o *MCPServerDiscoveryCredentialInputV2) GetClientAuthSettingsOrnOk() (*string, bool)`

GetClientAuthSettingsOrnOk returns a tuple with the ClientAuthSettingsOrn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientAuthSettingsOrn

`func (o *MCPServerDiscoveryCredentialInputV2) SetClientAuthSettingsOrn(v string)`

SetClientAuthSettingsOrn sets ClientAuthSettingsOrn field to given value.


### GetTokenRequestSettingsOrn

`func (o *MCPServerDiscoveryCredentialInputV2) GetTokenRequestSettingsOrn() string`

GetTokenRequestSettingsOrn returns the TokenRequestSettingsOrn field if non-nil, zero value otherwise.

### GetTokenRequestSettingsOrnOk

`func (o *MCPServerDiscoveryCredentialInputV2) GetTokenRequestSettingsOrnOk() (*string, bool)`

GetTokenRequestSettingsOrnOk returns a tuple with the TokenRequestSettingsOrn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokenRequestSettingsOrn

`func (o *MCPServerDiscoveryCredentialInputV2) SetTokenRequestSettingsOrn(v string)`

SetTokenRequestSettingsOrn sets TokenRequestSettingsOrn field to given value.

### HasTokenRequestSettingsOrn

`func (o *MCPServerDiscoveryCredentialInputV2) HasTokenRequestSettingsOrn() bool`

HasTokenRequestSettingsOrn returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


