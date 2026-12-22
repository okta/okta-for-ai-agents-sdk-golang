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

// AgentJsonSigningKeyRequestV2 - A JSON Web Key (JWK) to add to the AI agent's JWK Set (JWKS). Supports RSA and EC key types, distinguished by the `kty` property.
type AgentJsonSigningKeyRequestV2 struct {
	AgentJsonWebKeyECRequestV2  *AgentJsonWebKeyECRequestV2
	AgentJsonWebKeyRsaRequestV2 *AgentJsonWebKeyRsaRequestV2
}

// AgentJsonWebKeyECRequestV2AsAgentJsonSigningKeyRequestV2 is a convenience function that returns AgentJsonWebKeyECRequestV2 wrapped in AgentJsonSigningKeyRequestV2
func AgentJsonWebKeyECRequestV2AsAgentJsonSigningKeyRequestV2(v *AgentJsonWebKeyECRequestV2) AgentJsonSigningKeyRequestV2 {
	return AgentJsonSigningKeyRequestV2{
		AgentJsonWebKeyECRequestV2: v,
	}
}

// AgentJsonWebKeyRsaRequestV2AsAgentJsonSigningKeyRequestV2 is a convenience function that returns AgentJsonWebKeyRsaRequestV2 wrapped in AgentJsonSigningKeyRequestV2
func AgentJsonWebKeyRsaRequestV2AsAgentJsonSigningKeyRequestV2(v *AgentJsonWebKeyRsaRequestV2) AgentJsonSigningKeyRequestV2 {
	return AgentJsonSigningKeyRequestV2{
		AgentJsonWebKeyRsaRequestV2: v,
	}
}

// Unmarshal JSON data into one of the pointers in the struct
func (dst *AgentJsonSigningKeyRequestV2) UnmarshalJSON(data []byte) error {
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
		// try to unmarshal JSON data into AgentJsonWebKeyECRequestV2
		err = json.Unmarshal(data, &dst.AgentJsonWebKeyECRequestV2)
		if err == nil {
			return nil // data stored in dst.AgentJsonWebKeyECRequestV2, return on the first match
		} else {
			dst.AgentJsonWebKeyECRequestV2 = nil
			return fmt.Errorf("failed to unmarshal AgentJsonSigningKeyRequestV2 as AgentJsonWebKeyECRequestV2: %s", err.Error())
		}
	}

	// check if the discriminator value is 'RSA'
	if discriminatorValue == "RSA" {
		// try to unmarshal JSON data into AgentJsonWebKeyRsaRequestV2
		err = json.Unmarshal(data, &dst.AgentJsonWebKeyRsaRequestV2)
		if err == nil {
			return nil // data stored in dst.AgentJsonWebKeyRsaRequestV2, return on the first match
		} else {
			dst.AgentJsonWebKeyRsaRequestV2 = nil
			return fmt.Errorf("failed to unmarshal AgentJsonSigningKeyRequestV2 as AgentJsonWebKeyRsaRequestV2: %s", err.Error())
		}
	}

	// If discriminator value is empty/missing, default to the last mapped model (typically the most common type)
	if discriminatorValue == "" {
		err = json.Unmarshal(data, &dst.AgentJsonWebKeyRsaRequestV2)
		if err == nil {
			return nil
		}
		dst.AgentJsonWebKeyRsaRequestV2 = nil
	}

	// No match found or unmarshal failed - return nil to allow partial unmarshalling
	return nil
}

// Marshal data from the first non-nil pointers in the struct to JSON
func (src AgentJsonSigningKeyRequestV2) MarshalJSON() ([]byte, error) {
	if src.AgentJsonWebKeyECRequestV2 != nil {
		return json.Marshal(&src.AgentJsonWebKeyECRequestV2)
	}

	if src.AgentJsonWebKeyRsaRequestV2 != nil {
		return json.Marshal(&src.AgentJsonWebKeyRsaRequestV2)
	}

	return nil, nil // no data in oneOf schemas
}

// Get the actual instance
func (obj *AgentJsonSigningKeyRequestV2) GetActualInstance() interface{} {
	if obj == nil {
		return nil
	}
	if obj.AgentJsonWebKeyECRequestV2 != nil {
		return obj.AgentJsonWebKeyECRequestV2
	}

	if obj.AgentJsonWebKeyRsaRequestV2 != nil {
		return obj.AgentJsonWebKeyRsaRequestV2
	}

	// all schemas are nil
	return nil
}

// Get the actual instance value
func (obj AgentJsonSigningKeyRequestV2) GetActualInstanceValue() interface{} {
	if obj.AgentJsonWebKeyECRequestV2 != nil {
		return *obj.AgentJsonWebKeyECRequestV2
	}

	if obj.AgentJsonWebKeyRsaRequestV2 != nil {
		return *obj.AgentJsonWebKeyRsaRequestV2
	}

	// all schemas are nil
	return nil
}

type NullableAgentJsonSigningKeyRequestV2 struct {
	value *AgentJsonSigningKeyRequestV2
	isSet bool
}

func (v NullableAgentJsonSigningKeyRequestV2) Get() *AgentJsonSigningKeyRequestV2 {
	return v.value
}

func (v *NullableAgentJsonSigningKeyRequestV2) Set(val *AgentJsonSigningKeyRequestV2) {
	v.value = val
	v.isSet = true
}

func (v NullableAgentJsonSigningKeyRequestV2) IsSet() bool {
	return v.isSet
}

func (v *NullableAgentJsonSigningKeyRequestV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableAgentJsonSigningKeyRequestV2(val *AgentJsonSigningKeyRequestV2) *NullableAgentJsonSigningKeyRequestV2 {
	return &NullableAgentJsonSigningKeyRequestV2{value: val, isSet: true}
}

func (v NullableAgentJsonSigningKeyRequestV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableAgentJsonSigningKeyRequestV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
