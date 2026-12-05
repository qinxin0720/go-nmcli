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
	"bytes"
	"testing"

	"github.com/godbus/dbus/v5"
)

func TestSettingsRoundTrip(t *testing.T) {
	original := Settings{
		"connection": {
			"id":          dbus.MakeVariant("Home"),
			"uuid":        dbus.MakeVariant("abc-123"),
			"type":        dbus.MakeVariant("802-11-wireless"),
			"autoconnect": dbus.MakeVariant(true),
		},
		"802-11-wireless": {
			"ssid": dbus.MakeVariant([]byte("MySSID")),
		},
		"ipv4": {
			"method":   dbus.MakeVariant("manual"),
			"dns-data": dbus.MakeVariant([]string{"1.1.1.1", "8.8.8.8"}),
			"routes":   dbus.MakeVariant([]dbus.ObjectPath{dbus.ObjectPath("/org/freedesktop/NetworkManager/Devices/1")}),
			"gateway":  dbus.MakeVariant("192.168.1.1"),
			"address-data": dbus.MakeVariant([]map[string]dbus.Variant{
				{
					"address": dbus.MakeVariant("192.168.1.10"),
					"prefix":  dbus.MakeVariant(uint32(24)),
				},
			}),
		},
	}

	var buf bytes.Buffer
	if err := ExportSettings(&buf, original); err != nil {
		t.Fatal(err)
	}
	decoded, err := ImportSettings(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatal(err)
	}

	if got := settingString(decoded, "connection", "id"); got != "Home" {
		t.Fatalf("id = %q", got)
	}
	if got, err := variantAs[bool](decoded["connection"]["autoconnect"]); err != nil || !got {
		t.Fatalf("autoconnect = %v (%v)", got, err)
	}
	ssid, err := variantAs[[]byte](decoded["802-11-wireless"]["ssid"])
	if err != nil || string(ssid) != "MySSID" {
		t.Fatalf("ssid = %q (%v)", ssid, err)
	}
	dns, err := variantAs[[]string](decoded["ipv4"]["dns-data"])
	if err != nil || len(dns) != 2 || dns[0] != "1.1.1.1" {
		t.Fatalf("dns = %v (%v)", dns, err)
	}
	entries, err := variantAs[[]map[string]dbus.Variant](decoded["ipv4"]["address-data"])
	if err != nil || len(entries) != 1 {
		t.Fatalf("address-data = %v (%v)", entries, err)
	}
	if addr, _ := variantString(entries[0], "address"); addr != "192.168.1.10" {
		t.Fatalf("address = %q", addr)
	}
	if prefix, _ := variantUint32(entries[0], "prefix"); prefix != 24 {
		t.Fatalf("prefix = %d", prefix)
	}
}

type testStruct struct {
	Number uint32
	Text   string
}

func TestSettingsRoundTripExtendedSignatures(t *testing.T) {
	original := Settings{
		"test": {
			"string-map":  dbus.MakeVariant(map[string]string{"key": "value"}),
			"uint-map":    dbus.MakeVariant(map[uint32]string{7: "seven"}),
			"nested":      dbus.MakeVariant(map[string]map[string]dbus.Variant{"inner": {"flag": dbus.MakeVariant(true)}}),
			"struct":      dbus.MakeVariant(testStruct{Number: 1, Text: "two"}),
			"byte-slices": dbus.MakeVariant([][]byte{[]byte("ab"), []byte("cd")}),
			"variant":     dbus.MakeVariant(dbus.MakeVariant("nested")),
			"object-path": dbus.MakeVariant(dbus.ObjectPath("/org/freedesktop/NetworkManager")),
		},
	}

	var buf bytes.Buffer
	if err := ExportSettings(&buf, original); err != nil {
		t.Fatal(err)
	}
	decoded, err := ImportSettings(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatal(err)
	}

	for key, want := range original["test"] {
		got, ok := decoded["test"][key]
		if !ok {
			t.Fatalf("missing %s", key)
		}
		if got.Signature().String() != want.Signature().String() {
			t.Errorf("%s signature = %s, want %s", key, got.Signature(), want.Signature())
		}
	}

	stringMap, err := variantAs[map[string]string](decoded["test"]["string-map"])
	if err != nil || stringMap["key"] != "value" {
		t.Fatalf("string map = %v (%v)", stringMap, err)
	}
	uintMap, err := variantAs[map[uint32]string](decoded["test"]["uint-map"])
	if err != nil || uintMap[7] != "seven" {
		t.Fatalf("uint map = %v (%v)", uintMap, err)
	}
	byteSlices, err := variantAs[[][]byte](decoded["test"]["byte-slices"])
	if err != nil || string(byteSlices[0]) != "ab" {
		t.Fatalf("byte slices = %v (%v)", byteSlices, err)
	}
}

func TestImportSettingsRejectsUnknownVersion(t *testing.T) {
	_, err := ImportSettings(bytes.NewBufferString(`{"version":99,"settings":{}}`))
	if err == nil {
		t.Fatal("unknown version should be rejected")
	}
}

func variantString(entry map[string]dbus.Variant, key string) (string, bool) {
	v, ok := entry[key]
	if !ok {
		return "", false
	}
	s, err := variantAs[string](v)
	return s, err == nil
}

func variantUint32(entry map[string]dbus.Variant, key string) (uint32, bool) {
	v, ok := entry[key]
	if !ok {
		return 0, false
	}
	n, err := variantAs[uint32](v)
	return n, err == nil
}
