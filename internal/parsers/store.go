package parsers

import (
	"context"
	"fmt"

	"github.com/baking-bad/bcdhub/internal/models/account"
	"github.com/baking-bad/bcdhub/internal/models/bigmapdiff"
	"github.com/baking-bad/bcdhub/internal/models/block"
	"github.com/baking-bad/bcdhub/internal/models/contract"
	"github.com/baking-bad/bcdhub/internal/models/migration"
	"github.com/baking-bad/bcdhub/internal/models/operation"
	smartrollup "github.com/baking-bad/bcdhub/internal/models/smart_rollup"
	"github.com/baking-bad/bcdhub/internal/models/ticket"
	accountTypes "github.com/baking-bad/bcdhub/internal/models/types"
)

// Store -
type Store interface {
	AddBigMapStates(states ...*bigmapdiff.BigMapState)
	AddContracts(contracts ...*contract.Contract)
	AddMigrations(migrations ...*migration.Migration)
	// AddScriptUpdate - registers an in-place script update of an indexed contract together with its migration
	AddScriptUpdate(update *migration.ScriptUpdate)
	// GetScriptUpdate - returns the script update of the contract registered in this block or nil
	GetScriptUpdate(address string) *migration.ScriptUpdate
	AddOperations(operations ...*operation.Operation)
	AddGlobalConstants(constants ...*contract.GlobalConstant)
	AddSmartRollups(rollups ...*smartrollup.SmartRollup)
	AddTickets(tickets ...ticket.Ticket)
	AddTicketBalances(balances ...ticket.Balance)
	ListContracts() []*contract.Contract
	ListOperations() []*operation.Operation
	AddAccounts(accounts ...account.Account)
	MarkAccountGhost(address string)
	Save(ctx context.Context) error
	SetBlock(block *block.Block)
}

// TestStore -
type TestStore struct {
	Block           *block.Block
	BigMapState     []*bigmapdiff.BigMapState
	Contracts       []*contract.Contract
	Migrations      []*migration.Migration
	ScriptUpdates   []*migration.ScriptUpdate
	Operations      []*operation.Operation
	GlobalConstants []*contract.GlobalConstant
	SmartRollups    []*smartrollup.SmartRollup
	Tickets         map[string]*ticket.Ticket
	TicketBalances  map[string]*ticket.Balance
	Accounts        map[string]*account.Account
}

// NewTestStore -
func NewTestStore() *TestStore {
	return &TestStore{
		BigMapState:     make([]*bigmapdiff.BigMapState, 0),
		Contracts:       make([]*contract.Contract, 0),
		Migrations:      make([]*migration.Migration, 0),
		Operations:      make([]*operation.Operation, 0),
		GlobalConstants: make([]*contract.GlobalConstant, 0),
		SmartRollups:    make([]*smartrollup.SmartRollup, 0),
		Tickets:         make(map[string]*ticket.Ticket, 0),
		TicketBalances:  make(map[string]*ticket.Balance, 0),
		Accounts:        make(map[string]*account.Account),
	}
}

// AddBigMapStates -
func (store *TestStore) AddBigMapStates(states ...*bigmapdiff.BigMapState) {
	store.BigMapState = append(store.BigMapState, states...)
}

// AddContracts -
func (store *TestStore) AddContracts(contracts ...*contract.Contract) {
	store.Contracts = append(store.Contracts, contracts...)
}

// AddMigrations -
func (store *TestStore) AddMigrations(migrations ...*migration.Migration) {
	store.Migrations = append(store.Migrations, migrations...)
}

// AddScriptUpdate -
func (store *TestStore) AddScriptUpdate(update *migration.ScriptUpdate) {
	store.ScriptUpdates = append(store.ScriptUpdates, update)
	store.AddMigrations(update.Migration)
}

// GetScriptUpdate -
func (store *TestStore) GetScriptUpdate(address string) *migration.ScriptUpdate {
	for i := len(store.ScriptUpdates) - 1; i >= 0; i-- {
		if store.ScriptUpdates[i].Migration.Contract.Account.Address == address {
			return store.ScriptUpdates[i]
		}
	}
	return nil
}

// AddOperations -
func (store *TestStore) AddOperations(operations ...*operation.Operation) {
	store.Operations = append(store.Operations, operations...)
}

// AddGlobalConstants -
func (store *TestStore) AddGlobalConstants(constants ...*contract.GlobalConstant) {
	store.GlobalConstants = append(store.GlobalConstants, constants...)
}

// AddSmartRollups -
func (store *TestStore) AddSmartRollups(rollups ...*smartrollup.SmartRollup) {
	store.SmartRollups = append(store.SmartRollups, rollups...)
}

// AddAccounts -
func (store *TestStore) AddAccounts(accounts ...account.Account) {
	for i := range accounts {
		if existing, ok := store.Accounts[accounts[i].Address]; !ok {
			store.Accounts[accounts[i].Address] = &accounts[i]
		} else {
			existing.OperationsCount += accounts[i].OperationsCount
			existing.EventsCount += accounts[i].EventsCount
			existing.MigrationsCount += accounts[i].MigrationsCount
			existing.TicketUpdatesCount += accounts[i].TicketUpdatesCount
			if accounts[i].Type != accountTypes.AccountTypeUnknown {
				existing.Type = accounts[i].Type
			}
		}
	}
}

// MarkAccountGhost -
func (store *TestStore) MarkAccountGhost(address string) {
	if acc, ok := store.Accounts[address]; ok {
		acc.Type = accountTypes.AccountTypeGhost
	}
}

// AddTickets -
func (store *TestStore) AddTickets(tickets ...ticket.Ticket) {
	for i := range tickets {
		hash := tickets[i].GetHash()
		if t, ok := store.Tickets[hash]; !ok {
			store.Tickets[hash] = &tickets[i]
		} else {
			t.UpdatesCount += tickets[i].UpdatesCount
		}
	}
}

// AddTicketBalances -
func (store *TestStore) AddTicketBalances(balance ...ticket.Balance) {
	for i := range balance {
		key := fmt.Sprintf("%s_%s", balance[i].Ticket.GetHash(), balance[i].Account.Address)
		if t, ok := store.TicketBalances[key]; !ok {
			store.TicketBalances[key] = &balance[i]
		} else {
			t.Amount = t.Amount.Add(balance[i].Amount)
		}
	}
}

// ListContracts -
func (store *TestStore) ListContracts() []*contract.Contract {
	return store.Contracts
}

// ListOperations -
func (store *TestStore) ListOperations() []*operation.Operation {
	return store.Operations
}

// Save -
func (store *TestStore) Save(ctx context.Context) error {
	return nil
}

func (store *TestStore) SetBlock(block *block.Block) {
	store.Block = block
}
