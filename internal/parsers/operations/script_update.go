package operations

import (
	"context"

	"github.com/baking-bad/bcdhub/internal/bcd"
	"github.com/baking-bad/bcdhub/internal/bcd/ast"
	"github.com/baking-bad/bcdhub/internal/bcd/consts"
	"github.com/baking-bad/bcdhub/internal/bcd/types"
	"github.com/baking-bad/bcdhub/internal/models/account"
	modelsContract "github.com/baking-bad/bcdhub/internal/models/contract"
	"github.com/baking-bad/bcdhub/internal/models/migration"
	"github.com/baking-bad/bcdhub/internal/models/operation"
	modelsTypes "github.com/baking-bad/bcdhub/internal/models/types"
	"github.com/baking-bad/bcdhub/internal/noderpc"
	"github.com/baking-bad/bcdhub/internal/parsers"
	"github.com/baking-bad/bcdhub/internal/parsers/contract"
	"github.com/pkg/errors"
	"github.com/rs/zerolog/log"
)

// hasUnknownEntrypoint - true if the transaction calls an entrypoint by name which is absent in the parameter type of `tree`
func hasUnknownEntrypoint(tree *ast.Script, parameters []byte) (bool, error) {
	if tree == nil || len(parameters) == 0 {
		return false, nil
	}
	entrypoint := types.NewParameters(parameters).Entrypoint
	if entrypoint == "" || entrypoint == consts.DefaultEntrypoint {
		return false, nil
	}
	param, err := tree.ParameterType()
	if err != nil {
		return false, err
	}
	return param.FindByName(entrypoint, true) == nil, nil
}

// refreshScript - handles a script updated in place, which is how the kernel upgrades enshrined contracts:
// there is neither an operation nor a protocol change, so the indexed script just gets outdated.
// The applied transaction calling an unknown entrypoint is the sign of it. Then the script is received
// from the node at the level of the transaction, and if it differs from the indexed one, the contract
// is switched to it with an `update` migration.
// Every later transaction to the contract in the block, whatever its entrypoint, uses the new script.
// The migration level is the level of detection: the level of the upgrade itself is unknown.
//
// The transaction keeps the indexed script if the node answers that it can not serve the script.
// A transport error or an unavailable node fails the block, so it is parsed again: otherwise
// the operation would be saved without its parameters for good.
func (p Transaction) refreshScript(ctx context.Context, tx *operation.Operation, store parsers.Store) error {
	address := tx.Destination.Address
	if update := store.GetScriptUpdate(address); update != nil {
		return p.useScript(tx, update.Script)
	}

	if !tx.IsApplied() {
		return nil
	}
	unknown, err := hasUnknownEntrypoint(tx.AST, tx.Parameters)
	if err != nil || !unknown {
		return err
	}

	logger := log.With().
		Str("network", p.ctx.Network.String()).
		Str("contract", address).
		Int64("level", tx.Level).
		Logger()

	indexed, err := p.ctx.Contracts.Get(ctx, address)
	if err != nil {
		if p.ctx.Storage.IsRecordNotFound(err) {
			return nil
		}
		return err
	}

	raw, err := p.ctx.RPC.GetRawScript(ctx, address, tx.Level)
	if err != nil {
		if !isNodeAnswer(err) {
			return errors.Wrapf(err, "receiving script of %s to check whether it was updated", address)
		}
		logger.Warn().Err(err).Msg("node can't serve script to check whether it was updated")
		return nil
	}

	// BuildScript works on an origination-like operation: script, level and AST
	scriptOperation := operation.Operation{
		Level:  tx.Level,
		Script: raw,
	}
	script, err := contract.BuildScript(ctx, p.ctx, &scriptOperation)
	if err != nil {
		return errors.Wrapf(err, "parsing received script of %s", address)
	}

	prev := currentScript(&indexed, p.protocol.SymLink)
	if prev == nil {
		logger.Warn().Str("symlink", p.protocol.SymLink).Msg("indexed contract has no script of the protocol")
		return nil
	}
	if err := p.useScript(tx, script); err != nil {
		return err
	}
	// the cached script can be older than the indexed one: drop it in any case
	p.ctx.Cache.InvalidateContract(address, p.protocol.SymLink)

	if prev.Hash == script.Hash {
		return nil
	}

	// the account is already in the store as the destination, the migration only increments its counter
	indexed.Account = account.Account{
		Address:         address,
		Type:            modelsTypes.AccountTypeContract,
		Level:           tx.Level,
		LastAction:      tx.Timestamp,
		MigrationsCount: 1,
	}
	store.AddScriptUpdate(&migration.ScriptUpdate{
		SymLink: p.protocol.SymLink,
		Script:  script,
		Migration: &migration.Migration{
			ProtocolID:   p.protocol.ID,
			Level:        tx.Level,
			Timestamp:    tx.Timestamp,
			Kind:         modelsTypes.MigrationKindUpdate,
			ContractID:   indexed.ID,
			Contract:     indexed,
			PrevScriptID: prev.ID,
		},
	})
	logger.Info().
		Str("prev_hash", prev.Hash).
		Str("hash", script.Hash).
		Msg("contract script was updated in place")
	return nil
}

// scriptUpdateTags - returns the contract with the tags of its script updated in this block or nil.
// The update is not saved yet, so the cached and the indexed tags of the contract are the old ones.
func scriptUpdateTags(store parsers.Store, address string) *modelsContract.Contract {
	update := store.GetScriptUpdate(address)
	if update == nil {
		return nil
	}
	return &modelsContract.Contract{Tags: update.Script.Tags}
}

// isNodeAnswer - true if the node definitely answered that it does not serve the script: 404 or
// errors none of which is temporary (e.g. a kernel without the entrypoint for old blocks).
// Such an answer does not change on retry, unlike a transport error, an unavailable node or a temporary error.
func isNodeAnswer(err error) bool {
	if errors.Is(err, noderpc.ErrNotFound) {
		return true
	}
	var invalid noderpc.InvalidNodeResponse
	if !errors.As(err, &invalid) || len(invalid.Errors) == 0 {
		return false
	}
	for i := range invalid.Errors {
		if invalid.Errors[i].Kind == "temporary" {
			return false
		}
	}
	return true
}

// useScript - makes the transaction use `script`
func (p Transaction) useScript(tx *operation.Operation, script modelsContract.Script) error {
	full, err := script.Full()
	if err != nil {
		return err
	}
	tree, err := ast.NewScriptWithoutCode(full)
	if err != nil {
		return err
	}
	tx.Script = full
	tx.AST = tree
	return nil
}

func currentScript(c *modelsContract.Contract, symLink string) *modelsContract.Script {
	var id int64
	var script *modelsContract.Script
	switch symLink {
	case bcd.SymLinkAlpha:
		id, script = c.AlphaID, &c.Alpha
	case bcd.SymLinkBabylon:
		id, script = c.BabylonID, &c.Babylon
	case bcd.SymLinkJakarta:
		id, script = c.JakartaID, &c.Jakarta
	}
	if id == 0 || script == nil {
		return nil
	}
	return script
}
