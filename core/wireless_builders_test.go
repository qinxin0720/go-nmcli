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
	"strings"
	"testing"
)

// testVariantUint32 reads a uint32 property from built settings.
func testVariantUint32(t *testing.T, settings Settings, section, key string) uint32 {
	t.Helper()
	v, ok := settings[section][key]
	if !ok {
		t.Fatalf("missing %s.%s", section, key)
	}
	got, err := variantAs[uint32](v)
	if err != nil {
		t.Fatalf("decode %s.%s: %v", section, key, err)
	}
	return got
}

func TestNewWiFiConnectionOptionOrder(t *testing.T) {
	s := NewWiFiConnection("Office", "MySSID", "secret", WithWirelessHidden(true))

	// The SSID and PSK written by the builder must survive option application.
	ssid, err := variantAs[[]byte](s[settingWireless]["ssid"])
	if err != nil || string(ssid) != "MySSID" {
		t.Fatalf("ssid = %q (%v), want MySSID", ssid, err)
	}
	testVariantString(t, s, settingWirelessSecurity, "psk", "secret")

	hidden, err := variantAs[bool](s[settingWireless]["hidden"])
	if err != nil || !hidden {
		t.Fatalf("hidden = %v (%v), want true", hidden, err)
	}
}

func TestNewWEPConnection(t *testing.T) {
	s := NewWEPConnection("Legacy", "OldNet", "wepkey", 0)
	testVariantString(t, s, settingWireless, "security", settingWirelessSecurity)
	testVariantString(t, s, settingWirelessSecurity, "key-mgmt", "none")
	testVariantString(t, s, settingWirelessSecurity, "wep-key0", "wepkey")
	if got := testVariantUint32(t, s, settingWirelessSecurity, "wep-key-type"); got != 1 {
		t.Fatalf("wep-key-type = %d, want default 1", got)
	}
	if _, ok := s[settingWirelessSecurity]["psk"]; ok {
		t.Fatal("WEP profile must not carry a WPA PSK")
	}

	passphrase := NewWEPConnection("Legacy", "OldNet", "passphrase", 2)
	if got := testVariantUint32(t, passphrase, settingWirelessSecurity, "wep-key-type"); got != 2 {
		t.Fatalf("wep-key-type = %d, want 2", got)
	}
}

func TestNewHotspotOptions(t *testing.T) {
	s := NewHotspot("Hot", "MyHotspot", "secret", "wlan0", WithWirelessBand("a"), WithWirelessChannel(36))
	testVariantString(t, s, settingWireless, "mode", "ap")
	testVariantString(t, s, settingWireless, "band", "a")
	if got := testVariantUint32(t, s, settingWireless, "channel"); got != 36 {
		t.Fatalf("channel = %d, want 36", got)
	}
	testVariantString(t, s, settingConnection, "interface-name", "wlan0")
	testVariantString(t, s, settingIPv4, "method", "shared")

	// Without options the band keeps its "bg" default.
	def := NewHotspot("Hot", "MyHotspot", "", "wlan0")
	testVariantString(t, def, settingWireless, "band", "bg")
}

func TestWithPrivateUser(t *testing.T) {
	s := NewWiFiConnection("Private", "Net", "", WithPrivateUser())
	v, ok := s[settingConnection]["permissions"]
	if !ok {
		t.Fatal("connection.permissions missing")
	}
	perms, err := variantAs[[]string](v)
	if err != nil {
		t.Fatal(err)
	}
	if len(perms) != 1 {
		t.Fatalf("permissions = %v, want one entry", perms)
	}
	if !strings.HasPrefix(perms[0], "user:") || !strings.HasSuffix(perms[0], ":") {
		t.Fatalf("permissions = %v, want user:<name>:", perms)
	}
}
