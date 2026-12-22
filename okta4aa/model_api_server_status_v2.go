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

// ApiServerStatusV2 Current status of the API server in its lifecycle
type ApiServerStatusV2 string

// List of ApiServerStatusV2
const (
	APISERVERSTATUSV2_ACTIVE   ApiServerStatusV2 = "ACTIVE"
	APISERVERSTATUSV2_INACTIVE ApiServerStatusV2 = "INACTIVE"
	APISERVERSTATUSV2_INVALID  ApiServerStatusV2 = "INVALID"
)

// All allowed values of ApiServerStatusV2 enum
var AllowedApiServerStatusV2EnumValues = []ApiServerStatusV2{
	"ACTIVE",
	"INACTIVE",
	"INVALID",
}

func (v *ApiServerStatusV2) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := ApiServerStatusV2(value)
	for _, existing := range AllowedApiServerStatusV2EnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid ApiServerStatusV2", value)
}

// NewApiServerStatusV2FromValue returns a pointer to a valid ApiServerStatusV2
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewApiServerStatusV2FromValue(v string) (*ApiServerStatusV2, error) {
	ev := ApiServerStatusV2(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for ApiServerStatusV2: valid values are %v", v, AllowedApiServerStatusV2EnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v ApiServerStatusV2) IsValid() bool {
	for _, existing := range AllowedApiServerStatusV2EnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ApiServerStatusV2 value
func (v ApiServerStatusV2) Ptr() *ApiServerStatusV2 {
	return &v
}

type NullableApiServerStatusV2 struct {
	value *ApiServerStatusV2
	isSet bool
}

func (v NullableApiServerStatusV2) Get() *ApiServerStatusV2 {
	return v.value
}

func (v *NullableApiServerStatusV2) Set(val *ApiServerStatusV2) {
	v.value = val
	v.isSet = true
}

func (v NullableApiServerStatusV2) IsSet() bool {
	return v.isSet
}

func (v *NullableApiServerStatusV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableApiServerStatusV2(val *ApiServerStatusV2) *NullableApiServerStatusV2 {
	return &NullableApiServerStatusV2{value: val, isSet: true}
}

func (v NullableApiServerStatusV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableApiServerStatusV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
