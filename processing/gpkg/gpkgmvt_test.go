package gpkg

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCleanData(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  any
		ok    bool
	}{
		{name: "blob", value: []byte("label"), want: nil, ok: true},
		{name: "empty blob", value: []byte{}, want: nil, ok: true},
		{name: "null", value: nil, want: nil, ok: true},
		{name: "integer", value: int64(7), want: int64(7), ok: true},
		{name: "real", value: 1.5, want: 1.5, ok: true},
		{name: "text", value: "label", want: "label", ok: true},
		{name: "boolean true", value: true, want: true, ok: true},
		{name: "boolean false", value: false, want: false, ok: true},
		{
			name:  "datetime",
			value: time.Date(2026, time.December, 4, 10, 0, 0, 0, time.UTC),
			want:  "2026-12-04T10:00:00Z",
			ok:    true,
		},
		{name: "unsupported slice", value: []bool{true}, want: nil, ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := cleanData(tt.value)
			assert.Equal(t, tt.ok, ok)
			assert.Equal(t, tt.want, got)
		})
	}
}
