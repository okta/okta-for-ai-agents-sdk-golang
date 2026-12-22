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

// ResourceConnectionActorTypeV2 Type of the workload principal that acts as the actor of the connection. Resolved by Okta from `wlpId`.
type ResourceConnectionActorTypeV2 string

// List of ResourceConnectionActorTypeV2
const (
	RESOURCECONNECTIONACTORTYPEV2_AI_AGENT           ResourceConnectionActorTypeV2 = "AI_AGENT"
	RESOURCECONNECTIONACTORTYPEV2_MCP_SERVER         ResourceConnectionActorTypeV2 = "MCP_SERVER"
	RESOURCECONNECTIONACTORTYPEV2_VIRTUAL_MCP_SERVER ResourceConnectionActorTypeV2 = "VIRTUAL_MCP_SERVER"
)

// All allowed values of ResourceConnectionActorTypeV2 enum
var AllowedResourceConnectionActorTypeV2EnumValues = []ResourceConnectionActorTypeV2{
	"AI_AGENT",
	"MCP_SERVER",
	"VIRTUAL_MCP_SERVER",
}

func (v *ResourceConnectionActorTypeV2) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := ResourceConnectionActorTypeV2(value)
	for _, existing := range AllowedResourceConnectionActorTypeV2EnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid ResourceConnectionActorTypeV2", value)
}

// NewResourceConnectionActorTypeV2FromValue returns a pointer to a valid ResourceConnectionActorTypeV2
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewResourceConnectionActorTypeV2FromValue(v string) (*ResourceConnectionActorTypeV2, error) {
	ev := ResourceConnectionActorTypeV2(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for ResourceConnectionActorTypeV2: valid values are %v", v, AllowedResourceConnectionActorTypeV2EnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v ResourceConnectionActorTypeV2) IsValid() bool {
	for _, existing := range AllowedResourceConnectionActorTypeV2EnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ResourceConnectionActorTypeV2 value
func (v ResourceConnectionActorTypeV2) Ptr() *ResourceConnectionActorTypeV2 {
	return &v
}

type NullableResourceConnectionActorTypeV2 struct {
	value *ResourceConnectionActorTypeV2
	isSet bool
}

func (v NullableResourceConnectionActorTypeV2) Get() *ResourceConnectionActorTypeV2 {
	return v.value
}

func (v *NullableResourceConnectionActorTypeV2) Set(val *ResourceConnectionActorTypeV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceConnectionActorTypeV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceConnectionActorTypeV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceConnectionActorTypeV2(val *ResourceConnectionActorTypeV2) *NullableResourceConnectionActorTypeV2 {
	return &NullableResourceConnectionActorTypeV2{value: val, isSet: true}
}

func (v NullableResourceConnectionActorTypeV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceConnectionActorTypeV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
