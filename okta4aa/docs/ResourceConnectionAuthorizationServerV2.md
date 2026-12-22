# ResourceConnectionAuthorizationServerV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DisplayName** | Pointer to **string** | Display name of the authorization server. Omitted for an &#x60;API_SERVER&#x60; connection, because its external authorization server has no name. For an &#x60;MCP_SERVER&#x60; connection to an external or org authorization server, it&#39;s the issuer URL. | [optional] [readonly] 
**IssuerUrl** | Pointer to **string** | Issuer URL of the authorization server. Derived by Okta and can&#39;t be set or updated. | [optional] [readonly] 
**Orn** | **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the authorization server | 
**Links** | Pointer to [**ResourceConnectionWebLinksV2**](ResourceConnectionWebLinksV2.md) |  | [optional] 

## Methods

### NewResourceConnectionAuthorizationServerV2

`func NewResourceConnectionAuthorizationServerV2(orn string, ) *ResourceConnectionAuthorizationServerV2`

NewResourceConnectionAuthorizationServerV2 instantiates a new ResourceConnectionAuthorizationServerV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceConnectionAuthorizationServerV2WithDefaults

`func NewResourceConnectionAuthorizationServerV2WithDefaults() *ResourceConnectionAuthorizationServerV2`

NewResourceConnectionAuthorizationServerV2WithDefaults instantiates a new ResourceConnectionAuthorizationServerV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDisplayName

`func (o *ResourceConnectionAuthorizationServerV2) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *ResourceConnectionAuthorizationServerV2) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *ResourceConnectionAuthorizationServerV2) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *ResourceConnectionAuthorizationServerV2) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetIssuerUrl

`func (o *ResourceConnectionAuthorizationServerV2) GetIssuerUrl() string`

GetIssuerUrl returns the IssuerUrl field if non-nil, zero value otherwise.

### GetIssuerUrlOk

`func (o *ResourceConnectionAuthorizationServerV2) GetIssuerUrlOk() (*string, bool)`

GetIssuerUrlOk returns a tuple with the IssuerUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIssuerUrl

`func (o *ResourceConnectionAuthorizationServerV2) SetIssuerUrl(v string)`

SetIssuerUrl sets IssuerUrl field to given value.

### HasIssuerUrl

`func (o *ResourceConnectionAuthorizationServerV2) HasIssuerUrl() bool`

HasIssuerUrl returns a boolean if a field has been set.

### GetOrn

`func (o *ResourceConnectionAuthorizationServerV2) GetOrn() string`

GetOrn returns the Orn field if non-nil, zero value otherwise.

### GetOrnOk

`func (o *ResourceConnectionAuthorizationServerV2) GetOrnOk() (*string, bool)`

GetOrnOk returns a tuple with the Orn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrn

`func (o *ResourceConnectionAuthorizationServerV2) SetOrn(v string)`

SetOrn sets Orn field to given value.


### GetLinks

`func (o *ResourceConnectionAuthorizationServerV2) GetLinks() ResourceConnectionWebLinksV2`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ResourceConnectionAuthorizationServerV2) GetLinksOk() (*ResourceConnectionWebLinksV2, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ResourceConnectionAuthorizationServerV2) SetLinks(v ResourceConnectionWebLinksV2)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ResourceConnectionAuthorizationServerV2) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


