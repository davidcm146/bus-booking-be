package jsonb

import (
	"database/sql/driver"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

type payload struct {
	Name  string          `json:"name"`
	Flags map[string]bool `json:"flags"`
}

func TestJSON_Scan(t *testing.T) {
	tests := []struct {
		name    string
		src     any
		want    payload
		wantErr bool
	}{
		{"bytes", []byte(`{"name":"a","flags":{"wifi":true}}`), payload{Name: "a", Flags: map[string]bool{"wifi": true}}, false},
		{"string", `{"name":"b"}`, payload{Name: "b"}, false},
		{"sql null resets to zero value", nil, payload{}, false},
		{"invalid json", []byte(`{`), payload{}, true},
		{"unsupported type", 42, payload{}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			j := New(payload{Name: "previous"})
			err := j.Scan(tt.src)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, j.Data)
		})
	}
}

func TestJSON_Scan_ReplacesPreviousData(t *testing.T) {
	j := New(map[string]string{"vi": "cũ", "en": "old"})

	require.NoError(t, j.Scan([]byte(`{"vi":"mới"}`)))

	require.Equal(t, map[string]string{"vi": "mới"}, j.Data)
}

func TestJSON_Value(t *testing.T) {
	tests := []struct {
		name string
		j    driver.Valuer
		want any
	}{
		{"struct", New(payload{Name: "a"}), `{"name":"a","flags":null}`},
		{"map", New(map[string]string{"vi": "Huế"}), `{"vi":"Huế"}`},
		{"nil map is sql null", New(map[string]string(nil)), nil},
		{"nil pointer is sql null", New[*payload](nil), nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.j.Value()
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestJSON_MarshalJSON_IsTransparent(t *testing.T) {
	type wrapper struct {
		Name JSON[map[string]string] `json:"name"`
	}

	b, err := json.Marshal(wrapper{Name: New(map[string]string{"en": "Hue"})})
	require.NoError(t, err)
	require.JSONEq(t, `{"name":{"en":"Hue"}}`, string(b))

	var decoded wrapper
	require.NoError(t, json.Unmarshal(b, &decoded))
	require.Equal(t, "Hue", decoded.Name.Data["en"])
}

func TestJSON_GormDataType(t *testing.T) {
	require.Equal(t, "jsonb", JSON[payload]{}.GormDataType())
}
