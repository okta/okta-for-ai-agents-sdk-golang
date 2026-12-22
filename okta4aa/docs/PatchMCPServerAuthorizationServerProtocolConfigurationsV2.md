# PatchMCPServerAuthorizationServerProtocolConfigurationsV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**IdentityAssertion** | Pointer to [**PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2**](PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2.md) |  | [optional] 
**Sts** | Pointer to [**MCPServerAuthorizationServerStsProtocolConfigurationV2**](MCPServerAuthorizationServerStsProtocolConfigurationV2.md) |  | [optional] 

## Methods

### NewPatchMCPServerAuthorizationServerProtocolConfigurationsV2

`func NewPatchMCPServerAuthorizationServerProtocolConfigurationsV2() *PatchMCPServerAuthorizationServerProtocolConfigurationsV2`

NewPatchMCPServerAuthorizationServerProtocolConfigurationsV2 instantiates a new PatchMCPServerAuthorizationServerProtocolConfigurationsV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPatchMCPServerAuthorizationServerProtocolConfigurationsV2WithDefaults

`func NewPatchMCPServerAuthorizationServerProtocolConfigurationsV2WithDefaults() *PatchMCPServerAuthorizationServerProtocolConfigurationsV2`

NewPatchMCPServerAuthorizationServerProtocolConfigurationsV2WithDefaults instantiates a new PatchMCPServerAuthorizationServerProtocolConfigurationsV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentityAssertion

`func (o *PatchMCPServerAuthorizationServerProtocolConfigurationsV2) GetIdentityAssertion() PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2`

GetIdentityAssertion returns the IdentityAssertion field if non-nil, zero value otherwise.

### GetIdentityAssertionOk

`func (o *PatchMCPServerAuthorizationServerProtocolConfigurationsV2) GetIdentityAssertionOk() (*PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2, bool)`

GetIdentityAssertionOk returns a tuple with the IdentityAssertion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentityAssertion

`func (o *PatchMCPServerAuthorizationServerProtocolConfigurationsV2) SetIdentityAssertion(v PatchMCPServerAuthorizationServerIdentityAssertionProtocolConfigurationV2)`

SetIdentityAssertion sets IdentityAssertion field to given value.

### HasIdentityAssertion

`func (o *PatchMCPServerAuthorizationServerProtocolConfigurationsV2) HasIdentityAssertion() bool`

HasIdentityAssertion returns a boolean if a field has been set.

### GetSts

`func (o *PatchMCPServerAuthorizationServerProtocolConfigurationsV2) GetSts() MCPServerAuthorizationServerStsProtocolConfigurationV2`

GetSts returns the Sts field if non-nil, zero value otherwise.

### GetStsOk

`func (o *PatchMCPServerAuthorizationServerProtocolConfigurationsV2) GetStsOk() (*MCPServerAuthorizationServerStsProtocolConfigurationV2, bool)`

GetStsOk returns a tuple with the Sts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSts

`func (o *PatchMCPServerAuthorizationServerProtocolConfigurationsV2) SetSts(v MCPServerAuthorizationServerStsProtocolConfigurationV2)`

SetSts sets Sts field to given value.

### HasSts

`func (o *PatchMCPServerAuthorizationServerProtocolConfigurationsV2) HasSts() bool`

HasSts returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


