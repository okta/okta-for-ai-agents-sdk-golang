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

// AIAgentProviderStatus The status of the AI agent provider
type AIAgentProviderStatus string

// List of AIAgentProviderStatus
const (
	AIAGENTPROVIDERSTATUS_ACTIVE         AIAgentProviderStatus = "ACTIVE"
	AIAGENTPROVIDERSTATUS_INACTIVE       AIAgentProviderStatus = "INACTIVE"
	AIAGENTPROVIDERSTATUS_REAUTHENTICATE AIAgentProviderStatus = "REAUTHENTICATE"
	AIAGENTPROVIDERSTATUS_REVALIDATE     AIAgentProviderStatus = "REVALIDATE"
)

// All allowed values of AIAgentProviderStatus enum
var AllowedAIAgentProviderStatusEnumValues = []AIAgentProviderStatus{
	"ACTIVE",
	"INACTIVE",
	"REAUTHENTICATE",
	"REVALIDATE",
}

func (v *AIAgentProviderStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := AIAgentProviderStatus(value)
	for _, existing := range AllowedAIAgentProviderStatusEnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid AIAgentProviderStatus", value)
}

// NewAIAgentProviderStatusFromValue returns a pointer to a valid AIAgentProviderStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewAIAgentProviderStatusFromValue(v string) (*AIAgentProviderStatus, error) {
	ev := AIAgentProviderStatus(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for AIAgentProviderStatus: valid values are %v", v, AllowedAIAgentProviderStatusEnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v AIAgentProviderStatus) IsValid() bool {
	for _, existing := range AllowedAIAgentProviderStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AIAgentProviderStatus value
func (v AIAgentProviderStatus) Ptr() *AIAgentProviderStatus {
	return &v
}

type NullableAIAgentProviderStatus struct {
	value *AIAgentProviderStatus
	isSet bool
}

func (v NullableAIAgentProviderStatus) Get() *AIAgentProviderStatus {
	return v.value
}

func (v *NullableAIAgentProviderStatus) Set(val *AIAgentProviderStatus) {
	v.value = val
	v.isSet = true
}

func (v NullableAIAgentProviderStatus) IsSet() bool {
	return v.isSet
}

func (v *NullableAIAgentProviderStatus) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAIAgentProviderStatus(val *AIAgentProviderStatus) *NullableAIAgentProviderStatus {
	return &NullableAIAgentProviderStatus{value: val, isSet: true}
}

func (v NullableAIAgentProviderStatus) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAIAgentProviderStatus) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
