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

// ResourceConnectionIdentityAssertionProtocolTypeV2 How the actor obtains the credential. Okta issues an identity assertion (ID-JAG) that the actor redeems at the authorization server protecting the resource.
type ResourceConnectionIdentityAssertionProtocolTypeV2 string

// List of ResourceConnectionIdentityAssertionProtocolTypeV2
const (
	RESOURCECONNECTIONIDENTITYASSERTIONPROTOCOLTYPEV2_IDENTITY_ASSERTION ResourceConnectionIdentityAssertionProtocolTypeV2 = "IDENTITY_ASSERTION"
)

// All allowed values of ResourceConnectionIdentityAssertionProtocolTypeV2 enum
var AllowedResourceConnectionIdentityAssertionProtocolTypeV2EnumValues = []ResourceConnectionIdentityAssertionProtocolTypeV2{
	"IDENTITY_ASSERTION",
}

func (v *ResourceConnectionIdentityAssertionProtocolTypeV2) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := ResourceConnectionIdentityAssertionProtocolTypeV2(value)
	for _, existing := range AllowedResourceConnectionIdentityAssertionProtocolTypeV2EnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid ResourceConnectionIdentityAssertionProtocolTypeV2", value)
}

// NewResourceConnectionIdentityAssertionProtocolTypeV2FromValue returns a pointer to a valid ResourceConnectionIdentityAssertionProtocolTypeV2
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewResourceConnectionIdentityAssertionProtocolTypeV2FromValue(v string) (*ResourceConnectionIdentityAssertionProtocolTypeV2, error) {
	ev := ResourceConnectionIdentityAssertionProtocolTypeV2(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for ResourceConnectionIdentityAssertionProtocolTypeV2: valid values are %v", v, AllowedResourceConnectionIdentityAssertionProtocolTypeV2EnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v ResourceConnectionIdentityAssertionProtocolTypeV2) IsValid() bool {
	for _, existing := range AllowedResourceConnectionIdentityAssertionProtocolTypeV2EnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ResourceConnectionIdentityAssertionProtocolTypeV2 value
func (v ResourceConnectionIdentityAssertionProtocolTypeV2) Ptr() *ResourceConnectionIdentityAssertionProtocolTypeV2 {
	return &v
}

type NullableResourceConnectionIdentityAssertionProtocolTypeV2 struct {
	value *ResourceConnectionIdentityAssertionProtocolTypeV2
	isSet bool
}

func (v NullableResourceConnectionIdentityAssertionProtocolTypeV2) Get() *ResourceConnectionIdentityAssertionProtocolTypeV2 {
	return v.value
}

func (v *NullableResourceConnectionIdentityAssertionProtocolTypeV2) Set(val *ResourceConnectionIdentityAssertionProtocolTypeV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceConnectionIdentityAssertionProtocolTypeV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceConnectionIdentityAssertionProtocolTypeV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceConnectionIdentityAssertionProtocolTypeV2(val *ResourceConnectionIdentityAssertionProtocolTypeV2) *NullableResourceConnectionIdentityAssertionProtocolTypeV2 {
	return &NullableResourceConnectionIdentityAssertionProtocolTypeV2{value: val, isSet: true}
}

func (v NullableResourceConnectionIdentityAssertionProtocolTypeV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceConnectionIdentityAssertionProtocolTypeV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
