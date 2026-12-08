package ast

import (
	"bytes"
	stdJSON "encoding/json"
	"fmt"
	"strings"

	"github.com/baking-bad/bcdhub/internal/bcd/base"
	"github.com/baking-bad/bcdhub/internal/bcd/consts"
	"github.com/baking-bad/bcdhub/internal/bcd/forge"
	"github.com/baking-bad/bcdhub/internal/bcd/formatter"
	"github.com/baking-bad/bcdhub/internal/bcd/types"
	"github.com/pkg/errors"
)

// Default -
type Default struct {
	ValueKind int
	ID        int
	ArgsCount int
	Depth     int

	Annots    []string
	Prim      string
	TypeName  string
	FieldName string

	Value interface{}
}

// NewDefault -
func NewDefault(prim string, argsCount, depth int) Default {
	return Default{
		Prim:      prim,
		ArgsCount: argsCount,
		Depth:     depth,
	}
}

// MarshalJSON -
func (d Default) MarshalJSON() ([]byte, error) {
	return marshalJSON(d.Prim, d.Annots)
}

// ParseType -
func (d *Default) ParseType(node *base.Node, id *int) error {
	(*id)++
	d.ID = *id
	d.Annots = node.Annots
	d.FieldName = getAnnotation(node.Annots, consts.AnnotPrefixFieldName)
	d.TypeName = getAnnotation(node.Annots, consts.AnnotPrefixrefixTypeName)

	prim := strings.ToLower(node.Prim)

	if prim != d.Prim {
		return errors.Wrap(consts.ErrInvalidPrim, fmt.Sprintf("expected %s got %s", d.Prim, node.Prim))
	}

	if len(node.Args) != d.ArgsCount && d.ArgsCount >= 0 {
		return errors.Wrap(consts.ErrInvalidArgsCount, fmt.Sprintf("expected %d got %d", d.ArgsCount, len(node.Args)))
	}

	switch {
	case node.IntValue != nil:
		d.Prim = consts.INT
	case node.StringValue != nil:
		d.Prim = consts.STRING
	case node.BytesValue != nil:
		d.Prim = consts.BYTES
	}
	return nil
}

// String -
func (d *Default) String() string {
	var typ string
	if d.FieldName != "" {
		typ = d.FieldName
	} else if d.TypeName != "" {
		typ = d.TypeName
	}
	if d.Value != nil {
		return fmt.Sprintf("[%d] %s=%v %s\n", d.ID, d.Prim, d.Value, typ)
	}
	return fmt.Sprintf("[%d] %s %s\n", d.ID, d.Prim, typ)
}

// ParseValue -
func (d *Default) ParseValue(node *base.Node) error {
	switch {
	case node.IntValue != nil:
		d.Value = node.IntValue
		d.ValueKind = valueKindInt
	case node.StringValue != nil:
		d.Value = *node.StringValue
		d.ValueKind = valueKindString
	case node.BytesValue != nil:
		d.Value = *node.BytesValue
		d.ValueKind = valueKindBytes
	}
	return nil
}

// GetTypeName -
func (d *Default) GetTypeName() string {
	switch {
	case d.TypeName != "":
		return d.TypeName
	case d.FieldName != "":
		return d.FieldName
	default:
		return fmt.Sprintf("@%s_%d", d.Prim, d.ID)
	}
}

// ToMiguel -
func (d *Default) ToMiguel() (*MiguelNode, error) {
	name := d.GetTypeName()
	node := &MiguelNode{
		Prim: d.Prim,
		Type: strings.ToLower(d.Prim),
		Name: &name,
	}
	node.Value = d.miguelValue()

	return node, nil
}

// GetEntrypoints -
func (d *Default) GetEntrypoints() []string {
	if d.FieldName != "" {
		return []string{d.FieldName}
	}
	return []string{""}
}

// IsNamed -
func (d *Default) IsNamed() bool {
	return d.FieldName != "" || d.TypeName != ""
}

// GetName -
func (d *Default) GetName() string {
	switch {
	case d.FieldName != "":
		return d.FieldName
	case d.TypeName != "":
		return d.TypeName
	}
	return fmt.Sprintf("@%s_%d", d.Prim, d.ID)
}

// GetValue -
func (d *Default) GetValue() interface{} {
	return d.Value
}

// GetPrim -
func (d *Default) GetPrim() string {
	return d.Prim
}

// IsPrim -
func (d *Default) IsPrim(prim string) bool {
	return d.Prim == prim
}

// ToBaseNode -
func (d *Default) ToBaseNode(optimized bool) (*base.Node, error) {
	node := new(base.Node)
	switch d.ValueKind {
	case valueKindString:
		val := d.Value.(string)
		node.StringValue = &val
	case valueKindBytes:
		val := d.Value.(string)
		node.BytesValue = &val
	case valueKindInt:
		val, ok := d.Value.(*types.BigInt)
		if !ok {
			return nil, errors.Errorf("expected big int value for %s: got %v", d.GetName(), d.Value)
		}
		node.IntValue = val
	default:
		node.Prim = d.Prim
		node.Annots = d.Annots
		node.Args = make([]*base.Node, 0)
	}
	return node, nil
}

// ToJSONSchema -
func (d *Default) ToJSONSchema() (*JSONSchema, error) {
	return wrapObject(&JSONSchema{
		Prim: d.Prim,
	}), nil
}

// FromJSONSchema -
func (d *Default) FromJSONSchema(data map[string]interface{}) error {
	key := d.GetName()

	if value, ok := data[key]; ok {
		d.Value = value
		d.ValueKind = valueKindString
	}
	return nil
}

// EnrichBigMap -
func (d *Default) EnrichBigMap(bmd []*types.BigMapDiff) error {
	return nil
}

// ToParameters -
func (d *Default) ToParameters() ([]byte, error) {
	switch d.ValueKind {
	case valueKindString, valueKindBytes:
		value, ok := d.Value.(string)
		if !ok {
			return nil, errors.Wrapf(consts.ErrValidation, "expected string value for %s: got %T", d.GetName(), d.Value)
		}
		field := "string"
		if d.ValueKind == valueKindBytes {
			field = "bytes"
		}
		return literalToParameters(field, value)
	case valueKindInt:
		i, ok := d.Value.(*types.BigInt)
		if !ok {
			return nil, errors.Errorf("expected big int value for %s: got %v", d.GetName(), d.Value)
		}
		value, err := i.MarshalJSON()
		if err != nil {
			return nil, err
		}
		return []byte(fmt.Sprintf(`{"int":%s}`, value)), nil
	}
	return nil, errors.Wrapf(consts.ErrValidation, "missing value for parameter %s", d.GetName())
}

// literalToParameters builds a Micheline literal {"<field>":"<value>"} with
// the value JSON-escaped. HTML characters are kept as is, so strings without
// characters JSON must escape are encoded byte for byte as before.
func literalToParameters(field, value string) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString(`{"`)
	buf.WriteString(field)
	buf.WriteString(`":`)
	enc := stdJSON.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(value); err != nil {
		return nil, err
	}
	// Encode appends a newline after the value
	buf.Truncate(buf.Len() - 1)
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// Docs -
func (d *Default) Docs(inferredName string) ([]Typedef, string, error) {
	return []Typedef{
		{
			Name: d.GetName(),
			Type: d.Prim,
		},
	}, d.Prim, nil
}

// FindByName -
func (d *Default) FindByName(name string, isEntrypoint bool) Node {
	if d.GetName() == name {
		return d
	}
	return nil
}

// Distinguish -
func (d *Default) Distinguish(x Distinguishable) (*MiguelNode, error) {
	second, ok := x.(*Default)
	if !ok {
		return nil, nil
	}
	if d.Prim != second.Prim {
		return nil, errors.Wrapf(consts.ErrInvalidPrim, "%s != %s", d.Prim, second.Prim)
	}
	name := d.GetName()
	node := new(MiguelNode)
	node.Prim = d.Prim
	node.Type = d.Prim
	node.Name = &name
	node.Value = d.miguelValue()

	switch {
	case d.Value != nil && second.Value == nil:
		node.DiffType = MiguelKindDelete
	case d.Value == nil && second.Value != nil:
		node.DiffType = MiguelKindCreate
	case d.Value != nil && second.Value != nil:
		if valuesEqual(d.Value, second.Value) {
			return node, nil
		}
		node.From = second.miguelValue()
		node.DiffType = MiguelKindUpdate
	}
	return node, nil
}

// Compare -
func (d *Default) Compare(second Comparable) (int, error) {
	return 0, consts.ErrTypeIsNotComparable
}

// EqualType -
func (d *Default) EqualType(node Node) bool {
	if d.Prim == node.GetPrim() {
		return true
	}
	second, ok := node.(*Default)
	if !ok {
		return false
	}
	return d.ValueKind == second.ValueKind
}

// Equal -
func (d *Default) Equal(node Node) bool {
	return d.EqualType(node) && d.GetName() == node.GetName() && d.equalValue(node.GetValue())
}

func (d *Default) equalValue(value interface{}) bool {
	return valuesEqual(d.Value, value)
}

func (d *Default) miguelValue() interface{} {
	if d.Value == nil {
		return nil
	}

	if v, ok := d.Value.(*types.BigInt); ok {
		return v.String()
	}

	stringValue, ok := d.Value.(string)
	if !ok {
		return d.Value
	}

	if d.ValueKind == valueKindString {
		return d.Value
	}

	unpacked := forge.TryUnpackString(stringValue)
	if len(unpacked) == 0 {
		return d.Value
	}

	if unpacked[0].StringValue != nil {
		return *unpacked[0].StringValue
	}
	if unpacked[0].IntValue != nil {
		return unpacked[0].IntValue.String()
	}

	marshaled, err := json.MarshalToString(unpacked)
	if err != nil {
		return d.Value
	}

	formatted, err := formatter.MichelineToMichelsonInline(marshaled)
	if err != nil {
		return d.Value
	}
	return formatted
}

// FindPointers -
func (d *Default) FindPointers() map[int64]*BigMap {
	return nil
}

// GetJSONModel -
func (d *Default) GetJSONModel(model JSONModel) {
	if model == nil {
		return
	}
	model[d.GetName()] = d.Value
}
