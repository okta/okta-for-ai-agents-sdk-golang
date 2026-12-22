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

// ResourceConnectionStsProtocolTypeV2 How the actor obtains the credential. The Okta Security Token Service (STS) vends a stored credential (access token, service account, or vaulted secret).
type ResourceConnectionStsProtocolTypeV2 string

// List of ResourceConnectionStsProtocolTypeV2
const (
	RESOURCECONNECTIONSTSPROTOCOLTYPEV2_STS ResourceConnectionStsProtocolTypeV2 = "STS"
)

// All allowed values of ResourceConnectionStsProtocolTypeV2 enum
var AllowedResourceConnectionStsProtocolTypeV2EnumValues = []ResourceConnectionStsProtocolTypeV2{
	"STS",
}

func (v *ResourceConnectionStsProtocolTypeV2) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := ResourceConnectionStsProtocolTypeV2(value)
	for _, existing := range AllowedResourceConnectionStsProtocolTypeV2EnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid ResourceConnectionStsProtocolTypeV2", value)
}

// NewResourceConnectionStsProtocolTypeV2FromValue returns a pointer to a valid ResourceConnectionStsProtocolTypeV2
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewResourceConnectionStsProtocolTypeV2FromValue(v string) (*ResourceConnectionStsProtocolTypeV2, error) {
	ev := ResourceConnectionStsProtocolTypeV2(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for ResourceConnectionStsProtocolTypeV2: valid values are %v", v, AllowedResourceConnectionStsProtocolTypeV2EnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v ResourceConnectionStsProtocolTypeV2) IsValid() bool {
	for _, existing := range AllowedResourceConnectionStsProtocolTypeV2EnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ResourceConnectionStsProtocolTypeV2 value
func (v ResourceConnectionStsProtocolTypeV2) Ptr() *ResourceConnectionStsProtocolTypeV2 {
	return &v
}

type NullableResourceConnectionStsProtocolTypeV2 struct {
	value *ResourceConnectionStsProtocolTypeV2
	isSet bool
}

func (v NullableResourceConnectionStsProtocolTypeV2) Get() *ResourceConnectionStsProtocolTypeV2 {
	return v.value
}

func (v *NullableResourceConnectionStsProtocolTypeV2) Set(val *ResourceConnectionStsProtocolTypeV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceConnectionStsProtocolTypeV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceConnectionStsProtocolTypeV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceConnectionStsProtocolTypeV2(val *ResourceConnectionStsProtocolTypeV2) *NullableResourceConnectionStsProtocolTypeV2 {
	return &NullableResourceConnectionStsProtocolTypeV2{value: val, isSet: true}
}

func (v NullableResourceConnectionStsProtocolTypeV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceConnectionStsProtocolTypeV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
