package operations

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/baking-bad/bcdhub/internal/bcd"
	"github.com/baking-bad/bcdhub/internal/bcd/ast"
	astContract "github.com/baking-bad/bcdhub/internal/bcd/contract"
	"github.com/baking-bad/bcdhub/internal/cache"
	"github.com/baking-bad/bcdhub/internal/config"
	"github.com/baking-bad/bcdhub/internal/models/account"
	modelsContract "github.com/baking-bad/bcdhub/internal/models/contract"
	"github.com/baking-bad/bcdhub/internal/models/migration"
	"github.com/baking-bad/bcdhub/internal/models/mock"
	mockContract "github.com/baking-bad/bcdhub/internal/models/mock/contract"
	"github.com/baking-bad/bcdhub/internal/models/operation"
	"github.com/baking-bad/bcdhub/internal/models/protocol"
	modelsTypes "github.com/baking-bad/bcdhub/internal/models/types"
	"github.com/baking-bad/bcdhub/internal/noderpc"
	"github.com/baking-bad/bcdhub/internal/parsers"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// The enshrined contract KT18oDJJKXMKhfE1bSuAPGp92pYcwVDiqsPw of tezosx_previewnet got
// the `materialize_alias` entrypoint at level 1704339 without any operation or protocol change.
func TestTransaction_refreshScript(t *testing.T) {
	const (
		address        = "KT18oDJJKXMKhfE1bSuAPGp92pYcwVDiqsPw"
		level          = int64(2016771)
		prevScriptID   = int64(5)
		contractID     = int64(7)
		materializeArg = `{"entrypoint":"materialize_alias","value":{"prim":"Pair","args":[{"string":"ethereum"},{"prim":"Pair","args":[{"string":"0xc2e97ae6ca9aafb19ce0b8bcd1f4c50285db2377"},{"prim":"None"}]}]}}`
	)

	oldRaw, err := os.ReadFile("data/rpc/script_update/old.json")
	require.NoError(t, err)
	newRaw, err := os.ReadFile("data/rpc/script_update/new.json")
	require.NoError(t, err)

	oldParser, err := astContract.NewParser(oldRaw)
	require.NoError(t, err)
	newParser, err := astContract.NewParser(newRaw)
	require.NoError(t, err)
	require.NotEqual(t, oldParser.Hash, newParser.Hash)

	oldAST := func(t *testing.T) *ast.Script {
		tree, err := ast.NewScriptWithoutCode(oldParser.CodeRaw)
		require.NoError(t, err)
		return tree
	}

	indexed := modelsContract.Contract{
		ID:        contractID,
		Account:   account.Account{ID: 1, Address: address, Type: modelsTypes.AccountTypeContract, OperationsCount: 100},
		JakartaID: prevScriptID,
		Jakarta:   modelsContract.Script{ID: prevScriptID, Hash: oldParser.Hash},
	}

	type setup struct {
		rpc       *noderpc.MockINode
		contracts *mockContract.MockRepository
		scripts   *mockContract.MockScriptRepository
		general   *mock.MockGeneralRepository
	}

	newParams := func(t *testing.T) (*ParseParams, setup) {
		ctrl := gomock.NewController(t)
		s := setup{
			rpc:       noderpc.NewMockINode(ctrl),
			contracts: mockContract.NewMockRepository(ctrl),
			scripts:   mockContract.NewMockScriptRepository(ctrl),
			general:   mock.NewMockGeneralRepository(ctrl),
		}
		s.general.EXPECT().IsRecordNotFound(gomock.Any()).DoAndReturn(func(err error) bool {
			return err == sql.ErrNoRows
		}).AnyTimes()

		ctx := &config.Context{
			Network:   modelsTypes.TezosxPreviewnet,
			RPC:       s.rpc,
			Contracts: s.contracts,
			Scripts:   s.scripts,
			Storage:   s.general,
			Cache:     cache.NewCache(s.rpc, nil, s.contracts, nil, nil),
		}
		return &ParseParams{
			ctx:      ctx,
			head:     noderpc.Header{Level: level, Timestamp: time.Now()},
			protocol: &protocol.Protocol{ID: 3, SymLink: bcd.SymLinkJakarta},
		}, s
	}

	newTx := func(t *testing.T) *operation.Operation {
		return &operation.Operation{
			Level:       level,
			Timestamp:   time.Now(),
			Status:      modelsTypes.OperationStatusApplied,
			Destination: account.Account{Address: address, Type: modelsTypes.AccountTypeContract},
			Parameters:  []byte(materializeArg),
			AST:         oldAST(t),
		}
	}

	t.Run("script updated in place", func(t *testing.T) {
		params, s := newParams(t)
		s.contracts.EXPECT().Get(gomock.Any(), address).Return(indexed, nil).Times(1)
		s.rpc.EXPECT().GetRawScript(gomock.Any(), address, level).Return(newRaw, nil).Times(1)
		s.scripts.EXPECT().ByHash(gomock.Any(), newParser.Hash).Return(modelsContract.Script{}, sql.ErrNoRows).Times(1)

		p := NewTransaction(params)
		store := parsers.NewTestStore()
		store.AddAccounts(newTx(t).Destination)

		tx := newTx(t)
		require.NoError(t, p.refreshScript(context.Background(), tx, store))
		require.NoError(t, p.getEntrypoint(tx))
		require.Equal(t, "materialize_alias", tx.Entrypoint.Str)

		require.Len(t, store.ScriptUpdates, 1)
		update := store.ScriptUpdates[0]
		require.Equal(t, bcd.SymLinkJakarta, update.SymLink)
		require.Equal(t, newParser.Hash, update.Script.Hash)
		require.Zero(t, update.Script.ID)
		require.Contains(t, update.Script.Entrypoints, "materialize_alias")
		require.EqualValues(t, level, update.Script.Level)

		require.Len(t, store.Migrations, 1)
		m := store.Migrations[0]
		require.Same(t, update.Migration, m)
		require.Equal(t, modelsTypes.MigrationKindUpdate, m.Kind)
		require.Equal(t, contractID, m.ContractID)
		require.Equal(t, prevScriptID, m.PrevScriptID)
		require.EqualValues(t, level, m.Level)

		// the store upserts the migration account by adding its counters, so the ones of the indexed account must not get there
		require.Equal(t, address, m.Contract.Account.Address)
		require.EqualValues(t, 1, m.Contract.Account.MigrationsCount)
		require.EqualValues(t, 0, m.Contract.Account.OperationsCount)

		// the next call in the same block uses the registered update without asking the node again
		next := newTx(t)
		require.NoError(t, p.refreshScript(context.Background(), next, store))
		require.NoError(t, p.getEntrypoint(next))
		require.Equal(t, "materialize_alias", next.Entrypoint.Str)
		require.Len(t, store.ScriptUpdates, 1)
		require.Len(t, store.Migrations, 1)

		// so do calls of known entrypoints and failed calls: their storage is parsed with the new script too
		known := newTx(t)
		known.Parameters = []byte(`{"entrypoint":"collect_result","value":{"bytes":"00"}}`)
		failed := newTx(t)
		failed.Status = modelsTypes.OperationStatusFailed
		for _, later := range []*operation.Operation{known, failed} {
			require.NoError(t, p.refreshScript(context.Background(), later, store))
			require.True(t, hasEntrypoint(t, later.AST, "materialize_alias"))
		}
		require.NoError(t, p.getEntrypoint(known))
		require.Equal(t, "collect_result", known.Entrypoint.Str)
	})

	t.Run("script already indexed under the new hash", func(t *testing.T) {
		params, s := newParams(t)
		s.contracts.EXPECT().Get(gomock.Any(), address).Return(indexed, nil).Times(1)
		s.rpc.EXPECT().GetRawScript(gomock.Any(), address, level).Return(newRaw, nil).Times(1)

		s.scripts.EXPECT().ByHash(gomock.Any(), newParser.Hash).Return(storedScript(t, 42, newParser), nil).Times(1)

		store := parsers.NewTestStore()
		tx := newTx(t)
		p := NewTransaction(params)
		require.NoError(t, p.refreshScript(context.Background(), tx, store))
		require.NoError(t, p.getEntrypoint(tx))
		require.Equal(t, "materialize_alias", tx.Entrypoint.Str)

		require.Len(t, store.ScriptUpdates, 1)
		require.EqualValues(t, 42, store.ScriptUpdates[0].Script.ID)
	})

	t.Run("node returns the indexed script", func(t *testing.T) {
		params, s := newParams(t)
		s.contracts.EXPECT().Get(gomock.Any(), address).Return(indexed, nil).Times(1)
		s.rpc.EXPECT().GetRawScript(gomock.Any(), address, level).Return(oldRaw, nil).Times(1)
		s.scripts.EXPECT().ByHash(gomock.Any(), oldParser.Hash).Return(storedScript(t, prevScriptID, oldParser), nil).Times(1)

		store := parsers.NewTestStore()
		tx := newTx(t)
		p := NewTransaction(params)
		require.NoError(t, p.refreshScript(context.Background(), tx, store))
		require.Empty(t, store.ScriptUpdates)
		require.Empty(t, store.Migrations)

		// the block is not stopped: the entrypoint name is kept as the node sent it
		require.NoError(t, p.getEntrypoint(tx))
		require.Equal(t, "materialize_alias", tx.Entrypoint.Str)
	})

	t.Run("cached script is older than the indexed one", func(t *testing.T) {
		// the update is committed, but the transaction got the old script from the cache
		updated := indexed
		updated.JakartaID = 42
		updated.Jakarta = modelsContract.Script{ID: 42, Hash: newParser.Hash}

		params, s := newParams(t)
		s.contracts.EXPECT().Get(gomock.Any(), address).Return(updated, nil).Times(1)
		s.rpc.EXPECT().GetRawScript(gomock.Any(), address, level).Return(newRaw, nil).Times(1)
		s.scripts.EXPECT().ByHash(gomock.Any(), newParser.Hash).Return(storedScript(t, 42, newParser), nil).Times(1)

		store := parsers.NewTestStore()
		tx := newTx(t)
		p := NewTransaction(params)
		require.NoError(t, p.refreshScript(context.Background(), tx, store))
		require.Empty(t, store.ScriptUpdates, "the indexed script is already the new one")
		require.True(t, hasEntrypoint(t, tx.AST, "materialize_alias"), "the transaction is parsed with the indexed script")
	})

	nodeErrors := []struct {
		name    string
		err     error
		wantErr bool
	}{
		{
			name:    "unavailable node fails the block",
			err:     noderpc.NewNodeUnavailiableError("node", 502),
			wantErr: true,
		}, {
			name:    "transport error fails the block",
			err:     context.DeadlineExceeded,
			wantErr: true,
		}, {
			name:    "temporary node error fails the block",
			err:     fmt.Errorf("%w: %w", noderpc.ErrNodeRPCError, noderpc.InvalidNodeResponse{Errors: []noderpc.RunCodeError{{ID: "proto.timeout", Kind: "temporary"}}}),
			wantErr: true,
		}, {
			name:    "error without a body fails the block",
			err:     fmt.Errorf("%w: %w", noderpc.ErrNodeRPCError, noderpc.InvalidNodeResponse{Raw: []byte("<html>bad gateway</html>")}),
			wantErr: true,
		}, {
			name: "not found keeps the indexed script",
			err:  fmt.Errorf("%w: %w", noderpc.ErrNodeRPCError, fmt.Errorf("%w: uri", noderpc.ErrNotFound)),
		}, {
			name: "permanent node error keeps the indexed script",
			err:  fmt.Errorf("%w: %w", noderpc.ErrNodeRPCError, noderpc.InvalidNodeResponse{Errors: []noderpc.RunCodeError{{ID: "evm_node.dev.tezosx.kernel_entrypoint_unavailable", Kind: "permanent"}}}),
		},
	}
	for _, tt := range nodeErrors {
		t.Run(tt.name, func(t *testing.T) {
			params, s := newParams(t)
			s.contracts.EXPECT().Get(gomock.Any(), address).Return(indexed, nil).Times(1)
			s.rpc.EXPECT().GetRawScript(gomock.Any(), address, level).Return(nil, tt.err).Times(1)

			store := parsers.NewTestStore()
			tx := newTx(t)
			p := NewTransaction(params)
			err := p.refreshScript(context.Background(), tx, store)
			require.Empty(t, store.ScriptUpdates)
			if tt.wantErr {
				require.ErrorIs(t, err, tt.err)
				return
			}
			require.NoError(t, err)
			require.NoError(t, p.getEntrypoint(tx))
			require.Equal(t, "materialize_alias", tx.Entrypoint.Str)
		})
	}

	t.Run("known entrypoint does not touch the node", func(t *testing.T) {
		params, _ := newParams(t)
		store := parsers.NewTestStore()
		tx := newTx(t)
		tx.Parameters = []byte(`{"entrypoint":"collect_result","value":{"bytes":"00"}}`)
		p := NewTransaction(params)
		require.NoError(t, p.refreshScript(context.Background(), tx, store))
		require.Empty(t, store.ScriptUpdates)
		require.NoError(t, p.getEntrypoint(tx))
		require.Equal(t, "collect_result", tx.Entrypoint.Str)
	})

	t.Run("failed transaction does not touch the node", func(t *testing.T) {
		params, _ := newParams(t)
		store := parsers.NewTestStore()
		tx := newTx(t)
		tx.Status = modelsTypes.OperationStatusFailed
		p := NewTransaction(params)
		require.NoError(t, p.refreshScript(context.Background(), tx, store))
		require.Empty(t, store.ScriptUpdates)
	})
}

// storedScript - the script model as ByHash returns it
func storedScript(t *testing.T, id int64, parser *astContract.Parser) modelsContract.Script {
	var raw bcd.RawScript
	require.NoError(t, json.Unmarshal(parser.CodeRaw, &raw))
	return modelsContract.Script{
		ID:        id,
		Hash:      parser.Hash,
		Code:      raw.Code,
		Parameter: raw.Parameter,
		Storage:   raw.Storage,
		Views:     raw.Views,
	}
}

func hasEntrypoint(t *testing.T, tree *ast.Script, name string) bool {
	param, err := tree.ParameterType()
	require.NoError(t, err)
	return param.FindByName(name, true) != nil
}

func TestTransaction_getEntrypoint_unknownEntrypoint(t *testing.T) {
	// before the fix the value was parsed against the whole parameter type:
	// "Or.ParseValue: expected Left or Right, got 'Pair'", and the indexer was stuck on the block
	tree, err := ast.NewScriptWithoutCode([]byte(`[{"prim":"parameter","args":[{"prim":"or","args":[{"prim":"bytes","annots":["%a"]},{"prim":"nat","annots":["%b"]}]}]},{"prim":"storage","args":[{"prim":"unit"}]},{"prim":"code","args":[[]]}]`))
	require.NoError(t, err)

	tx := &operation.Operation{
		Status:     modelsTypes.OperationStatusApplied,
		Parameters: []byte(`{"entrypoint":"c","value":{"prim":"Pair","args":[{"int":"1"},{"int":"2"}]}}`),
		AST:        tree,
	}
	p := Transaction{&ParseParams{ctx: &config.Context{Network: modelsTypes.Mainnet}}}
	require.NoError(t, p.getEntrypoint(tx))
	require.Equal(t, "c", tx.Entrypoint.Str)
}

func TestSetTags_scriptUpdate(t *testing.T) {
	const address = "KT18oDJJKXMKhfE1bSuAPGp92pYcwVDiqsPw"

	store := parsers.NewTestStore()
	require.Nil(t, scriptUpdateTags(store, address))

	store.AddScriptUpdate(&migration.ScriptUpdate{
		SymLink: bcd.SymLinkJakarta,
		Script:  modelsContract.Script{Tags: modelsTypes.NewTags([]string{modelsTypes.FA2StringTag})},
		Migration: &migration.Migration{
			Contract: modelsContract.Contract{Account: account.Account{Address: address}},
		},
	})

	tx := &operation.Operation{
		Destination: account.Account{Address: address, Type: modelsTypes.AccountTypeContract},
	}
	// the context has no cache: the tags of the update are used without reading the old ones
	require.NoError(t, setTags(context.Background(), &config.Context{}, scriptUpdateTags(store, address), tx))
	require.True(t, tx.Tags.Has(modelsTypes.FA2Tag))
}
