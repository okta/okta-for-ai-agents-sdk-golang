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

// ResourceConnectionApiServerResourceTypeV2 Type of the target resource. A third-party API server.
type ResourceConnectionApiServerResourceTypeV2 string

// List of ResourceConnectionApiServerResourceTypeV2
const (
	RESOURCECONNECTIONAPISERVERRESOURCETYPEV2_API_SERVER ResourceConnectionApiServerResourceTypeV2 = "API_SERVER"
)

// All allowed values of ResourceConnectionApiServerResourceTypeV2 enum
var AllowedResourceConnectionApiServerResourceTypeV2EnumValues = []ResourceConnectionApiServerResourceTypeV2{
	"API_SERVER",
}

func (v *ResourceConnectionApiServerResourceTypeV2) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := ResourceConnectionApiServerResourceTypeV2(value)
	for _, existing := range AllowedResourceConnectionApiServerResourceTypeV2EnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid ResourceConnectionApiServerResourceTypeV2", value)
}

// NewResourceConnectionApiServerResourceTypeV2FromValue returns a pointer to a valid ResourceConnectionApiServerResourceTypeV2
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewResourceConnectionApiServerResourceTypeV2FromValue(v string) (*ResourceConnectionApiServerResourceTypeV2, error) {
	ev := ResourceConnectionApiServerResourceTypeV2(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for ResourceConnectionApiServerResourceTypeV2: valid values are %v", v, AllowedResourceConnectionApiServerResourceTypeV2EnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v ResourceConnectionApiServerResourceTypeV2) IsValid() bool {
	for _, existing := range AllowedResourceConnectionApiServerResourceTypeV2EnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ResourceConnectionApiServerResourceTypeV2 value
func (v ResourceConnectionApiServerResourceTypeV2) Ptr() *ResourceConnectionApiServerResourceTypeV2 {
	return &v
}

type NullableResourceConnectionApiServerResourceTypeV2 struct {
	value *ResourceConnectionApiServerResourceTypeV2
	isSet bool
}

func (v NullableResourceConnectionApiServerResourceTypeV2) Get() *ResourceConnectionApiServerResourceTypeV2 {
	return v.value
}

func (v *NullableResourceConnectionApiServerResourceTypeV2) Set(val *ResourceConnectionApiServerResourceTypeV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceConnectionApiServerResourceTypeV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceConnectionApiServerResourceTypeV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceConnectionApiServerResourceTypeV2(val *ResourceConnectionApiServerResourceTypeV2) *NullableResourceConnectionApiServerResourceTypeV2 {
	return &NullableResourceConnectionApiServerResourceTypeV2{value: val, isSet: true}
}

func (v NullableResourceConnectionApiServerResourceTypeV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceConnectionApiServerResourceTypeV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
