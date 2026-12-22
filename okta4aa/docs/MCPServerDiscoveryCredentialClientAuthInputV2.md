# MCPServerDiscoveryCredentialClientAuthInputV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthType** | **string** | Authentication type discriminator | 
**ClientAuthSettingsOrn** | **string** | ORN of the &#x60;ClientAuthSettings&#x60; supplying the OAuth client used at both discovery and runtime. | 

## Methods

### NewMCPServerDiscoveryCredentialClientAuthInputV2

`func NewMCPServerDiscoveryCredentialClientAuthInputV2(authType string, clientAuthSettingsOrn string, ) *MCPServerDiscoveryCredentialClientAuthInputV2`

NewMCPServerDiscoveryCredentialClientAuthInputV2 instantiates a new MCPServerDiscoveryCredentialClientAuthInputV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMCPServerDiscoveryCredentialClientAuthInputV2WithDefaults

`func NewMCPServerDiscoveryCredentialClientAuthInputV2WithDefaults() *MCPServerDiscoveryCredentialClientAuthInputV2`

NewMCPServerDiscoveryCredentialClientAuthInputV2WithDefaults instantiates a new MCPServerDiscoveryCredentialClientAuthInputV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthType

`func (o *MCPServerDiscoveryCredentialClientAuthInputV2) GetAuthType() string`

GetAuthType returns the AuthType field if non-nil, zero value otherwise.

### GetAuthTypeOk

`func (o *MCPServerDiscoveryCredentialClientAuthInputV2) GetAuthTypeOk() (*string, bool)`

GetAuthTypeOk returns a tuple with the AuthType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthType

`func (o *MCPServerDiscoveryCredentialClientAuthInputV2) SetAuthType(v string)`

SetAuthType sets AuthType field to given value.


### GetClientAuthSettingsOrn

`func (o *MCPServerDiscoveryCredentialClientAuthInputV2) GetClientAuthSettingsOrn() string`

GetClientAuthSettingsOrn returns the ClientAuthSettingsOrn field if non-nil, zero value otherwise.

### GetClientAuthSettingsOrnOk

`func (o *MCPServerDiscoveryCredentialClientAuthInputV2) GetClientAuthSettingsOrnOk() (*string, bool)`

GetClientAuthSettingsOrnOk returns a tuple with the ClientAuthSettingsOrn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientAuthSettingsOrn

`func (o *MCPServerDiscoveryCredentialClientAuthInputV2) SetClientAuthSettingsOrn(v string)`

SetClientAuthSettingsOrn sets ClientAuthSettingsOrn field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


