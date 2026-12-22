# MCPServerToolDiscoveryV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credential** | [**MCPServerDiscoveryCredentialV2**](MCPServerDiscoveryCredentialV2.md) |  | 
**ErrorReason** | Pointer to **string** | Reason for the most recent discovery failure. Only present when &#x60;status&#x60; is &#x60;ERROR&#x60;. | [optional] [readonly] 
**Id** | **string** | Unique identifier for the discovery record. | [readonly] 
**LastDiscoveredAt** | Pointer to **time.Time** | Timestamp when discovery last completed successfully. Only present when &#x60;status&#x60; is &#x60;READY&#x60;. | [optional] [readonly] 
**McpServerId** | **string** | The MCP server this record belongs to. | [readonly] 
**Status** | **string** | Current status of the discovery record. | [readonly] 
**ToolsCount** | **int32** | Number of tools found by the most recent successful discovery. Zero when &#x60;status&#x60; is not &#x60;READY&#x60;. | [readonly] 

## Methods

### NewMCPServerToolDiscoveryV2

`func NewMCPServerToolDiscoveryV2(credential MCPServerDiscoveryCredentialV2, id string, mcpServerId string, status string, toolsCount int32, ) *MCPServerToolDiscoveryV2`

NewMCPServerToolDiscoveryV2 instantiates a new MCPServerToolDiscoveryV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMCPServerToolDiscoveryV2WithDefaults

`func NewMCPServerToolDiscoveryV2WithDefaults() *MCPServerToolDiscoveryV2`

NewMCPServerToolDiscoveryV2WithDefaults instantiates a new MCPServerToolDiscoveryV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredential

`func (o *MCPServerToolDiscoveryV2) GetCredential() MCPServerDiscoveryCredentialV2`

GetCredential returns the Credential field if non-nil, zero value otherwise.

### GetCredentialOk

`func (o *MCPServerToolDiscoveryV2) GetCredentialOk() (*MCPServerDiscoveryCredentialV2, bool)`

GetCredentialOk returns a tuple with the Credential field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredential

`func (o *MCPServerToolDiscoveryV2) SetCredential(v MCPServerDiscoveryCredentialV2)`

SetCredential sets Credential field to given value.


### GetErrorReason

`func (o *MCPServerToolDiscoveryV2) GetErrorReason() string`

GetErrorReason returns the ErrorReason field if non-nil, zero value otherwise.

### GetErrorReasonOk

`func (o *MCPServerToolDiscoveryV2) GetErrorReasonOk() (*string, bool)`

GetErrorReasonOk returns a tuple with the ErrorReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorReason

`func (o *MCPServerToolDiscoveryV2) SetErrorReason(v string)`

SetErrorReason sets ErrorReason field to given value.

### HasErrorReason

`func (o *MCPServerToolDiscoveryV2) HasErrorReason() bool`

HasErrorReason returns a boolean if a field has been set.

### GetId

`func (o *MCPServerToolDiscoveryV2) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MCPServerToolDiscoveryV2) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MCPServerToolDiscoveryV2) SetId(v string)`

SetId sets Id field to given value.


### GetLastDiscoveredAt

`func (o *MCPServerToolDiscoveryV2) GetLastDiscoveredAt() time.Time`

GetLastDiscoveredAt returns the LastDiscoveredAt field if non-nil, zero value otherwise.

### GetLastDiscoveredAtOk

`func (o *MCPServerToolDiscoveryV2) GetLastDiscoveredAtOk() (*time.Time, bool)`

GetLastDiscoveredAtOk returns a tuple with the LastDiscoveredAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastDiscoveredAt

`func (o *MCPServerToolDiscoveryV2) SetLastDiscoveredAt(v time.Time)`

SetLastDiscoveredAt sets LastDiscoveredAt field to given value.

### HasLastDiscoveredAt

`func (o *MCPServerToolDiscoveryV2) HasLastDiscoveredAt() bool`

HasLastDiscoveredAt returns a boolean if a field has been set.

### GetMcpServerId

`func (o *MCPServerToolDiscoveryV2) GetMcpServerId() string`

GetMcpServerId returns the McpServerId field if non-nil, zero value otherwise.

### GetMcpServerIdOk

`func (o *MCPServerToolDiscoveryV2) GetMcpServerIdOk() (*string, bool)`

GetMcpServerIdOk returns a tuple with the McpServerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMcpServerId

`func (o *MCPServerToolDiscoveryV2) SetMcpServerId(v string)`

SetMcpServerId sets McpServerId field to given value.


### GetStatus

`func (o *MCPServerToolDiscoveryV2) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *MCPServerToolDiscoveryV2) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *MCPServerToolDiscoveryV2) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetToolsCount

`func (o *MCPServerToolDiscoveryV2) GetToolsCount() int32`

GetToolsCount returns the ToolsCount field if non-nil, zero value otherwise.

### GetToolsCountOk

`func (o *MCPServerToolDiscoveryV2) GetToolsCountOk() (*int32, bool)`

GetToolsCountOk returns a tuple with the ToolsCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToolsCount

`func (o *MCPServerToolDiscoveryV2) SetToolsCount(v int32)`

SetToolsCount sets ToolsCount field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


