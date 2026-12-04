package store

import (
	"context"
	"testing"

	"github.com/baking-bad/bcdhub/internal/models/account"
	"github.com/baking-bad/bcdhub/internal/models/contract"
	"github.com/baking-bad/bcdhub/internal/models/migration"
	"github.com/baking-bad/bcdhub/internal/models/mock"
	"github.com/baking-bad/bcdhub/internal/models/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestStore_saveMigrations(t *testing.T) {
	newContract := func(id int64, address string) *contract.Contract {
		return &contract.Contract{
			ID:      id,
			Account: account.Account{Address: address, Type: types.AccountTypeContract},
		}
	}

	tests := []struct {
		name       string
		contracts  []*contract.Contract
		migrations []*migration.Migration
		want       []int64
		wantErr    bool
	}{
		{
			name: "bootstrap migration holds a copy of a contract saved in this block",
			contracts: []*contract.Contract{
				newContract(11, "KT1WCsbJx996ebZfutAitHYsZ8FUZFsTdaD7"),
				newContract(12, "KT1VqarPDicMFn1ejmQqqshUkUXTCTXwmkCN"),
			},
			migrations: []*migration.Migration{
				{Kind: types.MigrationKindBootstrap, Contract: *newContract(0, "KT1VqarPDicMFn1ejmQqqshUkUXTCTXwmkCN")},
				{Kind: types.MigrationKindBootstrap, Contract: *newContract(0, "KT1WCsbJx996ebZfutAitHYsZ8FUZFsTdaD7")},
			},
			want: []int64{12, 11},
		}, {
			name: "migration of an already stored contract",
			migrations: []*migration.Migration{
				{Kind: types.MigrationKindUpdate, Contract: *newContract(5, "KT1TxqZ8QtKvLu3V3JH7Gx58n7Co8pgtpQU5")},
			},
			want: []int64{5},
		}, {
			name: "contract id already set",
			migrations: []*migration.Migration{
				{Kind: types.MigrationKindLambda, ContractID: 7},
			},
			want: []int64{7},
		}, {
			name: "unknown contract",
			migrations: []*migration.Migration{
				{Kind: types.MigrationKindBootstrap, Contract: *newContract(0, "KT1AafHA1C1vk959wvHWBispY9Y2f3fxBUUo")},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			tx := mock.NewMockTransaction(ctrl)

			store := &Store{
				Contracts:  tt.contracts,
				Migrations: tt.migrations,
			}

			if !tt.wantErr {
				matchers := make([]any, len(tt.migrations))
				for i := range matchers {
					matchers[i] = gomock.Any()
				}
				tx.EXPECT().Migrations(gomock.Any(), matchers...).Return(nil).Times(1)
			}

			err := store.saveMigrations(context.Background(), tx)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)

			got := make([]int64, len(store.Migrations))
			for i := range store.Migrations {
				got[i] = store.Migrations[i].ContractID
			}
			require.Equal(t, tt.want, got)
		})
	}
}
