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

// AIAgentStagingAttributeDifferenceStatus Whether the attribute values match or the incoming value overwrites the existing value on merge
type AIAgentStagingAttributeDifferenceStatus string

// List of AIAgentStagingAttributeDifferenceStatus
const (
	AIAGENTSTAGINGATTRIBUTEDIFFERENCESTATUS_MATCH       AIAgentStagingAttributeDifferenceStatus = "MATCH"
	AIAGENTSTAGINGATTRIBUTEDIFFERENCESTATUS_OVERWRITING AIAgentStagingAttributeDifferenceStatus = "OVERWRITING"
)

// All allowed values of AIAgentStagingAttributeDifferenceStatus enum
var AllowedAIAgentStagingAttributeDifferenceStatusEnumValues = []AIAgentStagingAttributeDifferenceStatus{
	"MATCH",
	"OVERWRITING",
}

func (v *AIAgentStagingAttributeDifferenceStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := AIAgentStagingAttributeDifferenceStatus(value)
	for _, existing := range AllowedAIAgentStagingAttributeDifferenceStatusEnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid AIAgentStagingAttributeDifferenceStatus", value)
}

// NewAIAgentStagingAttributeDifferenceStatusFromValue returns a pointer to a valid AIAgentStagingAttributeDifferenceStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewAIAgentStagingAttributeDifferenceStatusFromValue(v string) (*AIAgentStagingAttributeDifferenceStatus, error) {
	ev := AIAgentStagingAttributeDifferenceStatus(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for AIAgentStagingAttributeDifferenceStatus: valid values are %v", v, AllowedAIAgentStagingAttributeDifferenceStatusEnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v AIAgentStagingAttributeDifferenceStatus) IsValid() bool {
	for _, existing := range AllowedAIAgentStagingAttributeDifferenceStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AIAgentStagingAttributeDifferenceStatus value
func (v AIAgentStagingAttributeDifferenceStatus) Ptr() *AIAgentStagingAttributeDifferenceStatus {
	return &v
}

type NullableAIAgentStagingAttributeDifferenceStatus struct {
	value *AIAgentStagingAttributeDifferenceStatus
	isSet bool
}

func (v NullableAIAgentStagingAttributeDifferenceStatus) Get() *AIAgentStagingAttributeDifferenceStatus {
	return v.value
}

func (v *NullableAIAgentStagingAttributeDifferenceStatus) Set(val *AIAgentStagingAttributeDifferenceStatus) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentStagingAttributeDifferenceStatus) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentStagingAttributeDifferenceStatus) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentStagingAttributeDifferenceStatus(val *AIAgentStagingAttributeDifferenceStatus) *NullableAIAgentStagingAttributeDifferenceStatus {
	return &NullableAIAgentStagingAttributeDifferenceStatus{value: val, isSet: true}
}

func (v NullableAIAgentStagingAttributeDifferenceStatus) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentStagingAttributeDifferenceStatus) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
