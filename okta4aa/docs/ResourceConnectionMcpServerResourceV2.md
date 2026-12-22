# ResourceConnectionMcpServerResourceV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DisplayName** | Pointer to **string** | Display name of the MCP server | [optional] [readonly] 
**Location** | Pointer to **string** | URL of the MCP server. Derived by Okta from the resource server and read-only. | [optional] [readonly] 
**Orn** | **string** | The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of the third-party MCP server | 
**ResourceType** | [**ResourceConnectionMcpServerResourceTypeV2**](ResourceConnectionMcpServerResourceTypeV2.md) |  | 
**Links** | Pointer to [**ResourceConnectionWebLinksV2**](ResourceConnectionWebLinksV2.md) |  | [optional] 

## Methods

### NewResourceConnectionMcpServerResourceV2

`func NewResourceConnectionMcpServerResourceV2(orn string, resourceType ResourceConnectionMcpServerResourceTypeV2, ) *ResourceConnectionMcpServerResourceV2`

NewResourceConnectionMcpServerResourceV2 instantiates a new ResourceConnectionMcpServerResourceV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceConnectionMcpServerResourceV2WithDefaults

`func NewResourceConnectionMcpServerResourceV2WithDefaults() *ResourceConnectionMcpServerResourceV2`

NewResourceConnectionMcpServerResourceV2WithDefaults instantiates a new ResourceConnectionMcpServerResourceV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDisplayName

`func (o *ResourceConnectionMcpServerResourceV2) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *ResourceConnectionMcpServerResourceV2) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *ResourceConnectionMcpServerResourceV2) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *ResourceConnectionMcpServerResourceV2) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetLocation

`func (o *ResourceConnectionMcpServerResourceV2) GetLocation() string`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *ResourceConnectionMcpServerResourceV2) GetLocationOk() (*string, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *ResourceConnectionMcpServerResourceV2) SetLocation(v string)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *ResourceConnectionMcpServerResourceV2) HasLocation() bool`

HasLocation returns a boolean if a field has been set.

### GetOrn

`func (o *ResourceConnectionMcpServerResourceV2) GetOrn() string`

GetOrn returns the Orn field if non-nil, zero value otherwise.

### GetOrnOk

`func (o *ResourceConnectionMcpServerResourceV2) GetOrnOk() (*string, bool)`

GetOrnOk returns a tuple with the Orn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrn

`func (o *ResourceConnectionMcpServerResourceV2) SetOrn(v string)`

SetOrn sets Orn field to given value.


### GetResourceType

`func (o *ResourceConnectionMcpServerResourceV2) GetResourceType() ResourceConnectionMcpServerResourceTypeV2`

GetResourceType returns the ResourceType field if non-nil, zero value otherwise.

### GetResourceTypeOk

`func (o *ResourceConnectionMcpServerResourceV2) GetResourceTypeOk() (*ResourceConnectionMcpServerResourceTypeV2, bool)`

GetResourceTypeOk returns a tuple with the ResourceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceType

`func (o *ResourceConnectionMcpServerResourceV2) SetResourceType(v ResourceConnectionMcpServerResourceTypeV2)`

SetResourceType sets ResourceType field to given value.


### GetLinks

`func (o *ResourceConnectionMcpServerResourceV2) GetLinks() ResourceConnectionWebLinksV2`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ResourceConnectionMcpServerResourceV2) GetLinksOk() (*ResourceConnectionWebLinksV2, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ResourceConnectionMcpServerResourceV2) SetLinks(v ResourceConnectionWebLinksV2)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ResourceConnectionMcpServerResourceV2) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


