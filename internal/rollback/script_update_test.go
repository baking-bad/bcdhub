package rollback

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

func TestManager_rollbackMigrations_scriptUpdate(t *testing.T) {
	const level = int64(2016771)

	ctrl := gomock.NewController(t)
	rb := mock.NewMockRollback(ctrl)

	rb.EXPECT().
		GetMigrations(gomock.Any(), level).
		Return([]migration.Migration{
			{
				Kind:         types.MigrationKindUpdate,
				ProtocolID:   3,
				ContractID:   7,
				Contract:     contract.Contract{AccountID: 1},
				ScriptID:     42,
				PrevScriptID: 5,
			},
			// a protocol migration update does not know the previous script
			{
				Kind:       types.MigrationKindUpdate,
				ContractID: 8,
				Contract:   contract.Contract{AccountID: 2},
			},
			{
				Kind:       types.MigrationKindBootstrap,
				ContractID: 9,
				Contract:   contract.Contract{AccountID: 3},
			},
		}, nil).
		Times(1)
	rb.EXPECT().RestoreContractScript(gomock.Any(), int64(7), int64(3), int64(42), int64(5)).Return(nil).Times(1)
	rb.EXPECT().DeleteAll(gomock.Any(), (*migration.Migration)(nil), level).Return(3, nil).Times(1)

	rCtx := rollbackContext{accountStats: make(map[int64]*account.Account)}
	require.NoError(t, Manager{rollback: rb}.rollbackMigrations(context.Background(), level, &rCtx))
	require.Len(t, rCtx.accountStats, 3)
}
