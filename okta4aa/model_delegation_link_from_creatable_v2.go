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

// DelegationLinkFromCreatableV2 - struct for DelegationLinkFromCreatableV2
type DelegationLinkFromCreatableV2 struct {
	OktaAuthorizationServerDelegationLinkFromCreatableV2 *OktaAuthorizationServerDelegationLinkFromCreatableV2
	SamlApplicationDelegationLinkFromCreatableV2         *SamlApplicationDelegationLinkFromCreatableV2
}

// OktaAuthorizationServerDelegationLinkFromCreatableV2AsDelegationLinkFromCreatableV2 is a convenience function that returns OktaAuthorizationServerDelegationLinkFromCreatableV2 wrapped in DelegationLinkFromCreatableV2
func OktaAuthorizationServerDelegationLinkFromCreatableV2AsDelegationLinkFromCreatableV2(v *OktaAuthorizationServerDelegationLinkFromCreatableV2) DelegationLinkFromCreatableV2 {
	return DelegationLinkFromCreatableV2{
		OktaAuthorizationServerDelegationLinkFromCreatableV2: v,
	}
}

// SamlApplicationDelegationLinkFromCreatableV2AsDelegationLinkFromCreatableV2 is a convenience function that returns SamlApplicationDelegationLinkFromCreatableV2 wrapped in DelegationLinkFromCreatableV2
func SamlApplicationDelegationLinkFromCreatableV2AsDelegationLinkFromCreatableV2(v *SamlApplicationDelegationLinkFromCreatableV2) DelegationLinkFromCreatableV2 {
	return DelegationLinkFromCreatableV2{
		SamlApplicationDelegationLinkFromCreatableV2: v,
	}
}

// Unmarshal JSON data into one of the pointers in the struct
func (dst *DelegationLinkFromCreatableV2) UnmarshalJSON(data []byte) error {
	var err error
	// use discriminator value to speed up the lookup
	var jsonDict map[string]interface{}
	err = newStrictDecoder(data).Decode(&jsonDict)
	if err != nil {
		return fmt.Errorf("failed to unmarshal JSON into map for the discriminator lookup")
	}

	// Get discriminator value, treating nil/missing as empty string for comparison
	discriminatorValue, _ := jsonDict["type"].(string)

	// check if the discriminator value is 'OKTA_AUTHORIZATION_SERVER'
	if discriminatorValue == "OKTA_AUTHORIZATION_SERVER" {
		// try to unmarshal JSON data into OktaAuthorizationServerDelegationLinkFromCreatableV2
		err = json.Unmarshal(data, &dst.OktaAuthorizationServerDelegationLinkFromCreatableV2)
		if err == nil {
			return nil // data stored in dst.OktaAuthorizationServerDelegationLinkFromCreatableV2, return on the first match
		} else {
			dst.OktaAuthorizationServerDelegationLinkFromCreatableV2 = nil
			return fmt.Errorf("failed to unmarshal DelegationLinkFromCreatableV2 as OktaAuthorizationServerDelegationLinkFromCreatableV2: %s", err.Error())
		}
	}

	// check if the discriminator value is 'SAML_APPLICATION'
	if discriminatorValue == "SAML_APPLICATION" {
		// try to unmarshal JSON data into SamlApplicationDelegationLinkFromCreatableV2
		err = json.Unmarshal(data, &dst.SamlApplicationDelegationLinkFromCreatableV2)
		if err == nil {
			return nil // data stored in dst.SamlApplicationDelegationLinkFromCreatableV2, return on the first match
		} else {
			dst.SamlApplicationDelegationLinkFromCreatableV2 = nil
			return fmt.Errorf("failed to unmarshal DelegationLinkFromCreatableV2 as SamlApplicationDelegationLinkFromCreatableV2: %s", err.Error())
		}
	}

	// If discriminator value is empty/missing, default to the last mapped model (typically the most common type)
	if discriminatorValue == "" {
		err = json.Unmarshal(data, &dst.SamlApplicationDelegationLinkFromCreatableV2)
		if err == nil {
			return nil
		}
		dst.SamlApplicationDelegationLinkFromCreatableV2 = nil
	}

	// No match found or unmarshal failed - return nil to allow partial unmarshalling
	return nil
}

// Marshal data from the first non-nil pointers in the struct to JSON
func (src DelegationLinkFromCreatableV2) MarshalJSON() ([]byte, error) {
	if src.OktaAuthorizationServerDelegationLinkFromCreatableV2 != nil {
		return json.Marshal(&src.OktaAuthorizationServerDelegationLinkFromCreatableV2)
	}

	if src.SamlApplicationDelegationLinkFromCreatableV2 != nil {
		return json.Marshal(&src.SamlApplicationDelegationLinkFromCreatableV2)
	}

	return nil, nil // no data in oneOf schemas
}

// Get the actual instance
func (obj *DelegationLinkFromCreatableV2) GetActualInstance() interface{} {
	if obj == nil {
		return nil
	}
	if obj.OktaAuthorizationServerDelegationLinkFromCreatableV2 != nil {
		return obj.OktaAuthorizationServerDelegationLinkFromCreatableV2
	}

	if obj.SamlApplicationDelegationLinkFromCreatableV2 != nil {
		return obj.SamlApplicationDelegationLinkFromCreatableV2
	}

	// all schemas are nil
	return nil
}

// Get the actual instance value
func (obj DelegationLinkFromCreatableV2) GetActualInstanceValue() interface{} {
	if obj.OktaAuthorizationServerDelegationLinkFromCreatableV2 != nil {
		return *obj.OktaAuthorizationServerDelegationLinkFromCreatableV2
	}

	if obj.SamlApplicationDelegationLinkFromCreatableV2 != nil {
		return *obj.SamlApplicationDelegationLinkFromCreatableV2
	}

	// all schemas are nil
	return nil
}

type NullableDelegationLinkFromCreatableV2 struct {
	value *DelegationLinkFromCreatableV2
	isSet bool
}

func (v NullableDelegationLinkFromCreatableV2) Get() *DelegationLinkFromCreatableV2 {
	return v.value
}

func (v *NullableDelegationLinkFromCreatableV2) Set(val *DelegationLinkFromCreatableV2) {
	v.value = val
	v.isSet = true
}

func (v NullableDelegationLinkFromCreatableV2) IsSet() bool {
	return v.isSet
}

func (v *NullableDelegationLinkFromCreatableV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableDelegationLinkFromCreatableV2(val *DelegationLinkFromCreatableV2) *NullableDelegationLinkFromCreatableV2 {
	return &NullableDelegationLinkFromCreatableV2{value: val, isSet: true}
}

func (v NullableDelegationLinkFromCreatableV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableDelegationLinkFromCreatableV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
