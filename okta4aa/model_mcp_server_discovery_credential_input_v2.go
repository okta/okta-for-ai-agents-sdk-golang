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

// MCPServerDiscoveryCredentialInputV2 - Credential context for a discovery run. Discriminated by `authType`.
type MCPServerDiscoveryCredentialInputV2 struct {
	MCPServerDiscoveryCredentialClientAuthInputV2        *MCPServerDiscoveryCredentialClientAuthInputV2
	MCPServerDiscoveryCredentialIdentityAssertionInputV2 *MCPServerDiscoveryCredentialIdentityAssertionInputV2
}

// MCPServerDiscoveryCredentialClientAuthInputV2AsMCPServerDiscoveryCredentialInputV2 is a convenience function that returns MCPServerDiscoveryCredentialClientAuthInputV2 wrapped in MCPServerDiscoveryCredentialInputV2
func MCPServerDiscoveryCredentialClientAuthInputV2AsMCPServerDiscoveryCredentialInputV2(v *MCPServerDiscoveryCredentialClientAuthInputV2) MCPServerDiscoveryCredentialInputV2 {
	return MCPServerDiscoveryCredentialInputV2{
		MCPServerDiscoveryCredentialClientAuthInputV2: v,
	}
}

// MCPServerDiscoveryCredentialIdentityAssertionInputV2AsMCPServerDiscoveryCredentialInputV2 is a convenience function that returns MCPServerDiscoveryCredentialIdentityAssertionInputV2 wrapped in MCPServerDiscoveryCredentialInputV2
func MCPServerDiscoveryCredentialIdentityAssertionInputV2AsMCPServerDiscoveryCredentialInputV2(v *MCPServerDiscoveryCredentialIdentityAssertionInputV2) MCPServerDiscoveryCredentialInputV2 {
	return MCPServerDiscoveryCredentialInputV2{
		MCPServerDiscoveryCredentialIdentityAssertionInputV2: v,
	}
}

// Unmarshal JSON data into one of the pointers in the struct
func (dst *MCPServerDiscoveryCredentialInputV2) UnmarshalJSON(data []byte) error {
	var err error
	// use discriminator value to speed up the lookup
	var jsonDict map[string]interface{}
	err = newStrictDecoder(data).Decode(&jsonDict)
	if err != nil {
		return fmt.Errorf("failed to unmarshal JSON into map for the discriminator lookup")
	}

	// Get discriminator value, treating nil/missing as empty string for comparison
	discriminatorValue, _ := jsonDict["authType"].(string)

	// check if the discriminator value is 'BROKERED_CONSENT'
	if discriminatorValue == "BROKERED_CONSENT" {
		// try to unmarshal JSON data into MCPServerDiscoveryCredentialClientAuthInputV2
		err = json.Unmarshal(data, &dst.MCPServerDiscoveryCredentialClientAuthInputV2)
		if err == nil {
			return nil // data stored in dst.MCPServerDiscoveryCredentialClientAuthInputV2, return on the first match
		} else {
			dst.MCPServerDiscoveryCredentialClientAuthInputV2 = nil
			return fmt.Errorf("failed to unmarshal MCPServerDiscoveryCredentialInputV2 as MCPServerDiscoveryCredentialClientAuthInputV2: %s", err.Error())
		}
	}

	// check if the discriminator value is 'IDENTITY_ASSERTION'
	if discriminatorValue == "IDENTITY_ASSERTION" {
		// try to unmarshal JSON data into MCPServerDiscoveryCredentialIdentityAssertionInputV2
		err = json.Unmarshal(data, &dst.MCPServerDiscoveryCredentialIdentityAssertionInputV2)
		if err == nil {
			return nil // data stored in dst.MCPServerDiscoveryCredentialIdentityAssertionInputV2, return on the first match
		} else {
			dst.MCPServerDiscoveryCredentialIdentityAssertionInputV2 = nil
			return fmt.Errorf("failed to unmarshal MCPServerDiscoveryCredentialInputV2 as MCPServerDiscoveryCredentialIdentityAssertionInputV2: %s", err.Error())
		}
	}

	// If discriminator value is empty/missing, default to the last mapped model (typically the most common type)
	if discriminatorValue == "" {
		err = json.Unmarshal(data, &dst.MCPServerDiscoveryCredentialIdentityAssertionInputV2)
		if err == nil {
			return nil
		}
		dst.MCPServerDiscoveryCredentialIdentityAssertionInputV2 = nil
	}

	// No match found or unmarshal failed - return nil to allow partial unmarshalling
	return nil
}

// Marshal data from the first non-nil pointers in the struct to JSON
func (src MCPServerDiscoveryCredentialInputV2) MarshalJSON() ([]byte, error) {
	if src.MCPServerDiscoveryCredentialClientAuthInputV2 != nil {
		return json.Marshal(&src.MCPServerDiscoveryCredentialClientAuthInputV2)
	}

	if src.MCPServerDiscoveryCredentialIdentityAssertionInputV2 != nil {
		return json.Marshal(&src.MCPServerDiscoveryCredentialIdentityAssertionInputV2)
	}

	return nil, nil // no data in oneOf schemas
}

// Get the actual instance
func (obj *MCPServerDiscoveryCredentialInputV2) GetActualInstance() interface{} {
	if obj == nil {
		return nil
	}
	if obj.MCPServerDiscoveryCredentialClientAuthInputV2 != nil {
		return obj.MCPServerDiscoveryCredentialClientAuthInputV2
	}

	if obj.MCPServerDiscoveryCredentialIdentityAssertionInputV2 != nil {
		return obj.MCPServerDiscoveryCredentialIdentityAssertionInputV2
	}

	// all schemas are nil
	return nil
}

// Get the actual instance value
func (obj MCPServerDiscoveryCredentialInputV2) GetActualInstanceValue() interface{} {
	if obj.MCPServerDiscoveryCredentialClientAuthInputV2 != nil {
		return *obj.MCPServerDiscoveryCredentialClientAuthInputV2
	}

	if obj.MCPServerDiscoveryCredentialIdentityAssertionInputV2 != nil {
		return *obj.MCPServerDiscoveryCredentialIdentityAssertionInputV2
	}

	// all schemas are nil
	return nil
}

type NullableMCPServerDiscoveryCredentialInputV2 struct {
	value *MCPServerDiscoveryCredentialInputV2
	isSet bool
}

func (v NullableMCPServerDiscoveryCredentialInputV2) Get() *MCPServerDiscoveryCredentialInputV2 {
	return v.value
}

func (v *NullableMCPServerDiscoveryCredentialInputV2) Set(val *MCPServerDiscoveryCredentialInputV2) {
	v.value = val
	v.isSet = true
}

func (v NullableMCPServerDiscoveryCredentialInputV2) IsSet() bool {
	return v.isSet
}

func (v *NullableMCPServerDiscoveryCredentialInputV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableMCPServerDiscoveryCredentialInputV2(val *MCPServerDiscoveryCredentialInputV2) *NullableMCPServerDiscoveryCredentialInputV2 {
	return &NullableMCPServerDiscoveryCredentialInputV2{value: val, isSet: true}
}

func (v NullableMCPServerDiscoveryCredentialInputV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableMCPServerDiscoveryCredentialInputV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
