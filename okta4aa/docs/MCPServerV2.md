# MCPServerV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthorizationServerCount** | **int32** | Number of authorization servers linked to this MCP server | [readonly] 
**Created** | **time.Time** | Timestamp when the MCP server was created | [readonly] 
**Id** | **string** | Unique identifier for the MCP server | [readonly] 
**LastUpdated** | **time.Time** | Timestamp when the MCP server was last updated | [readonly] 
**Metadata** | [**MCPServerMetadataV2**](MCPServerMetadataV2.md) |  | 
**OrgConfigPropertyValues** | Pointer to [**[]OrgConfigPropertyValueV2**](OrgConfigPropertyValueV2.md) | Values for the org-configured properties that the OIN catalog entry defines. Only returned for MCP servers that are registered from an OIN catalog entry. | [optional] [readonly] 
**Orn** | **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the MCP server | [readonly] 
**ResourceServerGlobalId** | Pointer to **string** | ID of the resource server in the Okta Integration Network (OIN) catalog that the MCP server was registered from. Only returned for MCP servers that are registered from an OIN catalog entry. | [optional] [readonly] 
**ResourceUrl** | **string** | The URL of the MCP server resource | 
**Status** | [**MCPServerStatusV2**](MCPServerStatusV2.md) |  | 
**Embedded** | [**ResourceServerEmbeddedV2**](ResourceServerEmbeddedV2.md) |  | 
**OauthClient** | Pointer to [**MCPServerClientV2**](MCPServerClientV2.md) |  | [optional] 

## Methods

### NewMCPServerV2

`func NewMCPServerV2(authorizationServerCount int32, created time.Time, id string, lastUpdated time.Time, metadata MCPServerMetadataV2, orn string, resourceUrl string, status MCPServerStatusV2, embedded ResourceServerEmbeddedV2, ) *MCPServerV2`

NewMCPServerV2 instantiates a new MCPServerV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMCPServerV2WithDefaults

`func NewMCPServerV2WithDefaults() *MCPServerV2`

NewMCPServerV2WithDefaults instantiates a new MCPServerV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthorizationServerCount

`func (o *MCPServerV2) GetAuthorizationServerCount() int32`

GetAuthorizationServerCount returns the AuthorizationServerCount field if non-nil, zero value otherwise.

### GetAuthorizationServerCountOk

`func (o *MCPServerV2) GetAuthorizationServerCountOk() (*int32, bool)`

GetAuthorizationServerCountOk returns a tuple with the AuthorizationServerCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorizationServerCount

`func (o *MCPServerV2) SetAuthorizationServerCount(v int32)`

SetAuthorizationServerCount sets AuthorizationServerCount field to given value.


### GetCreated

`func (o *MCPServerV2) GetCreated() time.Time`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *MCPServerV2) GetCreatedOk() (*time.Time, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *MCPServerV2) SetCreated(v time.Time)`

SetCreated sets Created field to given value.


### GetId

`func (o *MCPServerV2) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MCPServerV2) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MCPServerV2) SetId(v string)`

SetId sets Id field to given value.


### GetLastUpdated

`func (o *MCPServerV2) GetLastUpdated() time.Time`

GetLastUpdated returns the LastUpdated field if non-nil, zero value otherwise.

### GetLastUpdatedOk

`func (o *MCPServerV2) GetLastUpdatedOk() (*time.Time, bool)`

GetLastUpdatedOk returns a tuple with the LastUpdated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdated

`func (o *MCPServerV2) SetLastUpdated(v time.Time)`

SetLastUpdated sets LastUpdated field to given value.


### GetMetadata

`func (o *MCPServerV2) GetMetadata() MCPServerMetadataV2`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *MCPServerV2) GetMetadataOk() (*MCPServerMetadataV2, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *MCPServerV2) SetMetadata(v MCPServerMetadataV2)`

SetMetadata sets Metadata field to given value.


### GetOrgConfigPropertyValues

`func (o *MCPServerV2) GetOrgConfigPropertyValues() []OrgConfigPropertyValueV2`

GetOrgConfigPropertyValues returns the OrgConfigPropertyValues field if non-nil, zero value otherwise.

### GetOrgConfigPropertyValuesOk

`func (o *MCPServerV2) GetOrgConfigPropertyValuesOk() (*[]OrgConfigPropertyValueV2, bool)`

GetOrgConfigPropertyValuesOk returns a tuple with the OrgConfigPropertyValues field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgConfigPropertyValues

`func (o *MCPServerV2) SetOrgConfigPropertyValues(v []OrgConfigPropertyValueV2)`

SetOrgConfigPropertyValues sets OrgConfigPropertyValues field to given value.

### HasOrgConfigPropertyValues

`func (o *MCPServerV2) HasOrgConfigPropertyValues() bool`

HasOrgConfigPropertyValues returns a boolean if a field has been set.

### GetOrn

`func (o *MCPServerV2) GetOrn() string`

GetOrn returns the Orn field if non-nil, zero value otherwise.

### GetOrnOk

`func (o *MCPServerV2) GetOrnOk() (*string, bool)`

GetOrnOk returns a tuple with the Orn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrn

`func (o *MCPServerV2) SetOrn(v string)`

SetOrn sets Orn field to given value.


### GetResourceServerGlobalId

`func (o *MCPServerV2) GetResourceServerGlobalId() string`

GetResourceServerGlobalId returns the ResourceServerGlobalId field if non-nil, zero value otherwise.

### GetResourceServerGlobalIdOk

`func (o *MCPServerV2) GetResourceServerGlobalIdOk() (*string, bool)`

GetResourceServerGlobalIdOk returns a tuple with the ResourceServerGlobalId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceServerGlobalId

`func (o *MCPServerV2) SetResourceServerGlobalId(v string)`

SetResourceServerGlobalId sets ResourceServerGlobalId field to given value.

### HasResourceServerGlobalId

`func (o *MCPServerV2) HasResourceServerGlobalId() bool`

HasResourceServerGlobalId returns a boolean if a field has been set.

### GetResourceUrl

`func (o *MCPServerV2) GetResourceUrl() string`

GetResourceUrl returns the ResourceUrl field if non-nil, zero value otherwise.

### GetResourceUrlOk

`func (o *MCPServerV2) GetResourceUrlOk() (*string, bool)`

GetResourceUrlOk returns a tuple with the ResourceUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceUrl

`func (o *MCPServerV2) SetResourceUrl(v string)`

SetResourceUrl sets ResourceUrl field to given value.


### GetStatus

`func (o *MCPServerV2) GetStatus() MCPServerStatusV2`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *MCPServerV2) GetStatusOk() (*MCPServerStatusV2, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *MCPServerV2) SetStatus(v MCPServerStatusV2)`

SetStatus sets Status field to given value.


### GetEmbedded

`func (o *MCPServerV2) GetEmbedded() ResourceServerEmbeddedV2`

GetEmbedded returns the Embedded field if non-nil, zero value otherwise.

### GetEmbeddedOk

`func (o *MCPServerV2) GetEmbeddedOk() (*ResourceServerEmbeddedV2, bool)`

GetEmbeddedOk returns a tuple with the Embedded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbedded

`func (o *MCPServerV2) SetEmbedded(v ResourceServerEmbeddedV2)`

SetEmbedded sets Embedded field to given value.


### GetOauthClient

`func (o *MCPServerV2) GetOauthClient() MCPServerClientV2`

GetOauthClient returns the OauthClient field if non-nil, zero value otherwise.

### GetOauthClientOk

`func (o *MCPServerV2) GetOauthClientOk() (*MCPServerClientV2, bool)`

GetOauthClientOk returns a tuple with the OauthClient field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOauthClient

`func (o *MCPServerV2) SetOauthClient(v MCPServerClientV2)`

SetOauthClient sets OauthClient field to given value.

### HasOauthClient

`func (o *MCPServerV2) HasOauthClient() bool`

HasOauthClient returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


