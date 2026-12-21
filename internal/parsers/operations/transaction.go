package operations

import (
	"context"
	"strings"

	"github.com/baking-bad/bcdhub/internal/bcd"
	"github.com/baking-bad/bcdhub/internal/bcd/ast"
	"github.com/baking-bad/bcdhub/internal/bcd/consts"
	"github.com/baking-bad/bcdhub/internal/bcd/types"
	"github.com/baking-bad/bcdhub/internal/models/account"
	"github.com/baking-bad/bcdhub/internal/models/operation"
	modelsTypes "github.com/baking-bad/bcdhub/internal/models/types"
	"github.com/baking-bad/bcdhub/internal/noderpc"
	"github.com/baking-bad/bcdhub/internal/parsers"
	"github.com/pkg/errors"
	"github.com/rs/zerolog/log"

	jsoniter "github.com/json-iterator/go"
)

var json = jsoniter.ConfigCompatibleWithStandardLibrary

// Transaction -
type Transaction struct {
	*ParseParams
}

// NewTransaction -
func NewTransaction(params *ParseParams) Transaction {
	return Transaction{params}
}

// Parse -
func (p Transaction) Parse(ctx context.Context, data noderpc.Operation, store parsers.Store) error {
	source := account.Account{
		Address:         data.Source,
		Type:            modelsTypes.NewAccountType(data.Source),
		Level:           p.head.Level,
		OperationsCount: 1,
		LastAction:      p.head.Timestamp,
	}

	tx := operation.Operation{
		Hash:         p.hash,
		ProtocolID:   p.protocol.ID,
		Level:        p.head.Level,
		Timestamp:    p.head.Timestamp,
		Kind:         modelsTypes.NewOperationKind(data.Kind),
		Initiator:    source,
		Source:       source,
		Fee:          data.Fee,
		Counter:      data.Counter,
		GasLimit:     data.GasLimit,
		StorageLimit: data.StorageLimit,
		Amount:       *data.Amount,
		Destination: account.Account{
			Address:         *data.Destination,
			Type:            modelsTypes.NewAccountType(*data.Destination),
			Level:           p.head.Level,
			OperationsCount: 1,
			LastAction:      p.head.Timestamp,
		},
		Delegate: account.Account{
			Address:    data.Delegate,
			Type:       modelsTypes.NewAccountType(data.Delegate),
			Level:      p.head.Level,
			LastAction: p.head.Timestamp,
		},
		Nonce:        data.Nonce,
		Parameters:   data.Parameters,
		ContentIndex: p.contentIdx,
	}

	p.fillInternal(&tx)

	parseOperationResult(data, &tx, store)

	tx.SetBurned(*p.protocol.Constants)

	store.AddOperations(&tx)
	store.AddAccounts(
		tx.Source,
		tx.Delegate,
		tx.Destination,
	)

	if err := p.markGhostReferences(ctx, &tx, store); err != nil {
		return err
	}

	switch tx.Destination.Type {
	case modelsTypes.AccountTypeContract:
		return p.parseContractParams(ctx, data, store, &tx)
	case modelsTypes.AccountTypeSmartRollup:
		return p.parseSmartRollupParams(data, &tx)
	default:
		return nil
	}
}

func (p Transaction) parseSmartRollupParams(_ noderpc.Operation, tx *operation.Operation) error {
	if len(tx.Parameters) == 0 {
		return tx.Entrypoint.Set(consts.DefaultEntrypoint)
	}

	params := types.NewParameters(tx.Parameters)
	if err := tx.Entrypoint.Set(params.Entrypoint); err != nil {
		return err
	}
	return nil
}

func (p Transaction) parseContractParams(ctx context.Context, data noderpc.Operation, store parsers.Store, tx *operation.Operation) error {
	for i := range tx.Errors {
		if tx.Errors[i].Is(consts.NonExistingContractError) {
			return nil
		}
		if tx.Errors[i].Is(consts.TezlinkError) &&
			strings.Contains(tx.Errors[i].ErrorMessage, consts.TezlinkContractDoesNotExistMarker) {
			if bcd.FindContract(tx.Errors[i].ErrorMessage) == tx.Destination.Address {
				store.MarkAccountGhost(tx.Destination.Address)
			}
			return p.getEntrypoint(tx)
		}
	}

	scriptBytes, err := p.ctx.Cache.ScriptBytes(ctx, tx.Destination.Address, p.protocol.SymLink)
	if err != nil {
		notFound := p.ctx.Storage.IsRecordNotFound(err)

		if !tx.Internal {
			if !notFound {
				return err
			}
			store.MarkAccountGhost(tx.Destination.Address)
			return nil
		}

		contracts := store.ListContracts()
		for i := range contracts {
			if tx.Destination.Address != contracts[i].Account.Address {
				continue
			}
			switch p.protocol.SymLink {
			case bcd.SymLinkAlpha:
				tx.Script, err = contracts[i].Alpha.Full()
			case bcd.SymLinkBabylon:
				tx.Script, err = contracts[i].Babylon.Full()
			case bcd.SymLinkJakarta:
				tx.Script, err = contracts[i].Jakarta.Full()
			default:
				return errors.Errorf("unknown protocol symbolic link: %s", p.protocol.SymLink)
			}
			if err != nil {
				return err
			}
		}
		if tx.Script == nil {
			if !notFound {
				return err
			}
			store.MarkAccountGhost(tx.Destination.Address)
			return p.getEntrypoint(tx)
		}
	} else {
		tx.Script = scriptBytes
	}

	tx.AST, err = ast.NewScriptWithoutCode(tx.Script)
	if err != nil {
		return err
	}

	if err := p.refreshScript(ctx, tx, store); err != nil {
		return err
	}

	if err := setTags(ctx, p.ctx, scriptUpdateTags(store, tx.Destination.Address), tx); err != nil {
		return err
	}

	if err := p.getEntrypoint(tx); err != nil {
		return err
	}
	p.stackTrace.Add(*tx)

	if tx.IsApplied() {
		if err := p.appliedHandler(ctx, data, tx, store); err != nil {
			return err
		}
	}
	return nil
}

func (p Transaction) markGhostReferences(ctx context.Context, tx *operation.Operation, store parsers.Store) error {
	addr := tx.Source.Address
	if !bcd.IsContract(addr) || addr == tx.Destination.Address {
		return nil
	}
	for _, c := range store.ListContracts() {
		if c.Account.Address == addr {
			return nil
		}
	}
	if _, err := p.ctx.Cache.ScriptBytes(ctx, addr, p.protocol.SymLink); err != nil {
		if !p.ctx.Storage.IsRecordNotFound(err) {
			return err
		}
		store.MarkAccountGhost(addr)
	}
	return nil
}

func (p Transaction) fillInternal(tx *operation.Operation) {
	if p.main == nil {
		p.main = tx
		return
	}

	tx.Counter = p.main.Counter
	tx.Hash = p.main.Hash
	tx.Level = p.main.Level
	tx.Timestamp = p.main.Timestamp
	tx.Internal = true
	tx.Initiator = p.main.Source
}

func (p Transaction) appliedHandler(ctx context.Context, item noderpc.Operation, tx *operation.Operation, store parsers.Store) error {
	if err := p.specific.StorageParser.ParseTransaction(ctx, item, tx, store); err != nil {
		return err
	}

	return NewMigration(p.ctx.Contracts).Parse(ctx, item, tx, p.protocol.Hash, store)
}

func (p Transaction) getEntrypoint(tx *operation.Operation) error {
	if len(tx.Parameters) == 0 {
		return tx.Entrypoint.Set(consts.DefaultEntrypoint)
	}

	params := types.NewParameters(tx.Parameters)
	if err := tx.Entrypoint.Set(params.Entrypoint); err != nil {
		return err
	}

	if !tx.IsApplied() || tx.AST == nil {
		return nil
	}

	param, err := tx.AST.ParameterType()
	if err != nil {
		return err
	}

	// the indexed script may be outdated (see refreshScript): parsing the value of an unknown entrypoint
	// against the whole parameter type fails, and that would stop the indexer on the block for good
	if params.Entrypoint != "" && params.Entrypoint != consts.DefaultEntrypoint && param.FindByName(params.Entrypoint, true) == nil {
		log.Warn().
			Str("network", p.ctx.Network.String()).
			Str("contract", tx.Destination.Address).
			Str("entrypoint", params.Entrypoint).
			Int64("level", tx.Level).
			Msg("entrypoint is absent in the indexed script")
		return nil
	}

	subTree, err := param.FromParameters(params)
	if err != nil {
		return err
	}

	node, entrypointName := subTree.UnwrapAndGetEntrypointName()
	if node == nil {
		return nil
	}

	return tx.Entrypoint.Set(entrypointName)
}
