# MCPServerDiscoveredToolV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Created** | **time.Time** | Timestamp when the tool was first discovered. | [readonly] 
**Credential** | Pointer to [**MCPServerDiscoveryCredentialV2**](MCPServerDiscoveryCredentialV2.md) |  | [optional] 
**Description** | Pointer to **string** | Human-readable description of what the tool does. | [optional] [readonly] 
**Id** | **string** | Unique identifier for the tool. | [readonly] 
**InputSchema** | Pointer to **map[string]interface{}** | JSON Schema describing the tool&#39;s input parameters. | [optional] [readonly] 
**LastUpdated** | **time.Time** | Timestamp when the tool was last updated by a discovery run. | [readonly] 
**Name** | **string** | Name of the tool as reported by the MCP server. | [readonly] 

## Methods

### NewMCPServerDiscoveredToolV2

`func NewMCPServerDiscoveredToolV2(created time.Time, id string, lastUpdated time.Time, name string, ) *MCPServerDiscoveredToolV2`

NewMCPServerDiscoveredToolV2 instantiates a new MCPServerDiscoveredToolV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMCPServerDiscoveredToolV2WithDefaults

`func NewMCPServerDiscoveredToolV2WithDefaults() *MCPServerDiscoveredToolV2`

NewMCPServerDiscoveredToolV2WithDefaults instantiates a new MCPServerDiscoveredToolV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreated

`func (o *MCPServerDiscoveredToolV2) GetCreated() time.Time`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *MCPServerDiscoveredToolV2) GetCreatedOk() (*time.Time, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *MCPServerDiscoveredToolV2) SetCreated(v time.Time)`

SetCreated sets Created field to given value.


### GetCredential

`func (o *MCPServerDiscoveredToolV2) GetCredential() MCPServerDiscoveryCredentialV2`

GetCredential returns the Credential field if non-nil, zero value otherwise.

### GetCredentialOk

`func (o *MCPServerDiscoveredToolV2) GetCredentialOk() (*MCPServerDiscoveryCredentialV2, bool)`

GetCredentialOk returns a tuple with the Credential field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredential

`func (o *MCPServerDiscoveredToolV2) SetCredential(v MCPServerDiscoveryCredentialV2)`

SetCredential sets Credential field to given value.

### HasCredential

`func (o *MCPServerDiscoveredToolV2) HasCredential() bool`

HasCredential returns a boolean if a field has been set.

### GetDescription

`func (o *MCPServerDiscoveredToolV2) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *MCPServerDiscoveredToolV2) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *MCPServerDiscoveredToolV2) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *MCPServerDiscoveredToolV2) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetId

`func (o *MCPServerDiscoveredToolV2) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MCPServerDiscoveredToolV2) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MCPServerDiscoveredToolV2) SetId(v string)`

SetId sets Id field to given value.


### GetInputSchema

`func (o *MCPServerDiscoveredToolV2) GetInputSchema() map[string]interface{}`

GetInputSchema returns the InputSchema field if non-nil, zero value otherwise.

### GetInputSchemaOk

`func (o *MCPServerDiscoveredToolV2) GetInputSchemaOk() (*map[string]interface{}, bool)`

GetInputSchemaOk returns a tuple with the InputSchema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputSchema

`func (o *MCPServerDiscoveredToolV2) SetInputSchema(v map[string]interface{})`

SetInputSchema sets InputSchema field to given value.

### HasInputSchema

`func (o *MCPServerDiscoveredToolV2) HasInputSchema() bool`

HasInputSchema returns a boolean if a field has been set.

### GetLastUpdated

`func (o *MCPServerDiscoveredToolV2) GetLastUpdated() time.Time`

GetLastUpdated returns the LastUpdated field if non-nil, zero value otherwise.

### GetLastUpdatedOk

`func (o *MCPServerDiscoveredToolV2) GetLastUpdatedOk() (*time.Time, bool)`

GetLastUpdatedOk returns a tuple with the LastUpdated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdated

`func (o *MCPServerDiscoveredToolV2) SetLastUpdated(v time.Time)`

SetLastUpdated sets LastUpdated field to given value.


### GetName

`func (o *MCPServerDiscoveredToolV2) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *MCPServerDiscoveredToolV2) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *MCPServerDiscoveredToolV2) SetName(v string)`

SetName sets Name field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


