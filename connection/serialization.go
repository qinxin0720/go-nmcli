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
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"reflect"

	"github.com/godbus/dbus/v5"
)

const settingsFormatVersion = 1

// encodedVariant preserves the exact D-Bus signature of each value, so an
// exported profile can be imported without type guessing.  nmcli's keyfile
// format is a CLI presentation detail; this is the D-Bus-equivalent lossless
// representation.
type encodedVariant struct {
	Signature string `json:"signature"`
	Value     any    `json:"value"`
}

type encodedSettings struct {
	Version  int                                  `json:"version"`
	Settings map[string]map[string]encodedVariant `json:"settings"`
}

// ExportSettings writes settings as lossless JSON.
func ExportSettings(w io.Writer, settings Settings) error {
	doc := encodedSettings{
		Version:  settingsFormatVersion,
		Settings: make(map[string]map[string]encodedVariant, len(settings)),
	}
	for section, props := range settings {
		encodedProps := make(map[string]encodedVariant, len(props))
		for key, variant := range props {
			encodedProps[key] = encodeVariant(variant)
		}
		doc.Settings[section] = encodedProps
	}
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(doc)
}

// ImportSettings reads settings written by ExportSettings.
func ImportSettings(r io.Reader) (Settings, error) {
	decoder := json.NewDecoder(r)
	decoder.UseNumber()
	var doc encodedSettings
	if err := decoder.Decode(&doc); err != nil {
		return nil, fmt.Errorf("nmcli: decode settings: %w", err)
	}
	if doc.Version != settingsFormatVersion {
		return nil, fmt.Errorf("nmcli: unsupported settings format version %d", doc.Version)
	}
	out := make(Settings, len(doc.Settings))
	for section, props := range doc.Settings {
		out[section] = make(map[string]dbus.Variant, len(props))
		for key, encoded := range props {
			variant, err := decodeVariant(encoded)
			if err != nil {
				return nil, fmt.Errorf("nmcli: decode %s.%s: %w", section, key, err)
			}
			out[section][key] = variant
		}
	}
	return out, nil
}

// Export writes the profile's settings as lossless JSON.
func (c *Connection) Export(ctx context.Context, w io.Writer) error {
	settings, err := c.Settings(ctx)
	if err != nil {
		return err
	}
	return ExportSettings(w, settings)
}

// --- encoding -----------------------------------------------------------------

func encodeVariant(variant dbus.Variant) encodedVariant {
	return encodedVariant{
		Signature: variant.Signature().String(),
		Value:     encodeValue(variant.Value()),
	}
}

// encodeValue converts a decoded D-Bus value into a JSON-friendly form while
// preserving the information needed by decodeValue to rebuild its exact Go and
// D-Bus types from the variant's signature.
func encodeValue(value any) any {
	switch v := value.(type) {
	case dbus.Variant:
		return encodeVariant(v)
	case dbus.ObjectPath:
		return string(v)
	case dbus.Signature:
		return v.String()
	case []byte:
		return base64.StdEncoding.EncodeToString(v)
	}

	rv := reflect.ValueOf(value)
	if !rv.IsValid() {
		return nil
	}
	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		out := make([]any, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			out[i] = encodeValue(rv.Index(i).Interface())
		}
		return out
	case reflect.Struct:
		// godbus encodes exported struct fields as a D-Bus struct. Use the
		// same field selection so the JSON array matches the signature.
		t := rv.Type()
		out := make([]any, 0, t.NumField())
		for i := 0; i < t.NumField(); i++ {
			field := t.Field(i)
			if field.PkgPath != "" || field.Tag.Get("dbus") == "-" {
				continue
			}
			out = append(out, encodeValue(rv.Field(i).Interface()))
		}
		return out
	case reflect.Map:
		if rv.Type().Key().Kind() == reflect.String {
			out := make(map[string]any, rv.Len())
			iter := rv.MapRange()
			for iter.Next() {
				out[iter.Key().String()] = encodeValue(iter.Value().Interface())
			}
			return out
		}
		// Non-string dictionary keys cannot be JSON object keys. Pairs keep
		// their original D-Bus types instead of being stringified.
		out := make([]any, 0, rv.Len())
		iter := rv.MapRange()
		for iter.Next() {
			out = append(out, []any{encodeValue(iter.Key().Interface()), encodeValue(iter.Value().Interface())})
		}
		return out
	default:
		return value
	}
}
