# ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CredentialType** | Pointer to [**ClientAuthSettingsCredentialTypeV2**](ClientAuthSettingsCredentialTypeV2.md) |  | [optional] 
**ClientSecret** | **string** | The new OAuth client secret. This property is write-only and is never returned in responses. | 

## Methods

### NewClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials

`func NewClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials(clientSecret string, ) *ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials`

NewClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials instantiates a new ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentialsWithDefaults

`func NewClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentialsWithDefaults() *ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials`

NewClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentialsWithDefaults instantiates a new ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentialType

`func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials) GetCredentialType() ClientAuthSettingsCredentialTypeV2`

GetCredentialType returns the CredentialType field if non-nil, zero value otherwise.

### GetCredentialTypeOk

`func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials) GetCredentialTypeOk() (*ClientAuthSettingsCredentialTypeV2, bool)`

GetCredentialTypeOk returns a tuple with the CredentialType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentialType

`func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials) SetCredentialType(v ClientAuthSettingsCredentialTypeV2)`

SetCredentialType sets CredentialType field to given value.

### HasCredentialType

`func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials) HasCredentialType() bool`

HasCredentialType returns a boolean if a field has been set.

### GetClientSecret

`func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials) GetClientSecret() string`

GetClientSecret returns the ClientSecret field if non-nil, zero value otherwise.

### GetClientSecretOk

`func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials) GetClientSecretOk() (*string, bool)`

GetClientSecretOk returns a tuple with the ClientSecret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientSecret

`func (o *ClientAuthSettingsPatchableV2OauthClientConfigurationClientCredentials) SetClientSecret(v string)`

SetClientSecret sets ClientSecret field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


