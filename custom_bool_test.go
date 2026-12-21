package paddle

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCustomBoolEncoder(t *testing.T) {
	type A struct {
		B customBool  `schema:"b"`
		C *customBool `schema:"c"`
	}
	pTrue := customBool(true)
	pFalse := customBool(false)
	for _, tc := range []struct {
		name string
		data A
		key  string
		want string
	}{
		{
			name: "true",
			data: A{
				B: customBool(true),
			},
			key:  "b",
			want: "1",
		},
		{
			name: "false",
			data: A{
				B: customBool(false),
			},
			key:  "b",
			want: "0",
		},
		{
			name: "pointer of true",
			data: A{
				C: &pTrue,
			},
			key:  "c",
			want: "1",
		},
		{
			name: "pointer of false",
			data: A{
				C: &pFalse,
			},
			key:  "c",
			want: "0",
		},
		{
			name: "nil",
			data: A{
				C: nil,
			},
			key:  "c",
			want: "",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			form := url.Values{}
			require.NoError(t, encoder.Encode(tc.data, form))
			assert.Equal(t, tc.want, form.Get(tc.key))
		})
	}
}

func TestParseBool(t *testing.T) {
	_, err := parseBool("s")
	require.Error(t, err)
}

func TestCustomBoolUnmarshalJSON(t *testing.T) {
	for _, tc := range []struct {
		name    string
		data    string
		want    customBool
		wantErr bool
	}{
		{name: "true", data: `true`, want: true},
		{name: "false", data: `false`, want: false},
		{name: "one", data: `1`, want: true},
		{name: "zero", data: `0`, want: false},
		{name: "quoted one", data: `"1"`, want: true},
		{name: "quoted zero", data: `"0"`, want: false},
		{name: "garbage", data: `"yes please"`, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got customBool

			err := got.UnmarshalJSON([]byte(tc.data))

			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}
