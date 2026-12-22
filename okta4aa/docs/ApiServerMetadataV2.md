# ApiServerMetadataV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**App** | Pointer to [**ApiServerAppV2**](ApiServerAppV2.md) |  | [optional] 
**Description** | Pointer to **string** | Description of the API server | [optional] 
**DisplayName** | Pointer to **string** | Human-readable display name for the API server | [optional] 
**ScopesSupported** | Pointer to **[]string** | The OAuth 2.0 scopes that the API server supports. Provide these when you manually register an API server. | [optional] 

## Methods

### NewApiServerMetadataV2

`func NewApiServerMetadataV2() *ApiServerMetadataV2`

NewApiServerMetadataV2 instantiates a new ApiServerMetadataV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiServerMetadataV2WithDefaults

`func NewApiServerMetadataV2WithDefaults() *ApiServerMetadataV2`

NewApiServerMetadataV2WithDefaults instantiates a new ApiServerMetadataV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApp

`func (o *ApiServerMetadataV2) GetApp() ApiServerAppV2`

GetApp returns the App field if non-nil, zero value otherwise.

### GetAppOk

`func (o *ApiServerMetadataV2) GetAppOk() (*ApiServerAppV2, bool)`

GetAppOk returns a tuple with the App field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApp

`func (o *ApiServerMetadataV2) SetApp(v ApiServerAppV2)`

SetApp sets App field to given value.

### HasApp

`func (o *ApiServerMetadataV2) HasApp() bool`

HasApp returns a boolean if a field has been set.

### GetDescription

`func (o *ApiServerMetadataV2) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ApiServerMetadataV2) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ApiServerMetadataV2) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *ApiServerMetadataV2) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetDisplayName

`func (o *ApiServerMetadataV2) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *ApiServerMetadataV2) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *ApiServerMetadataV2) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *ApiServerMetadataV2) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetScopesSupported

`func (o *ApiServerMetadataV2) GetScopesSupported() []string`

GetScopesSupported returns the ScopesSupported field if non-nil, zero value otherwise.

### GetScopesSupportedOk

`func (o *ApiServerMetadataV2) GetScopesSupportedOk() (*[]string, bool)`

GetScopesSupportedOk returns a tuple with the ScopesSupported field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScopesSupported

`func (o *ApiServerMetadataV2) SetScopesSupported(v []string)`

SetScopesSupported sets ScopesSupported field to given value.

### HasScopesSupported

`func (o *ApiServerMetadataV2) HasScopesSupported() bool`

HasScopesSupported returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


