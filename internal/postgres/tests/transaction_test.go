package tests

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/baking-bad/bcdhub/internal/bcd"

	"github.com/baking-bad/bcdhub/internal/models/account"
	"github.com/baking-bad/bcdhub/internal/models/bigmapdiff"
	"github.com/baking-bad/bcdhub/internal/models/contract"
	"github.com/baking-bad/bcdhub/internal/models/migration"
	"github.com/baking-bad/bcdhub/internal/models/protocol"
	"github.com/baking-bad/bcdhub/internal/models/stats"
	"github.com/baking-bad/bcdhub/internal/models/ticket"
	"github.com/baking-bad/bcdhub/internal/models/types"
	"github.com/baking-bad/bcdhub/internal/postgres/core"
	"github.com/baking-bad/bcdhub/internal/testsuite"
	"github.com/shopspring/decimal"
	"github.com/uptrace/bun"
)

func (s *StorageTestSuite) TestSave() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	tx, err := core.NewTransaction(ctx, s.storage.DB)
	s.Require().NoError(err)

	account := account.Account{
		Address: "address",
		Type:    types.AccountTypeContract,
		Level:   100,
	}
	err = tx.Save(ctx, &account)
	s.Require().NoError(err)
	s.Require().Positive(account.ID)

	err = tx.Commit()
	s.Require().NoError(err)
}

func (s *StorageTestSuite) TestMigrations() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	tx, err := core.NewTransaction(ctx, s.storage.DB)
	s.Require().NoError(err)

	m := migration.Migration{
		ProtocolID:     1,
		PrevProtocolID: 0,
		Hash:           []byte{0, 1, 2, 3, 4},
		Timestamp:      time.Now(),
		Level:          100,
		Kind:           types.MigrationKindBootstrap,
		ContractID:     1,
	}
	err = tx.Migrations(ctx, &m)
	s.Require().NoError(err)
	s.Require().Positive(m.ID)

	err = tx.Commit()
	s.Require().NoError(err)
}

func (s *StorageTestSuite) TestProtocol() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	tx, err := core.NewTransaction(ctx, s.storage.DB)
	s.Require().NoError(err)

	p := protocol.Protocol{
		Hash:       "protocol_hash",
		StartLevel: 100,
		EndLevel:   200,
		SymLink:    "symlink",
		Alias:      "alias",
		ChainID:    "chain_id",
		Constants:  &protocol.Constants{},
	}
	err = tx.Protocol(ctx, &p)
	s.Require().NoError(err)
	s.Require().Positive(p.ID)

	err = tx.Commit()
	s.Require().NoError(err)
}

func (s *StorageTestSuite) TestScriptConstants() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	tx, err := core.NewTransaction(ctx, s.storage.DB)
	s.Require().NoError(err)

	sc := []*contract.ScriptConstants{
		{
			ScriptId:         1,
			GlobalConstantId: 1,
		}, {
			ScriptId:         2,
			GlobalConstantId: 1,
		}, {
			ScriptId:         1,
			GlobalConstantId: 2,
		},
	}
	err = tx.ScriptConstant(ctx, sc...)
	s.Require().NoError(err)

	err = tx.Commit()
	s.Require().NoError(err)
}

func (s *StorageTestSuite) TestScripts() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	tx, err := core.NewTransaction(ctx, s.storage.DB)
	s.Require().NoError(err)

	sc := []*contract.Script{
		{
			Hash: "hash_1",
		}, {
			Hash: "hash_2",
		}, {
			Hash: "hash_3",
		},
	}
	err = tx.Scripts(ctx, sc...)
	s.Require().NoError(err)

	err = tx.Commit()
	s.Require().NoError(err)
}

func (s *StorageTestSuite) TestScriptsConflict() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	tx, err := core.NewTransaction(ctx, s.storage.DB)
	s.Require().NoError(err)

	update := contract.Script{
		Hash: "8436dde35bd56644cd4f40c5f26839cb8f4b51052e415da2b9fadcd9bddcb03e",
	}
	err = tx.Scripts(ctx, &update)
	s.Require().NoError(err)
	s.Require().EqualValues(5, update.ID)

	err = tx.Commit()
	s.Require().NoError(err)
}

func (s *StorageTestSuite) TestAccounts() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	tx, err := core.NewTransaction(ctx, s.storage.DB)
	s.Require().NoError(err)

	sc := []*account.Account{
		{
			Address:            "address_1",
			Type:               types.AccountTypeContract,
			Level:              100,
			TicketUpdatesCount: 2,
		}, {
			Address:         "address_12",
			Type:            types.AccountTypeSmartRollup,
			Level:           100,
			MigrationsCount: 2,
		}, {
			Address:     "address_2",
			Type:        types.AccountTypeTz,
			Level:       100,
			EventsCount: 2,
		},
	}
	err = tx.Accounts(ctx, sc...)
	s.Require().NoError(err)

	err = tx.Commit()
	s.Require().NoError(err)
}

func (s *StorageTestSuite) TestBigMapStates() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	tx, err := core.NewTransaction(ctx, s.storage.DB)
	s.Require().NoError(err)

	sc := []*bigmapdiff.BigMapState{
		{
			Key:             []byte{0, 1, 2, 3},
			KeyHash:         "hash 1",
			Ptr:             100000,
			LastUpdateLevel: 100,
			Count:           1,
			Removed:         false,
			Contract:        "contract 1",
		}, {
			Key:             []byte{0, 1, 2, 3, 4},
			KeyHash:         "hash 2",
			Ptr:             100000,
			LastUpdateLevel: 100,
			Count:           1,
			Removed:         false,
			Contract:        "contract 2",
		}, {
			Key:             []byte{0, 1, 2, 3, 5},
			KeyHash:         "hash 3",
			Ptr:             100000,
			LastUpdateLevel: 100,
			Count:           1,
			Removed:         false,
			Contract:        "contract 3"},
	}
	err = tx.BigMapStates(ctx, sc...)
	s.Require().NoError(err)

	err = tx.Commit()
	s.Require().NoError(err)

	var result []bigmapdiff.BigMapState
	err = s.storage.DB.NewSelect().Model(&result).Where("ptr = 100000").Scan(ctx)
	s.Require().NoError(err)
	s.Require().Len(result, 3)
}

func (s *StorageTestSuite) TestBabylonUpdateNonDelegator() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	tx, err := core.NewTransaction(ctx, s.storage.DB)
	s.Require().NoError(err)

	c := contract.Contract{
		ID:        2,
		BabylonID: 10,
	}

	err = tx.BabylonUpdateNonDelegator(ctx, &c)
	s.Require().NoError(err)

	err = tx.Commit()
	s.Require().NoError(err)

	var newContract contract.Contract
	err = s.storage.DB.NewSelect().Model(&newContract).Where("id = 2").Scan(ctx)
	s.Require().NoError(err)
	s.Require().EqualValues(10, newContract.BabylonID)
}

func (s *StorageTestSuite) TestJakartaVesting() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	tx, err := core.NewTransaction(ctx, s.storage.DB)
	s.Require().NoError(err)

	c := contract.Contract{
		ID: 2,
	}

	err = tx.JakartaVesting(ctx, &c)
	s.Require().NoError(err)

	err = tx.Commit()
	s.Require().NoError(err)

	var newContract contract.Contract
	err = s.storage.DB.NewSelect().Model(&newContract).Where("id = 2").Scan(ctx)
	s.Require().NoError(err)
	s.Require().EqualValues(5, newContract.JakartaID)
}

func (s *StorageTestSuite) TestJakartaUpdateNonDelegator() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	tx, err := core.NewTransaction(ctx, s.storage.DB)
	s.Require().NoError(err)

	c := contract.Contract{
		ID:        2,
		JakartaID: 100,
	}

	err = tx.JakartaUpdateNonDelegator(ctx, &c)
	s.Require().NoError(err)

	err = tx.Commit()
	s.Require().NoError(err)

	var newContract contract.Contract
	err = s.storage.DB.NewSelect().Model(&newContract).Where("id = 2").Scan(ctx)
	s.Require().NoError(err)
	s.Require().EqualValues(100, newContract.JakartaID)
}

func (s *StorageTestSuite) TestUpdateContractScript() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	tx, err := core.NewTransaction(ctx, s.storage.DB)
	s.Require().NoError(err)

	err = tx.UpdateContractScript(ctx, 2, bcd.SymLinkBabylon, 14, types.Tags(4))
	s.Require().NoError(err)

	err = tx.Commit()
	s.Require().NoError(err)

	var newContract contract.Contract
	err = s.storage.DB.NewSelect().Model(&newContract).Where("id = 2").Scan(ctx)
	s.Require().NoError(err)
	s.Require().EqualValues(2, newContract.AlphaID)
	s.Require().EqualValues(14, newContract.BabylonID)
	s.Require().EqualValues(0, newContract.JakartaID)
	s.Require().EqualValues(4, newContract.Tags)
}

func (s *StorageTestSuite) TestUpdateContractScriptUnknownSymLink() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	tx, err := core.NewTransaction(ctx, s.storage.DB)
	s.Require().NoError(err)
	defer func() { _ = tx.Rollback() }()

	err = tx.UpdateContractScript(ctx, 2, "unknown", 14, types.Tags(4))
	s.Require().Error(err)
}

func (s *StorageTestSuite) TestToJakarta() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	tx, err := core.NewTransaction(ctx, s.storage.DB)
	s.Require().NoError(err)

	err = tx.ToJakarta(ctx)
	s.Require().NoError(err)

	err = tx.Commit()
	s.Require().NoError(err)

	var newContract contract.Contract
	err = s.storage.DB.NewSelect().Model(&newContract).Where("id = 16").Scan(ctx)
	s.Require().NoError(err)
	s.Require().EqualValues(14, newContract.JakartaID)
}

func (s *StorageTestSuite) TestDeleteBigMapStates() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	tx, err := core.NewTransaction(ctx, s.storage.DB)
	s.Require().NoError(err)

	states, err := tx.DeleteBigMapStatesByContract(ctx, "KT1Pz65ssbPF7Zv9Dh7ggqUkgAYNSuJ9iia7")
	s.Require().NoError(err)

	err = tx.Commit()
	s.Require().NoError(err)
	s.Require().Len(states, 9)

	s.Require().Equal("KT1Pz65ssbPF7Zv9Dh7ggqUkgAYNSuJ9iia7", states[0].Contract)
}

func (s *StorageTestSuite) TestUpdateStats() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	tx, err := core.NewTransaction(ctx, s.storage.DB)
	s.Require().NoError(err)

	err = tx.UpdateStats(ctx, stats.Stats{
		ID:                  1,
		ContractsCount:      1,
		OperationsCount:     4,
		OriginationsCount:   1,
		TransactionsCount:   1,
		EventsCount:         1,
		SrOriginationsCount: 1,
	})
	s.Require().NoError(err)

	err = tx.Commit()
	s.Require().NoError(err)

	var stats stats.Stats
	err = s.storage.DB.NewSelect().Model(&stats).Limit(1).Scan(ctx)
	s.Require().NoError(err)
	s.Require().EqualValues(121, stats.ContractsCount)
	s.Require().EqualValues(196, stats.OperationsCount)
	s.Require().EqualValues(73, stats.TransactionsCount)
	s.Require().EqualValues(119, stats.OriginationsCount)
	s.Require().EqualValues(3, stats.EventsCount)
	s.Require().EqualValues(1, stats.SrOriginationsCount)
}

func (s *StorageTestSuite) TestTickets() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	tx, err := core.NewTransaction(ctx, s.storage.DB)
	s.Require().NoError(err)

	tickets := []*ticket.Ticket{
		{
			ContentType:  testsuite.MustHexDecode("7b227072696d223a22737472696e67227d"),
			Content:      testsuite.MustHexDecode("7b22737472696e67223a22616263227d"),
			TicketerID:   133,
			UpdatesCount: 1,
			Ticketer: account.Account{
				Address: "KT1SM849krq9FFxGWCZyc7X5GvAz8XnRmXnf",
			},
			Hash: "1e2be4e81235c6c25e245b098cb9dd9ac32c5316ee9f2b3bc4289811cf8e0b67",
		}, {
			ContentType:  testsuite.MustHexDecode("7b227072696d223a22737472696e67227d"),
			Content:      testsuite.MustHexDecode("7b22737472696e67223a22616263227d"),
			TicketerID:   132,
			UpdatesCount: 2,
			Ticketer: account.Account{
				Address: "KT1BrG24EYvtYGeGgd615Yzhvoa14BNPLZzu",
			},
			Hash: "87b52da988c2bb5b6fd8bc53d816fae03faf51dcdc6c99d90203fdcecc8ee23c",
		},
	}

	err = tx.Tickets(ctx, tickets...)
	s.Require().NoError(err)

	err = tx.Commit()
	s.Require().NoError(err)

	var received []ticket.Ticket
	err = s.storage.DB.NewSelect().Model(&received).Relation("Ticketer").Scan(ctx)
	s.Require().NoError(err)
	s.Require().Len(received, 3)
}

func (s *StorageTestSuite) TestTicketBalances() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	tx, err := core.NewTransaction(ctx, s.storage.DB)
	s.Require().NoError(err)

	err = tx.TicketBalances(ctx, &ticket.Balance{
		TicketId:  1,
		AccountId: 131,
		Amount:    decimal.RequireFromString("17"),
	}, &ticket.Balance{
		TicketId:  1,
		AccountId: 10,
		Amount:    decimal.RequireFromString("1"),
	})
	s.Require().NoError(err)

	err = tx.Commit()
	s.Require().NoError(err)

	var balances []ticket.Balance
	err = s.storage.DB.NewSelect().Model(&balances).Where("ticket_id = 1").Scan(ctx)
	s.Require().NoError(err)
	s.Require().Len(balances, 3)
}

func (s *StorageTestSuite) TestBabylonUpdateBigMapDiffs() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	tx, err := core.NewTransaction(ctx, s.storage.DB)
	s.Require().NoError(err)

	count, err := tx.BabylonUpdateBigMapDiffs(ctx, "KT1R9BdHMfGTwKnbCHii8akcB7DqzfdnD9AD", 10000)
	s.Require().NoError(err)

	err = tx.Commit()
	s.Require().NoError(err)

	s.Require().EqualValues(4, count)

	var diffs []bigmapdiff.BigMapDiff
	err = s.storage.DB.NewSelect().Model(&diffs).Where("ptr = 10000").Scan(ctx)
	s.Require().NoError(err)
	s.Require().Len(diffs, 4)
}

func (s *StorageTestSuite) TestCloseRollsBackUncommitted() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tx, err := core.NewTransaction(ctx, s.storage.DB)
	s.Require().NoError(err)

	acc := account.Account{Address: "close_rolled_back", Type: types.AccountTypeContract, Level: 100}
	s.Require().NoError(tx.Save(ctx, &acc))
	tx.Close()

	count, err := s.storage.DB.NewSelect().Model((*account.Account)(nil)).Where("address = ?", acc.Address).Count(ctx)
	s.Require().NoError(err)
	s.Require().Zero(count)
}

func (s *StorageTestSuite) TestCloseAfterCommitKeepsData() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tx, err := core.NewTransaction(ctx, s.storage.DB)
	s.Require().NoError(err)

	acc := account.Account{Address: "close_after_commit", Type: types.AccountTypeContract, Level: 100}
	s.Require().NoError(tx.Save(ctx, &acc))
	s.Require().NoError(tx.Commit())
	tx.Close()

	count, err := s.storage.DB.NewSelect().Model((*account.Account)(nil)).Where("address = ?", acc.Address).Count(ctx)
	s.Require().NoError(err)
	s.Require().EqualValues(1, count)
}

// Ticket amounts are unbounded nats; numeric(200,0) columns used to reject
// such inserts and halt the indexer on the block for good.
func (s *StorageTestSuite) TestTicketAmountsBeyond200Digits() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	huge := decimal.RequireFromString("1" + strings.Repeat("0", 250))

	tx, err := core.NewTransaction(ctx, s.storage.DB)
	s.Require().NoError(err)
	defer tx.Close()

	s.Require().NoError(tx.TicketBalances(ctx, &ticket.Balance{TicketId: 1, AccountId: 105, Amount: huge}))
	s.Require().NoError(tx.TickerUpdates(ctx, &ticket.TicketUpdate{
		TicketId:    1,
		AccountId:   105,
		OperationId: 1,
		Level:       100,
		Timestamp:   time.Now(),
		Amount:      huge,
	}))
	s.Require().NoError(tx.Commit())

	var balance ticket.Balance
	s.Require().NoError(s.storage.DB.NewSelect().Model(&balance).Where("ticket_id = 1 AND account_id = 105").Scan(ctx))
	s.Require().True(balance.Amount.Equal(huge.Add(decimal.NewFromInt(42))), balance.Amount.String())
}

// Databases created before the limit was removed get their columns widened
// by InitDatabase.
func (s *StorageTestSuite) TestInitDatabaseWidensTicketAmounts() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	tables := []string{"ticket_balances", "ticket_updates"}
	// the schema is shared by the whole suite and SetupTest reloads only the
	// fixtures: restore the columns even if this test fails before InitDatabase
	s.T().Cleanup(func() {
		for _, table := range tables {
			_, err := s.storage.DB.NewRaw(`ALTER TABLE ? ALTER COLUMN amount TYPE numeric`, bun.Ident(table)).Exec(context.Background())
			s.Require().NoError(err)
		}
	})
	for _, table := range tables {
		_, err := s.storage.DB.NewRaw(`ALTER TABLE ? ALTER COLUMN amount TYPE numeric(200,0)`, bun.Ident(table)).Exec(ctx)
		s.Require().NoError(err)
	}

	s.Require().NoError(s.storage.InitDatabase(ctx))

	for _, table := range tables {
		var precision sql.NullInt64
		err := s.storage.DB.NewRaw(
			`SELECT numeric_precision FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = ? AND column_name = 'amount'`,
			table,
		).Scan(ctx, &precision)
		s.Require().NoError(err)
		s.Require().False(precision.Valid, table)
	}
}

// Databases created before in-place script updates get the script columns of migrations
// added by InitDatabase, and their existing migrations are read with zero script ids.
func (s *StorageTestSuite) TestInitDatabaseAddsMigrationScriptColumns() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	columns := []string{"script_id", "prev_script_id"}
	// the schema is shared by the whole suite and SetupTest reloads only the
	// fixtures: restore the columns even if this test fails before InitDatabase
	s.T().Cleanup(func() {
		for _, column := range columns {
			_, err := s.storage.DB.NewRaw(`ALTER TABLE migrations ADD COLUMN IF NOT EXISTS ? bigint`, bun.Ident(column)).Exec(context.Background())
			s.Require().NoError(err)
		}
	})
	for _, column := range columns {
		_, err := s.storage.DB.NewRaw(`ALTER TABLE migrations DROP COLUMN ?`, bun.Ident(column)).Exec(ctx)
		s.Require().NoError(err)
	}

	s.Require().NoError(s.storage.InitDatabase(ctx))
	// it is idempotent
	s.Require().NoError(s.storage.InitDatabase(ctx))

	for _, column := range columns {
		var count int
		err := s.storage.DB.NewRaw(
			`SELECT count(*) FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = 'migrations' AND column_name = ?`,
			column,
		).Scan(ctx, &count)
		s.Require().NoError(err)
		s.Require().Equal(1, count, column)
	}

	var old migration.Migration
	s.Require().NoError(s.storage.DB.NewSelect().Model(&old).Where("id = 1").Scan(ctx))
	s.Require().Zero(old.ScriptID)
	s.Require().Zero(old.PrevScriptID)

	tx, err := core.NewTransaction(ctx, s.storage.DB)
	s.Require().NoError(err)
	m := migration.Migration{
		ContractID:   2,
		Level:        100,
		Timestamp:    time.Now().UTC(),
		Kind:         types.MigrationKindUpdate,
		ScriptID:     14,
		PrevScriptID: 5,
	}
	s.Require().NoError(tx.Migrations(ctx, &m))
	s.Require().NoError(tx.Commit())

	var saved migration.Migration
	s.Require().NoError(s.storage.DB.NewSelect().Model(&saved).Where("id = ?", m.ID).Scan(ctx))
	s.Require().EqualValues(14, saved.ScriptID)
	s.Require().EqualValues(5, saved.PrevScriptID)
}
