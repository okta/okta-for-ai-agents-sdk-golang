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

// ResourceConnectionResourceV2 - The target resource of the connection, identified by its ORN. Okta resolves any owning app instance and returns it in the response. Omitted for a custom authorization server connection, which has no distinct resource server.
type ResourceConnectionResourceV2 struct {
	ResourceConnectionA2aServerResourceV2      *ResourceConnectionA2aServerResourceV2
	ResourceConnectionApiServerResourceV2      *ResourceConnectionApiServerResourceV2
	ResourceConnectionMcpServerResourceV2      *ResourceConnectionMcpServerResourceV2
	ResourceConnectionServiceAccountResourceV2 *ResourceConnectionServiceAccountResourceV2
	ResourceConnectionVaultSecretResourceV2    *ResourceConnectionVaultSecretResourceV2
}

// ResourceConnectionA2aServerResourceV2AsResourceConnectionResourceV2 is a convenience function that returns ResourceConnectionA2aServerResourceV2 wrapped in ResourceConnectionResourceV2
func ResourceConnectionA2aServerResourceV2AsResourceConnectionResourceV2(v *ResourceConnectionA2aServerResourceV2) ResourceConnectionResourceV2 {
	return ResourceConnectionResourceV2{
		ResourceConnectionA2aServerResourceV2: v,
	}
}

// ResourceConnectionApiServerResourceV2AsResourceConnectionResourceV2 is a convenience function that returns ResourceConnectionApiServerResourceV2 wrapped in ResourceConnectionResourceV2
func ResourceConnectionApiServerResourceV2AsResourceConnectionResourceV2(v *ResourceConnectionApiServerResourceV2) ResourceConnectionResourceV2 {
	return ResourceConnectionResourceV2{
		ResourceConnectionApiServerResourceV2: v,
	}
}

// ResourceConnectionMcpServerResourceV2AsResourceConnectionResourceV2 is a convenience function that returns ResourceConnectionMcpServerResourceV2 wrapped in ResourceConnectionResourceV2
func ResourceConnectionMcpServerResourceV2AsResourceConnectionResourceV2(v *ResourceConnectionMcpServerResourceV2) ResourceConnectionResourceV2 {
	return ResourceConnectionResourceV2{
		ResourceConnectionMcpServerResourceV2: v,
	}
}

// ResourceConnectionServiceAccountResourceV2AsResourceConnectionResourceV2 is a convenience function that returns ResourceConnectionServiceAccountResourceV2 wrapped in ResourceConnectionResourceV2
func ResourceConnectionServiceAccountResourceV2AsResourceConnectionResourceV2(v *ResourceConnectionServiceAccountResourceV2) ResourceConnectionResourceV2 {
	return ResourceConnectionResourceV2{
		ResourceConnectionServiceAccountResourceV2: v,
	}
}

// ResourceConnectionVaultSecretResourceV2AsResourceConnectionResourceV2 is a convenience function that returns ResourceConnectionVaultSecretResourceV2 wrapped in ResourceConnectionResourceV2
func ResourceConnectionVaultSecretResourceV2AsResourceConnectionResourceV2(v *ResourceConnectionVaultSecretResourceV2) ResourceConnectionResourceV2 {
	return ResourceConnectionResourceV2{
		ResourceConnectionVaultSecretResourceV2: v,
	}
}

// Unmarshal JSON data into one of the pointers in the struct
func (dst *ResourceConnectionResourceV2) UnmarshalJSON(data []byte) error {
	var err error
	// use discriminator value to speed up the lookup
	var jsonDict map[string]interface{}
	err = newStrictDecoder(data).Decode(&jsonDict)
	if err != nil {
		return fmt.Errorf("failed to unmarshal JSON into map for the discriminator lookup")
	}

	// Get discriminator value, treating nil/missing as empty string for comparison
	discriminatorValue, _ := jsonDict["resourceType"].(string)

	// check if the discriminator value is 'A2A_SERVER'
	if discriminatorValue == "A2A_SERVER" {
		// try to unmarshal JSON data into ResourceConnectionA2aServerResourceV2
		err = json.Unmarshal(data, &dst.ResourceConnectionA2aServerResourceV2)
		if err == nil {
			return nil // data stored in dst.ResourceConnectionA2aServerResourceV2, return on the first match
		} else {
			dst.ResourceConnectionA2aServerResourceV2 = nil
			return fmt.Errorf("failed to unmarshal ResourceConnectionResourceV2 as ResourceConnectionA2aServerResourceV2: %s", err.Error())
		}
	}

	// check if the discriminator value is 'API_SERVER'
	if discriminatorValue == "API_SERVER" {
		// try to unmarshal JSON data into ResourceConnectionApiServerResourceV2
		err = json.Unmarshal(data, &dst.ResourceConnectionApiServerResourceV2)
		if err == nil {
			return nil // data stored in dst.ResourceConnectionApiServerResourceV2, return on the first match
		} else {
			dst.ResourceConnectionApiServerResourceV2 = nil
			return fmt.Errorf("failed to unmarshal ResourceConnectionResourceV2 as ResourceConnectionApiServerResourceV2: %s", err.Error())
		}
	}

	// check if the discriminator value is 'MCP_SERVER'
	if discriminatorValue == "MCP_SERVER" {
		// try to unmarshal JSON data into ResourceConnectionMcpServerResourceV2
		err = json.Unmarshal(data, &dst.ResourceConnectionMcpServerResourceV2)
		if err == nil {
			return nil // data stored in dst.ResourceConnectionMcpServerResourceV2, return on the first match
		} else {
			dst.ResourceConnectionMcpServerResourceV2 = nil
			return fmt.Errorf("failed to unmarshal ResourceConnectionResourceV2 as ResourceConnectionMcpServerResourceV2: %s", err.Error())
		}
	}

	// check if the discriminator value is 'SERVICE_ACCOUNT'
	if discriminatorValue == "SERVICE_ACCOUNT" {
		// try to unmarshal JSON data into ResourceConnectionServiceAccountResourceV2
		err = json.Unmarshal(data, &dst.ResourceConnectionServiceAccountResourceV2)
		if err == nil {
			return nil // data stored in dst.ResourceConnectionServiceAccountResourceV2, return on the first match
		} else {
			dst.ResourceConnectionServiceAccountResourceV2 = nil
			return fmt.Errorf("failed to unmarshal ResourceConnectionResourceV2 as ResourceConnectionServiceAccountResourceV2: %s", err.Error())
		}
	}

	// check if the discriminator value is 'VAULT_SECRET'
	if discriminatorValue == "VAULT_SECRET" {
		// try to unmarshal JSON data into ResourceConnectionVaultSecretResourceV2
		err = json.Unmarshal(data, &dst.ResourceConnectionVaultSecretResourceV2)
		if err == nil {
			return nil // data stored in dst.ResourceConnectionVaultSecretResourceV2, return on the first match
		} else {
			dst.ResourceConnectionVaultSecretResourceV2 = nil
			return fmt.Errorf("failed to unmarshal ResourceConnectionResourceV2 as ResourceConnectionVaultSecretResourceV2: %s", err.Error())
		}
	}

	// If discriminator value is empty/missing, default to the last mapped model (typically the most common type)
	if discriminatorValue == "" {
		err = json.Unmarshal(data, &dst.ResourceConnectionVaultSecretResourceV2)
		if err == nil {
			return nil
		}
		dst.ResourceConnectionVaultSecretResourceV2 = nil
	}

	// No match found or unmarshal failed - return nil to allow partial unmarshalling
	return nil
}

// Marshal data from the first non-nil pointers in the struct to JSON
func (src ResourceConnectionResourceV2) MarshalJSON() ([]byte, error) {
	if src.ResourceConnectionA2aServerResourceV2 != nil {
		return json.Marshal(&src.ResourceConnectionA2aServerResourceV2)
	}

	if src.ResourceConnectionApiServerResourceV2 != nil {
		return json.Marshal(&src.ResourceConnectionApiServerResourceV2)
	}

	if src.ResourceConnectionMcpServerResourceV2 != nil {
		return json.Marshal(&src.ResourceConnectionMcpServerResourceV2)
	}

	if src.ResourceConnectionServiceAccountResourceV2 != nil {
		return json.Marshal(&src.ResourceConnectionServiceAccountResourceV2)
	}

	if src.ResourceConnectionVaultSecretResourceV2 != nil {
		return json.Marshal(&src.ResourceConnectionVaultSecretResourceV2)
	}

	return nil, nil // no data in oneOf schemas
}

// Get the actual instance
func (obj *ResourceConnectionResourceV2) GetActualInstance() interface{} {
	if obj == nil {
		return nil
	}
	if obj.ResourceConnectionA2aServerResourceV2 != nil {
		return obj.ResourceConnectionA2aServerResourceV2
	}

	if obj.ResourceConnectionApiServerResourceV2 != nil {
		return obj.ResourceConnectionApiServerResourceV2
	}

	if obj.ResourceConnectionMcpServerResourceV2 != nil {
		return obj.ResourceConnectionMcpServerResourceV2
	}

	if obj.ResourceConnectionServiceAccountResourceV2 != nil {
		return obj.ResourceConnectionServiceAccountResourceV2
	}

	if obj.ResourceConnectionVaultSecretResourceV2 != nil {
		return obj.ResourceConnectionVaultSecretResourceV2
	}

	// all schemas are nil
	return nil
}

// Get the actual instance value
func (obj ResourceConnectionResourceV2) GetActualInstanceValue() interface{} {
	if obj.ResourceConnectionA2aServerResourceV2 != nil {
		return *obj.ResourceConnectionA2aServerResourceV2
	}

	if obj.ResourceConnectionApiServerResourceV2 != nil {
		return *obj.ResourceConnectionApiServerResourceV2
	}

	if obj.ResourceConnectionMcpServerResourceV2 != nil {
		return *obj.ResourceConnectionMcpServerResourceV2
	}

	if obj.ResourceConnectionServiceAccountResourceV2 != nil {
		return *obj.ResourceConnectionServiceAccountResourceV2
	}

	if obj.ResourceConnectionVaultSecretResourceV2 != nil {
		return *obj.ResourceConnectionVaultSecretResourceV2
	}

	// all schemas are nil
	return nil
}

type NullableResourceConnectionResourceV2 struct {
	value *ResourceConnectionResourceV2
	isSet bool
}

func (v NullableResourceConnectionResourceV2) Get() *ResourceConnectionResourceV2 {
	return v.value
}

func (v *NullableResourceConnectionResourceV2) Set(val *ResourceConnectionResourceV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceConnectionResourceV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceConnectionResourceV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceConnectionResourceV2(val *ResourceConnectionResourceV2) *NullableResourceConnectionResourceV2 {
	return &NullableResourceConnectionResourceV2{value: val, isSet: true}
}

func (v NullableResourceConnectionResourceV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceConnectionResourceV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
