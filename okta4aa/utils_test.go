package okta4aa

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPtrHelpers(t *testing.T) {
	now := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	require.Equal(t, true, *PtrBool(true))
	require.Equal(t, 1, *PtrInt(1))
	require.Equal(t, int32(2), *PtrInt32(2))
	require.Equal(t, int64(3), *PtrInt64(3))
	require.Equal(t, float32(4.5), *PtrFloat32(4.5))
	require.Equal(t, 5.5, *PtrFloat64(5.5))
	require.Equal(t, "s", *PtrString("s"))
	require.Equal(t, now, *PtrTime(now))
}

// nullablePrimitive is the method set every Nullable<Primitive> wrapper in utils.go shares.
type nullablePrimitive[T any] interface {
	Get() *T
	Set(*T)
	IsSet() bool
	Unset()
	json.Marshaler
	json.Unmarshaler
}

func checkNullablePrimitive[T any, N nullablePrimitive[T]](t *testing.T, newNullable func(*T) N, empty N, v T, wantJSON string) {
	t.Helper()
	n := newNullable(&v)
	require.True(t, n.IsSet())
	require.Equal(t, v, *n.Get())

	raw, err := n.MarshalJSON()
	require.NoError(t, err)
	require.JSONEq(t, wantJSON, string(raw))

	n.Unset()
	require.False(t, n.IsSet())
	require.Nil(t, n.Get())
	raw, err = n.MarshalJSON()
	require.NoError(t, err)
	require.Equal(t, "null", string(raw))

	n.Set(&v)
	require.True(t, n.IsSet())
	require.Equal(t, v, *n.Get())

	require.NoError(t, empty.UnmarshalJSON([]byte(wantJSON)))
	require.True(t, empty.IsSet())
	require.Equal(t, v, *empty.Get())
	require.Error(t, empty.UnmarshalJSON([]byte(`{"not":"a primitive"}`)))
}

func TestNullablePrimitives(t *testing.T) {
	now := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	t.Run("Bool", func(t *testing.T) { checkNullablePrimitive(t, NewNullableBool, &NullableBool{}, true, `true`) })
	t.Run("Int", func(t *testing.T) { checkNullablePrimitive(t, NewNullableInt, &NullableInt{}, 7, `7`) })
	t.Run("Int32", func(t *testing.T) { checkNullablePrimitive(t, NewNullableInt32, &NullableInt32{}, int32(7), `7`) })
	t.Run("Int64", func(t *testing.T) { checkNullablePrimitive(t, NewNullableInt64, &NullableInt64{}, int64(7), `7`) })
	t.Run("Float32", func(t *testing.T) {
		checkNullablePrimitive(t, NewNullableFloat32, &NullableFloat32{}, float32(7.5), `7.5`)
	})
	t.Run("Float64", func(t *testing.T) { checkNullablePrimitive(t, NewNullableFloat64, &NullableFloat64{}, 7.5, `7.5`) })
	t.Run("String", func(t *testing.T) { checkNullablePrimitive(t, NewNullableString, &NullableString{}, "s", `"s"`) })
	t.Run("Time", func(t *testing.T) {
		checkNullablePrimitive(t, NewNullableTime, &NullableTime{}, now, `"2025-01-02T03:04:05Z"`)
	})
}

func TestIsNilAndIsZero(t *testing.T) {
	var nilPtr *string
	var nilSlice []string
	var nilMap map[string]string
	var nilFunc func()
	var nilChan chan int
	var nilIface interface{} = nilPtr

	for name, v := range map[string]interface{}{
		"untyped nil": nil, "nil pointer": nilPtr, "nil slice": nilSlice, "nil map": nilMap,
		"nil func": nilFunc, "nil chan": nilChan, "interface holding nil pointer": nilIface, "zero array": [2]int{},
	} {
		require.True(t, IsNil(v), name)
	}
	for name, v := range map[string]interface{}{
		"string": "", "int": 0, "pointer": PtrString(""), "slice": []string{}, "array": [2]int{1, 0}, "struct": struct{}{},
	} {
		require.False(t, IsNil(v), name)
	}

	require.True(t, IsZero(nil))
	require.True(t, IsZero(""))
	require.True(t, IsZero(0))
	require.True(t, IsZero(false))
	require.True(t, IsZero(time.Time{}))
	require.False(t, IsZero("x"))
	require.False(t, IsZero(1))
	require.False(t, IsZero(true))
}

func TestStrictDecoderAndReportError(t *testing.T) {
	var v struct {
		A string `json:"a"`
	}
	require.NoError(t, newStrictDecoder([]byte(`{"a":"x"}`)).Decode(&v))
	require.Equal(t, "x", v.A)
	require.Error(t, newStrictDecoder([]byte(`{"a":"x","b":1}`)).Decode(&v))
	require.EqualError(t, reportError("bad %s %d", "value", 3), "bad value 3")
}
