# PotentialConnectionV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Actor** | Pointer to [**ResourceConnectionActorV2**](ResourceConnectionActorV2.md) |  | [optional] 
**AuthorizationServer** | Pointer to [**ResourceConnectionAuthorizationServerV2**](ResourceConnectionAuthorizationServerV2.md) |  | [optional] 
**Protocol** | [**ResourceConnectionProtocolV2**](ResourceConnectionProtocolV2.md) |  | 
**Resource** | Pointer to [**ResourceConnectionResourceV2**](ResourceConnectionResourceV2.md) |  | [optional] 
**ResourceIdentifier** | Pointer to **string** | The resource identifier (audience) used when requesting tokens for the resource. Presence depends on &#x60;protocol.protocolType&#x60; and &#x60;resource.resourceType&#x60;:  * Required for &#x60;API_SERVER&#x60; (&#x60;IDENTITY_ASSERTION&#x60; or &#x60;STS&#x60;) and &#x60;MCP_SERVER&#x60; with &#x60;STS&#x60; * Optional for &#x60;SERVICE_ACCOUNT&#x60; and &#x60;VAULT_SECRET&#x60;. Defaults to &#x60;resource.orn&#x60;. * Read-only for &#x60;A2A_SERVER&#x60; and &#x60;MCP_SERVER&#x60; with &#x60;IDENTITY_ASSERTION&#x60;. Okta sets it to the URL of the server when the connection is created.   Send it as the &#x60;resource&#x60; of the token exchange. * Read-only for a custom authorization server connection (no &#x60;resource&#x60;). Okta sets it to the default audience of the custom authorization server when the connection is created.   Older connections may show a different value. Custom authorization servers don&#39;t support resource indicators, so don&#39;t send a &#x60;resource&#x60; in the token exchange.  You can&#39;t set a read-only value in a create or update request. If you send it, the request returns a &#x60;400&#x60; error. | [optional] 
**ScopesSupported** | Pointer to **[]string** | Scopes that the resource declares. Use these values for &#x60;protocol.scopes&#x60; when you create the connection. Returned only for &#x60;IDENTITY_ASSERTION&#x60; rows with one of these resources, when the resource declares scopes: * &#x60;API_SERVER&#x60;: The scopes configured on the API server * &#x60;MCP_SERVER&#x60;: The scopes from the MCP server&#39;s catalog entry. If the catalog entry declares none, these are the scopes that Okta detected from the MCP server&#39;s protected resource metadata | [optional] [readonly] 

## Methods

### NewPotentialConnectionV2

`func NewPotentialConnectionV2(protocol ResourceConnectionProtocolV2, ) *PotentialConnectionV2`

NewPotentialConnectionV2 instantiates a new PotentialConnectionV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPotentialConnectionV2WithDefaults

`func NewPotentialConnectionV2WithDefaults() *PotentialConnectionV2`

NewPotentialConnectionV2WithDefaults instantiates a new PotentialConnectionV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetActor

`func (o *PotentialConnectionV2) GetActor() ResourceConnectionActorV2`

GetActor returns the Actor field if non-nil, zero value otherwise.

### GetActorOk

`func (o *PotentialConnectionV2) GetActorOk() (*ResourceConnectionActorV2, bool)`

GetActorOk returns a tuple with the Actor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActor

`func (o *PotentialConnectionV2) SetActor(v ResourceConnectionActorV2)`

SetActor sets Actor field to given value.

### HasActor

`func (o *PotentialConnectionV2) HasActor() bool`

HasActor returns a boolean if a field has been set.

### GetAuthorizationServer

`func (o *PotentialConnectionV2) GetAuthorizationServer() ResourceConnectionAuthorizationServerV2`

GetAuthorizationServer returns the AuthorizationServer field if non-nil, zero value otherwise.

### GetAuthorizationServerOk

`func (o *PotentialConnectionV2) GetAuthorizationServerOk() (*ResourceConnectionAuthorizationServerV2, bool)`

GetAuthorizationServerOk returns a tuple with the AuthorizationServer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorizationServer

`func (o *PotentialConnectionV2) SetAuthorizationServer(v ResourceConnectionAuthorizationServerV2)`

SetAuthorizationServer sets AuthorizationServer field to given value.

### HasAuthorizationServer

`func (o *PotentialConnectionV2) HasAuthorizationServer() bool`

HasAuthorizationServer returns a boolean if a field has been set.

### GetProtocol

`func (o *PotentialConnectionV2) GetProtocol() ResourceConnectionProtocolV2`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *PotentialConnectionV2) GetProtocolOk() (*ResourceConnectionProtocolV2, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *PotentialConnectionV2) SetProtocol(v ResourceConnectionProtocolV2)`

SetProtocol sets Protocol field to given value.


### GetResource

`func (o *PotentialConnectionV2) GetResource() ResourceConnectionResourceV2`

GetResource returns the Resource field if non-nil, zero value otherwise.

### GetResourceOk

`func (o *PotentialConnectionV2) GetResourceOk() (*ResourceConnectionResourceV2, bool)`

GetResourceOk returns a tuple with the Resource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResource

`func (o *PotentialConnectionV2) SetResource(v ResourceConnectionResourceV2)`

SetResource sets Resource field to given value.

### HasResource

`func (o *PotentialConnectionV2) HasResource() bool`

HasResource returns a boolean if a field has been set.

### GetResourceIdentifier

`func (o *PotentialConnectionV2) GetResourceIdentifier() string`

GetResourceIdentifier returns the ResourceIdentifier field if non-nil, zero value otherwise.

### GetResourceIdentifierOk

`func (o *PotentialConnectionV2) GetResourceIdentifierOk() (*string, bool)`

GetResourceIdentifierOk returns a tuple with the ResourceIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceIdentifier

`func (o *PotentialConnectionV2) SetResourceIdentifier(v string)`

SetResourceIdentifier sets ResourceIdentifier field to given value.

### HasResourceIdentifier

`func (o *PotentialConnectionV2) HasResourceIdentifier() bool`

HasResourceIdentifier returns a boolean if a field has been set.

### GetScopesSupported

`func (o *PotentialConnectionV2) GetScopesSupported() []string`

GetScopesSupported returns the ScopesSupported field if non-nil, zero value otherwise.

### GetScopesSupportedOk

`func (o *PotentialConnectionV2) GetScopesSupportedOk() (*[]string, bool)`

GetScopesSupportedOk returns a tuple with the ScopesSupported field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScopesSupported

`func (o *PotentialConnectionV2) SetScopesSupported(v []string)`

SetScopesSupported sets ScopesSupported field to given value.

### HasScopesSupported

`func (o *PotentialConnectionV2) HasScopesSupported() bool`

HasScopesSupported returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


