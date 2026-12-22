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

// MCPServerStatusV2 Current status of the MCP server in its lifecycle
type MCPServerStatusV2 string

// List of MCPServerStatusV2
const (
	MCPSERVERSTATUSV2_ACTIVE   MCPServerStatusV2 = "ACTIVE"
	MCPSERVERSTATUSV2_INACTIVE MCPServerStatusV2 = "INACTIVE"
	MCPSERVERSTATUSV2_INVALID  MCPServerStatusV2 = "INVALID"
)

// All allowed values of MCPServerStatusV2 enum
var AllowedMCPServerStatusV2EnumValues = []MCPServerStatusV2{
	"ACTIVE",
	"INACTIVE",
	"INVALID",
}

func (v *MCPServerStatusV2) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := MCPServerStatusV2(value)
	for _, existing := range AllowedMCPServerStatusV2EnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid MCPServerStatusV2", value)
}

// NewMCPServerStatusV2FromValue returns a pointer to a valid MCPServerStatusV2
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewMCPServerStatusV2FromValue(v string) (*MCPServerStatusV2, error) {
	ev := MCPServerStatusV2(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for MCPServerStatusV2: valid values are %v", v, AllowedMCPServerStatusV2EnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v MCPServerStatusV2) IsValid() bool {
	for _, existing := range AllowedMCPServerStatusV2EnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to MCPServerStatusV2 value
func (v MCPServerStatusV2) Ptr() *MCPServerStatusV2 {
	return &v
}

type NullableMCPServerStatusV2 struct {
	value *MCPServerStatusV2
	isSet bool
}

func (v NullableMCPServerStatusV2) Get() *MCPServerStatusV2 {
	return v.value
}

func (v *NullableMCPServerStatusV2) Set(val *MCPServerStatusV2) {
	v.value = val
	v.isSet = true
}

func (v NullableMCPServerStatusV2) IsSet() bool {
	return v.isSet
}

func (v *NullableMCPServerStatusV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableMCPServerStatusV2(val *MCPServerStatusV2) *NullableMCPServerStatusV2 {
	return &NullableMCPServerStatusV2{value: val, isSet: true}
}

func (v NullableMCPServerStatusV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableMCPServerStatusV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
