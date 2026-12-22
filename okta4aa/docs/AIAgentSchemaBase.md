# AIAgentSchemaBase

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The subschema name | [optional] [readonly] 
**Properties** | Pointer to [**AIAgentSchemaBaseProperties**](AIAgentSchemaBaseProperties.md) | The &#x60;#base&#x60; object properties | [optional] 
**Required** | Pointer to **[]string** | A collection that indicates required property names | [optional] [readonly] 
**Type** | Pointer to **string** | The object type | [optional] [readonly] 

## Methods

### NewAIAgentSchemaBase

`func NewAIAgentSchemaBase() *AIAgentSchemaBase`

NewAIAgentSchemaBase instantiates a new AIAgentSchemaBase object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAIAgentSchemaBaseWithDefaults

`func NewAIAgentSchemaBaseWithDefaults() *AIAgentSchemaBase`

NewAIAgentSchemaBaseWithDefaults instantiates a new AIAgentSchemaBase object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *AIAgentSchemaBase) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AIAgentSchemaBase) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AIAgentSchemaBase) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *AIAgentSchemaBase) HasId() bool`

HasId returns a boolean if a field has been set.

### GetProperties

`func (o *AIAgentSchemaBase) GetProperties() AIAgentSchemaBaseProperties`

GetProperties returns the Properties field if non-nil, zero value otherwise.

### GetPropertiesOk

`func (o *AIAgentSchemaBase) GetPropertiesOk() (*AIAgentSchemaBaseProperties, bool)`

GetPropertiesOk returns a tuple with the Properties field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProperties

`func (o *AIAgentSchemaBase) SetProperties(v AIAgentSchemaBaseProperties)`

SetProperties sets Properties field to given value.

### HasProperties

`func (o *AIAgentSchemaBase) HasProperties() bool`

HasProperties returns a boolean if a field has been set.

### GetRequired

`func (o *AIAgentSchemaBase) GetRequired() []string`

GetRequired returns the Required field if non-nil, zero value otherwise.

### GetRequiredOk

`func (o *AIAgentSchemaBase) GetRequiredOk() (*[]string, bool)`

GetRequiredOk returns a tuple with the Required field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequired

`func (o *AIAgentSchemaBase) SetRequired(v []string)`

SetRequired sets Required field to given value.

### HasRequired

`func (o *AIAgentSchemaBase) HasRequired() bool`

HasRequired returns a boolean if a field has been set.

### GetType

`func (o *AIAgentSchemaBase) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AIAgentSchemaBase) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AIAgentSchemaBase) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *AIAgentSchemaBase) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


