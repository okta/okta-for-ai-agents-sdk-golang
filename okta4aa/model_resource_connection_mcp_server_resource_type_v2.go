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

// ResourceConnectionMcpServerResourceTypeV2 Type of the target resource. A third-party MCP server.
type ResourceConnectionMcpServerResourceTypeV2 string

// List of ResourceConnectionMcpServerResourceTypeV2
const (
	RESOURCECONNECTIONMCPSERVERRESOURCETYPEV2_MCP_SERVER ResourceConnectionMcpServerResourceTypeV2 = "MCP_SERVER"
)

// All allowed values of ResourceConnectionMcpServerResourceTypeV2 enum
var AllowedResourceConnectionMcpServerResourceTypeV2EnumValues = []ResourceConnectionMcpServerResourceTypeV2{
	"MCP_SERVER",
}

func (v *ResourceConnectionMcpServerResourceTypeV2) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := ResourceConnectionMcpServerResourceTypeV2(value)
	for _, existing := range AllowedResourceConnectionMcpServerResourceTypeV2EnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid ResourceConnectionMcpServerResourceTypeV2", value)
}

// NewResourceConnectionMcpServerResourceTypeV2FromValue returns a pointer to a valid ResourceConnectionMcpServerResourceTypeV2
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewResourceConnectionMcpServerResourceTypeV2FromValue(v string) (*ResourceConnectionMcpServerResourceTypeV2, error) {
	ev := ResourceConnectionMcpServerResourceTypeV2(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for ResourceConnectionMcpServerResourceTypeV2: valid values are %v", v, AllowedResourceConnectionMcpServerResourceTypeV2EnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v ResourceConnectionMcpServerResourceTypeV2) IsValid() bool {
	for _, existing := range AllowedResourceConnectionMcpServerResourceTypeV2EnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ResourceConnectionMcpServerResourceTypeV2 value
func (v ResourceConnectionMcpServerResourceTypeV2) Ptr() *ResourceConnectionMcpServerResourceTypeV2 {
	return &v
}

type NullableResourceConnectionMcpServerResourceTypeV2 struct {
	value *ResourceConnectionMcpServerResourceTypeV2
	isSet bool
}

func (v NullableResourceConnectionMcpServerResourceTypeV2) Get() *ResourceConnectionMcpServerResourceTypeV2 {
	return v.value
}

func (v *NullableResourceConnectionMcpServerResourceTypeV2) Set(val *ResourceConnectionMcpServerResourceTypeV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceConnectionMcpServerResourceTypeV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceConnectionMcpServerResourceTypeV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceConnectionMcpServerResourceTypeV2(val *ResourceConnectionMcpServerResourceTypeV2) *NullableResourceConnectionMcpServerResourceTypeV2 {
	return &NullableResourceConnectionMcpServerResourceTypeV2{value: val, isSet: true}
}

func (v NullableResourceConnectionMcpServerResourceTypeV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceConnectionMcpServerResourceTypeV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
