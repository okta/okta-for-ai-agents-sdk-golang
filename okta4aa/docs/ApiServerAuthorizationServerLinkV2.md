# ApiServerAuthorizationServerLinkV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthorizationServer** | [**ResourceServerAuthorizationServerV2**](ResourceServerAuthorizationServerV2.md) |  | 
**Created** | **time.Time** | Timestamp when the authorization server was linked to the resource server | [readonly] 
**LastUpdated** | **time.Time** | Timestamp when the link was last updated | [readonly] 
**TenantId** | Pointer to **string** | Identifier of the tenant at the authorization server for the app instance, emitted as the &#x60;aud_tenant&#x60; claim in the ID-JAG token. Only returned for an API server with an app instance (&#x60;metadata.app&#x60;), when a tenant is set. Read-only here. Set it when you register or update the app instance with the [Apps API](/secures-ai/openapi/secures-ai-resource-servers/tags/appresourceregistration). | [optional] [readonly] 

## Methods

### NewApiServerAuthorizationServerLinkV2

`func NewApiServerAuthorizationServerLinkV2(authorizationServer ResourceServerAuthorizationServerV2, created time.Time, lastUpdated time.Time, ) *ApiServerAuthorizationServerLinkV2`

NewApiServerAuthorizationServerLinkV2 instantiates a new ApiServerAuthorizationServerLinkV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiServerAuthorizationServerLinkV2WithDefaults

`func NewApiServerAuthorizationServerLinkV2WithDefaults() *ApiServerAuthorizationServerLinkV2`

NewApiServerAuthorizationServerLinkV2WithDefaults instantiates a new ApiServerAuthorizationServerLinkV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthorizationServer

`func (o *ApiServerAuthorizationServerLinkV2) GetAuthorizationServer() ResourceServerAuthorizationServerV2`

GetAuthorizationServer returns the AuthorizationServer field if non-nil, zero value otherwise.

### GetAuthorizationServerOk

`func (o *ApiServerAuthorizationServerLinkV2) GetAuthorizationServerOk() (*ResourceServerAuthorizationServerV2, bool)`

GetAuthorizationServerOk returns a tuple with the AuthorizationServer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthorizationServer

`func (o *ApiServerAuthorizationServerLinkV2) SetAuthorizationServer(v ResourceServerAuthorizationServerV2)`

SetAuthorizationServer sets AuthorizationServer field to given value.


### GetCreated

`func (o *ApiServerAuthorizationServerLinkV2) GetCreated() time.Time`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *ApiServerAuthorizationServerLinkV2) GetCreatedOk() (*time.Time, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *ApiServerAuthorizationServerLinkV2) SetCreated(v time.Time)`

SetCreated sets Created field to given value.


### GetLastUpdated

`func (o *ApiServerAuthorizationServerLinkV2) GetLastUpdated() time.Time`

GetLastUpdated returns the LastUpdated field if non-nil, zero value otherwise.

### GetLastUpdatedOk

`func (o *ApiServerAuthorizationServerLinkV2) GetLastUpdatedOk() (*time.Time, bool)`

GetLastUpdatedOk returns a tuple with the LastUpdated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdated

`func (o *ApiServerAuthorizationServerLinkV2) SetLastUpdated(v time.Time)`

SetLastUpdated sets LastUpdated field to given value.


### GetTenantId

`func (o *ApiServerAuthorizationServerLinkV2) GetTenantId() string`

GetTenantId returns the TenantId field if non-nil, zero value otherwise.

### GetTenantIdOk

`func (o *ApiServerAuthorizationServerLinkV2) GetTenantIdOk() (*string, bool)`

GetTenantIdOk returns a tuple with the TenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantId

`func (o *ApiServerAuthorizationServerLinkV2) SetTenantId(v string)`

SetTenantId sets TenantId field to given value.

### HasTenantId

`func (o *ApiServerAuthorizationServerLinkV2) HasTenantId() bool`

HasTenantId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


