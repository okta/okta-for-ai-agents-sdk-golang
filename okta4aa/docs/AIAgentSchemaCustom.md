# AIAgentSchemaCustom

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The subschema name | [optional] [readonly] 
**Properties** | Pointer to [**map[string]AIAgentSchemaAttribute**](AIAgentSchemaAttribute.md) | The &#x60;#custom&#x60; object properties | [optional] 
**Required** | Pointer to **[]string** | A collection that indicates required property names | [optional] [readonly] 
**Type** | Pointer to **string** | The object type | [optional] [readonly] 

## Methods

### NewAIAgentSchemaCustom

`func NewAIAgentSchemaCustom() *AIAgentSchemaCustom`

NewAIAgentSchemaCustom instantiates a new AIAgentSchemaCustom object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAIAgentSchemaCustomWithDefaults

`func NewAIAgentSchemaCustomWithDefaults() *AIAgentSchemaCustom`

NewAIAgentSchemaCustomWithDefaults instantiates a new AIAgentSchemaCustom object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *AIAgentSchemaCustom) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AIAgentSchemaCustom) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AIAgentSchemaCustom) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *AIAgentSchemaCustom) HasId() bool`

HasId returns a boolean if a field has been set.

### GetProperties

`func (o *AIAgentSchemaCustom) GetProperties() map[string]AIAgentSchemaAttribute`

GetProperties returns the Properties field if non-nil, zero value otherwise.

### GetPropertiesOk

`func (o *AIAgentSchemaCustom) GetPropertiesOk() (*map[string]AIAgentSchemaAttribute, bool)`

GetPropertiesOk returns a tuple with the Properties field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProperties

`func (o *AIAgentSchemaCustom) SetProperties(v map[string]AIAgentSchemaAttribute)`

SetProperties sets Properties field to given value.

### HasProperties

`func (o *AIAgentSchemaCustom) HasProperties() bool`

HasProperties returns a boolean if a field has been set.

### GetRequired

`func (o *AIAgentSchemaCustom) GetRequired() []string`

GetRequired returns the Required field if non-nil, zero value otherwise.

### GetRequiredOk

`func (o *AIAgentSchemaCustom) GetRequiredOk() (*[]string, bool)`

GetRequiredOk returns a tuple with the Required field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequired

`func (o *AIAgentSchemaCustom) SetRequired(v []string)`

SetRequired sets Required field to given value.

### HasRequired

`func (o *AIAgentSchemaCustom) HasRequired() bool`

HasRequired returns a boolean if a field has been set.

### GetType

`func (o *AIAgentSchemaCustom) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AIAgentSchemaCustom) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AIAgentSchemaCustom) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *AIAgentSchemaCustom) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


