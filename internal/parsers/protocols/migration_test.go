package protocols

import (
	"context"
	stdJSON "encoding/json"
	"testing"

	"github.com/baking-bad/bcdhub/internal/noderpc"
	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestGetBootstrapContractData(t *testing.T) {
	const (
		address = "KT1WCsbJx996ebZfutAitHYsZ8FUZFsTdaD7"
		level   = int64(1)
	)
	script := stdJSON.RawMessage(`{"code":[],"storage":{"int":"0"}}`)

	tests := []struct {
		name        string
		info        noderpc.ContractData
		fetchScript bool
		scriptErr   error
		want        stdJSON.RawMessage
		wantErr     bool
	}{
		{
			name: "script in contract info",
			info: noderpc.ContractData{RawScript: script, Balance: 10},
			want: script,
		}, {
			name:        "native contract without script",
			info:        noderpc.ContractData{Balance: 0},
			fetchScript: true,
			want:        script,
		}, {
			name:        "native contract with null script",
			info:        noderpc.ContractData{RawScript: stdJSON.RawMessage("null")},
			fetchScript: true,
			want:        script,
		}, {
			name:        "script endpoint error",
			info:        noderpc.ContractData{},
			fetchScript: true,
			scriptErr:   errors.New("not found"),
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			rpc := noderpc.NewMockINode(ctrl)

			rpc.EXPECT().GetContractData(gomock.Any(), address, level).Return(tt.info, nil).Times(1)
			if tt.fetchScript {
				var raw []byte
				if tt.scriptErr == nil {
					raw = script
				}
				rpc.EXPECT().GetRawScript(gomock.Any(), address, level).Return(raw, tt.scriptErr).Times(1)
			}

			got, err := getBootstrapContractData(context.Background(), rpc, address, level)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.JSONEq(t, string(tt.want), string(got.RawScript))
			require.Equal(t, tt.info.Balance, got.Balance)
		})
	}
}
