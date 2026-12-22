# MCPServerAuthorizationServerProtocolConfigurationsV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**IdentityAssertion** | Pointer to [**MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2**](MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2.md) |  | [optional] 
**Sts** | Pointer to [**MCPServerAuthorizationServerStsProtocolConfigurationV2**](MCPServerAuthorizationServerStsProtocolConfigurationV2.md) |  | [optional] 

## Methods

### NewMCPServerAuthorizationServerProtocolConfigurationsV2

`func NewMCPServerAuthorizationServerProtocolConfigurationsV2() *MCPServerAuthorizationServerProtocolConfigurationsV2`

NewMCPServerAuthorizationServerProtocolConfigurationsV2 instantiates a new MCPServerAuthorizationServerProtocolConfigurationsV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMCPServerAuthorizationServerProtocolConfigurationsV2WithDefaults

`func NewMCPServerAuthorizationServerProtocolConfigurationsV2WithDefaults() *MCPServerAuthorizationServerProtocolConfigurationsV2`

NewMCPServerAuthorizationServerProtocolConfigurationsV2WithDefaults instantiates a new MCPServerAuthorizationServerProtocolConfigurationsV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentityAssertion

`func (o *MCPServerAuthorizationServerProtocolConfigurationsV2) GetIdentityAssertion() MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2`

GetIdentityAssertion returns the IdentityAssertion field if non-nil, zero value otherwise.

### GetIdentityAssertionOk

`func (o *MCPServerAuthorizationServerProtocolConfigurationsV2) GetIdentityAssertionOk() (*MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2, bool)`

GetIdentityAssertionOk returns a tuple with the IdentityAssertion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentityAssertion

`func (o *MCPServerAuthorizationServerProtocolConfigurationsV2) SetIdentityAssertion(v MCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2)`

SetIdentityAssertion sets IdentityAssertion field to given value.

### HasIdentityAssertion

`func (o *MCPServerAuthorizationServerProtocolConfigurationsV2) HasIdentityAssertion() bool`

HasIdentityAssertion returns a boolean if a field has been set.

### GetSts

`func (o *MCPServerAuthorizationServerProtocolConfigurationsV2) GetSts() MCPServerAuthorizationServerStsProtocolConfigurationV2`

GetSts returns the Sts field if non-nil, zero value otherwise.

### GetStsOk

`func (o *MCPServerAuthorizationServerProtocolConfigurationsV2) GetStsOk() (*MCPServerAuthorizationServerStsProtocolConfigurationV2, bool)`

GetStsOk returns a tuple with the Sts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSts

`func (o *MCPServerAuthorizationServerProtocolConfigurationsV2) SetSts(v MCPServerAuthorizationServerStsProtocolConfigurationV2)`

SetSts sets Sts field to given value.

### HasSts

`func (o *MCPServerAuthorizationServerProtocolConfigurationsV2) HasSts() bool`

HasSts returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


