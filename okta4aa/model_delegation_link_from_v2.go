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

// DelegationLinkFromV2 - struct for DelegationLinkFromV2
type DelegationLinkFromV2 struct {
	OktaAuthorizationServerDelegationLinkFromV2 *OktaAuthorizationServerDelegationLinkFromV2
	SamlApplicationDelegationLinkFromV2         *SamlApplicationDelegationLinkFromV2
}

// OktaAuthorizationServerDelegationLinkFromV2AsDelegationLinkFromV2 is a convenience function that returns OktaAuthorizationServerDelegationLinkFromV2 wrapped in DelegationLinkFromV2
func OktaAuthorizationServerDelegationLinkFromV2AsDelegationLinkFromV2(v *OktaAuthorizationServerDelegationLinkFromV2) DelegationLinkFromV2 {
	return DelegationLinkFromV2{
		OktaAuthorizationServerDelegationLinkFromV2: v,
	}
}

// SamlApplicationDelegationLinkFromV2AsDelegationLinkFromV2 is a convenience function that returns SamlApplicationDelegationLinkFromV2 wrapped in DelegationLinkFromV2
func SamlApplicationDelegationLinkFromV2AsDelegationLinkFromV2(v *SamlApplicationDelegationLinkFromV2) DelegationLinkFromV2 {
	return DelegationLinkFromV2{
		SamlApplicationDelegationLinkFromV2: v,
	}
}

// Unmarshal JSON data into one of the pointers in the struct
func (dst *DelegationLinkFromV2) UnmarshalJSON(data []byte) error {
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
		// try to unmarshal JSON data into OktaAuthorizationServerDelegationLinkFromV2
		err = json.Unmarshal(data, &dst.OktaAuthorizationServerDelegationLinkFromV2)
		if err == nil {
			return nil // data stored in dst.OktaAuthorizationServerDelegationLinkFromV2, return on the first match
		} else {
			dst.OktaAuthorizationServerDelegationLinkFromV2 = nil
			return fmt.Errorf("failed to unmarshal DelegationLinkFromV2 as OktaAuthorizationServerDelegationLinkFromV2: %s", err.Error())
		}
	}

	// check if the discriminator value is 'SAML_APPLICATION'
	if discriminatorValue == "SAML_APPLICATION" {
		// try to unmarshal JSON data into SamlApplicationDelegationLinkFromV2
		err = json.Unmarshal(data, &dst.SamlApplicationDelegationLinkFromV2)
		if err == nil {
			return nil // data stored in dst.SamlApplicationDelegationLinkFromV2, return on the first match
		} else {
			dst.SamlApplicationDelegationLinkFromV2 = nil
			return fmt.Errorf("failed to unmarshal DelegationLinkFromV2 as SamlApplicationDelegationLinkFromV2: %s", err.Error())
		}
	}

	// If discriminator value is empty/missing, default to the last mapped model (typically the most common type)
	if discriminatorValue == "" {
		err = json.Unmarshal(data, &dst.SamlApplicationDelegationLinkFromV2)
		if err == nil {
			return nil
		}
		dst.SamlApplicationDelegationLinkFromV2 = nil
	}

	// No match found or unmarshal failed - return nil to allow partial unmarshalling
	return nil
}

// Marshal data from the first non-nil pointers in the struct to JSON
func (src DelegationLinkFromV2) MarshalJSON() ([]byte, error) {
	if src.OktaAuthorizationServerDelegationLinkFromV2 != nil {
		return json.Marshal(&src.OktaAuthorizationServerDelegationLinkFromV2)
	}

	if src.SamlApplicationDelegationLinkFromV2 != nil {
		return json.Marshal(&src.SamlApplicationDelegationLinkFromV2)
	}

	return nil, nil // no data in oneOf schemas
}

// Get the actual instance
func (obj *DelegationLinkFromV2) GetActualInstance() interface{} {
	if obj == nil {
		return nil
	}
	if obj.OktaAuthorizationServerDelegationLinkFromV2 != nil {
		return obj.OktaAuthorizationServerDelegationLinkFromV2
	}

	if obj.SamlApplicationDelegationLinkFromV2 != nil {
		return obj.SamlApplicationDelegationLinkFromV2
	}

	// all schemas are nil
	return nil
}

// Get the actual instance value
func (obj DelegationLinkFromV2) GetActualInstanceValue() interface{} {
	if obj.OktaAuthorizationServerDelegationLinkFromV2 != nil {
		return *obj.OktaAuthorizationServerDelegationLinkFromV2
	}

	if obj.SamlApplicationDelegationLinkFromV2 != nil {
		return *obj.SamlApplicationDelegationLinkFromV2
	}

	// all schemas are nil
	return nil
}

type NullableDelegationLinkFromV2 struct {
	value *DelegationLinkFromV2
	isSet bool
}

func (v NullableDelegationLinkFromV2) Get() *DelegationLinkFromV2 {
	return v.value
}

func (v *NullableDelegationLinkFromV2) Set(val *DelegationLinkFromV2) {
	v.value = val
	v.isSet = true
}

func (v NullableDelegationLinkFromV2) IsSet() bool {
	return v.isSet
}

func (v *NullableDelegationLinkFromV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableDelegationLinkFromV2(val *DelegationLinkFromV2) *NullableDelegationLinkFromV2 {
	return &NullableDelegationLinkFromV2{value: val, isSet: true}
}

func (v NullableDelegationLinkFromV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableDelegationLinkFromV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
