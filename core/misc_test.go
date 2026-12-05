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

package core

import (
	"testing"

	"github.com/godbus/dbus/v5"
)

func TestSettingChangeApply(t *testing.T) {
	s := Settings{settingIPv4: map[string]dbus.Variant{"method": dbus.MakeVariant("auto")}}
	if err := ApplyChanges(s,
		SettingChange{Section: settingIPv4, Property: "method", Value: "manual"},
		SettingChange{Section: settingConnection, Property: "autoconnect", Value: false},
		SettingChange{Section: settingIPv4, Property: "gateway", Value: dbus.MakeVariant("192.168.1.1")},
	); err != nil {
		t.Fatal(err)
	}
	testVariantString(t, s, settingIPv4, "method", "manual")
	testVariantString(t, s, settingIPv4, "gateway", "192.168.1.1")
	enabled, err := variantAs[bool](s[settingConnection]["autoconnect"])
	if err != nil || enabled {
		t.Fatalf("autoconnect = %v (%v), want false", enabled, err)
	}

	if err := (SettingChange{Section: settingIPv4, Property: "gateway", Remove: true}).Apply(s); err != nil {
		t.Fatal(err)
	}
	if _, ok := s[settingIPv4]["gateway"]; ok {
		t.Fatal("gateway should have been removed")
	}
	if err := (SettingChange{Property: "x"}).Apply(s); err == nil {
		t.Fatal("empty section should be rejected")
	}
}
