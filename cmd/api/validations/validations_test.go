package validations

import (
	"testing"

	"github.com/baking-bad/bcdhub/internal/config"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
)

func TestProtocolValidator(t *testing.T) {
	v := validator.New()
	require.NoError(t, Register(v, config.APIConfig{}))

	type request struct {
		Protocol string `validate:"omitempty,protocol"`
	}

	tests := []struct {
		name     string
		protocol string
		wantErr  bool
	}{
		{name: "empty is allowed", protocol: ""},
		{name: "known protocol", protocol: "PtUSHuaiA2pg9vB3Lruk6qkuvu55J41qxECxUuNRXj3HDFmykQy"},
		{name: "sql injection probe", protocol: "2'", wantErr: true},
		{name: "unknown protocol hash", protocol: "PtXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX", wantErr: true},
		{name: "known hash with trailing byte", protocol: "PtUSHuaiA2pg9vB3Lruk6qkuvu55J41qxECxUuNRXj3HDFmykQy\x00", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := v.Struct(request{Protocol: tt.protocol})
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
