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

package device

import (
	"context"
	"errors"
	"testing"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/core"
)

func TestNewBridgeConnection(t *testing.T) {
	s := NewBridgeConnection("br0", "br0")
	testVariantString(t, s, settingConnection, "id", "br0")
	testVariantString(t, s, settingConnection, "type", "bridge")
	testVariantString(t, s, settingConnection, "interface-name", "br0")
	stp, err := variantAs[bool](s[settingBridge]["stp"])
	if err != nil || !stp {
		t.Fatalf("bridge.stp = %v (%v), want true", stp, err)
	}
	testVariantString(t, s, settingIPv4, "method", "auto")
	testVariantString(t, s, settingIPv6, "method", "auto")
}

func TestNewBridgePortConnection(t *testing.T) {
	s := NewBridgePortConnection("br0-port-eth0", "eth0", "uuid-123")
	testVariantString(t, s, settingConnection, "type", "802-3-ethernet")
	testVariantString(t, s, settingConnection, "interface-name", "eth0")
	testVariantString(t, s, settingConnection, "master", "uuid-123")
	testVariantString(t, s, settingConnection, "slave-type", "bridge")
	testVariantString(t, s, settingIPv4, "method", "disabled")
	testVariantString(t, s, settingIPv6, "method", "disabled")
	if _, ok := s[settingBridgePort]; !ok {
		t.Fatal("bridge-port setting section is missing")
	}
}

func TestIPConfigApplyTo(t *testing.T) {
	cfg := &IPConfig{
		Addresses: []IPv4Address{{Address: "192.168.10.20", Prefix: 24}},
		Gateway:   "192.168.10.1",
		DNSServers: []string{
			"1.1.1.1",
			"8.8.8.8",
		},
		SearchDomains: []string{"example.test", "example.test"},
		Routes: []IPRoute{
			{Destination: "10.0.0.0", Prefix: 8, NextHop: "192.168.10.254", Metric: 100},
		},
	}
	s := Settings{}
	cfg.ApplyTo(s, settingIPv4)

	testVariantString(t, s, settingIPv4, "method", "manual")
	testVariantString(t, s, settingIPv4, "gateway", "192.168.10.1")

	dns, err := variantAs[[]string](s[settingIPv4]["dns-data"])
	if err != nil || len(dns) != 2 || dns[0] != "1.1.1.1" {
		t.Fatalf("dns-data = %v (%v)", dns, err)
	}
	search, err := variantAs[[]string](s[settingIPv4]["dns-search"])
	if err != nil || len(search) != 1 || search[0] != "example.test" {
		t.Fatalf("dns-search = %v (%v)", search, err)
	}
	routes, err := variantAs[[]map[string]dbus.Variant](s[settingIPv4]["route-data"])
	if err != nil || len(routes) != 1 {
		t.Fatalf("route-data = %v (%v)", routes, err)
	}
	if got, _ := variantString(routes[0], "dest"); got != "10.0.0.0" {
		t.Fatalf("route dest = %q", got)
	}
	if got, _ := variantString(routes[0], "next-hop"); got != "192.168.10.254" {
		t.Fatalf("route next-hop = %q", got)
	}
}

func TestIPConfigApplyToEmptyDisablesMethod(t *testing.T) {
	s := Settings{}
	var cfg *IPConfig
	cfg.ApplyTo(s, settingIPv6)
	testVariantString(t, s, settingIPv6, "method", "disabled")
}

func TestClearIPSettings(t *testing.T) {
	s := Settings{
		settingIPv4: map[string]dbus.Variant{
			"method":       dbus.MakeVariant("manual"),
			"gateway":      dbus.MakeVariant("192.168.1.1"),
			"dns-data":     dbus.MakeVariant([]string{"1.1.1.1"}),
			"address-data": dbus.MakeVariant([]map[string]dbus.Variant{}),
		},
	}
	clearIPSettings(s)
	testVariantString(t, s, settingIPv4, "method", "disabled")
	for _, key := range []string{"gateway", "dns-data", "address-data"} {
		if _, ok := s[settingIPv4][key]; ok {
			t.Fatalf("ipv4.%s should have been removed", key)
		}
	}
}

func TestIPv4FromUint32(t *testing.T) {
	if got := ipv4FromUint32(16781740).String(); got != "172.17.0.1" {
		t.Fatalf("ipv4FromUint32(16781740) = %s, want 172.17.0.1", got)
	}
	if got := ipv4FromUint32(0x0100007f).String(); got != "127.0.0.1" {
		t.Fatalf("ipv4FromUint32(0x0100007f) = %s, want 127.0.0.1", got)
	}
}

func TestConfigWithoutLinkLocal(t *testing.T) {
	cfg := &IPConfigs{
		V4: &IPConfig{Addresses: []IPv4Address{{Address: "192.168.1.10", Prefix: 24}}},
		V6: &IPConfig{
			Addresses: []IPv4Address{
				{Address: "fe80::1", Prefix: 64},
				{Address: "2001:db8::1", Prefix: 64},
			},
			Routes: []IPRoute{
				{Destination: "fe80::", Prefix: 64},
				{Destination: "2001:db8::", Prefix: 64},
			},
		},
	}
	got := configWithoutLinkLocal(cfg)
	if got == nil {
		t.Fatal("expected non-link-local config to survive")
	}
	if got.V6 == nil || len(got.V6.Addresses) != 1 || got.V6.Addresses[0].Address != "2001:db8::1" {
		t.Fatalf("unexpected IPv6 addresses: %+v", got.V6)
	}
	if len(got.V6.Routes) != 1 || got.V6.Routes[0].Destination != "2001:db8::" {
		t.Fatalf("unexpected IPv6 routes: %+v", got.V6.Routes)
	}
	if configWithoutLinkLocal(&IPConfigs{
		V6: &IPConfig{Addresses: []IPv4Address{{Address: "fe80::1", Prefix: 64}}},
	}) != nil {
		t.Fatal("link-local-only config should be dropped")
	}
}

func TestIPConflictError(t *testing.T) {
	err := &IPConflictError{Conflicts: []IPConflict{
		{Kind: IPConflictBridgeConfigured, Message: "bridge already has address 192.168.1.10"},
		{Kind: IPConflictAddressInUse, Message: "address 192.168.1.10 is in use"},
	}}
	if !errors.Is(err, ErrIPConflict) {
		t.Fatal("IPConflictError should match ErrIPConflict")
	}
	if !IsIPConflict(err) {
		t.Fatal("IsIPConflict should report true")
	}
	if got := err.Error(); got == "" {
		t.Fatal("empty conflict error message")
	}
}

func TestNewBridgeHandle(t *testing.T) {
	c := core.NewWithObjects(nil, nil)
	path := dbus.ObjectPath("/org/freedesktop/NetworkManager/Devices/42")
	b := NewBridge(c, path)
	if b == nil {
		t.Fatal("NewBridge returned nil")
	}
	if b.Device == nil || b.Device.Path != path {
		t.Fatalf("NewBridge device = %+v, want path %s", b.Device, path)
	}
	if b.c != c {
		t.Fatal("NewBridge did not keep the connection")
	}
}

func TestCreateBridgeWithSettingsValidation(t *testing.T) {
	ctx := context.Background()

	if _, err := CreateBridgeWithSettings(ctx, nil, "", "br0", nil); !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("empty ID: err = %v, want ErrInvalidArgs", err)
	}
	if _, err := CreateBridgeWithSettings(ctx, nil, "br0", "", nil); !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("empty interface: err = %v, want ErrInvalidArgs", err)
	}
}

func testVariantString(t *testing.T, settings Settings, section, key, want string) {
	t.Helper()
	v, ok := settings[section][key]
	if !ok {
		t.Fatalf("%s.%s is missing", section, key)
	}
	got, err := variantAs[string](v)
	if err != nil {
		t.Fatalf("%s.%s: %v", section, key, err)
	}
	if got != want {
		t.Fatalf("%s.%s = %q, want %q", section, key, got, want)
	}
}
