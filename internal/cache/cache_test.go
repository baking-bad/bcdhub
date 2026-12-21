package cache

import (
	"context"
	"testing"

	"github.com/baking-bad/bcdhub/internal/models/contract"
	mockContract "github.com/baking-bad/bcdhub/internal/models/mock/contract"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestCache_InvalidateContract(t *testing.T) {
	const (
		address = "KT18oDJJKXMKhfE1bSuAPGp92pYcwVDiqsPw"
		symLink = "jakarta"
	)

	script := func(parameter string) contract.Script {
		return contract.Script{Parameter: []byte(parameter), Storage: []byte(`{"prim":"unit"}`), Code: []byte(`[]`)}
	}

	tests := []struct {
		name       string
		invalidate func(c *Cache)
	}{
		{
			name:       "one contract",
			invalidate: func(c *Cache) { c.InvalidateContract(address, symLink) },
		}, {
			name:       "all contracts",
			invalidate: func(c *Cache) { c.InvalidateContracts() },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			contracts := mockContract.NewMockRepository(ctrl)
			gomock.InOrder(
				contracts.EXPECT().Script(gomock.Any(), address, symLink).Return(script(`{"prim":"unit"}`), nil).Times(1),
				contracts.EXPECT().Script(gomock.Any(), address, symLink).Return(script(`{"prim":"nat"}`), nil).Times(1),
			)

			c := NewCache(nil, nil, contracts, nil, nil)
			ctx := context.Background()

			old, err := c.ScriptBytes(ctx, address, symLink)
			require.NoError(t, err)
			cached, err := c.ScriptBytes(ctx, address, symLink)
			require.NoError(t, err)
			require.Equal(t, old, cached, "served from the cache")

			tt.invalidate(c)

			updated, err := c.ScriptBytes(ctx, address, symLink)
			require.NoError(t, err)
			require.Contains(t, string(updated), `{"prim":"nat"}`)
		})
	}

	t.Run("nil cache", func(t *testing.T) {
		var c *Cache
		require.NotPanics(t, func() {
			c.InvalidateContract(address, symLink)
			c.InvalidateContracts()
		})
	})
}
