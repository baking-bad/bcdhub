package ast

import (
	stdJSON "encoding/json"
	"testing"

	"github.com/baking-bad/bcdhub/internal/bcd/consts"
	"github.com/stretchr/testify/require"
)

// Malformed scripts must be rejected with an error, never with a panic.
func TestScript_MalformedIsError(t *testing.T) {
	for name, script := range map[string]string{
		"null section":              `[null]`,
		"null section in array":     `[[null]]`,
		"null storage type":         `[{"prim":"storage","args":[null]}]`,
		"sapling_state string":      `[{"prim":"storage","args":[{"prim":"sapling_state","args":[{"string":"x"}]}]}]`,
		"sapling_state null":        `[{"prim":"storage","args":[{"prim":"sapling_state","args":[null]}]}]`,
		"sapling_state huge":        `[{"prim":"storage","args":[{"prim":"sapling_state","args":[{"int":"99999999999999999999"}]}]}]`,
		"sapling_transaction bytes": `[{"prim":"storage","args":[{"prim":"sapling_transaction","args":[{"bytes":"00"}]}]}]`,
	} {
		t.Run(name, func(t *testing.T) {
			require.NotPanics(t, func() {
				script, err := NewScript([]byte(script))
				if err != nil {
					return
				}
				_, err = script.StorageType()
				require.Error(t, err)
			})
		})
	}
}

func TestConstant_NullArgDoesNotPanic(t *testing.T) {
	script, err := NewScript([]byte(`[{"prim":"storage","args":[{"prim":"constant","args":[null]}]}]`))
	require.NoError(t, err)
	require.NotPanics(t, func() { _, _ = script.StorageType() })
}

func TestSaplingState_MemoSize(t *testing.T) {
	script, err := NewScript([]byte(`[{"prim":"storage","args":[{"prim":"sapling_state","args":[{"int":"8"}]}]}]`))
	require.NoError(t, err)
	tree, err := script.StorageType()
	require.NoError(t, err)
	require.EqualValues(t, 8, tree.Nodes[0].(*SaplingState).MemoSize)
}

func stringStorage(t *testing.T, typ string, value any) ([]byte, error) {
	t.Helper()
	script, err := NewScript([]byte(`[{"prim":"storage","args":[` + typ + `]}]`))
	require.NoError(t, err)
	tree, err := script.StorageType()
	require.NoError(t, err)
	require.NoError(t, tree.FromJSONSchema(map[string]any{tree.Nodes[0].GetName(): value}))
	return tree.ToParameters("")
}

// String values must be JSON-escaped in Micheline, and must decode back to
// the same string.
func TestDefault_ToParameters_EscapesString(t *testing.T) {
	for _, value := range []string{`a"b`, `a\b`, "a\nb", "a\tb\x01", `<a&b>`, "юникод", ""} {
		t.Run(value, func(t *testing.T) {
			b, err := stringStorage(t, `{"prim":"string"}`, value)
			require.NoError(t, err)
			require.True(t, stdJSON.Valid(b), string(b))

			var got struct {
				String *string `json:"string"`
			}
			require.NoError(t, stdJSON.Unmarshal(b, &got))
			require.NotNil(t, got.String)
			require.Equal(t, value, *got.String)
		})
	}
}

// Characters JSON does not have to escape keep their bytes.
func TestDefault_ToParameters_KeepsPlainBytes(t *testing.T) {
	b, err := stringStorage(t, `{"prim":"string"}`, `<a&b> tz1`)
	require.NoError(t, err)
	require.Equal(t, `{"string":"<a&b> tz1"}`, string(b))

	b, err = stringStorage(t, `{"prim":"bytes"}`, `0a0b`)
	require.NoError(t, err)
	require.Equal(t, `{"bytes":"0a0b"}`, string(b))
}

func TestDefault_ToParameters_NonStringValueIsValidation(t *testing.T) {
	for _, value := range []any{5.0, true, map[string]any{"x": 1}, []any{"a"}} {
		_, err := stringStorage(t, `{"prim":"string"}`, value)
		require.ErrorIs(t, err, consts.ErrValidation)
	}
}

// Values read from the chain are escaped too.
func TestDefault_ToParameters_SettledString(t *testing.T) {
	script, err := NewScript([]byte(`[{"prim":"storage","args":[{"prim":"string"}]}]`))
	require.NoError(t, err)
	tree, err := script.StorageType()
	require.NoError(t, err)
	require.NoError(t, tree.SettleFromBytes([]byte(`{"string":"q\"q\\"}`)))

	b, err := tree.ToParameters("")
	require.NoError(t, err)
	require.JSONEq(t, `{"string":"q\"q\\"}`, string(b))
}
