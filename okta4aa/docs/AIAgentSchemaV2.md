# AIAgentSchemaV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Schema** | Pointer to **string** | JSON schema version identifier | [optional] [readonly] 
**Created** | Pointer to **time.Time** | Timestamp when the schema was created | [optional] [readonly] 
**Definitions** | Pointer to [**AIAgentSchemaDefinitions**](AIAgentSchemaDefinitions.md) |  | [optional] 
**Description** | Pointer to **string** | Description for the schema | [optional] 
**Id** | Pointer to **string** | URI of AI Agent schema | [optional] [readonly] 
**LastUpdated** | Pointer to **time.Time** | Timestamp when the schema was last updated | [optional] [readonly] 
**Name** | Pointer to **string** | Name of the schema | [optional] [readonly] 
**Properties** | Pointer to **map[string]interface{}** | AI Agent schema properties | [optional] 
**Title** | Pointer to **string** | Display name for the schema | [optional] 
**Type** | Pointer to **string** | Type of root schema | [optional] [readonly] 

## Methods

### NewAIAgentSchemaV2

`func NewAIAgentSchemaV2() *AIAgentSchemaV2`

NewAIAgentSchemaV2 instantiates a new AIAgentSchemaV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAIAgentSchemaV2WithDefaults

`func NewAIAgentSchemaV2WithDefaults() *AIAgentSchemaV2`

NewAIAgentSchemaV2WithDefaults instantiates a new AIAgentSchemaV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSchema

`func (o *AIAgentSchemaV2) GetSchema() string`

GetSchema returns the Schema field if non-nil, zero value otherwise.

### GetSchemaOk

`func (o *AIAgentSchemaV2) GetSchemaOk() (*string, bool)`

GetSchemaOk returns a tuple with the Schema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchema

`func (o *AIAgentSchemaV2) SetSchema(v string)`

SetSchema sets Schema field to given value.

### HasSchema

`func (o *AIAgentSchemaV2) HasSchema() bool`

HasSchema returns a boolean if a field has been set.

### GetCreated

`func (o *AIAgentSchemaV2) GetCreated() time.Time`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *AIAgentSchemaV2) GetCreatedOk() (*time.Time, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *AIAgentSchemaV2) SetCreated(v time.Time)`

SetCreated sets Created field to given value.

### HasCreated

`func (o *AIAgentSchemaV2) HasCreated() bool`

HasCreated returns a boolean if a field has been set.

### GetDefinitions

`func (o *AIAgentSchemaV2) GetDefinitions() AIAgentSchemaDefinitions`

GetDefinitions returns the Definitions field if non-nil, zero value otherwise.

### GetDefinitionsOk

`func (o *AIAgentSchemaV2) GetDefinitionsOk() (*AIAgentSchemaDefinitions, bool)`

GetDefinitionsOk returns a tuple with the Definitions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefinitions

`func (o *AIAgentSchemaV2) SetDefinitions(v AIAgentSchemaDefinitions)`

SetDefinitions sets Definitions field to given value.

### HasDefinitions

`func (o *AIAgentSchemaV2) HasDefinitions() bool`

HasDefinitions returns a boolean if a field has been set.

### GetDescription

`func (o *AIAgentSchemaV2) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *AIAgentSchemaV2) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *AIAgentSchemaV2) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *AIAgentSchemaV2) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetId

`func (o *AIAgentSchemaV2) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AIAgentSchemaV2) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AIAgentSchemaV2) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *AIAgentSchemaV2) HasId() bool`

HasId returns a boolean if a field has been set.

### GetLastUpdated

`func (o *AIAgentSchemaV2) GetLastUpdated() time.Time`

GetLastUpdated returns the LastUpdated field if non-nil, zero value otherwise.

### GetLastUpdatedOk

`func (o *AIAgentSchemaV2) GetLastUpdatedOk() (*time.Time, bool)`

GetLastUpdatedOk returns a tuple with the LastUpdated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastUpdated

`func (o *AIAgentSchemaV2) SetLastUpdated(v time.Time)`

SetLastUpdated sets LastUpdated field to given value.

### HasLastUpdated

`func (o *AIAgentSchemaV2) HasLastUpdated() bool`

HasLastUpdated returns a boolean if a field has been set.

### GetName

`func (o *AIAgentSchemaV2) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *AIAgentSchemaV2) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *AIAgentSchemaV2) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *AIAgentSchemaV2) HasName() bool`

HasName returns a boolean if a field has been set.

### GetProperties

`func (o *AIAgentSchemaV2) GetProperties() map[string]interface{}`

GetProperties returns the Properties field if non-nil, zero value otherwise.

### GetPropertiesOk

`func (o *AIAgentSchemaV2) GetPropertiesOk() (*map[string]interface{}, bool)`

GetPropertiesOk returns a tuple with the Properties field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProperties

`func (o *AIAgentSchemaV2) SetProperties(v map[string]interface{})`

SetProperties sets Properties field to given value.

### HasProperties

`func (o *AIAgentSchemaV2) HasProperties() bool`

HasProperties returns a boolean if a field has been set.

### GetTitle

`func (o *AIAgentSchemaV2) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *AIAgentSchemaV2) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *AIAgentSchemaV2) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *AIAgentSchemaV2) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetType

`func (o *AIAgentSchemaV2) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AIAgentSchemaV2) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AIAgentSchemaV2) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *AIAgentSchemaV2) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


