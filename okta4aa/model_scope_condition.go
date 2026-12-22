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

// ScopeCondition Determines how Okta evaluates requested scopes for the connection
type ScopeCondition string

// List of ScopeCondition
const (
	SCOPECONDITION_ALL_SCOPES   ScopeCondition = "ALL_SCOPES"
	SCOPECONDITION_EXCLUDE      ScopeCondition = "EXCLUDE"
	SCOPECONDITION_INCLUDE_ONLY ScopeCondition = "INCLUDE_ONLY"
)

// All allowed values of ScopeCondition enum
var AllowedScopeConditionEnumValues = []ScopeCondition{
	"ALL_SCOPES",
	"EXCLUDE",
	"INCLUDE_ONLY",
}

func (v *ScopeCondition) UnmarshalJSON(src []byte) error {
	var value string
	err := json.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	enumTypeValue := ScopeCondition(value)
	for _, existing := range AllowedScopeConditionEnumValues {
		if existing == enumTypeValue {
			*v = enumTypeValue
			return nil
		}
	}

	return fmt.Errorf("%+v is not a valid ScopeCondition", value)
}

// NewScopeConditionFromValue returns a pointer to a valid ScopeCondition
// for the value passed as argument, or an error if the value passed is not allowed by the enum
func NewScopeConditionFromValue(v string) (*ScopeCondition, error) {
	ev := ScopeCondition(v)
	if ev.IsValid() {
		return &ev, nil
	} else {
		return nil, fmt.Errorf("invalid value '%v' for ScopeCondition: valid values are %v", v, AllowedScopeConditionEnumValues)
	}
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v ScopeCondition) IsValid() bool {
	for _, existing := range AllowedScopeConditionEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ScopeCondition value
func (v ScopeCondition) Ptr() *ScopeCondition {
	return &v
}

type NullableScopeCondition struct {
	value *ScopeCondition
	isSet bool
}

func (v NullableScopeCondition) Get() *ScopeCondition {
	return v.value
}

func (v *NullableScopeCondition) Set(val *ScopeCondition) {
	v.value = val
	v.isSet = true
}

func (v NullableScopeCondition) IsSet() bool {
	return v.isSet
}

func (v *NullableScopeCondition) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableScopeCondition(val *ScopeCondition) *NullableScopeCondition {
	return &NullableScopeCondition{value: val, isSet: true}
}

func (v NullableScopeCondition) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableScopeCondition) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
