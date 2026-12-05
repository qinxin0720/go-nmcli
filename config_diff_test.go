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

package nmcli

import (
	"testing"

	"github.com/godbus/dbus/v5"
)

func TestDiffSettingsReportsMissingAndChangedProperties(t *testing.T) {
	current := Settings{
		"connection": {
			"id":          dbus.MakeVariant("old"),
			"autoconnect": dbus.MakeVariant(true),
		},
		"ipv4": {
			"method": dbus.MakeVariant("auto"),
		},
	}
	desired := Settings{
		"connection": {
			"id":             dbus.MakeVariant("new"),
			"autoconnect":    dbus.MakeVariant(true),
			"interface-name": dbus.MakeVariant("eth0"),
		},
		"ipv4": {
			"method": dbus.MakeVariant("manual"),
		},
	}

	changes := DiffSettings(current, desired)
	want := []SettingChange{
		{Section: "connection", Property: "id", Value: desired["connection"]["id"], Op: SettingSet},
		{Section: "connection", Property: "interface-name", Value: desired["connection"]["interface-name"], Op: SettingSet},
		{Section: "ipv4", Property: "method", Value: desired["ipv4"]["method"], Op: SettingSet},
	}
	assertSettingChanges(t, changes, want)
}

func TestDiffSettingsDoesNotRemoveExtraProperties(t *testing.T) {
	current := Settings{
		"connection": {
			"id":             dbus.MakeVariant("eth0"),
			"uuid":           dbus.MakeVariant("uuid-123"),
			"autoconnect":    dbus.MakeVariant(true),
			"interface-name": dbus.MakeVariant("eth0"),
		},
	}
	desired := Settings{
		"connection": {
			"id": dbus.MakeVariant("eth0"),
		},
	}
	if changes := DiffSettings(current, desired); len(changes) != 0 {
		t.Fatalf("unexpected changes: %+v", changes)
	}
}

func TestDiffSettingsComparesDBusSignatures(t *testing.T) {
	current := Settings{"vlan": {"id": dbus.MakeVariant(int32(10))}}
	desired := Settings{"vlan": {"id": dbus.MakeVariant(uint32(10))}}

	changes := DiffSettings(current, desired)
	want := []SettingChange{
		{Section: "vlan", Property: "id", Value: desired["vlan"]["id"], Op: SettingSet},
	}
	assertSettingChanges(t, changes, want)
}

func TestDiffEthernetConfigCanBeAppliedIdempotently(t *testing.T) {
	current := EthernetConfig{
		ID:        "eth-test",
		Interface: "eth0",
		IPv4: &IPv4Config{
			Addresses: []IPv4Address{{Address: "192.0.2.10", Prefix: 24}},
			DNS:       []string{"1.1.1.1"},
		},
	}.Settings()
	desired := EthernetConfig{
		ID:        "eth-test",
		Interface: "eth0",
		IPv4: &IPv4Config{
			Addresses: []IPv4Address{{Address: "192.0.2.10", Prefix: 24}},
			DNS:       []string{"8.8.8.8"},
		},
	}

	changes := DiffEthernetConfig(current, desired)
	want := []SettingChange{{
		Section:  "ipv4",
		Property: "dns-data",
		Value:    desired.Settings()["ipv4"]["dns-data"],
		Op:       SettingSet,
	}}
	assertSettingChanges(t, changes, want)

	if err := ApplyChanges(current, changes...); err != nil {
		t.Fatal(err)
	}
	if changes := DiffEthernetConfig(current, desired); len(changes) != 0 {
		t.Fatalf("second diff should be empty, got %+v", changes)
	}
	dns, _ := variantStrings(current["ipv4"]["dns-data"])
	if len(dns) != 1 || dns[0] != "8.8.8.8" {
		t.Fatalf("dns-data = %#v", dns)
	}
}

func TestDiffTypedConfigRejectsNil(t *testing.T) {
	if changes := DiffTypedConfig(nil, nil); len(changes) != 0 {
		t.Fatalf("nil config produced changes: %+v", changes)
	}
	var cfg *EthernetConfig
	if changes := DiffTypedConfig(nil, cfg); len(changes) != 0 {
		t.Fatalf("typed nil config produced changes: %+v", changes)
	}
}

func assertSettingChanges(t *testing.T, got, want []SettingChange) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("changes = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i].Section != want[i].Section || got[i].Property != want[i].Property ||
			got[i].Op != want[i].Op || got[i].Remove != want[i].Remove {
			t.Fatalf("change %d = %+v, want %+v", i, got[i], want[i])
		}
		gotVariant, ok := got[i].Value.(dbus.Variant)
		if !ok {
			t.Fatalf("change %d value = %T, want dbus.Variant", i, got[i].Value)
		}
		wantVariant := want[i].Value.(dbus.Variant)
		if !variantEqual(gotVariant, wantVariant) {
			t.Fatalf("change %d value = %#v, want %#v", i, gotVariant, wantVariant)
		}
	}
}
