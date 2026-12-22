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

// PatchWorkloadPrincipalSignOnProviderRequest - Sign-on provider to bind to the AI agent. Cannot be set to `null` if provided — omit the field instead to leave the binding unchanged.
type PatchWorkloadPrincipalSignOnProviderRequest struct {
	WorkloadPrincipalSignOnProviderExistingApp *WorkloadPrincipalSignOnProviderExistingApp
	WorkloadPrincipalSignOnProviderNewOidcApp  *WorkloadPrincipalSignOnProviderNewOidcApp
}

// WorkloadPrincipalSignOnProviderExistingAppAsPatchWorkloadPrincipalSignOnProviderRequest is a convenience function that returns WorkloadPrincipalSignOnProviderExistingApp wrapped in PatchWorkloadPrincipalSignOnProviderRequest
func WorkloadPrincipalSignOnProviderExistingAppAsPatchWorkloadPrincipalSignOnProviderRequest(v *WorkloadPrincipalSignOnProviderExistingApp) PatchWorkloadPrincipalSignOnProviderRequest {
	return PatchWorkloadPrincipalSignOnProviderRequest{
		WorkloadPrincipalSignOnProviderExistingApp: v,
	}
}

// WorkloadPrincipalSignOnProviderNewOidcAppAsPatchWorkloadPrincipalSignOnProviderRequest is a convenience function that returns WorkloadPrincipalSignOnProviderNewOidcApp wrapped in PatchWorkloadPrincipalSignOnProviderRequest
func WorkloadPrincipalSignOnProviderNewOidcAppAsPatchWorkloadPrincipalSignOnProviderRequest(v *WorkloadPrincipalSignOnProviderNewOidcApp) PatchWorkloadPrincipalSignOnProviderRequest {
	return PatchWorkloadPrincipalSignOnProviderRequest{
		WorkloadPrincipalSignOnProviderNewOidcApp: v,
	}
}

// Unmarshal JSON data into one of the pointers in the struct
func (dst *PatchWorkloadPrincipalSignOnProviderRequest) UnmarshalJSON(data []byte) error {
	var err error
	// this object is nullable so check if the payload is null or empty string
	if string(data) == "" || string(data) == "{}" {
		return nil
	}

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
			return fmt.Errorf("failed to unmarshal PatchWorkloadPrincipalSignOnProviderRequest as WorkloadPrincipalSignOnProviderExistingApp: %s", err.Error())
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
			return fmt.Errorf("failed to unmarshal PatchWorkloadPrincipalSignOnProviderRequest as WorkloadPrincipalSignOnProviderNewOidcApp: %s", err.Error())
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
func (src PatchWorkloadPrincipalSignOnProviderRequest) MarshalJSON() ([]byte, error) {
	if src.WorkloadPrincipalSignOnProviderExistingApp != nil {
		return json.Marshal(&src.WorkloadPrincipalSignOnProviderExistingApp)
	}

	if src.WorkloadPrincipalSignOnProviderNewOidcApp != nil {
		return json.Marshal(&src.WorkloadPrincipalSignOnProviderNewOidcApp)
	}

	return nil, nil // no data in oneOf schemas
}

// Get the actual instance
func (obj *PatchWorkloadPrincipalSignOnProviderRequest) GetActualInstance() interface{} {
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
func (obj PatchWorkloadPrincipalSignOnProviderRequest) GetActualInstanceValue() interface{} {
	if obj.WorkloadPrincipalSignOnProviderExistingApp != nil {
		return *obj.WorkloadPrincipalSignOnProviderExistingApp
	}

	if obj.WorkloadPrincipalSignOnProviderNewOidcApp != nil {
		return *obj.WorkloadPrincipalSignOnProviderNewOidcApp
	}

	// all schemas are nil
	return nil
}

type NullablePatchWorkloadPrincipalSignOnProviderRequest struct {
	value *PatchWorkloadPrincipalSignOnProviderRequest
	isSet bool
}

func (v NullablePatchWorkloadPrincipalSignOnProviderRequest) Get() *PatchWorkloadPrincipalSignOnProviderRequest {
	return v.value
}

func (v *NullablePatchWorkloadPrincipalSignOnProviderRequest) Set(val *PatchWorkloadPrincipalSignOnProviderRequest) {
	v.value = val
	v.isSet = true
}

func (v NullablePatchWorkloadPrincipalSignOnProviderRequest) IsSet() bool {
	return v.isSet
}

func (v *NullablePatchWorkloadPrincipalSignOnProviderRequest) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullablePatchWorkloadPrincipalSignOnProviderRequest(val *PatchWorkloadPrincipalSignOnProviderRequest) *NullablePatchWorkloadPrincipalSignOnProviderRequest {
	return &NullablePatchWorkloadPrincipalSignOnProviderRequest{value: val, isSet: true}
}

func (v NullablePatchWorkloadPrincipalSignOnProviderRequest) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullablePatchWorkloadPrincipalSignOnProviderRequest) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
