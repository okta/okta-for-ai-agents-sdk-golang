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

// ResourceConnectionStatusV2 Status of the resource connection. Use the lifecycle operations to change it.
type ResourceConnectionStatusV2 string

// List of ResourceConnectionStatusV2
const (
	RESOURCECONNECTIONSTATUSV2_ACTIVE   ResourceConnectionStatusV2 = "ACTIVE"
	RESOURCECONNECTIONSTATUSV2_INACTIVE ResourceConnectionStatusV2 = "INACTIVE"
)

// All allowed values of ResourceConnectionStatusV2 enum
var AllowedResourceConnectionStatusV2EnumValues = []ResourceConnectionStatusV2{
	"ACTIVE",
	"INACTIVE",
}

func (v *ResourceConnectionStatusV2) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := ResourceConnectionStatusV2(value)
	for _, existing := range AllowedResourceConnectionStatusV2EnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid ResourceConnectionStatusV2", value)
}

// NewResourceConnectionStatusV2FromValue returns a pointer to a valid ResourceConnectionStatusV2
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewResourceConnectionStatusV2FromValue(v string) (*ResourceConnectionStatusV2, error) {
	ev := ResourceConnectionStatusV2(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for ResourceConnectionStatusV2: valid values are %v", v, AllowedResourceConnectionStatusV2EnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v ResourceConnectionStatusV2) IsValid() bool {
	for _, existing := range AllowedResourceConnectionStatusV2EnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ResourceConnectionStatusV2 value
func (v ResourceConnectionStatusV2) Ptr() *ResourceConnectionStatusV2 {
	return &v
}

type NullableResourceConnectionStatusV2 struct {
	value *ResourceConnectionStatusV2
	isSet bool
}

func (v NullableResourceConnectionStatusV2) Get() *ResourceConnectionStatusV2 {
	return v.value
}

func (v *NullableResourceConnectionStatusV2) Set(val *ResourceConnectionStatusV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceConnectionStatusV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceConnectionStatusV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceConnectionStatusV2(val *ResourceConnectionStatusV2) *NullableResourceConnectionStatusV2 {
	return &NullableResourceConnectionStatusV2{value: val, isSet: true}
}

func (v NullableResourceConnectionStatusV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceConnectionStatusV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
