package validations

import (
	"reflect"
	"slices"
	"strings"

	"github.com/baking-bad/bcdhub/internal/bcd"
	"github.com/baking-bad/bcdhub/internal/bcd/consts"
	"github.com/baking-bad/bcdhub/internal/config"
	"github.com/btcsuite/btcutil/base58"
	"github.com/go-playground/validator/v10"
)

const (
	defaultMaxSize = 10
)

// Register -
func Register(v *validator.Validate, cfg config.APIConfig) error {
	if err := v.RegisterValidation("address", addressValidator()); err != nil {
		return err
	}

	if err := v.RegisterValidation("contract", contractValidator()); err != nil {
		return err
	}

	if err := v.RegisterValidation("opg", opgValidator()); err != nil {
		return err
	}

	if err := v.RegisterValidation("network", networkValidator(cfg.Networks)); err != nil {
		return err
	}

	if err := v.RegisterValidation("status", statusValidator()); err != nil {
		return err
	}

	if err := v.RegisterValidation("faversion", faVersionValidator()); err != nil {
		return err
	}

	if err := v.RegisterValidation("fill_type", fillTypeValidator()); err != nil {
		return err
	}

	if err := v.RegisterValidation("search", searchStringValidator()); err != nil {
		return err
	}

	if err := v.RegisterValidation("gt_int64_ptr", greatThanInt64PtrValidator()); err != nil {
		return err
	}

	if err := v.RegisterValidation("bcd_max_size", maxSizeValidator(cfg.PageSize)); err != nil {
		return err
	}

	if err := v.RegisterValidation("global_constant", exprHashValidator()); err != nil {
		return err
	}

	if err := v.RegisterValidation("keyhash", exprHashValidator()); err != nil {
		return err
	}

	if err := v.RegisterValidation("smart_rollup", smartRollupValidator()); err != nil {
		return err
	}

	if err := v.RegisterValidation("protocol", protocolValidator()); err != nil {
		return err
	}

	return nil
}

func addressValidator() validator.Func {
	return func(fl validator.FieldLevel) bool {
		return bcd.IsBase58Check(fl.Field().String(), bcd.IsAddress)
	}
}

func smartRollupValidator() validator.Func {
	return func(fl validator.FieldLevel) bool {
		return bcd.IsBase58Check(fl.Field().String(), bcd.IsSmartRollupHash)
	}
}

// protocolValidator accepts only protocol hashes known to bcd (see bcd.GetProtoSymLink).
func protocolValidator() validator.Func {
	return func(fl validator.FieldLevel) bool {
		_, err := bcd.GetProtoSymLink(fl.Field().String())
		return err == nil
	}
}

func contractValidator() validator.Func {
	return func(fl validator.FieldLevel) bool {
		return bcd.IsBase58Check(fl.Field().String(), bcd.IsContract)
	}
}

func networkValidator(networks []string) validator.Func {
	return func(fl validator.FieldLevel) bool {
		network := fl.Field().String()
		return slices.Contains(networks, network)
	}
}

func opgValidator() validator.Func {
	return func(fl validator.FieldLevel) bool {
		hash := fl.Field().String()
		if !strings.HasPrefix(hash, "o") || len(hash) != 51 {
			return false
		}
		_, _, err := base58.CheckDecode(hash)
		return err == nil
	}
}

func statusValidator() validator.Func {
	return func(fl validator.FieldLevel) bool {
		status := fl.Field().String()
		data := strings.Split(status, ",")
		for i := range data {
			if !slices.Contains([]string{
				consts.Applied,
				consts.Backtracked,
				consts.Failed,
				consts.Skipped,
			}, data[i]) {
				return false
			}
		}
		return true
	}
}

func faVersionValidator() validator.Func {
	return func(fl validator.FieldLevel) bool {
		version := fl.Field().String()
		return slices.Contains([]string{
			consts.FA1Tag,
			"fa12",
			consts.FA2Tag,
		}, version)
	}
}

func fillTypeValidator() validator.Func {
	return func(fl validator.FieldLevel) bool {
		fillType := fl.Field().String()
		return slices.Contains([]string{
			"empty",
			"current",
			"initial",
		}, fillType)
	}
}

func searchStringValidator() validator.Func {
	return func(fl validator.FieldLevel) bool {
		return len(fl.Field().String()) > 2 && len(fl.Field().String()) < 256
	}
}

func maxSizeValidator(maxSize int64) validator.Func {
	return func(fl validator.FieldLevel) bool {
		if maxSize == 0 {
			maxSize = defaultMaxSize
		}
		fieldValue := fl.Field().Int()
		if fieldValue < 0 {
			return false
		}
		return fieldValue <= maxSize
	}
}

func greatThanInt64PtrValidator() validator.Func {
	return func(fl validator.FieldLevel) bool {
		field := fl.Field()
		kind := field.Kind()

		currentField, currentKind, _, ok := fl.GetStructFieldOK2()
		if !ok {
			return false
		}

		switch {
		case kind == reflect.Pointer && currentKind == reflect.Pointer:
			return true
		case kind == reflect.Pointer && currentKind == reflect.Int64:
			return true
		case kind == reflect.Int64 && currentKind == reflect.Pointer:
			return true
		case kind == reflect.Int64 && currentKind == reflect.Int64:
			return field.Int() > currentField.Int()
		default:
			return false
		}
	}
}

// exprHashValidator accepts a Michelson script expression hash (expr..., 54 chars, base58check).
// Both global constant addresses and big map key hashes have this format.
func exprHashValidator() validator.Func {
	return func(fl validator.FieldLevel) bool {
		return isExprHash(fl.Field().String())
	}
}

// isExprHash reports whether s is a valid script expression hash.
func isExprHash(s string) bool {
	if !strings.HasPrefix(s, "expr") || len(s) != 54 {
		return false
	}
	_, _, err := base58.CheckDecode(s)
	return err == nil
}
