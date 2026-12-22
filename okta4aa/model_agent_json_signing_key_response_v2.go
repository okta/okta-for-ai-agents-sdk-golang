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

// AgentJsonSigningKeyResponseV2 - struct for AgentJsonSigningKeyResponseV2
type AgentJsonSigningKeyResponseV2 struct {
	AgentJsonWebKeyECResponseV2  *AgentJsonWebKeyECResponseV2
	AgentJsonWebKeyRsaResponseV2 *AgentJsonWebKeyRsaResponseV2
}

// AgentJsonWebKeyECResponseV2AsAgentJsonSigningKeyResponseV2 is a convenience function that returns AgentJsonWebKeyECResponseV2 wrapped in AgentJsonSigningKeyResponseV2
func AgentJsonWebKeyECResponseV2AsAgentJsonSigningKeyResponseV2(v *AgentJsonWebKeyECResponseV2) AgentJsonSigningKeyResponseV2 {
	return AgentJsonSigningKeyResponseV2{
		AgentJsonWebKeyECResponseV2: v,
	}
}

// AgentJsonWebKeyRsaResponseV2AsAgentJsonSigningKeyResponseV2 is a convenience function that returns AgentJsonWebKeyRsaResponseV2 wrapped in AgentJsonSigningKeyResponseV2
func AgentJsonWebKeyRsaResponseV2AsAgentJsonSigningKeyResponseV2(v *AgentJsonWebKeyRsaResponseV2) AgentJsonSigningKeyResponseV2 {
	return AgentJsonSigningKeyResponseV2{
		AgentJsonWebKeyRsaResponseV2: v,
	}
}

// Unmarshal JSON data into one of the pointers in the struct
func (dst *AgentJsonSigningKeyResponseV2) UnmarshalJSON(data []byte) error {
	var err error
	// use discriminator value to speed up the lookup
	var jsonDict map[string]interface{}
	err = newStrictDecoder(data).Decode(&jsonDict)
	if err != nil {
		return fmt.Errorf("failed to unmarshal JSON into map for the discriminator lookup")
	}

	// Get discriminator value, treating nil/missing as empty string for comparison
	discriminatorValue, _ := jsonDict["kty"].(string)

	// check if the discriminator value is 'EC'
	if discriminatorValue == "EC" {
		// try to unmarshal JSON data into AgentJsonWebKeyECResponseV2
		err = json.Unmarshal(data, &dst.AgentJsonWebKeyECResponseV2)
		if err == nil {
			return nil // data stored in dst.AgentJsonWebKeyECResponseV2, return on the first match
		} else {
			dst.AgentJsonWebKeyECResponseV2 = nil
			return fmt.Errorf("failed to unmarshal AgentJsonSigningKeyResponseV2 as AgentJsonWebKeyECResponseV2: %s", err.Error())
		}
	}

	// check if the discriminator value is 'RSA'
	if discriminatorValue == "RSA" {
		// try to unmarshal JSON data into AgentJsonWebKeyRsaResponseV2
		err = json.Unmarshal(data, &dst.AgentJsonWebKeyRsaResponseV2)
		if err == nil {
			return nil // data stored in dst.AgentJsonWebKeyRsaResponseV2, return on the first match
		} else {
			dst.AgentJsonWebKeyRsaResponseV2 = nil
			return fmt.Errorf("failed to unmarshal AgentJsonSigningKeyResponseV2 as AgentJsonWebKeyRsaResponseV2: %s", err.Error())
		}
	}

	// If discriminator value is empty/missing, default to the last mapped model (typically the most common type)
	if discriminatorValue == "" {
		err = json.Unmarshal(data, &dst.AgentJsonWebKeyRsaResponseV2)
		if err == nil {
			return nil
		}
		dst.AgentJsonWebKeyRsaResponseV2 = nil
	}

	// No match found or unmarshal failed - return nil to allow partial unmarshalling
	return nil
}

// Marshal data from the first non-nil pointers in the struct to JSON
func (src AgentJsonSigningKeyResponseV2) MarshalJSON() ([]byte, error) {
	if src.AgentJsonWebKeyECResponseV2 != nil {
		return json.Marshal(&src.AgentJsonWebKeyECResponseV2)
	}

	if src.AgentJsonWebKeyRsaResponseV2 != nil {
		return json.Marshal(&src.AgentJsonWebKeyRsaResponseV2)
	}

	return nil, nil // no data in oneOf schemas
}

// Get the actual instance
func (obj *AgentJsonSigningKeyResponseV2) GetActualInstance() interface{} {
	if obj == nil {
		return nil
	}
	if obj.AgentJsonWebKeyECResponseV2 != nil {
		return obj.AgentJsonWebKeyECResponseV2
	}

	if obj.AgentJsonWebKeyRsaResponseV2 != nil {
		return obj.AgentJsonWebKeyRsaResponseV2
	}

	// all schemas are nil
	return nil
}

// Get the actual instance value
func (obj AgentJsonSigningKeyResponseV2) GetActualInstanceValue() interface{} {
	if obj.AgentJsonWebKeyECResponseV2 != nil {
		return *obj.AgentJsonWebKeyECResponseV2
	}

	if obj.AgentJsonWebKeyRsaResponseV2 != nil {
		return *obj.AgentJsonWebKeyRsaResponseV2
	}

	// all schemas are nil
	return nil
}

type NullableAgentJsonSigningKeyResponseV2 struct {
	value *AgentJsonSigningKeyResponseV2
	isSet bool
}

func (v NullableAgentJsonSigningKeyResponseV2) Get() *AgentJsonSigningKeyResponseV2 {
	return v.value
}

func (v *NullableAgentJsonSigningKeyResponseV2) Set(val *AgentJsonSigningKeyResponseV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAgentJsonSigningKeyResponseV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAgentJsonSigningKeyResponseV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAgentJsonSigningKeyResponseV2(val *AgentJsonSigningKeyResponseV2) *NullableAgentJsonSigningKeyResponseV2 {
	return &NullableAgentJsonSigningKeyResponseV2{value: val, isSet: true}
}

func (v NullableAgentJsonSigningKeyResponseV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAgentJsonSigningKeyResponseV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
