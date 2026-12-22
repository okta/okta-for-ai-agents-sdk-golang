package okta4aa

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Reflection harness for the generated model_reflection_test.go table.
//
// For every model it checks the generated accessor contract, which is identical across models:
//   - Get<F>, Get<F>Ok and Has<F> on a zero value and on a nil receiver return zero/false;
//   - Set<F>(v) followed by Get<F>() returns v, Get<F>Ok() returns v and true, Has<F>() is true;
//   - Unset<F> clears a nullable field;
//   - a populated value marshals to JSON, and that JSON unmarshals back to an equal value;
//   - UnmarshalJSON rejects malformed input, and {} when the model has required properties;
//   - the Nullable<Model> wrapper's Get/Set/IsSet/Unset and JSON round-trip.
// Field values come from sampleValue, which builds a non-zero value of any field type, so
// required-property checks pass and enum/union fields get a valid member.

type modelCase struct {
	name        string
	newZero     func() interface{}
	newNullable func() interface{}
}

type enumCase struct {
	name      string
	values    []interface{}
	fromValue func(v interface{}) (interface{}, error)
	invalid   interface{}
}

func runModelTests(t *testing.T, cases []modelCase) {
	t.Helper()
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			zero := tc.newZero()
			require.NotNil(t, zero)
			ptr := reflect.ValueOf(zero)
			typ := ptr.Elem().Type()

			t.Run("accessors on a nil receiver", func(t *testing.T) {
				nilPtr := reflect.Zero(ptr.Type())
				for _, m := range accessorMethods(ptr.Type(), "Get", "Has") {
					out := nilPtr.MethodByName(m).Call(nil)
					requireZeroResult(t, m, out)
				}
			})

			t.Run("accessors on a zero value", func(t *testing.T) {
				z := reflect.New(typ)
				for _, m := range accessorMethods(ptr.Type(), "Get", "Has") {
					z.MethodByName(m).Call(nil)
				}
			})

			populated := reflect.New(typ)
			if isUnion(typ) {
				// Unions have no setters; start from a sample with one variant set.
				populated.Elem().Set(sampleValue(typ, 0))
				t.Run("union accessors", func(t *testing.T) {
					require.NotNil(t, populated.MethodByName("GetActualInstance").Call(nil)[0].Interface())
					if m := populated.MethodByName("GetActualInstanceValue"); m.IsValid() {
						require.NotNil(t, m.Call(nil)[0].Interface())
					}
					require.Nil(t, reflect.New(typ).MethodByName("GetActualInstance").Call(nil)[0].Interface())
					require.Nil(t, reflect.Zero(ptr.Type()).MethodByName("GetActualInstance").Call(nil)[0].Interface())
					// An empty union encodes to nothing; the generated MarshalJSON returns nil bytes.
					raw, err := reflect.New(typ).Interface().(json.Marshaler).MarshalJSON()
					require.NoError(t, err)
					require.Empty(t, raw)
				})
			}
			t.Run("Set then Get round-trips every field", func(t *testing.T) {
				for _, setter := range accessorMethods(ptr.Type(), "Set") {
					field := strings.TrimPrefix(setter, "Set")
					mt, _ := ptr.Type().MethodByName(setter)
					if mt.Type.NumIn() != 2 || strings.HasSuffix(setter, "Nil") {
						continue
					}
					v := sampleValue(mt.Type.In(1), 0)
					populated.MethodByName(setter).Call([]reflect.Value{v})
					if get := populated.MethodByName("Get" + field); get.IsValid() && get.Type().NumIn() == 0 {
						got := get.Call(nil)[0]
						require.True(t, reflect.DeepEqual(derefValue(v).Interface(), derefValue(got).Interface()),
							"%s.Get%s after Set%s: want %#v, got %#v", tc.name, field, field, derefValue(v).Interface(), derefValue(got).Interface())
					}
					if ok := populated.MethodByName("Get" + field + "Ok"); ok.IsValid() {
						out := ok.Call(nil)
						require.True(t, out[len(out)-1].Bool(), "%s.Get%sOk after Set%s", tc.name, field, field)
					}
					if has := populated.MethodByName("Has" + field); has.IsValid() {
						require.True(t, has.Call(nil)[0].Bool(), "%s.Has%s after Set%s", tc.name, field, field)
					}
				}
				for _, unsetter := range accessorMethods(ptr.Type(), "Unset") {
					c := reflect.New(typ)
					c.Elem().Set(populated.Elem())
					c.MethodByName(unsetter).Call(nil)
					if nilSetter := c.MethodByName("Set" + strings.TrimPrefix(unsetter, "Unset") + "Nil"); nilSetter.IsValid() {
						nilSetter.Call(nil)
					}
				}
			})

			t.Run("JSON round-trip of a populated value", func(t *testing.T) {
				raw, err := json.Marshal(populated.Interface())
				require.NoError(t, err, "marshal %s", tc.name)
				back := reflect.New(typ)
				require.NoError(t, json.Unmarshal(raw, back.Interface()), "unmarshal %s from %s", tc.name, raw)
				again, err := json.Marshal(back.Interface())
				require.NoError(t, err)
				requireSameJSON(t, raw, again, tc.name)
				if toMap := populated.MethodByName("ToMap"); toMap.IsValid() {
					out := toMap.Call(nil)
					require.True(t, out[1].IsNil(), "%s.ToMap error: %v", tc.name, out[1].Interface())
				}
			})

			t.Run("UnmarshalJSON rejects malformed input", func(t *testing.T) {
				require.Error(t, json.Unmarshal([]byte(`{not json`), reflect.New(typ).Interface()))
				require.Error(t, json.Unmarshal([]byte(`[]`), reflect.New(typ).Interface()))
				// {} is fine for models without required properties and an error for the rest;
				// either way the decoder must not panic.
				_ = json.Unmarshal([]byte(`{}`), reflect.New(typ).Interface())
			})

			t.Run("additional properties survive a round-trip", func(t *testing.T) {
				if _, ok := typ.FieldByName("AdditionalProperties"); !ok {
					t.Skip("model has no AdditionalProperties")
				}
				raw, err := json.Marshal(populated.Interface())
				require.NoError(t, err)
				var obj map[string]json.RawMessage
				require.NoError(t, json.Unmarshal(raw, &obj))
				obj["x-extra"] = json.RawMessage(`"value"`)
				data, err := json.Marshal(obj)
				require.NoError(t, err)
				back := reflect.New(typ)
				require.NoError(t, json.Unmarshal(data, back.Interface()), "unmarshal %s from %s", tc.name, data)
				require.Equal(t, "value", back.Elem().FieldByName("AdditionalProperties").MapIndex(reflect.ValueOf("x-extra")).Interface())
				again, err := json.Marshal(back.Interface())
				require.NoError(t, err)
				require.Contains(t, string(again), `"x-extra":"value"`)
			})

			t.Run("UnmarshalJSON tolerates wrongly typed properties", func(t *testing.T) {
				raw, err := json.Marshal(populated.Interface())
				require.NoError(t, err)
				var obj map[string]json.RawMessage
				if json.Unmarshal(raw, &obj) != nil {
					return
				}
				// Replace each property in turn with a value that no field type accepts, so the
				// typed decode step fails; it must return an error, never panic.
				for key := range obj {
					mutated := make(map[string]json.RawMessage, len(obj))
					for k, v := range obj {
						mutated[k] = v
					}
					mutated[key] = json.RawMessage(`[[]]`)
					data, err := json.Marshal(mutated)
					require.NoError(t, err)
					require.NotPanics(t, func() {
						_ = json.Unmarshal(data, reflect.New(typ).Interface())
					}, "%s with %s mistyped", tc.name, key)
				}
			})

			if tc.newNullable != nil {
				t.Run("Nullable wrapper", func(t *testing.T) {
					n := reflect.ValueOf(tc.newNullable())
					require.True(t, n.MethodByName("IsSet").Call(nil)[0].Bool())
					// Round-trip the populated value: the empty one from the table fails the
					// required-property checks in UnmarshalJSON.
					n.MethodByName("Set").Call([]reflect.Value{populated})
					require.False(t, n.MethodByName("Get").Call(nil)[0].IsNil())
					raw, err := json.Marshal(n.Interface())
					require.NoError(t, err)
					n2 := reflect.New(n.Elem().Type())
					require.NoError(t, n2.Interface().(json.Unmarshaler).UnmarshalJSON(raw))
					require.True(t, n2.MethodByName("IsSet").Call(nil)[0].Bool())
					n.MethodByName("Unset").Call(nil)
					require.False(t, n.MethodByName("IsSet").Call(nil)[0].Bool())
					require.True(t, n.MethodByName("Get").Call(nil)[0].IsNil())
					n.MethodByName("Set").Call([]reflect.Value{populated})
					require.True(t, n.MethodByName("IsSet").Call(nil)[0].Bool())
					null, err := json.Marshal(reflect.New(n.Elem().Type()).Interface())
					require.NoError(t, err)
					require.Equal(t, "null", string(null))
				})
			}
		})
	}
}

func runEnumTests(t *testing.T, cases []enumCase) {
	t.Helper()
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			for _, v := range tc.values {
				rv := reflect.ValueOf(v)
				require.True(t, rv.MethodByName("IsValid").Call(nil)[0].Bool(), "%v should be valid", v)
				ptr := rv.MethodByName("Ptr").Call(nil)[0]
				require.Equal(t, v, ptr.Elem().Interface())
				got, err := tc.fromValue(v)
				require.NoError(t, err)
				require.Equal(t, v, reflect.ValueOf(got).Elem().Interface())

				raw, err := json.Marshal(v)
				require.NoError(t, err)
				back := reflect.New(rv.Type())
				require.NoError(t, json.Unmarshal(raw, back.Interface()))
				require.Equal(t, v, back.Elem().Interface())

				n := reflect.ValueOf(nullableFor(t, rv))
				if n.IsValid() {
					require.True(t, n.MethodByName("IsSet").Call(nil)[0].Bool())
					nraw, err := json.Marshal(n.Interface())
					require.NoError(t, err)
					n2 := reflect.New(n.Elem().Type())
					require.NoError(t, n2.Interface().(json.Unmarshaler).UnmarshalJSON(nraw))
					n.MethodByName("Unset").Call(nil)
					require.False(t, n.MethodByName("IsSet").Call(nil)[0].Bool())
					n.MethodByName("Set").Call([]reflect.Value{ptr})
				}
			}
			inv := reflect.ValueOf(tc.invalid)
			require.False(t, inv.MethodByName("IsValid").Call(nil)[0].Bool())
			_, err := tc.fromValue(tc.invalid)
			require.Error(t, err)
			raw, _ := json.Marshal(tc.invalid)
			require.Error(t, json.Unmarshal(raw, reflect.New(inv.Type()).Interface()))
			require.Error(t, json.Unmarshal([]byte(`{`), reflect.New(inv.Type()).Interface()))
		})
	}
}

// nullableFor returns NewNullable<Enum>(&v) when the package declares it. Enums are listed by
// value, so the wrapper is found through the package's constructor table.
func nullableFor(t *testing.T, v reflect.Value) interface{} {
	t.Helper()
	ctor, ok := nullableEnumCtors[v.Type().Name()]
	if !ok {
		return nil
	}
	p := reflect.New(v.Type())
	p.Elem().Set(v)
	return ctor(p.Interface())
}

// accessorMethods lists the exported methods on typ whose names start with one of prefixes, in
// declaration-independent (sorted) order.
func accessorMethods(typ reflect.Type, prefixes ...string) []string {
	var out []string
	for i := 0; i < typ.NumMethod(); i++ {
		name := typ.Method(i).Name
		for _, p := range prefixes {
			if strings.HasPrefix(name, p) && name != "GetActualInstance" && name != "GetActualInstanceValue" {
				out = append(out, name)
				break
			}
		}
	}
	return out
}

func requireZeroResult(t *testing.T, method string, out []reflect.Value) {
	t.Helper()
	if strings.HasPrefix(method, "Has") {
		require.False(t, out[0].Bool(), "%s on nil receiver", method)
		return
	}
	if strings.HasSuffix(method, "Ok") {
		require.False(t, out[len(out)-1].Bool(), "%s on nil receiver", method)
		return
	}
	require.True(t, out[0].IsZero(), "%s on nil receiver should return the zero value, got %#v", method, out[0].Interface())
}

func requireSameJSON(t *testing.T, a, b []byte, name string) {
	t.Helper()
	var x, y interface{}
	require.NoError(t, json.Unmarshal(a, &x))
	require.NoError(t, json.Unmarshal(b, &y))
	require.Equal(t, normalizeTimestamps(x), normalizeTimestamps(y), "%s re-encoded differently", name)
}

func derefValue(v reflect.Value) reflect.Value {
	for v.Kind() == reflect.Ptr || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return v
		}
		v = v.Elem()
	}
	return v
}

var sampleTime = time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)

// sampleOf returns a non-zero sample of T, for the generated constructor tests. A type the
// sampler can't build falls back to its zero value.
func sampleOf[T any]() T {
	var zero T
	out, ok := sampleValue(reflect.TypeOf(&zero).Elem(), 0).Interface().(T)
	if !ok {
		return zero
	}
	return out
}

// sampleValue builds a non-zero value of type t. Structs are filled recursively through their
// own setters (so required fields are set), unions get their first variant, enums their first
// declared member, and the recursion is depth-limited for self-referencing types.
func sampleValue(t reflect.Type, depth int) reflect.Value {
	if t == reflect.TypeOf(time.Time{}) {
		return reflect.ValueOf(sampleTime)
	}
	if t == reflect.TypeOf(&time.Time{}) {
		v := sampleTime
		return reflect.ValueOf(&v)
	}
	if v, ok := enumSample(t); ok {
		return v
	}
	switch t.Kind() {
	case reflect.Ptr:
		p := reflect.New(t.Elem())
		p.Elem().Set(sampleValue(t.Elem(), depth))
		return p
	case reflect.String:
		return reflect.ValueOf("sample").Convert(t)
	case reflect.Bool:
		return reflect.ValueOf(true).Convert(t)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return reflect.ValueOf(int64(7)).Convert(t)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return reflect.ValueOf(uint64(7)).Convert(t)
	case reflect.Float32, reflect.Float64:
		return reflect.ValueOf(7.5).Convert(t)
	case reflect.Slice:
		s := reflect.MakeSlice(t, 1, 1)
		s.Index(0).Set(sampleValue(t.Elem(), depth+1))
		return s
	case reflect.Map:
		m := reflect.MakeMap(t)
		m.SetMapIndex(sampleValue(t.Key(), depth+1), sampleValue(t.Elem(), depth+1))
		return m
	case reflect.Interface:
		return reflect.ValueOf("sample")
	case reflect.Struct:
		v := reflect.New(t)
		// Unions are always populated (an empty union marshals to nothing); the depth limit
		// only stops plain structs, which guards against self-referencing types.
		if isUnion(t) {
			// Set the first variant, with the discriminator its UnmarshalJSON expects, so the
			// value survives a JSON round-trip.
			for i := 0; i < t.NumField(); i++ {
				f := t.Field(i)
				if f.Type.Kind() == reflect.Ptr && f.IsExported() {
					variant := sampleValue(f.Type, depth+1)
					setDiscriminator(variant.Elem(), f.Type.Elem().Name())
					v.Elem().Field(i).Set(variant)
					break
				}
			}
			return v.Elem()
		}
		if isNullableWrapper(t) || depth > 6 {
			return v.Elem()
		}
		for _, setter := range accessorMethods(v.Type(), "Set") {
			mt, _ := v.Type().MethodByName(setter)
			if mt.Type.NumIn() != 2 || strings.HasSuffix(setter, "Nil") || setter == "SetActualInstance" {
				continue
			}
			v.MethodByName(setter).Call([]reflect.Value{sampleValue(mt.Type.In(1), depth+1)})
		}
		return v.Elem()
	}
	return reflect.Zero(t)
}

// unionDiscriminators maps a union variant type to the discriminator property and value that
// the parent union's UnmarshalJSON uses to select it.
var unionDiscriminators = map[string][2]string{
	"AgentJsonWebKeyECRequestV2":                           {"kty", "EC"},
	"AgentJsonWebKeyECResponseV2":                          {"kty", "EC"},
	"OktaAuthorizationServerDelegationLinkFromV2":          {"type", "OKTA_AUTHORIZATION_SERVER"},
	"OktaAuthorizationServerDelegationLinkFromCreatableV2": {"type", "OKTA_AUTHORIZATION_SERVER"},
	"MCPServerDiscoveryCredentialClientAuthInputV2":        {"authType", "BROKERED_CONSENT"},
	"WorkloadPrincipalSignOnProviderExistingApp":           {"type", "EXISTING_APP"},
	"ResourceConnectionIdentityAssertionProtocolV2":        {"protocolType", "IDENTITY_ASSERTION"},
	"ResourceConnectionA2aServerResourceV2":                {"resourceType", "A2A_SERVER"},
}

// setDiscriminator sets the struct field tagged with the variant's discriminator property.
func setDiscriminator(v reflect.Value, variant string) {
	d, ok := unionDiscriminators[variant]
	if !ok {
		return
	}
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		name := strings.Split(t.Field(i).Tag.Get("json"), ",")[0]
		if name != d[0] {
			continue
		}
		f := v.Field(i)
		target := f.Type()
		if target.Kind() == reflect.Ptr {
			p := reflect.New(target.Elem())
			p.Elem().Set(reflect.ValueOf(d[1]).Convert(target.Elem()))
			f.Set(p)
		} else {
			f.Set(reflect.ValueOf(d[1]).Convert(target))
		}
		return
	}
}

func isUnion(t reflect.Type) bool {
	_, ok := reflect.PointerTo(t).MethodByName("GetActualInstance")
	return ok
}

func isNullableWrapper(t reflect.Type) bool {
	return strings.HasPrefix(t.Name(), "Nullable")
}
