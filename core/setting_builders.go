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
	"os/user"

	"github.com/godbus/dbus/v5"
)

// --- High-level connection builders ---

// SettingOption customises a connection profile built by one of the New*
// helpers.
type SettingOption func(Settings)

// WithUUID overrides the randomly generated connection UUID.
func WithUUID(uuid string) SettingOption {
	return func(s Settings) {
		s[settingConnection]["uuid"] = dbus.MakeVariant(uuid)
	}
}

// WithAutoconnect sets connection.autoconnect.
func WithAutoconnect(enabled bool) SettingOption {
	return func(s Settings) {
		s[settingConnection]["autoconnect"] = dbus.MakeVariant(enabled)
	}
}

// WithInterface sets connection.interface-name.
func WithInterface(ifname string) SettingOption {
	return func(s Settings) {
		s[settingConnection]["interface-name"] = dbus.MakeVariant(ifname)
	}
}

// WithIPv4DHCP configures IPv4 to use DHCP.
func WithIPv4DHCP() SettingOption {
	return func(s Settings) {
		s[settingIPv4]["method"] = dbus.MakeVariant("auto")
	}
}

// WithIPv4Manual configures static IPv4 addresses. The first non-empty
// Gateway in addresses is written to ipv4.gateway.
func WithIPv4Manual(addresses ...IPv4Address) SettingOption {
	return func(s Settings) {
		s[settingIPv4]["method"] = dbus.MakeVariant("manual")
		p := PropIPv4AddressData(addresses...)
		s[settingIPv4][p.Name] = p.Value
		for _, a := range addresses {
			if a.Gateway != "" {
				g := PropIPv4Gateway(a.Gateway)
				s[settingIPv4][g.Name] = g.Value
				break
			}
		}
	}
}

// WithIPv4DNS sets static DNS servers.
func WithIPv4DNS(servers ...string) SettingOption {
	return func(s Settings) {
		p := PropIPv4DNS(servers...)
		s[settingIPv4][p.Name] = p.Value
	}
}

// WithWirelessHidden sets 802-11-wireless.hidden (nmcli --hidden).
func WithWirelessHidden(hidden bool) SettingOption {
	return sectionOption(settingWireless, PropWirelessHidden(hidden))
}

// WithWirelessBand sets 802-11-wireless.band ("a" or "bg").
func WithWirelessBand(band string) SettingOption {
	return sectionOption(settingWireless, PropWirelessBand(band))
}

// WithWirelessChannel sets 802-11-wireless.channel.
func WithWirelessChannel(channel uint32) SettingOption {
	return sectionOption(settingWireless, PropWirelessChannel(channel))
}

// WithPrivateUser restricts a profile to the current OS user, matching
// nmcli's wifi connect --private: connection.permissions is set to
// "user:<username>:". If the current user cannot be determined the profile is
// left unchanged.
func WithPrivateUser() SettingOption {
	return func(s Settings) {
		u, err := user.Current()
		if err != nil || u.Username == "" {
			return
		}
		s[settingConnection]["permissions"] = dbus.MakeVariant([]string{"user:" + u.Username + ":"})
	}
}

// sectionOption returns a SettingOption that sets properties in one section,
// creating the section when it does not exist yet.
func sectionOption(section string, props ...Property) SettingOption {
	return func(s Settings) {
		if s[section] == nil {
			s[section] = map[string]dbus.Variant{}
		}
		for _, p := range props {
			s[section][p.Name] = p.Value
		}
	}
}

func baseConnectionSettings(id, typ string, opts ...SettingOption) Settings {
	s := NewSettings(NewSetting(settingConnection,
		PropConnectionID(id),
		PropConnectionUUID(GenerateUUID()),
		PropConnectionType(typ),
		PropConnectionAutoconnect(true),
	))
	s[settingIPv4] = map[string]dbus.Variant{"method": dbus.MakeVariant("auto")}
	s[settingIPv6] = map[string]dbus.Variant{"method": dbus.MakeVariant("auto")}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// NewEthernetConnection builds a wired Ethernet profile.
func NewEthernetConnection(id, ifname string, opts ...SettingOption) Settings {
	all := append([]SettingOption{WithInterface(ifname)}, opts...)
	return baseConnectionSettings(id, "802-3-ethernet", all...)
}

// NewWiFiConnection builds an infrastructure-mode Wi-Fi profile.  An empty
// password produces an open network profile.
// NewWiFiConnection builds a Wi-Fi profile. A non-empty password selects
// WPA-PSK security. opts are applied last, so they can override or extend the
// generated properties (for example WithWirelessHidden).
func NewWiFiConnection(id, ssid, password string, opts ...SettingOption) Settings {
	s := baseConnectionSettings(id, "802-11-wireless")
	// Do not set 802-11-wireless.mode: NetworkManager completes it from the
	// selected access point. Explicitly setting "infra" can make NM reject
	// the profile with "connection does not match access point" on some
	// versions when a specific AP is supplied.
	s[settingWireless] = map[string]dbus.Variant{
		"ssid": dbus.MakeVariant([]byte(ssid)),
	}
	if password != "" {
		s[settingWireless]["security"] = dbus.MakeVariant(settingWirelessSecurity)
		s[settingWirelessSecurity] = map[string]dbus.Variant{
			"key-mgmt": dbus.MakeVariant("wpa-psk"),
			"psk":      dbus.MakeVariant(password),
		}
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// NewWEPConnection builds a Wi-Fi profile using WEP security. key is the WEP
// key; keyType is 1 for a raw key (the default when 0) or 2 for a passphrase.
// opts are applied last.
func NewWEPConnection(id, ssid, key string, keyType uint32, opts ...SettingOption) Settings {
	s := baseConnectionSettings(id, "802-11-wireless")
	s[settingWireless] = map[string]dbus.Variant{
		"ssid":     dbus.MakeVariant([]byte(ssid)),
		"security": dbus.MakeVariant(settingWirelessSecurity),
	}
	if keyType == 0 {
		keyType = 1
	}
	security := map[string]dbus.Variant{
		"key-mgmt":     dbus.MakeVariant("none"),
		"wep-key-type": dbus.MakeVariant(keyType),
	}
	if key != "" {
		security["wep-key0"] = dbus.MakeVariant(key)
	}
	s[settingWirelessSecurity] = security
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// NewHotspot builds an AP-mode Wi-Fi profile with IPv4 sharing enabled.
func NewHotspot(id, ssid, password, ifname string, opts ...SettingOption) Settings {
	s := baseConnectionSettings(id, "802-11-wireless")
	s[settingConnection]["interface-name"] = dbus.MakeVariant(ifname)
	s[settingIPv4]["method"] = dbus.MakeVariant("shared")
	s[settingIPv6]["method"] = dbus.MakeVariant("disabled")
	s[settingWireless] = map[string]dbus.Variant{
		"ssid": dbus.MakeVariant([]byte(ssid)),
		"mode": dbus.MakeVariant("ap"),
		"band": dbus.MakeVariant("bg"),
	}
	if password != "" {
		s[settingWireless]["security"] = dbus.MakeVariant(settingWirelessSecurity)
		s[settingWirelessSecurity] = map[string]dbus.Variant{
			"key-mgmt": dbus.MakeVariant("wpa-psk"),
			"psk":      dbus.MakeVariant(password),
		}
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// NewVPNConnection builds a VPN profile.  Provider-specific data should be
// added to the returned Settings under the "vpn" section.
func NewVPNConnection(id, serviceType string, opts ...SettingOption) Settings {
	s := baseConnectionSettings(id, "vpn", opts...)
	s[settingVPN] = map[string]dbus.Variant{
		"service-type": dbus.MakeVariant(serviceType),
	}
	return s
}

// NewBridgeConnection builds a Linux bridge profile.  The bridge is created
// when the profile is activated.
func NewBridgeConnection(id, ifname string, opts ...SettingOption) Settings {
	all := append([]SettingOption{
		WithInterface(ifname),
		PropBridgeSTP(true).asOption(settingBridge),
	}, opts...)
	s := baseConnectionSettings(id, "bridge", all...)
	if _, ok := s[settingBridge]; !ok {
		s[settingBridge] = map[string]dbus.Variant{}
	}
	return s
}

// NewBridgePortConnection builds a profile that enslaves ifname to the bridge
// identified by masterUUID.  IP configuration is disabled on bridge ports;
// it belongs on the bridge interface itself.
func NewBridgePortConnection(id, ifname, masterUUID string, opts ...SettingOption) Settings {
	all := append([]SettingOption{
		WithInterface(ifname),
		func(s Settings) {
			s[settingConnection]["master"] = dbus.MakeVariant(masterUUID)
			s[settingConnection]["slave-type"] = dbus.MakeVariant("bridge")
			s[settingIPv4]["method"] = dbus.MakeVariant("disabled")
			s[settingIPv6]["method"] = dbus.MakeVariant("disabled")
			s[settingBridgePort] = map[string]dbus.Variant{}
		},
	}, opts...)

	// Start from a plain ethernet profile but replace its type and drop any
	// interface-specific settings that do not apply to a bridge port.
	s := baseConnectionSettings(id, "802-3-ethernet", all...)
	return s
}

// NewVLANConnection builds a VLAN profile on parent. parent may be an
// interface name or a connection UUID.
func NewVLANConnection(id, ifname, parent string, vlanID uint32, opts ...SettingOption) Settings {
	all := append([]SettingOption{
		WithInterface(ifname),
		PropVLANID(vlanID).asOption(settingVLAN),
		PropVLANParent(parent).asOption(settingVLAN),
	}, opts...)
	s := baseConnectionSettings(id, "vlan", all...)
	if _, ok := s[settingVLAN]; !ok {
		s[settingVLAN] = map[string]dbus.Variant{}
	}
	return s
}

// NewBondConnection builds a bond profile. A default "mode=active-backup"
// option is added unless opts override it.
func NewBondConnection(id, ifname string, opts ...SettingOption) Settings {
	all := append([]SettingOption{
		WithInterface(ifname),
		PropBondOptions("mode=active-backup").asOption(settingBond),
	}, opts...)
	s := baseConnectionSettings(id, "bond", all...)
	if _, ok := s[settingBond]; !ok {
		s[settingBond] = map[string]dbus.Variant{}
	}
	return s
}

// NewBondPortConnection builds a profile that enslaves ifname to the bond
// identified by masterUUID.
func NewBondPortConnection(id, ifname, masterUUID string, opts ...SettingOption) Settings {
	all := append([]SettingOption{
		WithInterface(ifname),
		func(s Settings) {
			s[settingConnection]["master"] = dbus.MakeVariant(masterUUID)
			s[settingConnection]["slave-type"] = dbus.MakeVariant("bond")
			s[settingIPv4]["method"] = dbus.MakeVariant("disabled")
			s[settingIPv6]["method"] = dbus.MakeVariant("disabled")
			s[settingBondPort] = map[string]dbus.Variant{}
		},
	}, opts...)
	return baseConnectionSettings(id, "802-3-ethernet", all...)
}

// NewVXLANConnection builds a VXLAN profile. parent may be an interface name
// or a connection UUID; remote is the remote VTEP address.
func NewVXLANConnection(id, ifname, parent, remote string, vni uint32, opts ...SettingOption) Settings {
	all := append([]SettingOption{
		WithInterface(ifname),
		PropVXLANID(vni).asOption(settingVXLAN),
		PropVXLANRemote(remote).asOption(settingVXLAN),
		PropVXLANParent(parent).asOption(settingVXLAN),
	}, opts...)
	s := baseConnectionSettings(id, "vxlan", all...)
	if _, ok := s[settingVXLAN]; !ok {
		s[settingVXLAN] = map[string]dbus.Variant{}
	}
	return s
}

// NewIPTunnelConnection builds an IP tunnel profile.
func NewIPTunnelConnection(id, ifname string, mode IPTunnelMode, remote string, opts ...SettingOption) Settings {
	all := append([]SettingOption{
		WithInterface(ifname),
		PropIPTunnelMode(uint32(mode)).asOption(settingIPTunnel),
		PropIPTunnelRemote(remote).asOption(settingIPTunnel),
	}, opts...)
	s := baseConnectionSettings(id, "ip-tunnel", all...)
	if _, ok := s[settingIPTunnel]; !ok {
		s[settingIPTunnel] = map[string]dbus.Variant{}
	}
	return s
}

// NewOVSBridgeConnection builds an Open vSwitch bridge profile.
func NewOVSBridgeConnection(id, ifname string, opts ...SettingOption) Settings {
	all := append([]SettingOption{WithInterface(ifname)}, opts...)
	s := baseConnectionSettings(id, "ovs-bridge", all...)
	if _, ok := s[settingOVSBridge]; !ok {
		s[settingOVSBridge] = map[string]dbus.Variant{}
	}
	return s
}

// NewOVSPortConnection builds an OVS port attached to the bridge identified by
// masterUUID.
func NewOVSPortConnection(id, ifname, masterUUID string, opts ...SettingOption) Settings {
	all := append([]SettingOption{
		WithInterface(ifname),
		func(s Settings) {
			s[settingConnection]["master"] = dbus.MakeVariant(masterUUID)
			s[settingConnection]["slave-type"] = dbus.MakeVariant("ovs-bridge")
			s[settingIPv4]["method"] = dbus.MakeVariant("disabled")
			s[settingIPv6]["method"] = dbus.MakeVariant("disabled")
			s[settingOVSPort] = map[string]dbus.Variant{}
		},
	}, opts...)
	return baseConnectionSettings(id, "ovs-port", all...)
}

// NewOVSInterfaceConnection builds an OVS interface attached to the port
// identified by masterUUID. ifType is usually "internal", "patch" or "dpdk".
func NewOVSInterfaceConnection(id, ifname, masterUUID, ifType string, opts ...SettingOption) Settings {
	all := append([]SettingOption{
		WithInterface(ifname),
		func(s Settings) {
			s[settingConnection]["master"] = dbus.MakeVariant(masterUUID)
			s[settingConnection]["slave-type"] = dbus.MakeVariant("ovs-port")
			s[settingOVSInterface] = map[string]dbus.Variant{}
		},
	}, opts...)
	if ifType != "" {
		all = append(all, PropOVSInterfaceType(ifType).asOption(settingOVSInterface))
	}
	return baseConnectionSettings(id, "ovs-interface", all...)
}

// NewWiFiP2PConnection builds a Wi-Fi P2P profile. peer is the P2P device to
// connect to.
func NewWiFiP2PConnection(id, ifname, peer string, opts ...SettingOption) Settings {
	all := append([]SettingOption{
		WithInterface(ifname),
		PropWiFiP2PPeer(peer).asOption(settingWiFiP2P),
	}, opts...)
	s := baseConnectionSettings(id, "wifi-p2p", all...)
	if _, ok := s[settingWiFiP2P]; !ok {
		s[settingWiFiP2P] = map[string]dbus.Variant{}
	}
	return s
}

// asOption turns a Property into a SettingOption for the named section.
func (p Property) asOption(section string) SettingOption {
	return func(s Settings) {
		if _, ok := s[section]; !ok {
			s[section] = map[string]dbus.Variant{}
		}
		s[section][p.Name] = p.Value
	}
}
