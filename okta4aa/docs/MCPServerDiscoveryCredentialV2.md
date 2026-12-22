# MCPServerDiscoveryCredentialV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthType** | **string** | Authentication type used for discovery | [readonly] 
**ClientAuthSettingsId** | Pointer to **string** | ID of the &#x60;ClientAuthSettings&#x60; that supplied the credential. Present when the authorization server is external and Okta holds a client registration there. | [optional] [readonly] 
**TokenRequestSettingsId** | Pointer to **string** | ID of the &#x60;TokenRequestSettings&#x60; that supplied the credential. Present when the authorization server is an Okta authorization server. | [optional] [readonly] 

## Methods

### NewMCPServerDiscoveryCredentialV2

`func NewMCPServerDiscoveryCredentialV2(authType string, ) *MCPServerDiscoveryCredentialV2`

NewMCPServerDiscoveryCredentialV2 instantiates a new MCPServerDiscoveryCredentialV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMCPServerDiscoveryCredentialV2WithDefaults

`func NewMCPServerDiscoveryCredentialV2WithDefaults() *MCPServerDiscoveryCredentialV2`

NewMCPServerDiscoveryCredentialV2WithDefaults instantiates a new MCPServerDiscoveryCredentialV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthType

`func (o *MCPServerDiscoveryCredentialV2) GetAuthType() string`

GetAuthType returns the AuthType field if non-nil, zero value otherwise.

### GetAuthTypeOk

`func (o *MCPServerDiscoveryCredentialV2) GetAuthTypeOk() (*string, bool)`

GetAuthTypeOk returns a tuple with the AuthType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthType

`func (o *MCPServerDiscoveryCredentialV2) SetAuthType(v string)`

SetAuthType sets AuthType field to given value.


### GetClientAuthSettingsId

`func (o *MCPServerDiscoveryCredentialV2) GetClientAuthSettingsId() string`

GetClientAuthSettingsId returns the ClientAuthSettingsId field if non-nil, zero value otherwise.

### GetClientAuthSettingsIdOk

`func (o *MCPServerDiscoveryCredentialV2) GetClientAuthSettingsIdOk() (*string, bool)`

GetClientAuthSettingsIdOk returns a tuple with the ClientAuthSettingsId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientAuthSettingsId

`func (o *MCPServerDiscoveryCredentialV2) SetClientAuthSettingsId(v string)`

SetClientAuthSettingsId sets ClientAuthSettingsId field to given value.

### HasClientAuthSettingsId

`func (o *MCPServerDiscoveryCredentialV2) HasClientAuthSettingsId() bool`

HasClientAuthSettingsId returns a boolean if a field has been set.

### GetTokenRequestSettingsId

`func (o *MCPServerDiscoveryCredentialV2) GetTokenRequestSettingsId() string`

GetTokenRequestSettingsId returns the TokenRequestSettingsId field if non-nil, zero value otherwise.

### GetTokenRequestSettingsIdOk

`func (o *MCPServerDiscoveryCredentialV2) GetTokenRequestSettingsIdOk() (*string, bool)`

GetTokenRequestSettingsIdOk returns a tuple with the TokenRequestSettingsId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokenRequestSettingsId

`func (o *MCPServerDiscoveryCredentialV2) SetTokenRequestSettingsId(v string)`

SetTokenRequestSettingsId sets TokenRequestSettingsId field to given value.

### HasTokenRequestSettingsId

`func (o *MCPServerDiscoveryCredentialV2) HasTokenRequestSettingsId() bool`

HasTokenRequestSettingsId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


