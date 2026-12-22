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

// ResourceConnectionCredentialTypeV2 Type of the credential that the STS uses to obtain a token for the resource
type ResourceConnectionCredentialTypeV2 string

// List of ResourceConnectionCredentialTypeV2
const (
	RESOURCECONNECTIONCREDENTIALTYPEV2_ACCESS_TOKEN ResourceConnectionCredentialTypeV2 = "ACCESS_TOKEN"
)

// All allowed values of ResourceConnectionCredentialTypeV2 enum
var AllowedResourceConnectionCredentialTypeV2EnumValues = []ResourceConnectionCredentialTypeV2{
	"ACCESS_TOKEN",
}

func (v *ResourceConnectionCredentialTypeV2) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := ResourceConnectionCredentialTypeV2(value)
	for _, existing := range AllowedResourceConnectionCredentialTypeV2EnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid ResourceConnectionCredentialTypeV2", value)
}

// NewResourceConnectionCredentialTypeV2FromValue returns a pointer to a valid ResourceConnectionCredentialTypeV2
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewResourceConnectionCredentialTypeV2FromValue(v string) (*ResourceConnectionCredentialTypeV2, error) {
	ev := ResourceConnectionCredentialTypeV2(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for ResourceConnectionCredentialTypeV2: valid values are %v", v, AllowedResourceConnectionCredentialTypeV2EnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v ResourceConnectionCredentialTypeV2) IsValid() bool {
	for _, existing := range AllowedResourceConnectionCredentialTypeV2EnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ResourceConnectionCredentialTypeV2 value
func (v ResourceConnectionCredentialTypeV2) Ptr() *ResourceConnectionCredentialTypeV2 {
	return &v
}

type NullableResourceConnectionCredentialTypeV2 struct {
	value *ResourceConnectionCredentialTypeV2
	isSet bool
}

func (v NullableResourceConnectionCredentialTypeV2) Get() *ResourceConnectionCredentialTypeV2 {
	return v.value
}

func (v *NullableResourceConnectionCredentialTypeV2) Set(val *ResourceConnectionCredentialTypeV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceConnectionCredentialTypeV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceConnectionCredentialTypeV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceConnectionCredentialTypeV2(val *ResourceConnectionCredentialTypeV2) *NullableResourceConnectionCredentialTypeV2 {
	return &NullableResourceConnectionCredentialTypeV2{value: val, isSet: true}
}

func (v NullableResourceConnectionCredentialTypeV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceConnectionCredentialTypeV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
