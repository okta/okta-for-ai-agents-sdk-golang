# ResourceConnectionPatchV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Protocol** | Pointer to [**ResourceConnectionProtocolPatchV2**](ResourceConnectionProtocolPatchV2.md) |  | [optional] 
**ResourceIdentifier** | Pointer to **NullableString** | The resource identifier used when requesting tokens. For &#x60;SERVICE_ACCOUNT&#x60; and &#x60;VAULT_SECRET&#x60;, set to &#x60;null&#x60; to reset it to &#x60;resource.orn&#x60;. For &#x60;API_SERVER&#x60; (any protocol) and &#x60;MCP_SERVER&#x60; with &#x60;STS&#x60;, the value can&#39;t be &#x60;null&#x60;. For &#x60;A2A_SERVER&#x60;, &#x60;MCP_SERVER&#x60; with &#x60;IDENTITY_ASSERTION&#x60;, and custom authorization server connections, the value is read-only. If you send it, including &#x60;null&#x60;, the request returns a &#x60;400&#x60; error. | [optional] 

## Methods

### NewResourceConnectionPatchV2

`func NewResourceConnectionPatchV2() *ResourceConnectionPatchV2`

NewResourceConnectionPatchV2 instantiates a new ResourceConnectionPatchV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceConnectionPatchV2WithDefaults

`func NewResourceConnectionPatchV2WithDefaults() *ResourceConnectionPatchV2`

NewResourceConnectionPatchV2WithDefaults instantiates a new ResourceConnectionPatchV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetProtocol

`func (o *ResourceConnectionPatchV2) GetProtocol() ResourceConnectionProtocolPatchV2`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *ResourceConnectionPatchV2) GetProtocolOk() (*ResourceConnectionProtocolPatchV2, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *ResourceConnectionPatchV2) SetProtocol(v ResourceConnectionProtocolPatchV2)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *ResourceConnectionPatchV2) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.

### GetResourceIdentifier

`func (o *ResourceConnectionPatchV2) GetResourceIdentifier() string`

GetResourceIdentifier returns the ResourceIdentifier field if non-nil, zero value otherwise.

### GetResourceIdentifierOk

`func (o *ResourceConnectionPatchV2) GetResourceIdentifierOk() (*string, bool)`

GetResourceIdentifierOk returns a tuple with the ResourceIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceIdentifier

`func (o *ResourceConnectionPatchV2) SetResourceIdentifier(v string)`

SetResourceIdentifier sets ResourceIdentifier field to given value.

### HasResourceIdentifier

`func (o *ResourceConnectionPatchV2) HasResourceIdentifier() bool`

HasResourceIdentifier returns a boolean if a field has been set.

### SetResourceIdentifierNil

`func (o *ResourceConnectionPatchV2) SetResourceIdentifierNil(b bool)`

 SetResourceIdentifierNil sets the value for ResourceIdentifier to be an explicit nil

### UnsetResourceIdentifier
`func (o *ResourceConnectionPatchV2) UnsetResourceIdentifier()`

UnsetResourceIdentifier ensures that no value is present for ResourceIdentifier, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


