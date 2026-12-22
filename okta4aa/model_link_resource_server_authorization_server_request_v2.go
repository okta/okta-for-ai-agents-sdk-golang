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

// checks if the LinkResourceServerAuthorizationServerRequestV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &LinkResourceServerAuthorizationServerRequestV2{}

// LinkResourceServerAuthorizationServerRequestV2 Request to link an existing authorization server to a resource server
type LinkResourceServerAuthorizationServerRequestV2 struct {
	// The [ORN](https://developer.okta.com/docs/api/openapi/okta-management/guides/roles/#okta-resource-name-orn) of an existing Okta custom or external authorization server
	Orn                  string `json:"orn"`
	AdditionalProperties map[string]interface{}
}

type _LinkResourceServerAuthorizationServerRequestV2 LinkResourceServerAuthorizationServerRequestV2

// NewLinkResourceServerAuthorizationServerRequestV2 instantiates a new LinkResourceServerAuthorizationServerRequestV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewLinkResourceServerAuthorizationServerRequestV2(orn string) *LinkResourceServerAuthorizationServerRequestV2 {
	this := LinkResourceServerAuthorizationServerRequestV2{}
	this.Orn = orn
	return &this
}

// NewLinkResourceServerAuthorizationServerRequestV2WithDefaults instantiates a new LinkResourceServerAuthorizationServerRequestV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewLinkResourceServerAuthorizationServerRequestV2WithDefaults() *LinkResourceServerAuthorizationServerRequestV2 {
	this := LinkResourceServerAuthorizationServerRequestV2{}
	return &this
}

// GetOrn returns the Orn field value
func (o *LinkResourceServerAuthorizationServerRequestV2) GetOrn() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Orn
}

// GetOrnOk returns a tuple with the Orn field value
// and a boolean to check if the value has been set.
func (o *LinkResourceServerAuthorizationServerRequestV2) GetOrnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Orn, true
}

// SetOrn sets field value
func (o *LinkResourceServerAuthorizationServerRequestV2) SetOrn(v string) {
	o.Orn = v
}

func (o LinkResourceServerAuthorizationServerRequestV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o LinkResourceServerAuthorizationServerRequestV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["orn"] = o.Orn

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *LinkResourceServerAuthorizationServerRequestV2) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"orn",
	}

	allProperties := make(map[string]interface{})

	err = json.Unmarshal(data, &allProperties)

	if err != nil {
		return err
	}

	for _, requiredProperty := range requiredProperties {
		if _, exists := allProperties[requiredProperty]; !exists {
			return fmt.Errorf("no value given for required property %v", requiredProperty)
		}
	}

	varLinkResourceServerAuthorizationServerRequestV2 := _LinkResourceServerAuthorizationServerRequestV2{}

	err = json.Unmarshal(data, &varLinkResourceServerAuthorizationServerRequestV2)

	if err != nil {
		return err
	}

	*o = LinkResourceServerAuthorizationServerRequestV2(varLinkResourceServerAuthorizationServerRequestV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "orn")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableLinkResourceServerAuthorizationServerRequestV2 struct {
	value *LinkResourceServerAuthorizationServerRequestV2
	isSet bool
}

func (v NullableLinkResourceServerAuthorizationServerRequestV2) Get() *LinkResourceServerAuthorizationServerRequestV2 {
	return v.value
}

func (v *NullableLinkResourceServerAuthorizationServerRequestV2) Set(val *LinkResourceServerAuthorizationServerRequestV2) {
	v.value = val
	v.isSet = true
}

func (v NullableLinkResourceServerAuthorizationServerRequestV2) IsSet() bool {
	return v.isSet
}

func (v *NullableLinkResourceServerAuthorizationServerRequestV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableLinkResourceServerAuthorizationServerRequestV2(val *LinkResourceServerAuthorizationServerRequestV2) *NullableLinkResourceServerAuthorizationServerRequestV2 {
	return &NullableLinkResourceServerAuthorizationServerRequestV2{value: val, isSet: true}
}

func (v NullableLinkResourceServerAuthorizationServerRequestV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableLinkResourceServerAuthorizationServerRequestV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
