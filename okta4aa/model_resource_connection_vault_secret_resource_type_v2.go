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

// ResourceConnectionVaultSecretResourceTypeV2 Type of the target resource. A vaulted secret in Okta Privileged Access.
type ResourceConnectionVaultSecretResourceTypeV2 string

// List of ResourceConnectionVaultSecretResourceTypeV2
const (
	RESOURCECONNECTIONVAULTSECRETRESOURCETYPEV2_VAULT_SECRET ResourceConnectionVaultSecretResourceTypeV2 = "VAULT_SECRET"
)

// All allowed values of ResourceConnectionVaultSecretResourceTypeV2 enum
var AllowedResourceConnectionVaultSecretResourceTypeV2EnumValues = []ResourceConnectionVaultSecretResourceTypeV2{
	"VAULT_SECRET",
}

func (v *ResourceConnectionVaultSecretResourceTypeV2) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := ResourceConnectionVaultSecretResourceTypeV2(value)
	for _, existing := range AllowedResourceConnectionVaultSecretResourceTypeV2EnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid ResourceConnectionVaultSecretResourceTypeV2", value)
}

// NewResourceConnectionVaultSecretResourceTypeV2FromValue returns a pointer to a valid ResourceConnectionVaultSecretResourceTypeV2
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewResourceConnectionVaultSecretResourceTypeV2FromValue(v string) (*ResourceConnectionVaultSecretResourceTypeV2, error) {
	ev := ResourceConnectionVaultSecretResourceTypeV2(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for ResourceConnectionVaultSecretResourceTypeV2: valid values are %v", v, AllowedResourceConnectionVaultSecretResourceTypeV2EnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v ResourceConnectionVaultSecretResourceTypeV2) IsValid() bool {
	for _, existing := range AllowedResourceConnectionVaultSecretResourceTypeV2EnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ResourceConnectionVaultSecretResourceTypeV2 value
func (v ResourceConnectionVaultSecretResourceTypeV2) Ptr() *ResourceConnectionVaultSecretResourceTypeV2 {
	return &v
}

type NullableResourceConnectionVaultSecretResourceTypeV2 struct {
	value *ResourceConnectionVaultSecretResourceTypeV2
	isSet bool
}

func (v NullableResourceConnectionVaultSecretResourceTypeV2) Get() *ResourceConnectionVaultSecretResourceTypeV2 {
	return v.value
}

func (v *NullableResourceConnectionVaultSecretResourceTypeV2) Set(val *ResourceConnectionVaultSecretResourceTypeV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceConnectionVaultSecretResourceTypeV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceConnectionVaultSecretResourceTypeV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceConnectionVaultSecretResourceTypeV2(val *ResourceConnectionVaultSecretResourceTypeV2) *NullableResourceConnectionVaultSecretResourceTypeV2 {
	return &NullableResourceConnectionVaultSecretResourceTypeV2{value: val, isSet: true}
}

func (v NullableResourceConnectionVaultSecretResourceTypeV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceConnectionVaultSecretResourceTypeV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
