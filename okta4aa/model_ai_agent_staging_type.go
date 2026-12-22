/*
Okta for AI Agents

APIs for registering, managing, and securing AI agents and their connections to resources in your Okta org.

Copyright 2026 Okta, Inc.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.

API version: 2025.08.0
Contact: devex-public@okta.com
*/

package okta4aa

import (
	"encoding/json"
	"fmt"
)

// AIAgentStagingType The staging item type
type AIAgentStagingType string

// List of AIAgentStagingType
const (
	AIAGENTSTAGINGTYPE_DUPLICATE AIAgentStagingType = "DUPLICATE"
	AIAGENTSTAGINGTYPE_IGNORED   AIAgentStagingType = "IGNORED"
	AIAGENTSTAGINGTYPE_NEW       AIAgentStagingType = "NEW"
)

// All allowed values of AIAgentStagingType enum
var AllowedAIAgentStagingTypeEnumValues = []AIAgentStagingType{
	"DUPLICATE",
	"IGNORED",
	"NEW",
}

func (v *AIAgentStagingType) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := AIAgentStagingType(value)
	for _, existing := range AllowedAIAgentStagingTypeEnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid AIAgentStagingType", value)
}

// NewAIAgentStagingTypeFromValue returns a pointer to a valid AIAgentStagingType
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewAIAgentStagingTypeFromValue(v string) (*AIAgentStagingType, error) {
	ev := AIAgentStagingType(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for AIAgentStagingType: valid values are %v", v, AllowedAIAgentStagingTypeEnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v AIAgentStagingType) IsValid() bool {
	for _, existing := range AllowedAIAgentStagingTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AIAgentStagingType value
func (v AIAgentStagingType) Ptr() *AIAgentStagingType {
	return &v
}

type NullableAIAgentStagingType struct {
	value *AIAgentStagingType
	isSet bool
}

func (v NullableAIAgentStagingType) Get() *AIAgentStagingType {
	return v.value
}

func (v *NullableAIAgentStagingType) Set(val *AIAgentStagingType) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentStagingType) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentStagingType) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentStagingType(val *AIAgentStagingType) *NullableAIAgentStagingType {
	return &NullableAIAgentStagingType{value: val, isSet: true}
}

func (v NullableAIAgentStagingType) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentStagingType) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
