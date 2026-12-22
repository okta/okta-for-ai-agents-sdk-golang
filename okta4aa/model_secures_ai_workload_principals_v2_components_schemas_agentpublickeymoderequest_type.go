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

// SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType The active key source mode. JWKS uses inline JWK entries stored on the agent; JWKS_URI uses an external JWKS endpoint. Both sources may coexist in storage — this field is the sole authority on which is used during token verification.
type SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType string

// List of secures-ai-workload-principals-v2-components-schemas-agentpublickeymoderequest-type
const (
	SECURESAIWORKLOADPRINCIPALSV2COMPONENTSSCHEMASAGENTPUBLICKEYMODEREQUESTTYPE_JWKS     SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType = "JWKS"
	SECURESAIWORKLOADPRINCIPALSV2COMPONENTSSCHEMASAGENTPUBLICKEYMODEREQUESTTYPE_JWKS_URI SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType = "JWKS_URI"
)

// All allowed values of SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType enum
var AllowedSecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestTypeEnumValues = []SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType{
	"JWKS",
	"JWKS_URI",
}

func (v *SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType(value)
	for _, existing := range AllowedSecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestTypeEnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType", value)
}

// NewSecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestTypeFromValue returns a pointer to a valid SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewSecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestTypeFromValue(v string) (*SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType, error) {
	ev := SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType: valid values are %v", v, AllowedSecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestTypeEnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType) IsValid() bool {
	for _, existing := range AllowedSecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to secures-ai-workload-principals-v2-components-schemas-agentpublickeymoderequest-type value
func (v SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType) Ptr() *SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType {
	return &v
}

type NullableSecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType struct {
	value *SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType
	isSet bool
}

func (v NullableSecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType) Get() *SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType {
	return v.value
}

func (v *NullableSecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType) Set(val *SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType) {
	v.value = val
	v.isSet = true
}

func (v NullableSecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType) IsSet() bool {
	return v.isSet
}

func (v *NullableSecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableSecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType(val *SecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType) *NullableSecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType {
	return &NullableSecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType{value: val, isSet: true}
}

func (v NullableSecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableSecuresAiWorkloadPrincipalsV2ComponentsSchemasAgentpublickeymoderequestType) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
