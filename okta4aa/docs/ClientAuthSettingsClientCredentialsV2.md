# ClientAuthSettingsClientCredentialsV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClientId** | **string** | OAuth client ID | 
**CredentialType** | [**ClientAuthSettingsCredentialTypeV2**](ClientAuthSettingsCredentialTypeV2.md) |  | 

## Methods

### NewClientAuthSettingsClientCredentialsV2

`func NewClientAuthSettingsClientCredentialsV2(clientId string, credentialType ClientAuthSettingsCredentialTypeV2, ) *ClientAuthSettingsClientCredentialsV2`

NewClientAuthSettingsClientCredentialsV2 instantiates a new ClientAuthSettingsClientCredentialsV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientAuthSettingsClientCredentialsV2WithDefaults

`func NewClientAuthSettingsClientCredentialsV2WithDefaults() *ClientAuthSettingsClientCredentialsV2`

NewClientAuthSettingsClientCredentialsV2WithDefaults instantiates a new ClientAuthSettingsClientCredentialsV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClientId

`func (o *ClientAuthSettingsClientCredentialsV2) GetClientId() string`

GetClientId returns the ClientId field if non-nil, zero value otherwise.

### GetClientIdOk

`func (o *ClientAuthSettingsClientCredentialsV2) GetClientIdOk() (*string, bool)`

GetClientIdOk returns a tuple with the ClientId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientId

`func (o *ClientAuthSettingsClientCredentialsV2) SetClientId(v string)`

SetClientId sets ClientId field to given value.


### GetCredentialType

`func (o *ClientAuthSettingsClientCredentialsV2) GetCredentialType() ClientAuthSettingsCredentialTypeV2`

GetCredentialType returns the CredentialType field if non-nil, zero value otherwise.

### GetCredentialTypeOk

`func (o *ClientAuthSettingsClientCredentialsV2) GetCredentialTypeOk() (*ClientAuthSettingsCredentialTypeV2, bool)`

GetCredentialTypeOk returns a tuple with the CredentialType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentialType

`func (o *ClientAuthSettingsClientCredentialsV2) SetCredentialType(v ClientAuthSettingsCredentialTypeV2)`

SetCredentialType sets CredentialType field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


