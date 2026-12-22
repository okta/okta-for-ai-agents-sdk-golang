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

// WorkloadPrincipalSignOnProviderRequest - Sign-on provider to bind to the workload principal.
type WorkloadPrincipalSignOnProviderRequest struct {
	WorkloadPrincipalSignOnProviderExistingApp *WorkloadPrincipalSignOnProviderExistingApp
	WorkloadPrincipalSignOnProviderNewOidcApp  *WorkloadPrincipalSignOnProviderNewOidcApp
}

// WorkloadPrincipalSignOnProviderExistingAppAsWorkloadPrincipalSignOnProviderRequest is a convenience function that returns WorkloadPrincipalSignOnProviderExistingApp wrapped in WorkloadPrincipalSignOnProviderRequest
func WorkloadPrincipalSignOnProviderExistingAppAsWorkloadPrincipalSignOnProviderRequest(v *WorkloadPrincipalSignOnProviderExistingApp) WorkloadPrincipalSignOnProviderRequest {
	return WorkloadPrincipalSignOnProviderRequest{
		WorkloadPrincipalSignOnProviderExistingApp: v,
	}
}

// WorkloadPrincipalSignOnProviderNewOidcAppAsWorkloadPrincipalSignOnProviderRequest is a convenience function that returns WorkloadPrincipalSignOnProviderNewOidcApp wrapped in WorkloadPrincipalSignOnProviderRequest
func WorkloadPrincipalSignOnProviderNewOidcAppAsWorkloadPrincipalSignOnProviderRequest(v *WorkloadPrincipalSignOnProviderNewOidcApp) WorkloadPrincipalSignOnProviderRequest {
	return WorkloadPrincipalSignOnProviderRequest{
		WorkloadPrincipalSignOnProviderNewOidcApp: v,
	}
}

// Unmarshal JSON data into one of the pointers in the struct
func (dst *WorkloadPrincipalSignOnProviderRequest) UnmarshalJSON(data []byte) error {
	var err error
	// use discriminator value to speed up the lookup
	var jsonDict map[string]interface{}
	err = newStrictDecoder(data).Decode(&jsonDict)
	if err != nil {
		return fmt.Errorf("failed to unmarshal JSON into map for the discriminator lookup")
	}

	// Get discriminator value, treating nil/missing as empty string for comparison
	discriminatorValue, _ := jsonDict["type"].(string)

	// check if the discriminator value is 'EXISTING_APP'
	if discriminatorValue == "EXISTING_APP" {
		// try to unmarshal JSON data into WorkloadPrincipalSignOnProviderExistingApp
		err = json.Unmarshal(data, &dst.WorkloadPrincipalSignOnProviderExistingApp)
		if err == nil {
			return nil // data stored in dst.WorkloadPrincipalSignOnProviderExistingApp, return on the first match
		} else {
			dst.WorkloadPrincipalSignOnProviderExistingApp = nil
			return fmt.Errorf("failed to unmarshal WorkloadPrincipalSignOnProviderRequest as WorkloadPrincipalSignOnProviderExistingApp: %s", err.Error())
		}
	}

	// check if the discriminator value is 'NEW_OIDC_APP'
	if discriminatorValue == "NEW_OIDC_APP" {
		// try to unmarshal JSON data into WorkloadPrincipalSignOnProviderNewOidcApp
		err = json.Unmarshal(data, &dst.WorkloadPrincipalSignOnProviderNewOidcApp)
		if err == nil {
			return nil // data stored in dst.WorkloadPrincipalSignOnProviderNewOidcApp, return on the first match
		} else {
			dst.WorkloadPrincipalSignOnProviderNewOidcApp = nil
			return fmt.Errorf("failed to unmarshal WorkloadPrincipalSignOnProviderRequest as WorkloadPrincipalSignOnProviderNewOidcApp: %s", err.Error())
		}
	}

	// If discriminator value is empty/missing, default to the last mapped model (typically the most common type)
	if discriminatorValue == "" {
		err = json.Unmarshal(data, &dst.WorkloadPrincipalSignOnProviderNewOidcApp)
		if err == nil {
			return nil
		}
		dst.WorkloadPrincipalSignOnProviderNewOidcApp = nil
	}

	// No match found or unmarshal failed - return nil to allow partial unmarshalling
	return nil
}

// Marshal data from the first non-nil pointers in the struct to JSON
func (src WorkloadPrincipalSignOnProviderRequest) MarshalJSON() ([]byte, error) {
	if src.WorkloadPrincipalSignOnProviderExistingApp != nil {
		return json.Marshal(&src.WorkloadPrincipalSignOnProviderExistingApp)
	}

	if src.WorkloadPrincipalSignOnProviderNewOidcApp != nil {
		return json.Marshal(&src.WorkloadPrincipalSignOnProviderNewOidcApp)
	}

	return nil, nil // no data in oneOf schemas
}

// Get the actual instance
func (obj *WorkloadPrincipalSignOnProviderRequest) GetActualInstance() interface{} {
	if obj == nil {
		return nil
	}
	if obj.WorkloadPrincipalSignOnProviderExistingApp != nil {
		return obj.WorkloadPrincipalSignOnProviderExistingApp
	}

	if obj.WorkloadPrincipalSignOnProviderNewOidcApp != nil {
		return obj.WorkloadPrincipalSignOnProviderNewOidcApp
	}

	// all schemas are nil
	return nil
}

// Get the actual instance value
func (obj WorkloadPrincipalSignOnProviderRequest) GetActualInstanceValue() interface{} {
	if obj.WorkloadPrincipalSignOnProviderExistingApp != nil {
		return *obj.WorkloadPrincipalSignOnProviderExistingApp
	}

	if obj.WorkloadPrincipalSignOnProviderNewOidcApp != nil {
		return *obj.WorkloadPrincipalSignOnProviderNewOidcApp
	}

	// all schemas are nil
	return nil
}

type NullableWorkloadPrincipalSignOnProviderRequest struct {
	value *WorkloadPrincipalSignOnProviderRequest
	isSet bool
}

func (v NullableWorkloadPrincipalSignOnProviderRequest) Get() *WorkloadPrincipalSignOnProviderRequest {
	return v.value
}

func (v *NullableWorkloadPrincipalSignOnProviderRequest) Set(val *WorkloadPrincipalSignOnProviderRequest) {
	v.value = val
	v.isSet = true
}

func (v NullableWorkloadPrincipalSignOnProviderRequest) IsSet() bool {
	return v.isSet
}

func (v *NullableWorkloadPrincipalSignOnProviderRequest) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableWorkloadPrincipalSignOnProviderRequest(val *WorkloadPrincipalSignOnProviderRequest) *NullableWorkloadPrincipalSignOnProviderRequest {
	return &NullableWorkloadPrincipalSignOnProviderRequest{value: val, isSet: true}
}

func (v NullableWorkloadPrincipalSignOnProviderRequest) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableWorkloadPrincipalSignOnProviderRequest) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
