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

// PatchAIAgentProviderStage Preview option to unify identity for imported agents. If not provided, the default behavior is to import agents as AUTO_MERGE.
type PatchAIAgentProviderStage string

// List of PatchAIAgentProviderStage
const (
	PATCHAIAGENTPROVIDERSTAGE_AUTO_MERGE     PatchAIAgentProviderStage = "AUTO_MERGE"
	PATCHAIAGENTPROVIDERSTAGE_DUPLICATE      PatchAIAgentProviderStage = "DUPLICATE"
	PATCHAIAGENTPROVIDERSTAGE_NEWLY_IMPORTED PatchAIAgentProviderStage = "NEWLY_IMPORTED"
)

// All allowed values of PatchAIAgentProviderStage enum
var AllowedPatchAIAgentProviderStageEnumValues = []PatchAIAgentProviderStage{
	"AUTO_MERGE",
	"DUPLICATE",
	"NEWLY_IMPORTED",
}

func (v *PatchAIAgentProviderStage) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := PatchAIAgentProviderStage(value)
	for _, existing := range AllowedPatchAIAgentProviderStageEnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid PatchAIAgentProviderStage", value)
}

// NewPatchAIAgentProviderStageFromValue returns a pointer to a valid PatchAIAgentProviderStage
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewPatchAIAgentProviderStageFromValue(v string) (*PatchAIAgentProviderStage, error) {
	ev := PatchAIAgentProviderStage(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for PatchAIAgentProviderStage: valid values are %v", v, AllowedPatchAIAgentProviderStageEnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v PatchAIAgentProviderStage) IsValid() bool {
	for _, existing := range AllowedPatchAIAgentProviderStageEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to PatchAIAgentProviderStage value
func (v PatchAIAgentProviderStage) Ptr() *PatchAIAgentProviderStage {
	return &v
}

type NullablePatchAIAgentProviderStage struct {
	value *PatchAIAgentProviderStage
	isSet bool
}

func (v NullablePatchAIAgentProviderStage) Get() *PatchAIAgentProviderStage {
	return v.value
}

func (v *NullablePatchAIAgentProviderStage) Set(val *PatchAIAgentProviderStage) {
	v.value = val
	v.isSet = true
}

func (v NullablePatchAIAgentProviderStage) IsSet() bool {
	return v.isSet
}

func (v *NullablePatchAIAgentProviderStage) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullablePatchAIAgentProviderStage(val *PatchAIAgentProviderStage) *NullablePatchAIAgentProviderStage {
	return &NullablePatchAIAgentProviderStage{value: val, isSet: true}
}

func (v NullablePatchAIAgentProviderStage) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullablePatchAIAgentProviderStage) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
