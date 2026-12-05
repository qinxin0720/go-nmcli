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

func testString(t *testing.T, settings Settings, section, key string) string {
	t.Helper()
	v, ok := settings[section][key]
	if !ok {
		t.Fatalf("%s.%s is missing", section, key)
	}
	s, ok := v.Value().(string)
	if !ok {
		t.Fatalf("%s.%s = %T, want string", section, key, v.Value())
	}
	return s
}

func TestEthernetConfigSettings(t *testing.T) {
	autoconnect := false
	settings := EthernetConfig{
		ID:          "eth-test",
		Interface:   "eth0",
		Autoconnect: &autoconnect,
		IPv4: &IPv4Config{
			Addresses: []IPv4Address{{Address: "192.0.2.10", Prefix: 24, Gateway: "192.0.2.1"}},
			DNS:       []string{"1.1.1.1"},
		},
		IPv6: &IPv6Config{
			Method:    "disabled",
			Addresses: []IPv4Address{},
		},
	}.Settings()

	if got := testString(t, settings, "connection", "id"); got != "eth-test" {
		t.Fatalf("id = %q", got)
	}
	if got := testString(t, settings, "connection", "type"); got != "802-3-ethernet" {
		t.Fatalf("type = %q", got)
	}
	if got := testString(t, settings, "connection", "interface-name"); got != "eth0" {
		t.Fatalf("interface-name = %q", got)
	}
	if got, ok := settings["connection"]["autoconnect"].Value().(bool); !ok || got {
		t.Fatalf("autoconnect = %v, want false", settings["connection"]["autoconnect"].Value())
	}
	if got := testString(t, settings, "ipv4", "method"); got != "manual" {
		t.Fatalf("ipv4.method = %q", got)
	}
	if got := testString(t, settings, "ipv4", "gateway"); got != "192.0.2.1" {
		t.Fatalf("ipv4.gateway = %q", got)
	}
	if got := testString(t, settings, "ipv6", "method"); got != "disabled" {
		t.Fatalf("ipv6.method = %q", got)
	}

	dns, ok := settings["ipv4"]["dns-data"].Value().([]string)
	if !ok || len(dns) != 1 || dns[0] != "1.1.1.1" {
		t.Fatalf("dns-data = %#v", settings["ipv4"]["dns-data"].Value())
	}
	addresses, ok := settings["ipv4"]["address-data"].Value().([]map[string]dbus.Variant)
	if !ok || len(addresses) != 1 {
		t.Fatalf("address-data = %#v", settings["ipv4"]["address-data"].Value())
	}
	if got, _ := addresses[0]["address"].Value().(string); got != "192.0.2.10" {
		t.Fatalf("address = %q", got)
	}
}

func TestWiFiConfigSettings(t *testing.T) {
	settings := WiFiConfig{
		ID:        "wifi-test",
		SSID:      "Example",
		Password:  "secret",
		Interface: "wlan0",
		Hidden:    true,
	}.Settings()

	if got := testString(t, settings, "connection", "type"); got != "802-11-wireless" {
		t.Fatalf("type = %q", got)
	}
	if got := testString(t, settings, "connection", "interface-name"); got != "wlan0" {
		t.Fatalf("interface-name = %q", got)
	}
	ssid, ok := settings["802-11-wireless"]["ssid"].Value().([]byte)
	if !ok || string(ssid) != "Example" {
		t.Fatalf("ssid = %#v", settings["802-11-wireless"]["ssid"].Value())
	}
	if got, ok := settings["802-11-wireless"]["hidden"].Value().(bool); !ok || !got {
		t.Fatalf("hidden = %#v, want true", settings["802-11-wireless"]["hidden"].Value())
	}
	if got := testString(t, settings, "802-11-wireless-security", "key-mgmt"); got != "wpa-psk" {
		t.Fatalf("key-mgmt = %q", got)
	}
	if got := testString(t, settings, "802-11-wireless-security", "psk"); got != "secret" {
		t.Fatalf("psk = %q", got)
	}
	if got := testString(t, settings, "ipv4", "method"); got != "auto" {
		t.Fatalf("ipv4.method = %q", got)
	}
}

func TestWiFiConfigOpenNetwork(t *testing.T) {
	settings := WiFiConfig{ID: "open", SSID: "Open"}.Settings()
	if _, ok := settings["802-11-wireless-security"]; ok {
		t.Fatal("open network should not have a security section")
	}
}

func TestBridgeConfigSettings(t *testing.T) {
	stp := false
	settings := BridgeConfig{
		ID:         "br-test",
		Interface:  "br0",
		STP:        &stp,
		MACAddress: "00:11:22:33:44:55",
	}.Settings()

	if got := testString(t, settings, "connection", "type"); got != "bridge" {
		t.Fatalf("type = %q", got)
	}
	if got := testString(t, settings, "bridge", "mac-address"); got != "00:11:22:33:44:55" {
		t.Fatalf("bridge.mac-address = %q", got)
	}
	if got, ok := settings["bridge"]["stp"].Value().(bool); !ok || got {
		t.Fatalf("bridge.stp = %#v, want false", settings["bridge"]["stp"].Value())
	}
}

func TestHotspotConfigSettings(t *testing.T) {
	settings := HotspotConfig{
		ID:        "hotspot-test",
		SSID:      "Hotspot",
		Password:  "secret",
		Interface: "wlan0",
		Band:      "a",
	}.Settings()

	if got := testString(t, settings, "connection", "type"); got != "802-11-wireless" {
		t.Fatalf("type = %q", got)
	}
	if got := testString(t, settings, "802-11-wireless", "mode"); got != "ap" {
		t.Fatalf("mode = %q", got)
	}
	if got := testString(t, settings, "802-11-wireless", "band"); got != "a" {
		t.Fatalf("band = %q", got)
	}
	if got := testString(t, settings, "ipv4", "method"); got != "shared" {
		t.Fatalf("ipv4.method = %q", got)
	}
}

func TestVPNConfigSettings(t *testing.T) {
	settings := VPNConfig{
		ID:          "vpn-test",
		ServiceType: "org.freedesktop.NetworkManager.openvpn",
		Data: map[string]any{
			"user":       "alice",
			"persistent": true,
		},
	}.Settings()

	if got := testString(t, settings, "vpn", "service-type"); got != "org.freedesktop.NetworkManager.openvpn" {
		t.Fatalf("vpn.service-type = %q", got)
	}
	if got := testString(t, settings, "vpn", "user"); got != "alice" {
		t.Fatalf("vpn.user = %q", got)
	}
	if got, ok := settings["vpn"]["persistent"].Value().(bool); !ok || !got {
		t.Fatalf("vpn.persistent = %#v", settings["vpn"]["persistent"].Value())
	}
}

func TestVLANConfigSettings(t *testing.T) {
	settings := VLANConfig{
		ID:        "vlan-test",
		Interface: "vlan10",
		Parent:    "eth0",
		VLANID:    10,
	}.Settings()

	if got := testString(t, settings, "connection", "type"); got != "vlan" {
		t.Fatalf("type = %q", got)
	}
	if got := testString(t, settings, "vlan", "parent"); got != "eth0" {
		t.Fatalf("vlan.parent = %q", got)
	}
	if got, ok := settings["vlan"]["id"].Value().(uint32); !ok || got != 10 {
		t.Fatalf("vlan.id = %#v", settings["vlan"]["id"].Value())
	}

	decoded := ReadVLANConfig(settings)
	if decoded.ID != "vlan-test" || decoded.Interface != "vlan10" ||
		decoded.Parent != "eth0" || decoded.VLANID != 10 {
		t.Fatalf("decoded = %+v", decoded)
	}
}

func TestBondConfigSettings(t *testing.T) {
	settings := BondConfig{
		ID:        "bond-test",
		Interface: "bond0",
		Options:   []string{"mode=802.3ad", "miimon=100"},
	}.Settings()

	if got := testString(t, settings, "connection", "type"); got != "bond" {
		t.Fatalf("type = %q", got)
	}
	options, ok := settings["bond"]["options"].Value().([]string)
	if !ok || len(options) != 2 || options[0] != "mode=802.3ad" {
		t.Fatalf("bond.options = %#v", settings["bond"]["options"].Value())
	}

	decoded := ReadBondConfig(settings)
	if len(decoded.Options) != 2 || decoded.Options[1] != "miimon=100" {
		t.Fatalf("decoded options = %#v", decoded.Options)
	}
}

func TestBondPortConfigSettings(t *testing.T) {
	settings := BondPortConfig{
		ID:             "bond0-port",
		Interface:      "eth1",
		ControllerUUID: "uuid-123",
	}.Settings()

	if got := testString(t, settings, "connection", "master"); got != "uuid-123" {
		t.Fatalf("master = %q", got)
	}
	if got := testString(t, settings, "connection", "slave-type"); got != "bond" {
		t.Fatalf("slave-type = %q", got)
	}
	if got := testString(t, settings, "ipv4", "method"); got != "disabled" {
		t.Fatalf("ipv4.method = %q", got)
	}
	if _, ok := settings["bond-port"]; !ok {
		t.Fatal("bond-port section is missing")
	}
	decoded := ReadBondPortConfig(settings)
	if decoded.ControllerUUID != "uuid-123" || decoded.Interface != "eth1" {
		t.Fatalf("decoded = %+v", decoded)
	}
}

func TestWiFiP2PConfigSettings(t *testing.T) {
	settings := WiFiP2PConfig{
		ID:        "p2p-test",
		Interface: "p2p-dev-wlan0",
		Peer:      "aa:bb:cc:dd:ee:ff",
		WPSMethod: 1,
		WFDIEs:    []byte{0x01, 0x02},
	}.Settings()

	if got := testString(t, settings, "connection", "type"); got != "wifi-p2p" {
		t.Fatalf("type = %q", got)
	}
	if got := testString(t, settings, "wifi-p2p", "peer"); got != "aa:bb:cc:dd:ee:ff" {
		t.Fatalf("peer = %q", got)
	}
	if got, ok := settings["wifi-p2p"]["wps-method"].Value().(uint32); !ok || got != 1 {
		t.Fatalf("wps-method = %#v", settings["wifi-p2p"]["wps-method"].Value())
	}
	ies, ok := settings["wifi-p2p"]["wfd-ies"].Value().([]byte)
	if !ok || len(ies) != 2 {
		t.Fatalf("wfd-ies = %#v", settings["wifi-p2p"]["wfd-ies"].Value())
	}

	decoded := ReadWiFiP2PConfig(settings)
	if decoded.Peer != "aa:bb:cc:dd:ee:ff" || decoded.WPSMethod != 1 || len(decoded.WFDIEs) != 2 {
		t.Fatalf("decoded = %+v", decoded)
	}
}

func TestOVSConfigSettings(t *testing.T) {
	stp := true
	bridge := OVSBridgeConfig{
		ID:           "ovs-br0",
		Interface:    "br0",
		STP:          &stp,
		FailMode:     "secure",
		DatapathType: "netdev",
	}.Settings()
	if got := testString(t, bridge, "connection", "type"); got != "ovs-bridge" {
		t.Fatalf("bridge type = %q", got)
	}
	if got := testString(t, bridge, "ovs-bridge", "fail-mode"); got != "secure" {
		t.Fatalf("fail-mode = %q", got)
	}

	port := OVSPortConfig{
		ID:             "ovs-port0",
		Interface:      "port0",
		ControllerUUID: "uuid-br0",
		VLANMode:       "trunk",
		Tag:            120,
		LACP:           "active",
	}.Settings()
	if got := testString(t, port, "connection", "slave-type"); got != "ovs-bridge" {
		t.Fatalf("port slave-type = %q", got)
	}
	if got := testString(t, port, "connection", "master"); got != "uuid-br0" {
		t.Fatalf("port master = %q", got)
	}
	if got := testString(t, port, "ipv4", "method"); got != "disabled" {
		t.Fatalf("port ipv4.method = %q", got)
	}
	if got, ok := port["ovs-port"]["tag"].Value().(uint32); !ok || got != 120 {
		t.Fatalf("port tag = %#v", port["ovs-port"]["tag"].Value())
	}

	iface := OVSInterfaceConfig{
		ID:             "ovs-iface0",
		Interface:      "iface0",
		ControllerUUID: "uuid-port0",
		Type:           "internal",
		IPv4:           &IPv4Config{Addresses: []IPv4Address{{Address: "192.0.2.10", Prefix: 24}}},
	}.Settings()
	if got := testString(t, iface, "connection", "type"); got != "ovs-interface" {
		t.Fatalf("interface type = %q", got)
	}
	if got := testString(t, iface, "connection", "slave-type"); got != "ovs-port" {
		t.Fatalf("interface slave-type = %q", got)
	}
	if got := testString(t, iface, "ovs-interface", "type"); got != "internal" {
		t.Fatalf("ovs-interface.type = %q", got)
	}

	if got := ReadOVSBridgeConfig(bridge).FailMode; got != "secure" {
		t.Fatalf("decoded fail-mode = %q", got)
	}
	if got := ReadOVSPortConfig(port).Tag; got != 120 {
		t.Fatalf("decoded tag = %d", got)
	}
	if got := ReadOVSInterfaceConfig(iface); got.Type != "internal" || got.ControllerUUID != "uuid-port0" {
		t.Fatalf("decoded interface = %+v", got)
	}
}

func TestIPTunnelConfigSettings(t *testing.T) {
	pmtu := false
	settings := IPTunnelConfig{
		ID:               "gre-test",
		Interface:        "gre1",
		Mode:             IPTunnelModeGRE,
		Remote:           "192.0.2.2",
		Local:            "192.0.2.1",
		Parent:           "eth0",
		TTL:              64,
		MTU:              1400,
		InputKey:         "in",
		OutputKey:        "out",
		PathMTUDiscovery: &pmtu,
	}.Settings()

	if got := testString(t, settings, "connection", "type"); got != "ip-tunnel" {
		t.Fatalf("type = %q", got)
	}
	if got := testString(t, settings, "ip-tunnel", "remote"); got != "192.0.2.2" {
		t.Fatalf("remote = %q", got)
	}
	if got, ok := settings["ip-tunnel"]["mode"].Value().(uint32); !ok || got != uint32(IPTunnelModeGRE) {
		t.Fatalf("mode = %#v", settings["ip-tunnel"]["mode"].Value())
	}
	if got := testString(t, settings, "ip-tunnel", "input-key"); got != "in" {
		t.Fatalf("input-key = %q", got)
	}

	decoded := ReadIPTunnelConfig(settings)
	if decoded.Mode != IPTunnelModeGRE || decoded.Remote != "192.0.2.2" ||
		decoded.Local != "192.0.2.1" || decoded.Parent != "eth0" {
		t.Fatalf("decoded = %+v", decoded)
	}
	if decoded.TTL != 64 || decoded.MTU != 1400 || decoded.InputKey != "in" || decoded.OutputKey != "out" {
		t.Fatalf("decoded = %+v", decoded)
	}
	if decoded.PathMTUDiscovery == nil || *decoded.PathMTUDiscovery {
		t.Fatalf("path-mtu-discovery = %v, want false", decoded.PathMTUDiscovery)
	}
}

func TestVXLANConfigSettings(t *testing.T) {
	learning := false
	settings := VXLANConfig{
		ID:              "vxlan-test",
		Interface:       "vxlan100",
		Parent:          "eth0",
		Remote:          "192.0.2.2",
		Local:           "192.0.2.1",
		VNI:             100,
		DestinationPort: 4789,
		Learning:        &learning,
		Ageing:          300,
	}.Settings()

	if got := testString(t, settings, "connection", "type"); got != "vxlan" {
		t.Fatalf("type = %q", got)
	}
	if got := testString(t, settings, "vxlan", "parent"); got != "eth0" {
		t.Fatalf("vxlan.parent = %q", got)
	}
	if got := testString(t, settings, "vxlan", "remote"); got != "192.0.2.2" {
		t.Fatalf("vxlan.remote = %q", got)
	}
	if got, ok := settings["vxlan"]["id"].Value().(uint32); !ok || got != 100 {
		t.Fatalf("vxlan.id = %#v", settings["vxlan"]["id"].Value())
	}

	decoded := ReadVXLANConfig(settings)
	if decoded.VNI != 100 || decoded.Remote != "192.0.2.2" || decoded.Local != "192.0.2.1" {
		t.Fatalf("decoded = %+v", decoded)
	}
	if decoded.Learning == nil || *decoded.Learning {
		t.Fatalf("learning = %v, want false", decoded.Learning)
	}
	if decoded.DestinationPort != 4789 || decoded.Ageing != 300 {
		t.Fatalf("decoded = %+v", decoded)
	}
}

func TestReadBridgeConfig(t *testing.T) {
	stp := false
	settings := BridgeConfig{
		ID:         "bridge-test",
		Interface:  "br0",
		STP:        &stp,
		MACAddress: "00:11:22:33:44:55",
	}.Settings()
	decoded := ReadBridgeConfig(settings)
	if decoded.ID != "bridge-test" || decoded.Interface != "br0" {
		t.Fatalf("decoded = %+v", decoded)
	}
	if decoded.STP == nil || *decoded.STP {
		t.Fatalf("stp = %v, want false", decoded.STP)
	}
	if decoded.MACAddress != "00:11:22:33:44:55" {
		t.Fatalf("mac = %q", decoded.MACAddress)
	}
}

func TestReadHotspotConfig(t *testing.T) {
	settings := HotspotConfig{
		ID:        "hotspot-test",
		SSID:      "Hotspot",
		Password:  "secret",
		Interface: "wlan0",
		Band:      "a",
	}.Settings()
	decoded := ReadHotspotConfig(settings)
	if decoded.ID != "hotspot-test" || decoded.SSID != "Hotspot" ||
		decoded.Interface != "wlan0" || decoded.Band != "a" {
		t.Fatalf("decoded = %+v", decoded)
	}
	if decoded.Password != "" {
		t.Fatalf("password = %q, want empty", decoded.Password)
	}
}

func TestReadVPNConfig(t *testing.T) {
	settings := VPNConfig{
		ID:          "vpn-test",
		ServiceType: "org.freedesktop.NetworkManager.openvpn",
		Data:        map[string]any{"user": "alice", "persistent": true},
	}.Settings()
	decoded := ReadVPNConfig(settings)
	if decoded.ID != "vpn-test" || decoded.ServiceType != "org.freedesktop.NetworkManager.openvpn" {
		t.Fatalf("decoded = %+v", decoded)
	}
	if decoded.Data["user"] != "alice" {
		t.Fatalf("user = %#v", decoded.Data["user"])
	}
	if got, ok := decoded.Data["persistent"].(bool); !ok || !got {
		t.Fatalf("persistent = %#v", decoded.Data["persistent"])
	}
}

func TestReadEthernetConfigRoundTrip(t *testing.T) {
	autoconnect := false
	original := EthernetConfig{
		ID:          "eth-roundtrip",
		Interface:   "eth0",
		Autoconnect: &autoconnect,
		IPv4: &IPv4Config{
			Addresses:     []IPv4Address{{Address: "192.0.2.10", Prefix: 24}},
			Gateway:       "192.0.2.1",
			DNS:           []string{"1.1.1.1", "8.8.8.8"},
			SearchDomains: []string{"example.com"},
			Routes:        []IPRoute{{Destination: "198.51.100.0", Prefix: 24, NextHop: "192.0.2.1", Metric: 10}},
		},
	}
	decoded := ReadEthernetConfig(original.Settings())
	if decoded.ID != original.ID || decoded.Interface != original.Interface {
		t.Fatalf("decoded = %+v", decoded)
	}
	if decoded.Autoconnect == nil || *decoded.Autoconnect {
		t.Fatalf("autoconnect = %v, want false", decoded.Autoconnect)
	}
	if decoded.IPv4 == nil {
		t.Fatal("missing IPv4 config")
	}
	if decoded.IPv4.Method != "manual" || decoded.IPv4.Gateway != "192.0.2.1" {
		t.Fatalf("ipv4 = %+v", decoded.IPv4)
	}
	if len(decoded.IPv4.Addresses) != 1 || decoded.IPv4.Addresses[0].Address != "192.0.2.10" {
		t.Fatalf("addresses = %+v", decoded.IPv4.Addresses)
	}
	if len(decoded.IPv4.DNS) != 2 || decoded.IPv4.DNS[1] != "8.8.8.8" {
		t.Fatalf("dns = %+v", decoded.IPv4.DNS)
	}
	if len(decoded.IPv4.Routes) != 1 || decoded.IPv4.Routes[0].NextHop != "192.0.2.1" {
		t.Fatalf("routes = %+v", decoded.IPv4.Routes)
	}
}

func TestReadWiFiConfigRoundTrip(t *testing.T) {
	original := WiFiConfig{
		ID:        "wifi-roundtrip",
		SSID:      "Example",
		Password:  "secret",
		Interface: "wlan0",
		Hidden:    true,
	}
	decoded := ReadWiFiConfig(original.Settings())
	if decoded.ID != original.ID || decoded.SSID != original.SSID || decoded.Interface != original.Interface {
		t.Fatalf("decoded = %+v", decoded)
	}
	if !decoded.Hidden {
		t.Fatal("hidden was not preserved")
	}
	if decoded.Password != "" {
		t.Fatalf("password = %q, want empty (GetSettings does not expose secrets)", decoded.Password)
	}
}

func TestWiFiConfigWEP(t *testing.T) {
	settings := WiFiConfig{
		ID:       "wep-test",
		SSID:     "Legacy",
		Password: "wepkey",
		WEP:      true,
	}.Settings()

	if got := testString(t, settings, "802-11-wireless", "security"); got != "802-11-wireless-security" {
		t.Fatalf("security = %q", got)
	}
	if got := testString(t, settings, "802-11-wireless-security", "key-mgmt"); got != "none" {
		t.Fatalf("key-mgmt = %q, want none", got)
	}
	if got := testString(t, settings, "802-11-wireless-security", "wep-key0"); got != "wepkey" {
		t.Fatalf("wep-key0 = %q", got)
	}
	if got, ok := settings["802-11-wireless-security"]["wep-key-type"].Value().(uint32); !ok || got != 1 {
		t.Fatalf("wep-key-type = %#v, want 1", settings["802-11-wireless-security"]["wep-key-type"].Value())
	}

	cfg := ReadWiFiConfig(settings)
	if !cfg.WEP || cfg.WEPKeyType != 1 {
		t.Fatalf("ReadWiFiConfig = WEP %v keyType %d, want true/1", cfg.WEP, cfg.WEPKeyType)
	}
}

func TestWiFiConfigPrivate(t *testing.T) {
	settings := WiFiConfig{ID: "private-test", SSID: "Private", Private: true}.Settings()
	perms, ok := settings["connection"]["permissions"].Value().([]string)
	if !ok || len(perms) != 1 || permPrefix(perms[0]) != "user:" {
		t.Fatalf("permissions = %#v, want one user: entry", settings["connection"]["permissions"].Value())
	}
	if cfg := ReadWiFiConfig(settings); !cfg.Private {
		t.Fatal("ReadWiFiConfig did not report Private")
	}
}

func permPrefix(perm string) string {
	if len(perm) < 5 {
		return perm
	}
	return perm[:5]
}

func TestHotspotConfigChannel(t *testing.T) {
	settings := HotspotConfig{
		ID:        "hotspot-test",
		SSID:      "Hotspot",
		Password:  "secret",
		Interface: "wlan0",
		Band:      "a",
		Channel:   36,
	}.Settings()

	if got := testString(t, settings, "802-11-wireless", "mode"); got != "ap" {
		t.Fatalf("mode = %q", got)
	}
	if got := testString(t, settings, "802-11-wireless", "band"); got != "a" {
		t.Fatalf("band = %q, want a", got)
	}
	if got, ok := settings["802-11-wireless"]["channel"].Value().(uint32); !ok || got != 36 {
		t.Fatalf("channel = %#v, want 36", settings["802-11-wireless"]["channel"].Value())
	}

	cfg := ReadHotspotConfig(settings)
	if cfg.Band != "a" || cfg.Channel != 36 {
		t.Fatalf("ReadHotspotConfig = band %q channel %d, want a/36", cfg.Band, cfg.Channel)
	}
}
