package migration

import (
	"time"

	"github.com/baking-bad/bcdhub/internal/models/contract"
	"github.com/baking-bad/bcdhub/internal/models/types"
	"github.com/uptrace/bun"
)

// Migration -
type Migration struct {
	bun.BaseModel `bun:"migrations"`

	ID             int64 `bun:"id,pk,notnull,autoincrement"`
	ProtocolID     int64 `bun:"protocol_id,type:SMALLINT"`
	PrevProtocolID int64
	Hash           []byte
	Timestamp      time.Time `bun:"timestamp,pk,notnull"`
	Level          int64
	Kind           types.MigrationKind `bun:"kind,type:SMALLINT"`
	ContractID     int64
	Contract       contract.Contract `bun:"rel:belongs-to"`

	// ScriptID and PrevScriptID are set by an in-place script update (see ScriptUpdate):
	// the script the contract was switched to and the one it had before, so a rollback can switch it back.
	ScriptID     int64
	PrevScriptID int64
}

// GetID -
func (m *Migration) GetID() int64 {
	return m.ID
}

// TableName -
func (Migration) TableName() string {
	return "migrations"
}

// LogFields -
func (m *Migration) LogFields() map[string]interface{} {
	return map[string]interface{}{
		"id":    m.ID,
		"block": m.Level,
		"kind":  m.Kind,
	}
}

// ScriptUpdate - in-place replacement of the script of an already indexed contract.
// Enshrined contracts can be upgraded by the kernel without any operation or protocol change.
type ScriptUpdate struct {
	// Migration - the `update` migration to save, its Contract is the indexed contract.
	Migration *Migration
	// SymLink - protocol symbolic link, it chooses which script column of the contract is replaced.
	SymLink string
	// Script - the new script, its ID is zero if it is not saved yet.
	Script contract.Script
}
