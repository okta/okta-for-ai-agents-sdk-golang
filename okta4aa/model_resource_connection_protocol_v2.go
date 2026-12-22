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

// ResourceConnectionProtocolV2 - How the actor obtains the credential that it presents to the resource
type ResourceConnectionProtocolV2 struct {
	ResourceConnectionIdentityAssertionProtocolV2 *ResourceConnectionIdentityAssertionProtocolV2
	ResourceConnectionStsProtocolV2               *ResourceConnectionStsProtocolV2
}

// ResourceConnectionIdentityAssertionProtocolV2AsResourceConnectionProtocolV2 is a convenience function that returns ResourceConnectionIdentityAssertionProtocolV2 wrapped in ResourceConnectionProtocolV2
func ResourceConnectionIdentityAssertionProtocolV2AsResourceConnectionProtocolV2(v *ResourceConnectionIdentityAssertionProtocolV2) ResourceConnectionProtocolV2 {
	return ResourceConnectionProtocolV2{
		ResourceConnectionIdentityAssertionProtocolV2: v,
	}
}

// ResourceConnectionStsProtocolV2AsResourceConnectionProtocolV2 is a convenience function that returns ResourceConnectionStsProtocolV2 wrapped in ResourceConnectionProtocolV2
func ResourceConnectionStsProtocolV2AsResourceConnectionProtocolV2(v *ResourceConnectionStsProtocolV2) ResourceConnectionProtocolV2 {
	return ResourceConnectionProtocolV2{
		ResourceConnectionStsProtocolV2: v,
	}
}

// Unmarshal JSON data into one of the pointers in the struct
func (dst *ResourceConnectionProtocolV2) UnmarshalJSON(data []byte) error {
	var err error
	// use discriminator value to speed up the lookup
	var jsonDict map[string]interface{}
	err = newStrictDecoder(data).Decode(&jsonDict)
	if err != nil {
		return fmt.Errorf("failed to unmarshal JSON into map for the discriminator lookup")
	}

	// Get discriminator value, treating nil/missing as empty string for comparison
	discriminatorValue, _ := jsonDict["protocolType"].(string)

	// check if the discriminator value is 'IDENTITY_ASSERTION'
	if discriminatorValue == "IDENTITY_ASSERTION" {
		// try to unmarshal JSON data into ResourceConnectionIdentityAssertionProtocolV2
		err = json.Unmarshal(data, &dst.ResourceConnectionIdentityAssertionProtocolV2)
		if err == nil {
			return nil // data stored in dst.ResourceConnectionIdentityAssertionProtocolV2, return on the first match
		} else {
			dst.ResourceConnectionIdentityAssertionProtocolV2 = nil
			return fmt.Errorf("failed to unmarshal ResourceConnectionProtocolV2 as ResourceConnectionIdentityAssertionProtocolV2: %s", err.Error())
		}
	}

	// check if the discriminator value is 'STS'
	if discriminatorValue == "STS" {
		// try to unmarshal JSON data into ResourceConnectionStsProtocolV2
		err = json.Unmarshal(data, &dst.ResourceConnectionStsProtocolV2)
		if err == nil {
			return nil // data stored in dst.ResourceConnectionStsProtocolV2, return on the first match
		} else {
			dst.ResourceConnectionStsProtocolV2 = nil
			return fmt.Errorf("failed to unmarshal ResourceConnectionProtocolV2 as ResourceConnectionStsProtocolV2: %s", err.Error())
		}
	}

	// If discriminator value is empty/missing, default to the last mapped model (typically the most common type)
	if discriminatorValue == "" {
		err = json.Unmarshal(data, &dst.ResourceConnectionStsProtocolV2)
		if err == nil {
			return nil
		}
		dst.ResourceConnectionStsProtocolV2 = nil
	}

	// No match found or unmarshal failed - return nil to allow partial unmarshalling
	return nil
}

// Marshal data from the first non-nil pointers in the struct to JSON
func (src ResourceConnectionProtocolV2) MarshalJSON() ([]byte, error) {
	if src.ResourceConnectionIdentityAssertionProtocolV2 != nil {
		return json.Marshal(&src.ResourceConnectionIdentityAssertionProtocolV2)
	}

	if src.ResourceConnectionStsProtocolV2 != nil {
		return json.Marshal(&src.ResourceConnectionStsProtocolV2)
	}

	return nil, nil // no data in oneOf schemas
}

// Get the actual instance
func (obj *ResourceConnectionProtocolV2) GetActualInstance() interface{} {
	if obj == nil {
		return nil
	}
	if obj.ResourceConnectionIdentityAssertionProtocolV2 != nil {
		return obj.ResourceConnectionIdentityAssertionProtocolV2
	}

	if obj.ResourceConnectionStsProtocolV2 != nil {
		return obj.ResourceConnectionStsProtocolV2
	}

	// all schemas are nil
	return nil
}

// Get the actual instance value
func (obj ResourceConnectionProtocolV2) GetActualInstanceValue() interface{} {
	if obj.ResourceConnectionIdentityAssertionProtocolV2 != nil {
		return *obj.ResourceConnectionIdentityAssertionProtocolV2
	}

	if obj.ResourceConnectionStsProtocolV2 != nil {
		return *obj.ResourceConnectionStsProtocolV2
	}

	// all schemas are nil
	return nil
}

type NullableResourceConnectionProtocolV2 struct {
	value *ResourceConnectionProtocolV2
	isSet bool
}

func (v NullableResourceConnectionProtocolV2) Get() *ResourceConnectionProtocolV2 {
	return v.value
}

func (v *NullableResourceConnectionProtocolV2) Set(val *ResourceConnectionProtocolV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceConnectionProtocolV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceConnectionProtocolV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceConnectionProtocolV2(val *ResourceConnectionProtocolV2) *NullableResourceConnectionProtocolV2 {
	return &NullableResourceConnectionProtocolV2{value: val, isSet: true}
}

func (v NullableResourceConnectionProtocolV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceConnectionProtocolV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
