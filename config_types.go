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

const (
	settingIPv4             = "ipv4"
	settingIPv6             = "ipv6"
	settingWireless         = "802-11-wireless"
	settingWirelessSecurity = "802-11-wireless-security"
	settingBridge           = "bridge"
	settingVLAN             = "vlan"
	settingBond             = "bond"
	settingVXLAN            = "vxlan"
	settingIPTunnel         = "ip-tunnel"
	settingOVSBridge        = "ovs-bridge"
	settingOVSPort          = "ovs-port"
	settingOVSInterface     = "ovs-interface"
	settingWiFiP2P          = "wifi-p2p"
)

// IPv4Config describes IPv4 addressing for a connection profile. The zero
// value means automatic (DHCP); setting Addresses switches the method to
// "manual" unless Method is set explicitly.
type IPv4Config struct {
	Method        string
	Addresses     []IPv4Address
	Gateway       string
	DNS           []string
	SearchDomains []string
	Routes        []IPRoute
}

// IPv6Config describes IPv6 addressing for a connection profile.
type IPv6Config struct {
	Method        string
	Addresses     []IPv4Address
	Gateway       string
	DNS           []string
	SearchDomains []string
	Routes        []IPRoute
}

// EthernetConfig describes a wired Ethernet profile.
type EthernetConfig struct {
	ID          string
	Interface   string
	Autoconnect *bool
	IPv4        *IPv4Config
	IPv6        *IPv6Config
}

// WiFiConfig describes an infrastructure Wi-Fi profile. An empty Password
// creates an open-network profile. Set WEP to interpret Password as a WEP key
// instead of a WPA-PSK passphrase.
type WiFiConfig struct {
	ID          string
	SSID        string
	Password    string
	Interface   string
	Hidden      bool
	WEP         bool   // use WEP security instead of WPA-PSK
	WEPKeyType  uint32 // 1 = key (default), 2 = passphrase; used when WEP is set
	Private     bool   // restrict the profile to the current user (nmcli --private)
	Autoconnect *bool
	IPv4        *IPv4Config
	IPv6        *IPv6Config
}

// Settings builds the raw NetworkManager settings for the profile.
func (c EthernetConfig) Settings() Settings {
	opts := make([]SettingOption, 0, 4)
	if c.Autoconnect != nil {
		opts = append(opts, WithAutoconnect(*c.Autoconnect))
	}
	if c.IPv4 != nil {
		opts = append(opts, c.IPv4.options()...)
	}
	if c.IPv6 != nil {
		opts = append(opts, c.IPv6.options()...)
	}
	return NewEthernetConnection(c.ID, c.Interface, opts...)
}

// Settings builds the raw NetworkManager settings for the profile.
func (c WiFiConfig) Settings() Settings {
	opts := make([]SettingOption, 0, 7)
	if c.Interface != "" {
		opts = append(opts, WithInterface(c.Interface))
	}
	if c.Autoconnect != nil {
		opts = append(opts, WithAutoconnect(*c.Autoconnect))
	}
	if c.IPv4 != nil {
		opts = append(opts, c.IPv4.options()...)
	}
	if c.IPv6 != nil {
		opts = append(opts, c.IPv6.options()...)
	}
	if c.Hidden {
		opts = append(opts, WithWirelessHidden(true))
	}
	if c.Private {
		opts = append(opts, WithPrivateUser())
	}
	if c.WEP {
		return NewWEPConnection(c.ID, c.SSID, c.Password, c.WEPKeyType, opts...)
	}
	return NewWiFiConnection(c.ID, c.SSID, c.Password, opts...)
}

// BridgeConfig describes a Linux bridge profile.
type BridgeConfig struct {
	ID          string
	Interface   string
	STP         *bool
	MACAddress  string
	Autoconnect *bool
	IPv4        *IPv4Config
	IPv6        *IPv6Config
}

// VLANConfig describes an 802.1Q VLAN profile. Parent may be an interface
// name or a connection UUID.
type VLANConfig struct {
	ID          string
	Interface   string
	Parent      string
	VLANID      uint32
	Autoconnect *bool
	IPv4        *IPv4Config
	IPv6        *IPv6Config
}

// BondConfig describes a Linux bond profile.
type BondConfig struct {
	ID          string
	Interface   string
	Options     []string // e.g. "mode=active-backup", "miimon=100"
	Autoconnect *bool
	IPv4        *IPv4Config
	IPv6        *IPv6Config
}

// BondPortConfig describes a profile that enslaves an interface to a bond.
type BondPortConfig struct {
	ID             string
	Interface      string
	ControllerUUID string
}

// IPTunnelConfig describes an IP tunnel profile.
type IPTunnelConfig struct {
	ID               string
	Interface        string
	Mode             IPTunnelMode
	Remote           string
	Local            string
	Parent           string
	TTL              uint32
	MTU              uint32
	InputKey         string
	OutputKey        string
	PathMTUDiscovery *bool
	Autoconnect      *bool
	IPv4             *IPv4Config
	IPv6             *IPv6Config
}

// WiFiP2PConfig describes a Wi-Fi P2P profile.
type WiFiP2PConfig struct {
	ID          string
	Interface   string
	Peer        string
	WPSMethod   uint32
	WFDIEs      []byte
	Autoconnect *bool
	IPv4        *IPv4Config
	IPv6        *IPv6Config
}

// OVSBridgeConfig describes an Open vSwitch bridge profile.
type OVSBridgeConfig struct {
	ID            string
	Interface     string
	STP           *bool
	RSTP          *bool
	McastSnooping *bool
	FailMode      string
	DatapathType  string
}

// OVSPortConfig describes an Open vSwitch port profile.
type OVSPortConfig struct {
	ID             string
	Interface      string
	ControllerUUID string
	VLANMode       string
	Tag            uint32
	LACP           string
	BondMode       string
	BondUpdelay    uint32
	BondDowndelay  uint32
}

// OVSInterfaceConfig describes an Open vSwitch interface profile.
type OVSInterfaceConfig struct {
	ID             string
	Interface      string
	ControllerUUID string
	Type           string // "internal", "patch", "dpdk", or empty
	OFPortRequest  uint32
	Autoconnect    *bool
	IPv4           *IPv4Config
	IPv6           *IPv6Config
}

// VXLANConfig describes a VXLAN profile.
type VXLANConfig struct {
	ID              string
	Interface       string
	Parent          string
	Remote          string
	Local           string
	VNI             uint32
	DestinationPort uint32
	Learning        *bool
	Ageing          uint32
	Autoconnect     *bool
	IPv4            *IPv4Config
	IPv6            *IPv6Config
}

// HotspotConfig describes a Wi-Fi access-point-mode profile with IPv4
// sharing enabled.
type HotspotConfig struct {
	ID        string
	SSID      string
	Password  string
	Interface string
	Band      string // "bg" by default, or "a"
	Channel   uint32 // fixed channel; 0 lets NetworkManager choose
}

// VPNConfig describes a VPN profile. Data is written to the "vpn" setting and
// is provider-specific. Values must be representable as D-Bus variants
// (string, bool, numeric, slices, maps, and so on).
type VPNConfig struct {
	ID          string
	ServiceType string
	Data        map[string]any
	Autoconnect *bool
	IPv4        *IPv4Config
	IPv6        *IPv6Config
}
