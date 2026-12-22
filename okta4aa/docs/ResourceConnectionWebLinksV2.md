# ResourceConnectionWebLinksV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Web** | Pointer to **string** | Absolute URL of the page for this object: * App instance: The app instance page in the Admin Console * MCP server: The MCP server page in the Admin Console * Okta custom authorization server: The authorization server page in the Admin Console * Service account: The service account page in Okta Privileged Access * Vaulted secret: The secret page in Okta Privileged Access  A2A servers, API servers, and external or org authorization servers have no &#x60;web&#x60; link. The link is also omitted when Okta can&#39;t build it, for example when the org has no Okta Privileged Access app. | [optional] [readonly] 

## Methods

### NewResourceConnectionWebLinksV2

`func NewResourceConnectionWebLinksV2() *ResourceConnectionWebLinksV2`

NewResourceConnectionWebLinksV2 instantiates a new ResourceConnectionWebLinksV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceConnectionWebLinksV2WithDefaults

`func NewResourceConnectionWebLinksV2WithDefaults() *ResourceConnectionWebLinksV2`

NewResourceConnectionWebLinksV2WithDefaults instantiates a new ResourceConnectionWebLinksV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetWeb

`func (o *ResourceConnectionWebLinksV2) GetWeb() string`

GetWeb returns the Web field if non-nil, zero value otherwise.

### GetWebOk

`func (o *ResourceConnectionWebLinksV2) GetWebOk() (*string, bool)`

GetWebOk returns a tuple with the Web field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWeb

`func (o *ResourceConnectionWebLinksV2) SetWeb(v string)`

SetWeb sets Web field to given value.

### HasWeb

`func (o *ResourceConnectionWebLinksV2) HasWeb() bool`

HasWeb returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


