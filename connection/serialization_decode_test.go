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
	"encoding/json"
	"testing"

	"github.com/godbus/dbus/v5"
)

// TestDecodeValueScalars covers every scalar branch of decodeDBusValue.
func TestDecodeValueScalars(t *testing.T) {
	tests := []struct {
		name string
		sig  string
		in   any
		want any
	}{
		{"byte", "y", json.Number("255"), uint8(255)},
		{"bool", "b", true, true},
		{"int16", "n", json.Number("-2"), int16(-2)},
		{"uint16", "q", json.Number("65000"), uint16(65000)},
		{"int32", "i", json.Number("-3"), int32(-3)},
		{"uint32", "u", json.Number("4000000000"), uint32(4000000000)},
		{"int64", "x", json.Number("-9000000000"), int64(-9000000000)},
		{"uint64", "t", json.Number("18000000000000000000"), uint64(18000000000000000000)},
		{"double", "d", 1.5, float64(1.5)},
		{"string", "s", "hello", "hello"},
		{"object-path", "o", "/a/b", dbus.ObjectPath("/a/b")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := decodeValue(tc.sig, tc.in)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("decodeValue(%q, %v) = %#v, want %#v", tc.sig, tc.in, got, tc.want)
			}
		})
	}
}

func TestDecodeValueSignature(t *testing.T) {
	got, err := decodeValue("g", "a{sv}")
	if err != nil {
		t.Fatal(err)
	}
	sig, ok := got.(dbus.Signature)
	if !ok {
		t.Fatalf("decodeValue(g) = %T, want dbus.Signature", got)
	}
	if sig.String() != "a{sv}" {
		t.Fatalf("signature = %q, want a{sv}", sig)
	}
}

func TestDecodeValueContainers(t *testing.T) {
	got, err := decodeValue("as", []any{"a", "b"})
	if err != nil {
		t.Fatal(err)
	}
	if strings, ok := got.([]string); !ok || len(strings) != 2 || strings[1] != "b" {
		t.Fatalf("decodeValue(as) = %#v, want []string{a b}", got)
	}

	got, err = decodeValue("(is)", []any{json.Number("1"), "two"})
	if err != nil {
		t.Fatal(err)
	}
	if fields, ok := got.([]any); !ok || len(fields) != 2 || fields[0] != int32(1) || fields[1] != "two" {
		t.Fatalf("decodeValue((is)) = %#v, want []any{int32(1) two}", got)
	}

	got, err = decodeValue("ay", "YWJj") // base64("abc")
	if err != nil {
		t.Fatal(err)
	}
	if b, ok := got.([]byte); !ok || string(b) != "abc" {
		t.Fatalf("decodeValue(ay) = %#v, want []byte(abc)", got)
	}

	got, err = decodeValue("a{sv}", map[string]any{
		"key": map[string]any{"signature": "s", "value": "value"},
	})
	if err != nil {
		t.Fatal(err)
	}
	m, ok := got.(map[string]dbus.Variant)
	if !ok {
		t.Fatalf("decodeValue(a{sv}) = %T, want map[string]dbus.Variant", got)
	}
	if v, err := variantAs[string](m["key"]); err != nil || v != "value" {
		t.Fatalf("variant = %v (%v), want value", v, err)
	}
}

func TestDecodeValueErrors(t *testing.T) {
	tests := []struct {
		name string
		sig  string
		in   any
	}{
		{"unsupported type", "?", 1},
		{"bool type mismatch", "b", "not-a-bool"},
		{"struct field count", "(ii)", []any{json.Number("1")}},
		{"byte array type", "ay", json.Number("5")},
		{"invalid signature value", "g", "a{"},
		{"dict with non-string JSON keys", "a{us}", map[string]any{"k": json.Number("1")}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := decodeValue(tc.sig, tc.in); err == nil {
				t.Fatalf("decodeValue(%q, %v) = nil error, want an error", tc.sig, tc.in)
			}
		})
	}
}
