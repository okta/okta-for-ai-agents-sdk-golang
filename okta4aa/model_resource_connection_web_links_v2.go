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
)

// checks if the ResourceConnectionWebLinksV2 type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ResourceConnectionWebLinksV2{}

// ResourceConnectionWebLinksV2 Links to related pages. Returned only when you request them with the `links` query parameter on a list or retrieve request. Create, update, activate, and deactivate requests always return all links. Potential connections don't return links.
type ResourceConnectionWebLinksV2 struct {
	// Absolute URL of the page for this object: * App instance: The app instance page in the Admin Console * MCP server: The MCP server page in the Admin Console * Okta custom authorization server: The authorization server page in the Admin Console * Service account: The service account page in Okta Privileged Access * Vaulted secret: The secret page in Okta Privileged Access  A2A servers, API servers, and external or org authorization servers have no `web` link. The link is also omitted when Okta can't build it, for example when the org has no Okta Privileged Access app.
	Web                  *string `json:"web,omitempty"`
	AdditionalProperties map[string]interface{}
}

type _ResourceConnectionWebLinksV2 ResourceConnectionWebLinksV2

// NewResourceConnectionWebLinksV2 instantiates a new ResourceConnectionWebLinksV2 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewResourceConnectionWebLinksV2() *ResourceConnectionWebLinksV2 {
	this := ResourceConnectionWebLinksV2{}
	return &this
}

// NewResourceConnectionWebLinksV2WithDefaults instantiates a new ResourceConnectionWebLinksV2 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewResourceConnectionWebLinksV2WithDefaults() *ResourceConnectionWebLinksV2 {
	this := ResourceConnectionWebLinksV2{}
	return &this
}

// GetWeb returns the Web field value if set, zero value otherwise.
func (o *ResourceConnectionWebLinksV2) GetWeb() string {
	if o == nil || IsNil(o.Web) {
		var ret string
		return ret
	}
	return *o.Web
}

// GetWebOk returns a tuple with the Web field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ResourceConnectionWebLinksV2) GetWebOk() (*string, bool) {
	if o == nil || IsNil(o.Web) {
		return nil, false
	}
	return o.Web, true
}

// HasWeb returns a boolean if a field has been set.
func (o *ResourceConnectionWebLinksV2) HasWeb() bool {
	if o != nil && !IsNil(o.Web) {
		return true
	}

	return false
}

// SetWeb gets a reference to the given string and assigns it to the Web field.
func (o *ResourceConnectionWebLinksV2) SetWeb(v string) {
	o.Web = &v
}

func (o ResourceConnectionWebLinksV2) MarshalJSON() ([]byte, error) {
	toSerialize, _ := o.ToMap()
	return json.Marshal(toSerialize)
}

func (o ResourceConnectionWebLinksV2) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Web) {
		toSerialize["web"] = o.Web
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}

	return toSerialize, nil
}

func (o *ResourceConnectionWebLinksV2) UnmarshalJSON(data []byte) (err error) {
	varResourceConnectionWebLinksV2 := _ResourceConnectionWebLinksV2{}

	err = json.Unmarshal(data, &varResourceConnectionWebLinksV2)

	if err != nil {
		return err
	}

	*o = ResourceConnectionWebLinksV2(varResourceConnectionWebLinksV2)

	additionalProperties := make(map[string]interface{})

	if err = json.Unmarshal(data, &additionalProperties); err == nil {
		delete(additionalProperties, "web")
		o.AdditionalProperties = additionalProperties
	}

	return err
}

type NullableResourceConnectionWebLinksV2 struct {
	value *ResourceConnectionWebLinksV2
	isSet bool
}

func (v NullableResourceConnectionWebLinksV2) Get() *ResourceConnectionWebLinksV2 {
	return v.value
}

func (v *NullableResourceConnectionWebLinksV2) Set(val *ResourceConnectionWebLinksV2) {
	v.value = val
	v.isSet = true
}

func (v NullableResourceConnectionWebLinksV2) IsSet() bool {
	return v.isSet
}

func (v *NullableResourceConnectionWebLinksV2) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableResourceConnectionWebLinksV2(val *ResourceConnectionWebLinksV2) *NullableResourceConnectionWebLinksV2 {
	return &NullableResourceConnectionWebLinksV2{value: val, isSet: true}
}

func (v NullableResourceConnectionWebLinksV2) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableResourceConnectionWebLinksV2) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
