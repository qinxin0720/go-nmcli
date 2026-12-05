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
	"os"
	"path/filepath"
	"testing"

	"github.com/godbus/dbus/v5"
)

func TestParseConnectionSelector(t *testing.T) {
	tests := []struct {
		input string
		kind  ConnectionSelectorKind
		value string
	}{
		{"Home", SelectorID, "Home"},
		{"id:Home", SelectorID, "Home"},
		{"uuid:abc", SelectorUUID, "abc"},
		{"path:/org/freedesktop/NetworkManager/Settings/1", SelectorPath, "/org/freedesktop/NetworkManager/Settings/1"},
		{"apath:/org/freedesktop/NetworkManager/ActiveConnection/1", SelectorActivePath, "/org/freedesktop/NetworkManager/ActiveConnection/1"},
	}
	for _, tt := range tests {
		got, err := ParseConnectionSelector(tt.input)
		if err != nil {
			t.Fatalf("ParseConnectionSelector(%q): %v", tt.input, err)
		}
		if got.Kind != tt.kind || got.Value != tt.value {
			t.Fatalf("ParseConnectionSelector(%q) = %s, want %s", tt.input, got, ConnectionSelector{Kind: tt.kind, Value: tt.value})
		}
	}
	if _, err := ParseConnectionSelector("foo:bar"); err == nil {
		t.Fatal("invalid selector prefix should fail")
	}
}

func TestSettingChangeAppend(t *testing.T) {
	settings := Settings{settingIPv4: map[string]dbus.Variant{
		"dns-data": dbus.MakeVariant([]string{"1.1.1.1"}),
		"method":   dbus.MakeVariant("auto"),
	}}
	change := SettingChange{Section: settingIPv4, Property: "dns-data", Value: "8.8.8.8", Op: SettingAppend}
	if err := change.Apply(settings); err != nil {
		t.Fatal(err)
	}
	dns, err := variantAs[[]string](settings[settingIPv4]["dns-data"])
	if err != nil || len(dns) != 2 || dns[1] != "8.8.8.8" {
		t.Fatalf("dns-data = %v (%v)", dns, err)
	}

	bad := SettingChange{Section: settingIPv4, Property: "method", Value: "x", Op: SettingAppend}
	if err := bad.Apply(settings); err == nil {
		t.Fatal("appending to a scalar should fail")
	}
}

func TestUpdateArgsVariantMaps(t *testing.T) {
	update := Update2Args{Plugin: "keyfile", VersionID: 42}.VariantMap()
	if got, err := variantAs[string](update["plugin"]); err != nil || got != "keyfile" {
		t.Fatalf("plugin = %q (%v)", got, err)
	}
	if got, err := variantAs[uint64](update["version-id"]); err != nil || got != 42 {
		t.Fatalf("version-id = %d (%v)", got, err)
	}
	if _, ok := (Update2Args{}).VariantMap()["version-id"]; ok {
		t.Fatal("zero version-id should be omitted")
	}

	add := AddConnection2Args{Plugin: "ifcfg-rh"}.VariantMap()
	if got, err := variantAs[string](add["plugin"]); err != nil || got != "ifcfg-rh" {
		t.Fatalf("add plugin = %q (%v)", got, err)
	}
}

func TestConnectionFlags(t *testing.T) {
	flags := ConnectionFlagUnsaved | ConnectionFlagNMGenerated
	if !flags.Has(ConnectionFlagUnsaved) || !flags.Has(ConnectionFlagNMGenerated) {
		t.Fatal("expected both flags to be set")
	}
	if flags.Has(ConnectionFlagVolatile) {
		t.Fatal("unexpected volatile flag")
	}
}

func TestReadSecretFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secrets")
	content := "# comment\n802-11-wireless-security.psk:secret-value\nvpn.user=alice\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	changes, err := ReadSecretFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) != 2 {
		t.Fatalf("got %d changes, want 2", len(changes))
	}
	if changes[0].Section != settingWirelessSecurity || changes[0].Property != "psk" || changes[0].Value != "secret-value" {
		t.Fatalf("unexpected first change: %+v", changes[0])
	}
	if changes[1].Value != "alice" {
		t.Fatalf("unexpected second change: %+v", changes[1])
	}
}
