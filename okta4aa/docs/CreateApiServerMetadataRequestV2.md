# CreateApiServerMetadataRequestV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**App** | Pointer to [**ApiServerAppV2**](ApiServerAppV2.md) |  | [optional] 
**Description** | Pointer to **string** | Description of the API server | [optional] 
**DisplayName** | Pointer to **string** | Human-readable display name for the API server | [optional] 
**ScopesSupported** | Pointer to **[]string** | The OAuth 2.0 scopes that the API server supports. Provide these when you manually register an API server. | [optional] 

## Methods

### NewCreateApiServerMetadataRequestV2

`func NewCreateApiServerMetadataRequestV2() *CreateApiServerMetadataRequestV2`

NewCreateApiServerMetadataRequestV2 instantiates a new CreateApiServerMetadataRequestV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateApiServerMetadataRequestV2WithDefaults

`func NewCreateApiServerMetadataRequestV2WithDefaults() *CreateApiServerMetadataRequestV2`

NewCreateApiServerMetadataRequestV2WithDefaults instantiates a new CreateApiServerMetadataRequestV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApp

`func (o *CreateApiServerMetadataRequestV2) GetApp() ApiServerAppV2`

GetApp returns the App field if non-nil, zero value otherwise.

### GetAppOk

`func (o *CreateApiServerMetadataRequestV2) GetAppOk() (*ApiServerAppV2, bool)`

GetAppOk returns a tuple with the App field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApp

`func (o *CreateApiServerMetadataRequestV2) SetApp(v ApiServerAppV2)`

SetApp sets App field to given value.

### HasApp

`func (o *CreateApiServerMetadataRequestV2) HasApp() bool`

HasApp returns a boolean if a field has been set.

### GetDescription

`func (o *CreateApiServerMetadataRequestV2) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *CreateApiServerMetadataRequestV2) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *CreateApiServerMetadataRequestV2) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *CreateApiServerMetadataRequestV2) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetDisplayName

`func (o *CreateApiServerMetadataRequestV2) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *CreateApiServerMetadataRequestV2) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *CreateApiServerMetadataRequestV2) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *CreateApiServerMetadataRequestV2) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetScopesSupported

`func (o *CreateApiServerMetadataRequestV2) GetScopesSupported() []string`

GetScopesSupported returns the ScopesSupported field if non-nil, zero value otherwise.

### GetScopesSupportedOk

`func (o *CreateApiServerMetadataRequestV2) GetScopesSupportedOk() (*[]string, bool)`

GetScopesSupportedOk returns a tuple with the ScopesSupported field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScopesSupported

`func (o *CreateApiServerMetadataRequestV2) SetScopesSupported(v []string)`

SetScopesSupported sets ScopesSupported field to given value.

### HasScopesSupported

`func (o *CreateApiServerMetadataRequestV2) HasScopesSupported() bool`

HasScopesSupported returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


