# AuthorizationServerMetadataV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthorizationEndpoint** | Pointer to **string** | URL of the authorization endpoint | [optional] 
**GrantTypesSupported** | Pointer to **[]string** | OAuth 2.0 grant types supported by this authorization server | [optional] 
**IdentityChainingRequestedTokenTypesSupported** | Pointer to **[]string** | Token types supported for identity chaining requested tokens. Only present when Okta detects the metadata. | [optional] [readonly] 
**ProtocolSupported** | Pointer to [**[]AuthorizationServerProtocolV2**](AuthorizationServerProtocolV2.md) | The mechanism(s) this authorization server supports for obtaining tokens for resource servers — some combination of &#x60;STS&#x60; and &#x60;IDENTITY_ASSERTION&#x60;. | [optional] [readonly] 
**RegistrationEndpoint** | Pointer to **string** | URL of the OAuth 2.0 Dynamic Client Registration endpoint | [optional] 
**TokenEndpoint** | Pointer to **string** | URL of the token endpoint | [optional] 
**TokenEndpointAuthMethod** | Pointer to **string** | The client authentication method used when presenting tokens to the authorization server&#39;s token endpoint. Valid values are &#x60;client_secret_post&#x60; and &#x60;client_secret_basic&#x60;. Defaults to &#x60;client_secret_basic&#x60;. | [optional] [default to "client_secret_basic"]
**TokenEndpointAuthMethodsSupported** | Pointer to **[]string** | Client authentication methods supported by the token endpoint. Only present when Okta detects the metadata. | [optional] [readonly] 

## Methods

### NewAuthorizationServerMetadataV2

`func NewAuthorizationServerMetadataV2() *AuthorizationServerMetadataV2`

NewAuthorizationServerMetadataV2 instantiates a new AuthorizationServerMetadataV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAuthorizationServerMetadataV2WithDefaults

`func NewAuthorizationServerMetadataV2WithDefaults() *AuthorizationServerMetadataV2`

NewAuthorizationServerMetadataV2WithDefaults instantiates a new AuthorizationServerMetadataV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthorizationEndpoint

`func (o *AuthorizationServerMetadataV2) GetAuthorizationEndpoint() string`

GetAuthorizationEndpoint returns the AuthorizationEndpoint field if non-nil, zero value otherwise.

### GetAuthorizationEndpointOk

`func (o *AuthorizationServerMetadataV2) GetAuthorizationEndpointOk() (*string, bool)`

GetAuthorizationEndpointOk returns a tuple with the AuthorizationEndpoint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorizationEndpoint

`func (o *AuthorizationServerMetadataV2) SetAuthorizationEndpoint(v string)`

SetAuthorizationEndpoint sets AuthorizationEndpoint field to given value.

### HasAuthorizationEndpoint

`func (o *AuthorizationServerMetadataV2) HasAuthorizationEndpoint() bool`

HasAuthorizationEndpoint returns a boolean if a field has been set.

### GetGrantTypesSupported

`func (o *AuthorizationServerMetadataV2) GetGrantTypesSupported() []string`

GetGrantTypesSupported returns the GrantTypesSupported field if non-nil, zero value otherwise.

### GetGrantTypesSupportedOk

`func (o *AuthorizationServerMetadataV2) GetGrantTypesSupportedOk() (*[]string, bool)`

GetGrantTypesSupportedOk returns a tuple with the GrantTypesSupported field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrantTypesSupported

`func (o *AuthorizationServerMetadataV2) SetGrantTypesSupported(v []string)`

SetGrantTypesSupported sets GrantTypesSupported field to given value.

### HasGrantTypesSupported

`func (o *AuthorizationServerMetadataV2) HasGrantTypesSupported() bool`

HasGrantTypesSupported returns a boolean if a field has been set.

### GetIdentityChainingRequestedTokenTypesSupported

`func (o *AuthorizationServerMetadataV2) GetIdentityChainingRequestedTokenTypesSupported() []string`

GetIdentityChainingRequestedTokenTypesSupported returns the IdentityChainingRequestedTokenTypesSupported field if non-nil, zero value otherwise.

### GetIdentityChainingRequestedTokenTypesSupportedOk

`func (o *AuthorizationServerMetadataV2) GetIdentityChainingRequestedTokenTypesSupportedOk() (*[]string, bool)`

GetIdentityChainingRequestedTokenTypesSupportedOk returns a tuple with the IdentityChainingRequestedTokenTypesSupported field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentityChainingRequestedTokenTypesSupported

`func (o *AuthorizationServerMetadataV2) SetIdentityChainingRequestedTokenTypesSupported(v []string)`

SetIdentityChainingRequestedTokenTypesSupported sets IdentityChainingRequestedTokenTypesSupported field to given value.

### HasIdentityChainingRequestedTokenTypesSupported

`func (o *AuthorizationServerMetadataV2) HasIdentityChainingRequestedTokenTypesSupported() bool`

HasIdentityChainingRequestedTokenTypesSupported returns a boolean if a field has been set.

### GetProtocolSupported

`func (o *AuthorizationServerMetadataV2) GetProtocolSupported() []AuthorizationServerProtocolV2`

GetProtocolSupported returns the ProtocolSupported field if non-nil, zero value otherwise.

### GetProtocolSupportedOk

`func (o *AuthorizationServerMetadataV2) GetProtocolSupportedOk() (*[]AuthorizationServerProtocolV2, bool)`

GetProtocolSupportedOk returns a tuple with the ProtocolSupported field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocolSupported

`func (o *AuthorizationServerMetadataV2) SetProtocolSupported(v []AuthorizationServerProtocolV2)`

SetProtocolSupported sets ProtocolSupported field to given value.

### HasProtocolSupported

`func (o *AuthorizationServerMetadataV2) HasProtocolSupported() bool`

HasProtocolSupported returns a boolean if a field has been set.

### GetRegistrationEndpoint

`func (o *AuthorizationServerMetadataV2) GetRegistrationEndpoint() string`

GetRegistrationEndpoint returns the RegistrationEndpoint field if non-nil, zero value otherwise.

### GetRegistrationEndpointOk

`func (o *AuthorizationServerMetadataV2) GetRegistrationEndpointOk() (*string, bool)`

GetRegistrationEndpointOk returns a tuple with the RegistrationEndpoint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegistrationEndpoint

`func (o *AuthorizationServerMetadataV2) SetRegistrationEndpoint(v string)`

SetRegistrationEndpoint sets RegistrationEndpoint field to given value.

### HasRegistrationEndpoint

`func (o *AuthorizationServerMetadataV2) HasRegistrationEndpoint() bool`

HasRegistrationEndpoint returns a boolean if a field has been set.

### GetTokenEndpoint

`func (o *AuthorizationServerMetadataV2) GetTokenEndpoint() string`

GetTokenEndpoint returns the TokenEndpoint field if non-nil, zero value otherwise.

### GetTokenEndpointOk

`func (o *AuthorizationServerMetadataV2) GetTokenEndpointOk() (*string, bool)`

GetTokenEndpointOk returns a tuple with the TokenEndpoint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokenEndpoint

`func (o *AuthorizationServerMetadataV2) SetTokenEndpoint(v string)`

SetTokenEndpoint sets TokenEndpoint field to given value.

### HasTokenEndpoint

`func (o *AuthorizationServerMetadataV2) HasTokenEndpoint() bool`

HasTokenEndpoint returns a boolean if a field has been set.

### GetTokenEndpointAuthMethod

`func (o *AuthorizationServerMetadataV2) GetTokenEndpointAuthMethod() string`

GetTokenEndpointAuthMethod returns the TokenEndpointAuthMethod field if non-nil, zero value otherwise.

### GetTokenEndpointAuthMethodOk

`func (o *AuthorizationServerMetadataV2) GetTokenEndpointAuthMethodOk() (*string, bool)`

GetTokenEndpointAuthMethodOk returns a tuple with the TokenEndpointAuthMethod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokenEndpointAuthMethod

`func (o *AuthorizationServerMetadataV2) SetTokenEndpointAuthMethod(v string)`

SetTokenEndpointAuthMethod sets TokenEndpointAuthMethod field to given value.

### HasTokenEndpointAuthMethod

`func (o *AuthorizationServerMetadataV2) HasTokenEndpointAuthMethod() bool`

HasTokenEndpointAuthMethod returns a boolean if a field has been set.

### GetTokenEndpointAuthMethodsSupported

`func (o *AuthorizationServerMetadataV2) GetTokenEndpointAuthMethodsSupported() []string`

GetTokenEndpointAuthMethodsSupported returns the TokenEndpointAuthMethodsSupported field if non-nil, zero value otherwise.

### GetTokenEndpointAuthMethodsSupportedOk

`func (o *AuthorizationServerMetadataV2) GetTokenEndpointAuthMethodsSupportedOk() (*[]string, bool)`

GetTokenEndpointAuthMethodsSupportedOk returns a tuple with the TokenEndpointAuthMethodsSupported field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokenEndpointAuthMethodsSupported

`func (o *AuthorizationServerMetadataV2) SetTokenEndpointAuthMethodsSupported(v []string)`

SetTokenEndpointAuthMethodsSupported sets TokenEndpointAuthMethodsSupported field to given value.

### HasTokenEndpointAuthMethodsSupported

`func (o *AuthorizationServerMetadataV2) HasTokenEndpointAuthMethodsSupported() bool`

HasTokenEndpointAuthMethodsSupported returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


