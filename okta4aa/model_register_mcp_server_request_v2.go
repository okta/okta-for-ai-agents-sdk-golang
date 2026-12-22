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

// RegisterMCPServerRequestV2 - Request to register a third-party Model Context Protocol (MCP) server
type RegisterMCPServerRequestV2 struct {
	CreateMCPServerRequestV2    *CreateMCPServerRequestV2
	CreateOINMCPServerRequestV2 *CreateOINMCPServerRequestV2
}

// CreateMCPServerRequestV2AsRegisterMCPServerRequestV2 is a convenience function that returns CreateMCPServerRequestV2 wrapped in RegisterMCPServerRequestV2
func CreateMCPServerRequestV2AsRegisterMCPServerRequestV2(v *CreateMCPServerRequestV2) RegisterMCPServerRequestV2 {
	return RegisterMCPServerRequestV2{
		CreateMCPServerRequestV2: v,
	}
}

// CreateOINMCPServerRequestV2AsRegisterMCPServerRequestV2 is a convenience function that returns CreateOINMCPServerRequestV2 wrapped in RegisterMCPServerRequestV2
func CreateOINMCPServerRequestV2AsRegisterMCPServerRequestV2(v *CreateOINMCPServerRequestV2) RegisterMCPServerRequestV2 {
	return RegisterMCPServerRequestV2{
		CreateOINMCPServerRequestV2: v,
	}
}

// Unmarshal JSON data into one of the pointers in the struct
func (dst *RegisterMCPServerRequestV2) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into CreateMCPServerRequestV2
	err = json.Unmarshal(data, &dst.CreateMCPServerRequestV2)
	if err == nil {
		jsonCreateMCPServerRequestV2, _ := json.Marshal(dst.CreateMCPServerRequestV2)
		if string(jsonCreateMCPServerRequestV2) == "{}" { // empty struct
			dst.CreateMCPServerRequestV2 = nil
		} else {
			match++
		}
	} else {
		dst.CreateMCPServerRequestV2 = nil
	}

	// try to unmarshal data into CreateOINMCPServerRequestV2
	err = json.Unmarshal(data, &dst.CreateOINMCPServerRequestV2)
	if err == nil {
		jsonCreateOINMCPServerRequestV2, _ := json.Marshal(dst.CreateOINMCPServerRequestV2)
		if string(jsonCreateOINMCPServerRequestV2) == "{}" { // empty struct
			dst.CreateOINMCPServerRequestV2 = nil
		} else {
			match++
		}
	} else {
		dst.CreateOINMCPServerRequestV2 = nil
	}

	if match > 1 { // more than 1 match
		// reset to nil
		dst.CreateMCPServerRequestV2 = nil
		dst.CreateOINMCPServerRequestV2 = nil

		return fmt.Errorf("data matches more than one schema in oneOf(RegisterMCPServerRequestV2)")
	} else if match == 1 {
		return nil // exactly one match
	} else { // no match
		return fmt.Errorf("data failed to match schemas in oneOf(RegisterMCPServerRequestV2)")
	}
}

// Marshal data from the first non-nil pointers in the struct to JSON
func (src RegisterMCPServerRequestV2) MarshalJSON() ([]byte, error) {
	if src.CreateMCPServerRequestV2 != nil {
		return json.Marshal(&src.CreateMCPServerRequestV2)
	}

	if src.CreateOINMCPServerRequestV2 != nil {
		return json.Marshal(&src.CreateOINMCPServerRequestV2)
	}

	return nil, nil // no data in oneOf schemas
}

// Get the actual instance
func (obj *RegisterMCPServerRequestV2) GetActualInstance() interface{} {
	if obj == nil {
		return nil
	}
	if obj.CreateMCPServerRequestV2 != nil {
		return obj.CreateMCPServerRequestV2
	}

	if obj.CreateOINMCPServerRequestV2 != nil {
		return obj.CreateOINMCPServerRequestV2
	}

	// all schemas are nil
	return nil
}

// Get the actual instance value
func (obj RegisterMCPServerRequestV2) GetActualInstanceValue() interface{} {
	if obj.CreateMCPServerRequestV2 != nil {
		return *obj.CreateMCPServerRequestV2
	}

	if obj.CreateOINMCPServerRequestV2 != nil {
		return *obj.CreateOINMCPServerRequestV2
	}

	// all schemas are nil
	return nil
}

type NullableRegisterMCPServerRequestV2 struct {
	value *RegisterMCPServerRequestV2
	isSet bool
}

func (v NullableRegisterMCPServerRequestV2) Get() *RegisterMCPServerRequestV2 {
	return v.value
}

func (v *NullableRegisterMCPServerRequestV2) Set(val *RegisterMCPServerRequestV2) {
	v.value = val
	v.isSet = true
}

func (v NullableRegisterMCPServerRequestV2) IsSet() bool {
	return v.isSet
}

func (v *NullableRegisterMCPServerRequestV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableRegisterMCPServerRequestV2(val *RegisterMCPServerRequestV2) *NullableRegisterMCPServerRequestV2 {
	return &NullableRegisterMCPServerRequestV2{value: val, isSet: true}
}

func (v NullableRegisterMCPServerRequestV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableRegisterMCPServerRequestV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
