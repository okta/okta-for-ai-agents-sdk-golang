# RegisterMCPServerRequestV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Metadata** | [**CreateOINMCPServerMetadataRequestV2**](CreateOINMCPServerMetadataRequestV2.md) |  | 
**RegistrationType** | **string** | How the MCP server&#39;s metadata is sourced. &#x60;OIN&#x60; sources the metadata from an OIN catalog entry and skips discovery. Immutable after creation. | 
**ResourceUrl** | **string** | The URL of the MCP server resource | 
**AppName** | **string** | Name of the OIN app that the resource server catalog entry belongs to | 
**OrgConfigPropertyValues** | Pointer to [**[]OrgConfigPropertyValueV2**](OrgConfigPropertyValueV2.md) | Values for the org-configured properties that the OIN catalog entry defines | [optional] 
**ResourceServerGlobalId** | **string** | ID of the resource server entry in the OIN catalog. Used with &#x60;appName&#x60; to identify the catalog entry. | 

## Methods

### NewRegisterMCPServerRequestV2

`func NewRegisterMCPServerRequestV2(metadata CreateOINMCPServerMetadataRequestV2, registrationType string, resourceUrl string, appName string, resourceServerGlobalId string, ) *RegisterMCPServerRequestV2`

NewRegisterMCPServerRequestV2 instantiates a new RegisterMCPServerRequestV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRegisterMCPServerRequestV2WithDefaults

`func NewRegisterMCPServerRequestV2WithDefaults() *RegisterMCPServerRequestV2`

NewRegisterMCPServerRequestV2WithDefaults instantiates a new RegisterMCPServerRequestV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMetadata

`func (o *RegisterMCPServerRequestV2) GetMetadata() CreateOINMCPServerMetadataRequestV2`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *RegisterMCPServerRequestV2) GetMetadataOk() (*CreateOINMCPServerMetadataRequestV2, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *RegisterMCPServerRequestV2) SetMetadata(v CreateOINMCPServerMetadataRequestV2)`

SetMetadata sets Metadata field to given value.


### GetRegistrationType

`func (o *RegisterMCPServerRequestV2) GetRegistrationType() string`

GetRegistrationType returns the RegistrationType field if non-nil, zero value otherwise.

### GetRegistrationTypeOk

`func (o *RegisterMCPServerRequestV2) GetRegistrationTypeOk() (*string, bool)`

GetRegistrationTypeOk returns a tuple with the RegistrationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegistrationType

`func (o *RegisterMCPServerRequestV2) SetRegistrationType(v string)`

SetRegistrationType sets RegistrationType field to given value.


### GetResourceUrl

`func (o *RegisterMCPServerRequestV2) GetResourceUrl() string`

GetResourceUrl returns the ResourceUrl field if non-nil, zero value otherwise.

### GetResourceUrlOk

`func (o *RegisterMCPServerRequestV2) GetResourceUrlOk() (*string, bool)`

GetResourceUrlOk returns a tuple with the ResourceUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceUrl

`func (o *RegisterMCPServerRequestV2) SetResourceUrl(v string)`

SetResourceUrl sets ResourceUrl field to given value.


### GetAppName

`func (o *RegisterMCPServerRequestV2) GetAppName() string`

GetAppName returns the AppName field if non-nil, zero value otherwise.

### GetAppNameOk

`func (o *RegisterMCPServerRequestV2) GetAppNameOk() (*string, bool)`

GetAppNameOk returns a tuple with the AppName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppName

`func (o *RegisterMCPServerRequestV2) SetAppName(v string)`

SetAppName sets AppName field to given value.


### GetOrgConfigPropertyValues

`func (o *RegisterMCPServerRequestV2) GetOrgConfigPropertyValues() []OrgConfigPropertyValueV2`

GetOrgConfigPropertyValues returns the OrgConfigPropertyValues field if non-nil, zero value otherwise.

### GetOrgConfigPropertyValuesOk

`func (o *RegisterMCPServerRequestV2) GetOrgConfigPropertyValuesOk() (*[]OrgConfigPropertyValueV2, bool)`

GetOrgConfigPropertyValuesOk returns a tuple with the OrgConfigPropertyValues field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgConfigPropertyValues

`func (o *RegisterMCPServerRequestV2) SetOrgConfigPropertyValues(v []OrgConfigPropertyValueV2)`

SetOrgConfigPropertyValues sets OrgConfigPropertyValues field to given value.

### HasOrgConfigPropertyValues

`func (o *RegisterMCPServerRequestV2) HasOrgConfigPropertyValues() bool`

HasOrgConfigPropertyValues returns a boolean if a field has been set.

### GetResourceServerGlobalId

`func (o *RegisterMCPServerRequestV2) GetResourceServerGlobalId() string`

GetResourceServerGlobalId returns the ResourceServerGlobalId field if non-nil, zero value otherwise.

### GetResourceServerGlobalIdOk

`func (o *RegisterMCPServerRequestV2) GetResourceServerGlobalIdOk() (*string, bool)`

GetResourceServerGlobalIdOk returns a tuple with the ResourceServerGlobalId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceServerGlobalId

`func (o *RegisterMCPServerRequestV2) SetResourceServerGlobalId(v string)`

SetResourceServerGlobalId sets ResourceServerGlobalId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


