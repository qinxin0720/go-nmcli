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
	"regexp"
	"testing"

	"github.com/godbus/dbus/v5"
)

func testVariantString(t *testing.T, settings Settings, section, key, want string) {
	t.Helper()
	v, ok := settings[section][key]
	if !ok {
		t.Fatalf("missing %s.%s", section, key)
	}
	got, err := variantAs[string](v)
	if err != nil {
		t.Fatalf("decode %s.%s: %v", section, key, err)
	}
	if got != want {
		t.Fatalf("%s.%s = %q, want %q", section, key, got, want)
	}
}

func TestNewWiFiConnection(t *testing.T) {
	s := NewWiFiConnection("Office", "MySSID", "secret")

	testVariantString(t, s, settingConnection, "id", "Office")
	testVariantString(t, s, settingConnection, "type", "802-11-wireless")
	if _, ok := s[settingWireless]["mode"]; ok {
		t.Fatal("NewWiFiConnection should leave mode for NM to complete")
	}
	testVariantString(t, s, settingWirelessSecurity, "key-mgmt", "wpa-psk")
	testVariantString(t, s, settingWirelessSecurity, "psk", "secret")

	ssid, ok := s[settingWireless]["ssid"]
	if !ok {
		t.Fatal("missing 802-11-wireless.ssid")
	}
	b, err := variantAs[[]byte](ssid)
	if err != nil {
		t.Fatalf("decode ssid: %v", err)
	}
	if string(b) != "MySSID" {
		t.Fatalf("ssid = %q, want MySSID", b)
	}

	uuid, ok := ConnectionUUID(s)
	if !ok {
		t.Fatal("missing connection.uuid")
	}
	if !regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`).MatchString(uuid) {
		t.Fatalf("invalid UUID %q", uuid)
	}
}

func TestNewWiFiConnectionOpen(t *testing.T) {
	s := NewWiFiConnection("Open", "Guest", "")
	if _, ok := s[settingWirelessSecurity]; ok {
		t.Fatal("open network should not have a security setting")
	}
}

func TestNewHotspot(t *testing.T) {
	s := NewHotspot("AP", "Car", "pass", "wlan0")

	testVariantString(t, s, settingWireless, "mode", "ap")
	testVariantString(t, s, settingIPv4, "method", "shared")
	testVariantString(t, s, settingIPv6, "method", "disabled")
	testVariantString(t, s, settingConnection, "interface-name", "wlan0")
}

func TestWithIPv4Manual(t *testing.T) {
	s := NewEthernetConnection("static", "eth0", WithIPv4Manual(IPv4Address{
		Address: "192.168.1.10",
		Prefix:  24,
		Gateway: "192.168.1.1",
	}), WithIPv4DNS("1.1.1.1", "8.8.8.8"))

	testVariantString(t, s, settingIPv4, "method", "manual")

	data, ok := s[settingIPv4]["address-data"]
	if !ok {
		t.Fatal("missing ipv4.address-data")
	}
	entries, err := variantAs[[]map[string]dbus.Variant](data)
	if err != nil {
		t.Fatalf("decode ipv4.address-data: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("address-data has %d entries, want 1", len(entries))
	}
	addr, err := variantAs[string](entries[0]["address"])
	if err != nil || addr != "192.168.1.10" {
		t.Fatalf("address = %q (%v), want 192.168.1.10", addr, err)
	}
	prefix, err := variantAs[uint32](entries[0]["prefix"])
	if err != nil || prefix != 24 {
		t.Fatalf("prefix = %d (%v), want 24", prefix, err)
	}
	if _, ok := entries[0]["gateway"]; ok {
		t.Fatal("gateway belongs in ipv4.gateway, not address-data")
	}
	testVariantString(t, s, settingIPv4, "gateway", "192.168.1.1")

	dns, err := variantAs[[]string](s[settingIPv4]["dns-data"])
	if err != nil {
		t.Fatalf("decode ipv4.dns-data: %v", err)
	}
	if len(dns) != 2 || dns[0] != "1.1.1.1" {
		t.Fatalf("dns = %v", dns)
	}
}

func TestNewVPNConnection(t *testing.T) {
	s := NewVPNConnection("corp", "org.freedesktop.NetworkManager.openvpn")
	testVariantString(t, s, settingConnection, "type", "vpn")
	testVariantString(t, s, settingVPN, "service-type", "org.freedesktop.NetworkManager.openvpn")
}
