# MCPServerDiscoveredToolsListV2Links

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Next** | Pointer to **string** | Specifies link relations (see [Web Linking](https://www.rfc-editor.org/rfc/rfc8288)) available for the current status of an application using the [JSON Hypertext Application Language](https://datatracker.ietf.org/doc/html/draft-kelly-json-hal-06) specification. | [optional] 
**Self** | **string** | Specifies link relations (see [Web Linking](https://www.rfc-editor.org/rfc/rfc8288)) available using the [JSON Hypertext Application Language](https://datatracker.ietf.org/doc/html/draft-kelly-json-hal-06) specification. This object is used for dynamic discovery of related resources and lifecycle operations. | 
**Parent** | Pointer to **string** | Link to the parent MCP server resource. | [optional] 

## Methods

### NewMCPServerDiscoveredToolsListV2Links

`func NewMCPServerDiscoveredToolsListV2Links(self string, ) *MCPServerDiscoveredToolsListV2Links`

NewMCPServerDiscoveredToolsListV2Links instantiates a new MCPServerDiscoveredToolsListV2Links object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMCPServerDiscoveredToolsListV2LinksWithDefaults

`func NewMCPServerDiscoveredToolsListV2LinksWithDefaults() *MCPServerDiscoveredToolsListV2Links`

NewMCPServerDiscoveredToolsListV2LinksWithDefaults instantiates a new MCPServerDiscoveredToolsListV2Links object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetNext

`func (o *MCPServerDiscoveredToolsListV2Links) GetNext() string`

GetNext returns the Next field if non-nil, zero value otherwise.

### GetNextOk

`func (o *MCPServerDiscoveredToolsListV2Links) GetNextOk() (*string, bool)`

GetNextOk returns a tuple with the Next field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNext

`func (o *MCPServerDiscoveredToolsListV2Links) SetNext(v string)`

SetNext sets Next field to given value.

### HasNext

`func (o *MCPServerDiscoveredToolsListV2Links) HasNext() bool`

HasNext returns a boolean if a field has been set.

### GetSelf

`func (o *MCPServerDiscoveredToolsListV2Links) GetSelf() string`

GetSelf returns the Self field if non-nil, zero value otherwise.

### GetSelfOk

`func (o *MCPServerDiscoveredToolsListV2Links) GetSelfOk() (*string, bool)`

GetSelfOk returns a tuple with the Self field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelf

`func (o *MCPServerDiscoveredToolsListV2Links) SetSelf(v string)`

SetSelf sets Self field to given value.


### GetParent

`func (o *MCPServerDiscoveredToolsListV2Links) GetParent() string`

GetParent returns the Parent field if non-nil, zero value otherwise.

### GetParentOk

`func (o *MCPServerDiscoveredToolsListV2Links) GetParentOk() (*string, bool)`

GetParentOk returns a tuple with the Parent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParent

`func (o *MCPServerDiscoveredToolsListV2Links) SetParent(v string)`

SetParent sets Parent field to given value.

### HasParent

`func (o *MCPServerDiscoveredToolsListV2Links) HasParent() bool`

HasParent returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


