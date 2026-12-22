# PatchAIAgentProfile

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **NullableString** | Description of the AI agent | [optional] 
**Name** | Pointer to **NullableString** | Unique name of the AI agent | [optional] 
**ExternalId** | Pointer to **NullableString** | Unique external ID for an AI agent | [optional] 
**Platform** | Pointer to **NullableString** | The hosting platform of the AI agent. Required when &#x60;externalId&#x60; is provided. | [optional] 

## Methods

### NewPatchAIAgentProfile

`func NewPatchAIAgentProfile() *PatchAIAgentProfile`

NewPatchAIAgentProfile instantiates a new PatchAIAgentProfile object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPatchAIAgentProfileWithDefaults

`func NewPatchAIAgentProfileWithDefaults() *PatchAIAgentProfile`

NewPatchAIAgentProfileWithDefaults instantiates a new PatchAIAgentProfile object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *PatchAIAgentProfile) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *PatchAIAgentProfile) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *PatchAIAgentProfile) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *PatchAIAgentProfile) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### SetDescriptionNil

`func (o *PatchAIAgentProfile) SetDescriptionNil(b bool)`

 SetDescriptionNil sets the value for Description to be an explicit nil

### UnsetDescription
`func (o *PatchAIAgentProfile) UnsetDescription()`

UnsetDescription ensures that no value is present for Description, not even an explicit nil
### GetName

`func (o *PatchAIAgentProfile) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *PatchAIAgentProfile) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *PatchAIAgentProfile) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *PatchAIAgentProfile) HasName() bool`

HasName returns a boolean if a field has been set.

### SetNameNil

`func (o *PatchAIAgentProfile) SetNameNil(b bool)`

 SetNameNil sets the value for Name to be an explicit nil

### UnsetName
`func (o *PatchAIAgentProfile) UnsetName()`

UnsetName ensures that no value is present for Name, not even an explicit nil
### GetExternalId

`func (o *PatchAIAgentProfile) GetExternalId() string`

GetExternalId returns the ExternalId field if non-nil, zero value otherwise.

### GetExternalIdOk

`func (o *PatchAIAgentProfile) GetExternalIdOk() (*string, bool)`

GetExternalIdOk returns a tuple with the ExternalId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalId

`func (o *PatchAIAgentProfile) SetExternalId(v string)`

SetExternalId sets ExternalId field to given value.

### HasExternalId

`func (o *PatchAIAgentProfile) HasExternalId() bool`

HasExternalId returns a boolean if a field has been set.

### SetExternalIdNil

`func (o *PatchAIAgentProfile) SetExternalIdNil(b bool)`

 SetExternalIdNil sets the value for ExternalId to be an explicit nil

### UnsetExternalId
`func (o *PatchAIAgentProfile) UnsetExternalId()`

UnsetExternalId ensures that no value is present for ExternalId, not even an explicit nil
### GetPlatform

`func (o *PatchAIAgentProfile) GetPlatform() string`

GetPlatform returns the Platform field if non-nil, zero value otherwise.

### GetPlatformOk

`func (o *PatchAIAgentProfile) GetPlatformOk() (*string, bool)`

GetPlatformOk returns a tuple with the Platform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatform

`func (o *PatchAIAgentProfile) SetPlatform(v string)`

SetPlatform sets Platform field to given value.

### HasPlatform

`func (o *PatchAIAgentProfile) HasPlatform() bool`

HasPlatform returns a boolean if a field has been set.

### SetPlatformNil

`func (o *PatchAIAgentProfile) SetPlatformNil(b bool)`

 SetPlatformNil sets the value for Platform to be an explicit nil

### UnsetPlatform
`func (o *PatchAIAgentProfile) UnsetPlatform()`

UnsetPlatform ensures that no value is present for Platform, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


