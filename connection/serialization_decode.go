// Copyright 2026 The go-nmcli Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package connection

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"

	"github.com/godbus/dbus/v5"
)

// --- decoding -----------------------------------------------------------------

func decodeVariant(encoded encodedVariant) (dbus.Variant, error) {
	signature, err := dbus.ParseSignature(encoded.Signature)
	if err != nil {
		return dbus.Variant{}, err
	}
	value, err := decodeValue(encoded.Signature, encoded.Value)
	if err != nil {
		return dbus.Variant{}, err
	}
	return dbus.MakeVariantWithSignature(value, signature), nil
}

// dbusType is a parsed single complete D-Bus type.
type dbusType struct {
	kind   byte
	elem   *dbusType  // array element or dictionary value
	key    *dbusType  // dictionary key
	fields []dbusType // struct fields
}

func decodeValue(signature string, value any) (any, error) {
	parsed, used, err := parseDBusType(signature)
	if err != nil {
		return nil, err
	}
	if used != len(signature) {
		return nil, fmt.Errorf("unsupported D-Bus signature %q", signature)
	}
	return decodeDBusValue(parsed, value)
}

// parseDBusType parses one complete type from the start of sig.
func parseDBusType(sig string) (dbusType, int, error) {
	if sig == "" {
		return dbusType{}, 0, fmt.Errorf("empty D-Bus signature")
	}
	switch sig[0] {
	case 'a':
		if len(sig) > 1 && sig[1] == '{' {
			if len(sig) < 4 || !isDBusKeyCode(sig[2]) {
				return dbusType{}, 0, fmt.Errorf("invalid D-Bus dictionary signature %q", sig)
			}
			val, used, err := parseDBusType(sig[3:])
			if err != nil {
				return dbusType{}, 0, err
			}
			if 3+used >= len(sig) || sig[3+used] != '}' {
				return dbusType{}, 0, fmt.Errorf("unterminated D-Bus dictionary signature %q", sig)
			}
			key := dbusType{kind: sig[2]}
			return dbusType{kind: '{', key: &key, elem: &val}, 4 + used, nil
		}
		elem, used, err := parseDBusType(sig[1:])
		if err != nil {
			return dbusType{}, 0, err
		}
		return dbusType{kind: 'a', elem: &elem}, 1 + used, nil
	case '(':
		fields := make([]dbusType, 0, 2)
		i := 1
		for i < len(sig) && sig[i] != ')' {
			field, used, err := parseDBusType(sig[i:])
			if err != nil {
				return dbusType{}, 0, err
			}
			fields = append(fields, field)
			i += used
		}
		if i >= len(sig) {
			return dbusType{}, 0, fmt.Errorf("unterminated D-Bus struct signature %q", sig)
		}
		return dbusType{kind: '(', fields: fields}, i + 1, nil
	default:
		if isDBusBasicCode(sig[0]) {
			return dbusType{kind: sig[0]}, 1, nil
		}
		return dbusType{}, 0, fmt.Errorf("unsupported D-Bus type %q in signature %q", sig[0], sig)
	}
}

func isDBusBasicCode(code byte) bool {
	switch code {
	case 'y', 'b', 'n', 'q', 'i', 'u', 'x', 't', 'd', 's', 'o', 'g', 'h', 'v':
		return true
	default:
		return false
	}
}

func isDBusKeyCode(code byte) bool {
	switch code {
	case 'y', 'b', 'n', 'q', 'i', 'u', 'x', 't', 'd', 's', 'o', 'g', 'h':
		return true
	default:
		return false
	}
}

// decodeDBusValue decodes one JSON value according to a parsed D-Bus type.
// Structure types dispatch to their own helpers; scalars funnel into the
// basic/text/float decoders.
func decodeDBusValue(typ dbusType, value any) (any, error) {
	switch typ.kind {
	case 'a':
		return decodeDBusArray(typ, value)
	case '{':
		return decodeDBusDict(typ, value)
	case '(':
		return decodeDBusStruct(typ, value)
	case 'v':
		return decodeDBusVariant(value)
	case 'd':
		return decodeDBusFloat(value)
	case 's', 'o', 'g':
		return decodeDBusText(typ.kind, value)
	case 'b', 'y', 'n', 'q', 'i', 'u', 'x', 't', 'h':
		return decodeDBusBasic(typ.kind, value)
	default:
		return nil, fmt.Errorf("unsupported D-Bus type %q", typ.kind)
	}
}

// decodeDBusArray decodes an array. Arrays of bytes are base64 strings; every
// other element type is decoded recursively and collected in a typed slice.
func decodeDBusArray(typ dbusType, value any) (any, error) {
	if typ.elem != nil && typ.elem.kind == 'y' {
		s, ok := value.(string)
		if !ok {
			return nil, fmt.Errorf("expected base64 byte array, got %T", value)
		}
		return base64.StdEncoding.DecodeString(s)
	}
	items, err := asJSONArray(value)
	if err != nil {
		return nil, err
	}
	out := make([]any, len(items))
	for i, item := range items {
		decoded, err := decodeDBusValue(*typ.elem, item)
		if err != nil {
			return nil, err
		}
		out[i] = decoded
	}
	return typedSlice(typ, out)
}

// decodeDBusStruct decodes a struct as []any, matching godbus's
// representation unless a concrete Go struct type is supplied by the caller.
func decodeDBusStruct(typ dbusType, value any) (any, error) {
	items, err := asJSONArray(value)
	if err != nil {
		return nil, err
	}
	if len(items) != len(typ.fields) {
		return nil, fmt.Errorf("struct has %d fields, want %d", len(items), len(typ.fields))
	}
	out := make([]any, len(items))
	for i, item := range items {
		decoded, err := decodeDBusValue(typ.fields[i], item)
		if err != nil {
			return nil, err
		}
		out[i] = decoded
	}
	return out, nil
}

// decodeDBusVariant decodes the {signature, value} object used for variants.
func decodeDBusVariant(value any) (any, error) {
	encoded, err := decodeEncodedVariant(value)
	if err != nil {
		return nil, err
	}
	return decodeVariant(encoded)
}

// decodeDBusFloat decodes a floating-point value encoded as a JSON number.
func decodeDBusFloat(value any) (any, error) {
	if f, ok := value.(float64); ok {
		return f, nil
	}
	n, err := jsonNumber(value)
	if err != nil {
		return nil, err
	}
	return strconv.ParseFloat(string(n), 64)
}

// decodeDBusText decodes strings, object paths and signatures.
func decodeDBusText(kind byte, value any) (any, error) {
	s, err := asJSONString(value)
	if err != nil {
		switch kind {
		case 'o':
			return dbus.ObjectPath(""), err
		case 'g':
			return dbus.Signature{}, err
		default:
			return s, err
		}
	}
	switch kind {
	case 'o':
		return dbus.ObjectPath(s), nil
	case 'g':
		return dbus.ParseSignature(s)
	default:
		return s, nil
	}
}

// decodeDBusBasic decodes fixed-width basic types from JSON numbers, with bool
// handled separately because it is not numeric.
func decodeDBusBasic(kind byte, value any) (any, error) {
	switch kind {
	case 'b':
		b, ok := value.(bool)
		if !ok {
			return nil, fmt.Errorf("expected bool, got %T", value)
		}
		return b, nil
	case 'y':
		n, err := jsonUint(value)
		return uint8(n), err
	case 'n':
		n, err := jsonInt(value)
		return int16(n), err
	case 'q':
		n, err := jsonUint(value)
		return uint16(n), err
	case 'i':
		n, err := jsonInt(value)
		return int32(n), err
	case 'u':
		n, err := jsonUint(value)
		return uint32(n), err
	case 'h':
		n, err := jsonUint(value)
		return uint32(n), err
	case 'x':
		return jsonInt(value)
	case 't':
		return jsonUint(value)
	default:
		return nil, fmt.Errorf("unsupported D-Bus type %q", kind)
	}
}

func decodeDBusDict(typ dbusType, value any) (any, error) {
	keyType, err := goDBusType(*typ.key)
	if err != nil {
		return nil, err
	}
	valType, err := goDBusType(*typ.elem)
	if err != nil {
		return nil, err
	}
	out := reflect.MakeMap(reflect.MapOf(keyType, valType))

	set := func(rawKey, rawVal any) error {
		key, err := decodeDBusValue(*typ.key, rawKey)
		if err != nil {
			return err
		}
		val, err := decodeDBusValue(*typ.elem, rawVal)
		if err != nil {
			return err
		}
		keyValue, err := assignableValue(key, keyType)
		if err != nil {
			return err
		}
		valValue, err := assignableValue(val, valType)
		if err != nil {
			return err
		}
		out.SetMapIndex(keyValue, valValue)
		return nil
	}

	switch items := value.(type) {
	case map[string]any:
		if keyType.Kind() != reflect.String {
			return nil, fmt.Errorf("dictionary key type %s cannot use JSON object keys", keyType)
		}
		for key, item := range items {
			if err := set(key, item); err != nil {
				return nil, err
			}
		}
	case []any:
		for _, item := range items {
			pair, ok := item.([]any)
			if !ok || len(pair) != 2 {
				return nil, fmt.Errorf("expected dictionary key/value pair, got %T", item)
			}
			if err := set(pair[0], pair[1]); err != nil {
				return nil, err
			}
		}
	case nil:
		// An empty dictionary is valid.
	default:
		return nil, fmt.Errorf("expected dictionary, got %T", value)
	}
	return out.Interface(), nil
}

func typedSlice(typ dbusType, values []any) (any, error) {
	elemType, err := goDBusType(*typ.elem)
	if err != nil {
		return nil, err
	}
	out := reflect.MakeSlice(reflect.SliceOf(elemType), len(values), len(values))
	for i, value := range values {
		v, err := assignableValue(value, elemType)
		if err != nil {
			return nil, err
		}
		out.Index(i).Set(v)
	}
	return out.Interface(), nil
}

func assignableValue(value any, target reflect.Type) (reflect.Value, error) {
	v := reflect.ValueOf(value)
	if !v.IsValid() {
		if target.Kind() == reflect.Interface {
			return reflect.Zero(target), nil
		}
		return reflect.Value{}, fmt.Errorf("cannot use nil as %s", target)
	}
	if v.Type().AssignableTo(target) {
		return v, nil
	}
	if v.Type().ConvertibleTo(target) {
		return v.Convert(target), nil
	}
	return reflect.Value{}, fmt.Errorf("cannot use %s as %s", v.Type(), target)
}

func goDBusType(typ dbusType) (reflect.Type, error) {
	switch typ.kind {
	case 'y':
		return reflect.TypeOf(uint8(0)), nil
	case 'b':
		return reflect.TypeOf(false), nil
	case 'n':
		return reflect.TypeOf(int16(0)), nil
	case 'q':
		return reflect.TypeOf(uint16(0)), nil
	case 'i':
		return reflect.TypeOf(int32(0)), nil
	case 'u', 'h':
		return reflect.TypeOf(uint32(0)), nil
	case 'x':
		return reflect.TypeOf(int64(0)), nil
	case 't':
		return reflect.TypeOf(uint64(0)), nil
	case 'd':
		return reflect.TypeOf(float64(0)), nil
	case 's':
		return reflect.TypeOf(""), nil
	case 'o':
		return reflect.TypeOf(dbus.ObjectPath("")), nil
	case 'g':
		return reflect.TypeOf(dbus.Signature{}), nil
	case 'v':
		return reflect.TypeOf(dbus.Variant{}), nil
	case 'a':
		if typ.elem != nil && typ.elem.kind == 'y' {
			return reflect.TypeOf([]byte{}), nil
		}
		elem, err := goDBusType(*typ.elem)
		if err != nil {
			return nil, err
		}
		return reflect.SliceOf(elem), nil
	case '{':
		key, err := goDBusType(*typ.key)
		if err != nil {
			return nil, err
		}
		val, err := goDBusType(*typ.elem)
		if err != nil {
			return nil, err
		}
		return reflect.MapOf(key, val), nil
	case '(':
		return reflect.TypeOf([]any{}), nil
	default:
		return nil, fmt.Errorf("unsupported D-Bus type %q", typ.kind)
	}
}

func asJSONString(value any) (string, error) {
	s, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("expected string, got %T", value)
	}
	return s, nil
}

func asJSONArray(value any) ([]any, error) {
	switch items := value.(type) {
	case []any:
		return items, nil
	case nil:
		return []any{}, nil
	default:
		return nil, fmt.Errorf("expected array, got %T", value)
	}
}

func jsonNumber(value any) (json.Number, error) {
	switch n := value.(type) {
	case json.Number:
		return n, nil
	case float64:
		return json.Number(strconv.FormatFloat(n, 'f', -1, 64)), nil
	default:
		return "", fmt.Errorf("expected number, got %T", value)
	}
}

func jsonUint(value any) (uint64, error) {
	n, err := jsonNumber(value)
	if err != nil {
		return 0, err
	}
	return strconv.ParseUint(string(n), 10, 64)
}

func jsonInt(value any) (int64, error) {
	n, err := jsonNumber(value)
	if err != nil {
		return 0, err
	}
	return strconv.ParseInt(string(n), 10, 64)
}

func decodeEncodedVariant(value any) (encodedVariant, error) {
	raw, ok := value.(map[string]any)
	if !ok {
		return encodedVariant{}, fmt.Errorf("expected encoded variant, got %T", value)
	}
	signature, err := asJSONString(raw["signature"])
	if err != nil {
		return encodedVariant{}, err
	}
	return encodedVariant{Signature: signature, Value: raw["value"]}, nil
}
