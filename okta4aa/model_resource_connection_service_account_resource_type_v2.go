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

// ResourceConnectionServiceAccountResourceTypeV2 Type of the target resource. A service account in Okta Privileged Access.
type ResourceConnectionServiceAccountResourceTypeV2 string

// List of ResourceConnectionServiceAccountResourceTypeV2
const (
	RESOURCECONNECTIONSERVICEACCOUNTRESOURCETYPEV2_SERVICE_ACCOUNT ResourceConnectionServiceAccountResourceTypeV2 = "SERVICE_ACCOUNT"
)

// All allowed values of ResourceConnectionServiceAccountResourceTypeV2 enum
var AllowedResourceConnectionServiceAccountResourceTypeV2EnumValues = []ResourceConnectionServiceAccountResourceTypeV2{
	"SERVICE_ACCOUNT",
}

func (v *ResourceConnectionServiceAccountResourceTypeV2) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := ResourceConnectionServiceAccountResourceTypeV2(value)
	for _, existing := range AllowedResourceConnectionServiceAccountResourceTypeV2EnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid ResourceConnectionServiceAccountResourceTypeV2", value)
}

// NewResourceConnectionServiceAccountResourceTypeV2FromValue returns a pointer to a valid ResourceConnectionServiceAccountResourceTypeV2
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewResourceConnectionServiceAccountResourceTypeV2FromValue(v string) (*ResourceConnectionServiceAccountResourceTypeV2, error) {
	ev := ResourceConnectionServiceAccountResourceTypeV2(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for ResourceConnectionServiceAccountResourceTypeV2: valid values are %v", v, AllowedResourceConnectionServiceAccountResourceTypeV2EnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v ResourceConnectionServiceAccountResourceTypeV2) IsValid() bool {
	for _, existing := range AllowedResourceConnectionServiceAccountResourceTypeV2EnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ResourceConnectionServiceAccountResourceTypeV2 value
func (v ResourceConnectionServiceAccountResourceTypeV2) Ptr() *ResourceConnectionServiceAccountResourceTypeV2 {
	return &v
}

type NullableResourceConnectionServiceAccountResourceTypeV2 struct {
	value *ResourceConnectionServiceAccountResourceTypeV2
	isSet bool
}

func (v NullableResourceConnectionServiceAccountResourceTypeV2) Get() *ResourceConnectionServiceAccountResourceTypeV2 {
	return v.value
}

func (v *NullableResourceConnectionServiceAccountResourceTypeV2) Set(val *ResourceConnectionServiceAccountResourceTypeV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceConnectionServiceAccountResourceTypeV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceConnectionServiceAccountResourceTypeV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceConnectionServiceAccountResourceTypeV2(val *ResourceConnectionServiceAccountResourceTypeV2) *NullableResourceConnectionServiceAccountResourceTypeV2 {
	return &NullableResourceConnectionServiceAccountResourceTypeV2{value: val, isSet: true}
}

func (v NullableResourceConnectionServiceAccountResourceTypeV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceConnectionServiceAccountResourceTypeV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
