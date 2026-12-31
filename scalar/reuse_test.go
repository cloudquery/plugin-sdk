package scalar

import (
	"net"
	"testing"

	"github.com/apache/arrow-go/v18/arrow"
	"github.com/cloudquery/plugin-sdk/v4/types"
	"github.com/stretchr/testify/require"
)

func TestSetNullOnReusedScalar(t *testing.T) {
	tests := []struct {
		name     string
		dataType arrow.DataType
		value    any
		null     any
	}{
		{name: "json nil", dataType: types.ExtensionTypes.JSON, value: `{"a":1}`, null: nil},
		{name: "json nil string pointer", dataType: types.ExtensionTypes.JSON, value: `{"a":1}`, null: (*string)(nil)},
		{name: "json empty string", dataType: types.ExtensionTypes.JSON, value: `{"a":1}`, null: ""},
		{name: "json nil bytes", dataType: types.ExtensionTypes.JSON, value: `{"a":1}`, null: []byte(nil)},
		{name: "json empty bytes", dataType: types.ExtensionTypes.JSON, value: `{"a":1}`, null: []byte{}},
		{name: "inet nil", dataType: types.ExtensionTypes.Inet, value: "192.168.0.1/24", null: nil},
		{name: "inet nil ip", dataType: types.ExtensionTypes.Inet, value: "192.168.0.1/24", null: net.IP(nil)},
		{name: "inet empty ip", dataType: types.ExtensionTypes.Inet, value: "192.168.0.1/24", null: net.IP{}},
		{name: "uuid nil", dataType: types.ExtensionTypes.UUID, value: "00000000-0000-0000-0000-000000000001", null: nil},
		{name: "list nil", dataType: arrow.ListOf(arrow.PrimitiveTypes.Int64), value: []int64{1}, null: nil},
		{name: "list nil slice", dataType: arrow.ListOf(arrow.PrimitiveTypes.Int64), value: []int64{1}, null: []int64(nil)},
		{name: "list nil slice pointer", dataType: arrow.ListOf(arrow.PrimitiveTypes.Int64), value: []int64{1}, null: (*[]int64)(nil)},
		{name: "list empty string", dataType: arrow.ListOf(arrow.PrimitiveTypes.Int64), value: []int64{1}, null: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewScalar(tt.dataType)
			require.NoError(t, s.Set(tt.value))
			require.True(t, s.IsValid())
			require.NoError(t, s.Set(tt.null))
			require.False(t, s.IsValid())
		})
	}
}
