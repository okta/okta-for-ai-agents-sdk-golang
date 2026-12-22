# ResourceConnectionV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Actor** | [**ResourceConnectionActorV2**](ResourceConnectionActorV2.md) |  | 
**AuthorizationServer** | Pointer to [**ResourceConnectionAuthorizationServerV2**](ResourceConnectionAuthorizationServerV2.md) |  | [optional] 
**Id** | **string** | Unique identifier of the resource connection | [readonly] 
**Orn** | **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the resource connection | [readonly] 
**Protocol** | [**ResourceConnectionProtocolV2**](ResourceConnectionProtocolV2.md) |  | 
**Resource** | Pointer to [**ResourceConnectionResourceV2**](ResourceConnectionResourceV2.md) |  | [optional] 
**ResourceIdentifier** | Pointer to **string** | The resource identifier (audience) used when requesting tokens for the resource. Presence depends on &#x60;protocol.protocolType&#x60; and &#x60;resource.resourceType&#x60;:  * Required for &#x60;API_SERVER&#x60; (&#x60;IDENTITY_ASSERTION&#x60; or &#x60;STS&#x60;) and &#x60;MCP_SERVER&#x60; with &#x60;STS&#x60; * Optional for &#x60;SERVICE_ACCOUNT&#x60; and &#x60;VAULT_SECRET&#x60;. Defaults to &#x60;resource.orn&#x60;. * Read-only for &#x60;A2A_SERVER&#x60; and &#x60;MCP_SERVER&#x60; with &#x60;IDENTITY_ASSERTION&#x60;. Okta sets it to the URL of the server when the connection is created.   Send it as the &#x60;resource&#x60; of the token exchange. * Read-only for a custom authorization server connection (no &#x60;resource&#x60;). Okta sets it to the default audience of the custom authorization server when the connection is created.   Older connections may show a different value. Custom authorization servers don&#39;t support resource indicators, so don&#39;t send a &#x60;resource&#x60; in the token exchange.  You can&#39;t set a read-only value in a create or update request. If you send it, the request returns a &#x60;400&#x60; error. | [optional] 
**Status** | [**ResourceConnectionStatusV2**](ResourceConnectionStatusV2.md) |  | 

## Methods

### NewResourceConnectionV2

`func NewResourceConnectionV2(actor ResourceConnectionActorV2, id string, orn string, protocol ResourceConnectionProtocolV2, status ResourceConnectionStatusV2, ) *ResourceConnectionV2`

NewResourceConnectionV2 instantiates a new ResourceConnectionV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceConnectionV2WithDefaults

`func NewResourceConnectionV2WithDefaults() *ResourceConnectionV2`

NewResourceConnectionV2WithDefaults instantiates a new ResourceConnectionV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetActor

`func (o *ResourceConnectionV2) GetActor() ResourceConnectionActorV2`

GetActor returns the Actor field if non-nil, zero value otherwise.

### GetActorOk

`func (o *ResourceConnectionV2) GetActorOk() (*ResourceConnectionActorV2, bool)`

GetActorOk returns a tuple with the Actor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActor

`func (o *ResourceConnectionV2) SetActor(v ResourceConnectionActorV2)`

SetActor sets Actor field to given value.


### GetAuthorizationServer

`func (o *ResourceConnectionV2) GetAuthorizationServer() ResourceConnectionAuthorizationServerV2`

GetAuthorizationServer returns the AuthorizationServer field if non-nil, zero value otherwise.

### GetAuthorizationServerOk

`func (o *ResourceConnectionV2) GetAuthorizationServerOk() (*ResourceConnectionAuthorizationServerV2, bool)`

GetAuthorizationServerOk returns a tuple with the AuthorizationServer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorizationServer

`func (o *ResourceConnectionV2) SetAuthorizationServer(v ResourceConnectionAuthorizationServerV2)`

SetAuthorizationServer sets AuthorizationServer field to given value.

### HasAuthorizationServer

`func (o *ResourceConnectionV2) HasAuthorizationServer() bool`

HasAuthorizationServer returns a boolean if a field has been set.

### GetId

`func (o *ResourceConnectionV2) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ResourceConnectionV2) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ResourceConnectionV2) SetId(v string)`

SetId sets Id field to given value.


### GetOrn

`func (o *ResourceConnectionV2) GetOrn() string`

GetOrn returns the Orn field if non-nil, zero value otherwise.

### GetOrnOk

`func (o *ResourceConnectionV2) GetOrnOk() (*string, bool)`

GetOrnOk returns a tuple with the Orn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrn

`func (o *ResourceConnectionV2) SetOrn(v string)`

SetOrn sets Orn field to given value.


### GetProtocol

`func (o *ResourceConnectionV2) GetProtocol() ResourceConnectionProtocolV2`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *ResourceConnectionV2) GetProtocolOk() (*ResourceConnectionProtocolV2, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *ResourceConnectionV2) SetProtocol(v ResourceConnectionProtocolV2)`

SetProtocol sets Protocol field to given value.


### GetResource

`func (o *ResourceConnectionV2) GetResource() ResourceConnectionResourceV2`

GetResource returns the Resource field if non-nil, zero value otherwise.

### GetResourceOk

`func (o *ResourceConnectionV2) GetResourceOk() (*ResourceConnectionResourceV2, bool)`

GetResourceOk returns a tuple with the Resource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResource

`func (o *ResourceConnectionV2) SetResource(v ResourceConnectionResourceV2)`

SetResource sets Resource field to given value.

### HasResource

`func (o *ResourceConnectionV2) HasResource() bool`

HasResource returns a boolean if a field has been set.

### GetResourceIdentifier

`func (o *ResourceConnectionV2) GetResourceIdentifier() string`

GetResourceIdentifier returns the ResourceIdentifier field if non-nil, zero value otherwise.

### GetResourceIdentifierOk

`func (o *ResourceConnectionV2) GetResourceIdentifierOk() (*string, bool)`

GetResourceIdentifierOk returns a tuple with the ResourceIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceIdentifier

`func (o *ResourceConnectionV2) SetResourceIdentifier(v string)`

SetResourceIdentifier sets ResourceIdentifier field to given value.

### HasResourceIdentifier

`func (o *ResourceConnectionV2) HasResourceIdentifier() bool`

HasResourceIdentifier returns a boolean if a field has been set.

### GetStatus

`func (o *ResourceConnectionV2) GetStatus() ResourceConnectionStatusV2`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ResourceConnectionV2) GetStatusOk() (*ResourceConnectionStatusV2, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ResourceConnectionV2) SetStatus(v ResourceConnectionStatusV2)`

SetStatus sets Status field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


