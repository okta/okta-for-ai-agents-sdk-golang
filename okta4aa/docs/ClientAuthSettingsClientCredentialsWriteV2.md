# ClientAuthSettingsClientCredentialsWriteV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClientId** | **string** | OAuth client ID | 
**ClientSecret** | **string** | OAuth client secret (write-only, never returned in responses) | 
**CredentialType** | [**ClientAuthSettingsCredentialTypeV2**](ClientAuthSettingsCredentialTypeV2.md) |  | 

## Methods

### NewClientAuthSettingsClientCredentialsWriteV2

`func NewClientAuthSettingsClientCredentialsWriteV2(clientId string, clientSecret string, credentialType ClientAuthSettingsCredentialTypeV2, ) *ClientAuthSettingsClientCredentialsWriteV2`

NewClientAuthSettingsClientCredentialsWriteV2 instantiates a new ClientAuthSettingsClientCredentialsWriteV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientAuthSettingsClientCredentialsWriteV2WithDefaults

`func NewClientAuthSettingsClientCredentialsWriteV2WithDefaults() *ClientAuthSettingsClientCredentialsWriteV2`

NewClientAuthSettingsClientCredentialsWriteV2WithDefaults instantiates a new ClientAuthSettingsClientCredentialsWriteV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClientId

`func (o *ClientAuthSettingsClientCredentialsWriteV2) GetClientId() string`

GetClientId returns the ClientId field if non-nil, zero value otherwise.

### GetClientIdOk

`func (o *ClientAuthSettingsClientCredentialsWriteV2) GetClientIdOk() (*string, bool)`

GetClientIdOk returns a tuple with the ClientId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientId

`func (o *ClientAuthSettingsClientCredentialsWriteV2) SetClientId(v string)`

SetClientId sets ClientId field to given value.


### GetClientSecret

`func (o *ClientAuthSettingsClientCredentialsWriteV2) GetClientSecret() string`

GetClientSecret returns the ClientSecret field if non-nil, zero value otherwise.

### GetClientSecretOk

`func (o *ClientAuthSettingsClientCredentialsWriteV2) GetClientSecretOk() (*string, bool)`

GetClientSecretOk returns a tuple with the ClientSecret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientSecret

`func (o *ClientAuthSettingsClientCredentialsWriteV2) SetClientSecret(v string)`

SetClientSecret sets ClientSecret field to given value.


### GetCredentialType

`func (o *ClientAuthSettingsClientCredentialsWriteV2) GetCredentialType() ClientAuthSettingsCredentialTypeV2`

GetCredentialType returns the CredentialType field if non-nil, zero value otherwise.

### GetCredentialTypeOk

`func (o *ClientAuthSettingsClientCredentialsWriteV2) GetCredentialTypeOk() (*ClientAuthSettingsCredentialTypeV2, bool)`

GetCredentialTypeOk returns a tuple with the CredentialType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentialType

`func (o *ClientAuthSettingsClientCredentialsWriteV2) SetCredentialType(v ClientAuthSettingsCredentialTypeV2)`

SetCredentialType sets CredentialType field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


