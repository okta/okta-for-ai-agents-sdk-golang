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

// ResourceConnectionA2aServerResourceTypeV2 Type of the target resource. An agent-to-agent (A2A) server.
type ResourceConnectionA2aServerResourceTypeV2 string

// List of ResourceConnectionA2aServerResourceTypeV2
const (
	RESOURCECONNECTIONA2ASERVERRESOURCETYPEV2_A2_A_SERVER ResourceConnectionA2aServerResourceTypeV2 = "A2A_SERVER"
)

// All allowed values of ResourceConnectionA2aServerResourceTypeV2 enum
var AllowedResourceConnectionA2aServerResourceTypeV2EnumValues = []ResourceConnectionA2aServerResourceTypeV2{
	"A2A_SERVER",
}

func (v *ResourceConnectionA2aServerResourceTypeV2) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := ResourceConnectionA2aServerResourceTypeV2(value)
	for _, existing := range AllowedResourceConnectionA2aServerResourceTypeV2EnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid ResourceConnectionA2aServerResourceTypeV2", value)
}

// NewResourceConnectionA2aServerResourceTypeV2FromValue returns a pointer to a valid ResourceConnectionA2aServerResourceTypeV2
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewResourceConnectionA2aServerResourceTypeV2FromValue(v string) (*ResourceConnectionA2aServerResourceTypeV2, error) {
	ev := ResourceConnectionA2aServerResourceTypeV2(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for ResourceConnectionA2aServerResourceTypeV2: valid values are %v", v, AllowedResourceConnectionA2aServerResourceTypeV2EnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v ResourceConnectionA2aServerResourceTypeV2) IsValid() bool {
	for _, existing := range AllowedResourceConnectionA2aServerResourceTypeV2EnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ResourceConnectionA2aServerResourceTypeV2 value
func (v ResourceConnectionA2aServerResourceTypeV2) Ptr() *ResourceConnectionA2aServerResourceTypeV2 {
	return &v
}

type NullableResourceConnectionA2aServerResourceTypeV2 struct {
	value *ResourceConnectionA2aServerResourceTypeV2
	isSet bool
}

func (v NullableResourceConnectionA2aServerResourceTypeV2) Get() *ResourceConnectionA2aServerResourceTypeV2 {
	return v.value
}

func (v *NullableResourceConnectionA2aServerResourceTypeV2) Set(val *ResourceConnectionA2aServerResourceTypeV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceConnectionA2aServerResourceTypeV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceConnectionA2aServerResourceTypeV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceConnectionA2aServerResourceTypeV2(val *ResourceConnectionA2aServerResourceTypeV2) *NullableResourceConnectionA2aServerResourceTypeV2 {
	return &NullableResourceConnectionA2aServerResourceTypeV2{value: val, isSet: true}
}

func (v NullableResourceConnectionA2aServerResourceTypeV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceConnectionA2aServerResourceTypeV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
