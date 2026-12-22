# ResourceConnectionCredentialV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CredentialType** | [**ResourceConnectionCredentialTypeV2**](ResourceConnectionCredentialTypeV2.md) |  | 
**DisplayName** | Pointer to **string** | Display name of the credential | [optional] [readonly] 
**Orn** | **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the client authentication settings | 
**Scopes** | Pointer to **[]string** | The OAuth scopes configured on the client auth settings that back this credential. Derived by Okta and returned only in responses. Omitted when no scopes are set. This isn&#39;t &#x60;protocol.scopes&#x60;, which applies only to &#x60;IDENTITY_ASSERTION&#x60; connections. | [optional] [readonly] 

## Methods

### NewResourceConnectionCredentialV2

`func NewResourceConnectionCredentialV2(credentialType ResourceConnectionCredentialTypeV2, orn string, ) *ResourceConnectionCredentialV2`

NewResourceConnectionCredentialV2 instantiates a new ResourceConnectionCredentialV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceConnectionCredentialV2WithDefaults

`func NewResourceConnectionCredentialV2WithDefaults() *ResourceConnectionCredentialV2`

NewResourceConnectionCredentialV2WithDefaults instantiates a new ResourceConnectionCredentialV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentialType

`func (o *ResourceConnectionCredentialV2) GetCredentialType() ResourceConnectionCredentialTypeV2`

GetCredentialType returns the CredentialType field if non-nil, zero value otherwise.

### GetCredentialTypeOk

`func (o *ResourceConnectionCredentialV2) GetCredentialTypeOk() (*ResourceConnectionCredentialTypeV2, bool)`

GetCredentialTypeOk returns a tuple with the CredentialType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentialType

`func (o *ResourceConnectionCredentialV2) SetCredentialType(v ResourceConnectionCredentialTypeV2)`

SetCredentialType sets CredentialType field to given value.


### GetDisplayName

`func (o *ResourceConnectionCredentialV2) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *ResourceConnectionCredentialV2) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *ResourceConnectionCredentialV2) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *ResourceConnectionCredentialV2) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetOrn

`func (o *ResourceConnectionCredentialV2) GetOrn() string`

GetOrn returns the Orn field if non-nil, zero value otherwise.

### GetOrnOk

`func (o *ResourceConnectionCredentialV2) GetOrnOk() (*string, bool)`

GetOrnOk returns a tuple with the Orn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrn

`func (o *ResourceConnectionCredentialV2) SetOrn(v string)`

SetOrn sets Orn field to given value.


### GetScopes

`func (o *ResourceConnectionCredentialV2) GetScopes() []string`

GetScopes returns the Scopes field if non-nil, zero value otherwise.

### GetScopesOk

`func (o *ResourceConnectionCredentialV2) GetScopesOk() (*[]string, bool)`

GetScopesOk returns a tuple with the Scopes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScopes

`func (o *ResourceConnectionCredentialV2) SetScopes(v []string)`

SetScopes sets Scopes field to given value.

### HasScopes

`func (o *ResourceConnectionCredentialV2) HasScopes() bool`

HasScopes returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


