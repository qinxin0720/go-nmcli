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
	"strings"

	"github.com/godbus/dbus/v5"
)

// ReadEthernetConfig converts profile settings into an EthernetConfig. It is
// the inverse of EthernetConfig.Settings for the fields this package models.
func ReadEthernetConfig(settings Settings) EthernetConfig {
	cfg := EthernetConfig{
		ID:        settingString(settings, "connection", "id"),
		Interface: settingString(settings, "connection", "interface-name"),
	}
	if v, ok := settingBool(settings, "connection", "autoconnect"); ok {
		cfg.Autoconnect = &v
	}
	if ip, ok := readIPSection(settings, settingIPv4); ok {
		cfg.IPv4 = ip.asIPv4()
	}
	if ip, ok := readIPSection(settings, settingIPv6); ok {
		cfg.IPv6 = ip.asIPv6()
	}
	return cfg
}

// ReadWiFiConfig converts profile settings into a WiFiConfig. Passwords are
// not part of GetSettings output; use Connection.Secrets to read them.
func ReadWiFiConfig(settings Settings) WiFiConfig {
	cfg := WiFiConfig{
		ID:        settingString(settings, "connection", "id"),
		Interface: settingString(settings, "connection", "interface-name"),
	}
	if ssid, ok := settingBytes(settings, settingWireless, "ssid"); ok {
		cfg.SSID = string(ssid)
	}
	if hidden, ok := settingBool(settings, settingWireless, "hidden"); ok {
		cfg.Hidden = hidden
	}
	if settingString(settings, settingWirelessSecurity, "key-mgmt") == "none" {
		cfg.WEP = true
		if keyType, ok := settingUint32(settings, settingWirelessSecurity, "wep-key-type"); ok {
			cfg.WEPKeyType = keyType
		}
	}
	if perms, ok := settingStrings(settings, "connection", "permissions"); ok {
		for _, perm := range perms {
			if strings.HasPrefix(perm, "user:") {
				cfg.Private = true
				break
			}
		}
	}
	if v, ok := settingBool(settings, "connection", "autoconnect"); ok {
		cfg.Autoconnect = &v
	}
	if ip, ok := readIPSection(settings, settingIPv4); ok {
		cfg.IPv4 = ip.asIPv4()
	}
	if ip, ok := readIPSection(settings, settingIPv6); ok {
		cfg.IPv6 = ip.asIPv6()
	}
	return cfg
}

// ReadBridgeConfig converts profile settings into a BridgeConfig.
func ReadBridgeConfig(settings Settings) BridgeConfig {
	cfg := BridgeConfig{
		ID:         settingString(settings, "connection", "id"),
		Interface:  settingString(settings, "connection", "interface-name"),
		MACAddress: settingString(settings, settingBridge, "mac-address"),
	}
	if stp, ok := settingBool(settings, settingBridge, "stp"); ok {
		cfg.STP = &stp
	}
	if v, ok := settingBool(settings, "connection", "autoconnect"); ok {
		cfg.Autoconnect = &v
	}
	if ip, ok := readIPSection(settings, settingIPv4); ok {
		cfg.IPv4 = ip.asIPv4()
	}
	if ip, ok := readIPSection(settings, settingIPv6); ok {
		cfg.IPv6 = ip.asIPv6()
	}
	return cfg
}

// ReadHotspotConfig converts profile settings into a HotspotConfig. Passwords
// are not part of GetSettings output.
func ReadHotspotConfig(settings Settings) HotspotConfig {
	cfg := HotspotConfig{
		ID:        settingString(settings, "connection", "id"),
		Interface: settingString(settings, "connection", "interface-name"),
		Band:      settingString(settings, settingWireless, "band"),
	}
	if ssid, ok := settingBytes(settings, settingWireless, "ssid"); ok {
		cfg.SSID = string(ssid)
	}
	if channel, ok := settingUint32(settings, settingWireless, "channel"); ok {
		cfg.Channel = channel
	}
	return cfg
}

// ReadVPNConfig converts profile settings into a VPNConfig.
func ReadVPNConfig(settings Settings) VPNConfig {
	cfg := VPNConfig{
		ID:          settingString(settings, "connection", "id"),
		ServiceType: settingString(settings, "vpn", "service-type"),
	}
	if v, ok := settingBool(settings, "connection", "autoconnect"); ok {
		cfg.Autoconnect = &v
	}
	if ip, ok := readIPSection(settings, settingIPv4); ok {
		cfg.IPv4 = ip.asIPv4()
	}
	if ip, ok := readIPSection(settings, settingIPv6); ok {
		cfg.IPv6 = ip.asIPv6()
	}
	data := map[string]any{}
	for key, variant := range settings["vpn"] {
		if key != "service-type" {
			data[key] = variant.Value()
		}
	}
	if len(data) > 0 {
		cfg.Data = data
	}
	return cfg
}

// ReadVLANConfig converts profile settings into a VLANConfig.
func ReadVLANConfig(settings Settings) VLANConfig {
	cfg := VLANConfig{
		ID:        settingString(settings, "connection", "id"),
		Interface: settingString(settings, "connection", "interface-name"),
		Parent:    settingString(settings, settingVLAN, "parent"),
	}
	if v, ok := settingUint32(settings, settingVLAN, "id"); ok {
		cfg.VLANID = v
	}
	if v, ok := settingBool(settings, "connection", "autoconnect"); ok {
		cfg.Autoconnect = &v
	}
	if ip, ok := readIPSection(settings, settingIPv4); ok {
		cfg.IPv4 = ip.asIPv4()
	}
	if ip, ok := readIPSection(settings, settingIPv6); ok {
		cfg.IPv6 = ip.asIPv6()
	}
	return cfg
}

// ReadBondConfig converts profile settings into a BondConfig.
func ReadBondConfig(settings Settings) BondConfig {
	cfg := BondConfig{
		ID:        settingString(settings, "connection", "id"),
		Interface: settingString(settings, "connection", "interface-name"),
	}
	cfg.Options, _ = settingStrings(settings, settingBond, "options")
	if v, ok := settingBool(settings, "connection", "autoconnect"); ok {
		cfg.Autoconnect = &v
	}
	if ip, ok := readIPSection(settings, settingIPv4); ok {
		cfg.IPv4 = ip.asIPv4()
	}
	if ip, ok := readIPSection(settings, settingIPv6); ok {
		cfg.IPv6 = ip.asIPv6()
	}
	return cfg
}

// ReadBondPortConfig converts profile settings into a BondPortConfig.
func ReadBondPortConfig(settings Settings) BondPortConfig {
	return BondPortConfig{
		ID:             settingString(settings, "connection", "id"),
		Interface:      settingString(settings, "connection", "interface-name"),
		ControllerUUID: settingString(settings, "connection", "master"),
	}
}

// ReadIPTunnelConfig converts profile settings into an IPTunnelConfig.
func ReadIPTunnelConfig(settings Settings) IPTunnelConfig {
	cfg := IPTunnelConfig{
		ID:        settingString(settings, "connection", "id"),
		Interface: settingString(settings, "connection", "interface-name"),
		Remote:    settingString(settings, settingIPTunnel, "remote"),
		Local:     settingString(settings, settingIPTunnel, "local"),
		Parent:    settingString(settings, settingIPTunnel, "parent"),
		InputKey:  settingString(settings, settingIPTunnel, "input-key"),
		OutputKey: settingString(settings, settingIPTunnel, "output-key"),
	}
	if v, ok := settingUint32(settings, settingIPTunnel, "mode"); ok {
		cfg.Mode = IPTunnelMode(v)
	}
	if v, ok := settingUint32(settings, settingIPTunnel, "ttl"); ok {
		cfg.TTL = v
	}
	if v, ok := settingUint32(settings, settingIPTunnel, "mtu"); ok {
		cfg.MTU = v
	}
	if v, ok := settingBool(settings, settingIPTunnel, "path-mtu-discovery"); ok {
		cfg.PathMTUDiscovery = &v
	}
	if v, ok := settingBool(settings, "connection", "autoconnect"); ok {
		cfg.Autoconnect = &v
	}
	if ip, ok := readIPSection(settings, settingIPv4); ok {
		cfg.IPv4 = ip.asIPv4()
	}
	if ip, ok := readIPSection(settings, settingIPv6); ok {
		cfg.IPv6 = ip.asIPv6()
	}
	return cfg
}

// ReadWiFiP2PConfig converts profile settings into a WiFiP2PConfig.
func ReadWiFiP2PConfig(settings Settings) WiFiP2PConfig {
	cfg := WiFiP2PConfig{
		ID:        settingString(settings, "connection", "id"),
		Interface: settingString(settings, "connection", "interface-name"),
		Peer:      settingString(settings, settingWiFiP2P, "peer"),
	}
	if v, ok := settingUint32(settings, settingWiFiP2P, "wps-method"); ok {
		cfg.WPSMethod = v
	}
	if v, ok := settingBytes(settings, settingWiFiP2P, "wfd-ies"); ok {
		cfg.WFDIEs = v
	}
	if v, ok := settingBool(settings, "connection", "autoconnect"); ok {
		cfg.Autoconnect = &v
	}
	if ip, ok := readIPSection(settings, settingIPv4); ok {
		cfg.IPv4 = ip.asIPv4()
	}
	if ip, ok := readIPSection(settings, settingIPv6); ok {
		cfg.IPv6 = ip.asIPv6()
	}
	return cfg
}

// ReadOVSBridgeConfig converts profile settings into an OVSBridgeConfig.
func ReadOVSBridgeConfig(settings Settings) OVSBridgeConfig {
	cfg := OVSBridgeConfig{
		ID:           settingString(settings, "connection", "id"),
		Interface:    settingString(settings, "connection", "interface-name"),
		FailMode:     settingString(settings, settingOVSBridge, "fail-mode"),
		DatapathType: settingString(settings, settingOVSBridge, "datapath-type"),
	}
	if v, ok := settingBool(settings, settingOVSBridge, "stp-enable"); ok {
		cfg.STP = &v
	}
	if v, ok := settingBool(settings, settingOVSBridge, "rstp-enable"); ok {
		cfg.RSTP = &v
	}
	if v, ok := settingBool(settings, settingOVSBridge, "mcast-snooping-enable"); ok {
		cfg.McastSnooping = &v
	}
	return cfg
}

// ReadOVSPortConfig converts profile settings into an OVSPortConfig.
func ReadOVSPortConfig(settings Settings) OVSPortConfig {
	cfg := OVSPortConfig{
		ID:             settingString(settings, "connection", "id"),
		Interface:      settingString(settings, "connection", "interface-name"),
		ControllerUUID: settingString(settings, "connection", "master"),
		VLANMode:       settingString(settings, settingOVSPort, "vlan-mode"),
		LACP:           settingString(settings, settingOVSPort, "lacp"),
		BondMode:       settingString(settings, settingOVSPort, "bond-mode"),
	}
	if v, ok := settingUint32(settings, settingOVSPort, "tag"); ok {
		cfg.Tag = v
	}
	if v, ok := settingUint32(settings, settingOVSPort, "bond-updelay"); ok {
		cfg.BondUpdelay = v
	}
	if v, ok := settingUint32(settings, settingOVSPort, "bond-downdelay"); ok {
		cfg.BondDowndelay = v
	}
	return cfg
}

// ReadOVSInterfaceConfig converts profile settings into an OVSInterfaceConfig.
func ReadOVSInterfaceConfig(settings Settings) OVSInterfaceConfig {
	cfg := OVSInterfaceConfig{
		ID:             settingString(settings, "connection", "id"),
		Interface:      settingString(settings, "connection", "interface-name"),
		ControllerUUID: settingString(settings, "connection", "master"),
		Type:           settingString(settings, settingOVSInterface, "type"),
	}
	if v, ok := settingUint32(settings, settingOVSInterface, "ofport-request"); ok {
		cfg.OFPortRequest = v
	}
	if v, ok := settingBool(settings, "connection", "autoconnect"); ok {
		cfg.Autoconnect = &v
	}
	if ip, ok := readIPSection(settings, settingIPv4); ok {
		cfg.IPv4 = ip.asIPv4()
	}
	if ip, ok := readIPSection(settings, settingIPv6); ok {
		cfg.IPv6 = ip.asIPv6()
	}
	return cfg
}

// ReadVXLANConfig converts profile settings into a VXLANConfig.
func ReadVXLANConfig(settings Settings) VXLANConfig {
	cfg := VXLANConfig{
		ID:        settingString(settings, "connection", "id"),
		Interface: settingString(settings, "connection", "interface-name"),
		Parent:    settingString(settings, settingVXLAN, "parent"),
		Remote:    settingString(settings, settingVXLAN, "remote"),
		Local:     settingString(settings, settingVXLAN, "local"),
	}
	if v, ok := settingUint32(settings, settingVXLAN, "id"); ok {
		cfg.VNI = v
	}
	if v, ok := settingUint32(settings, settingVXLAN, "destination-port"); ok {
		cfg.DestinationPort = v
	}
	if v, ok := settingUint32(settings, settingVXLAN, "ageing"); ok {
		cfg.Ageing = v
	}
	if v, ok := settingBool(settings, settingVXLAN, "learning"); ok {
		cfg.Learning = &v
	}
	if v, ok := settingBool(settings, "connection", "autoconnect"); ok {
		cfg.Autoconnect = &v
	}
	if ip, ok := readIPSection(settings, settingIPv4); ok {
		cfg.IPv4 = ip.asIPv4()
	}
	if ip, ok := readIPSection(settings, settingIPv6); ok {
		cfg.IPv6 = ip.asIPv6()
	}
	return cfg
}

type ipSection struct {
	method    string
	addresses []IPv4Address
	gateway   string
	dns       []string
	search    []string
	routes    []IPRoute
}

func readIPSection(settings Settings, section string) (ipSection, bool) {
	sec, ok := settings[section]
	if !ok || len(sec) == 0 {
		return ipSection{}, false
	}
	out := ipSection{}
	out.method, _ = variantString(sec["method"])
	out.gateway, _ = variantString(sec["gateway"])
	out.dns, _ = variantStrings(sec["dns-data"])
	out.search, _ = variantStrings(sec["dns-search"])

	if v, ok := sec["address-data"]; ok {
		var entries []map[string]dbus.Variant
		if err := v.Store(&entries); err == nil {
			for _, entry := range entries {
				address, ok := variantString(entry["address"])
				if !ok {
					continue
				}
				prefix, _ := variantUint32(entry["prefix"])
				out.addresses = append(out.addresses, IPv4Address{Address: address, Prefix: prefix})
			}
		}
	}
	if v, ok := sec["route-data"]; ok {
		var entries []map[string]dbus.Variant
		if err := v.Store(&entries); err == nil {
			for _, entry := range entries {
				dest, ok := variantString(entry["dest"])
				if !ok {
					continue
				}
				prefix, _ := variantUint32(entry["prefix"])
				nextHop, _ := variantString(entry["next-hop"])
				metric, _ := variantUint32(entry["metric"])
				out.routes = append(out.routes, IPRoute{
					Destination: dest,
					Prefix:      prefix,
					NextHop:     nextHop,
					Metric:      metric,
				})
			}
		}
	}
	return out, true
}

func (s ipSection) asIPv4() *IPv4Config {
	return &IPv4Config{
		Method:        s.method,
		Addresses:     s.addresses,
		Gateway:       s.gateway,
		DNS:           s.dns,
		SearchDomains: s.search,
		Routes:        s.routes,
	}
}

func (s ipSection) asIPv6() *IPv6Config {
	return &IPv6Config{
		Method:        s.method,
		Addresses:     s.addresses,
		Gateway:       s.gateway,
		DNS:           s.dns,
		SearchDomains: s.search,
		Routes:        s.routes,
	}
}

func settingString(settings Settings, section, key string) string {
	value, _ := variantString(settings[section][key])
	return value
}

func settingBool(settings Settings, section, key string) (bool, bool) {
	return variantBool(settings[section][key])
}

func settingBytes(settings Settings, section, key string) ([]byte, bool) {
	return variantBytes(settings[section][key])
}

func settingUint32(settings Settings, section, key string) (uint32, bool) {
	return variantUint32(settings[section][key])
}

func settingStrings(settings Settings, section, key string) ([]string, bool) {
	return variantStrings(settings[section][key])
}

func variantString(v dbus.Variant) (string, bool) {
	if v.Value() == nil {
		return "", false
	}
	var value string
	if err := v.Store(&value); err != nil {
		return "", false
	}
	return value, true
}

func variantBool(v dbus.Variant) (bool, bool) {
	if v.Value() == nil {
		return false, false
	}
	var value bool
	if err := v.Store(&value); err != nil {
		return false, false
	}
	return value, true
}

func variantBytes(v dbus.Variant) ([]byte, bool) {
	if v.Value() == nil {
		return nil, false
	}
	var value []byte
	if err := v.Store(&value); err != nil {
		return nil, false
	}
	return value, true
}

func variantStrings(v dbus.Variant) ([]string, bool) {
	if v.Value() == nil {
		return nil, false
	}
	var value []string
	if err := v.Store(&value); err != nil {
		return nil, false
	}
	return value, true
}

func variantUint32(v dbus.Variant) (uint32, bool) {
	if v.Value() == nil {
		return 0, false
	}
	var value uint32
	if err := v.Store(&value); err != nil {
		return 0, false
	}
	return value, true
}
