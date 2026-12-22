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

// AIAgentProviderStage Preview option to unify identity for imported agents. If not provided, the default behavior is to import agents as AUTO_MERGE.
type AIAgentProviderStage string

// List of AIAgentProviderStage
const (
	AIAGENTPROVIDERSTAGE_AUTO_MERGE     AIAgentProviderStage = "AUTO_MERGE"
	AIAGENTPROVIDERSTAGE_DUPLICATE      AIAgentProviderStage = "DUPLICATE"
	AIAGENTPROVIDERSTAGE_NEWLY_IMPORTED AIAgentProviderStage = "NEWLY_IMPORTED"
)

// All allowed values of AIAgentProviderStage enum
var AllowedAIAgentProviderStageEnumValues = []AIAgentProviderStage{
	"AUTO_MERGE",
	"DUPLICATE",
	"NEWLY_IMPORTED",
}

func (v *AIAgentProviderStage) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := AIAgentProviderStage(value)
	for _, existing := range AllowedAIAgentProviderStageEnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid AIAgentProviderStage", value)
}

// NewAIAgentProviderStageFromValue returns a pointer to a valid AIAgentProviderStage
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewAIAgentProviderStageFromValue(v string) (*AIAgentProviderStage, error) {
	ev := AIAgentProviderStage(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for AIAgentProviderStage: valid values are %v", v, AllowedAIAgentProviderStageEnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v AIAgentProviderStage) IsValid() bool {
	for _, existing := range AllowedAIAgentProviderStageEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AIAgentProviderStage value
func (v AIAgentProviderStage) Ptr() *AIAgentProviderStage {
	return &v
}

type NullableAIAgentProviderStage struct {
	value *AIAgentProviderStage
	isSet bool
}

func (v NullableAIAgentProviderStage) Get() *AIAgentProviderStage {
	return v.value
}

func (v *NullableAIAgentProviderStage) Set(val *AIAgentProviderStage) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentProviderStage) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentProviderStage) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentProviderStage(val *AIAgentProviderStage) *NullableAIAgentProviderStage {
	return &NullableAIAgentProviderStage{value: val, isSet: true}
}

func (v NullableAIAgentProviderStage) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentProviderStage) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
