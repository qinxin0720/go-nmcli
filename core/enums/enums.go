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

package enums

import "fmt"

// State is the overall NetworkManager state (NMState).
type State uint32

const (
	StateUnknown         State = 0
	StateDisabled        State = 10
	StateDisconnected    State = 20
	StateDisconnecting   State = 30
	StateConnecting      State = 40
	StateConnectedLocal  State = 50
	StateConnectedSite   State = 60
	StateConnectedGlobal State = 70
)

func (s State) String() string {
	switch s {
	case StateUnknown:
		return "unknown"
	case StateDisabled:
		return "disabled"
	case StateDisconnected:
		return "disconnected"
	case StateDisconnecting:
		return "disconnecting"
	case StateConnecting:
		return "connecting"
	case StateConnectedLocal:
		return "connected-local"
	case StateConnectedSite:
		return "connected-site"
	case StateConnectedGlobal:
		return "connected-global"
	default:
		return fmt.Sprintf("State(%d)", uint32(s))
	}
}

// Connectivity is the result of the last connectivity check
// (NMConnectivityState).
type Connectivity uint32

const (
	ConnectivityUnknown Connectivity = 0
	ConnectivityNone    Connectivity = 1
	ConnectivityPortal  Connectivity = 2
	ConnectivityLimited Connectivity = 3
	ConnectivityFull    Connectivity = 4
)

func (c Connectivity) String() string {
	switch c {
	case ConnectivityUnknown:
		return "unknown"
	case ConnectivityNone:
		return "none"
	case ConnectivityPortal:
		return "portal"
	case ConnectivityLimited:
		return "limited"
	case ConnectivityFull:
		return "full"
	default:
		return fmt.Sprintf("Connectivity(%d)", uint32(c))
	}
}

// DeviceType is the general type of a network device (NMDeviceType).
type DeviceType uint32

const (
	DeviceTypeUnknown   DeviceType = 0
	DeviceTypeEthernet  DeviceType = 1
	DeviceTypeWiFi      DeviceType = 2
	DeviceTypeBluetooth DeviceType = 5
	DeviceTypeModem     DeviceType = 8
	DeviceTypeBond      DeviceType = 10
	DeviceTypeVLAN      DeviceType = 11
	DeviceTypeBridge    DeviceType = 13
	DeviceTypeGeneric   DeviceType = 14
	DeviceTypeTun       DeviceType = 16
	DeviceTypeVPN       DeviceType = 17
	DeviceTypeVXLAN     DeviceType = 19
	DeviceTypeWireGuard DeviceType = 29
	DeviceTypeWiFiP2P   DeviceType = 30
	DeviceTypeLoopback  DeviceType = 32
)

func (t DeviceType) String() string {
	switch t {
	case DeviceTypeUnknown:
		return "unknown"
	case DeviceTypeEthernet:
		return "ethernet"
	case DeviceTypeWiFi:
		return "wifi"
	case DeviceTypeBluetooth:
		return "bluetooth"
	case DeviceTypeModem:
		return "modem"
	case DeviceTypeBond:
		return "bond"
	case DeviceTypeVLAN:
		return "vlan"
	case DeviceTypeBridge:
		return "bridge"
	case DeviceTypeGeneric:
		return "generic"
	case DeviceTypeTun:
		return "tun"
	case DeviceTypeVPN:
		return "vpn"
	case DeviceTypeVXLAN:
		return "vxlan"
	case DeviceTypeWireGuard:
		return "wireguard"
	case DeviceTypeWiFiP2P:
		return "wifi-p2p"
	case DeviceTypeLoopback:
		return "loopback"
	default:
		return fmt.Sprintf("DeviceType(%d)", uint32(t))
	}
}

// DeviceState is the state of a single device (NMDeviceState).
type DeviceState uint32

const (
	DeviceStateUnknown      DeviceState = 0
	DeviceStateUnmanaged    DeviceState = 10
	DeviceStateUnavailable  DeviceState = 20
	DeviceStateDisconnected DeviceState = 30
	DeviceStatePrepare      DeviceState = 40
	DeviceStateConfig       DeviceState = 50
	DeviceStateNeedAuth     DeviceState = 60
	DeviceStateIPConfig     DeviceState = 70
	DeviceStateIPCheck      DeviceState = 80
	DeviceStateSecondaries  DeviceState = 90
	DeviceStateActivated    DeviceState = 100
	DeviceStateDeactivating DeviceState = 110
	DeviceStateFailed       DeviceState = 120
)

func (s DeviceState) String() string {
	switch s {
	case DeviceStateUnknown:
		return "unknown"
	case DeviceStateUnmanaged:
		return "unmanaged"
	case DeviceStateUnavailable:
		return "unavailable"
	case DeviceStateDisconnected:
		return "disconnected"
	case DeviceStatePrepare:
		return "prepare"
	case DeviceStateConfig:
		return "config"
	case DeviceStateNeedAuth:
		return "need-auth"
	case DeviceStateIPConfig:
		return "ip-config"
	case DeviceStateIPCheck:
		return "ip-check"
	case DeviceStateSecondaries:
		return "secondaries"
	case DeviceStateActivated:
		return "activated"
	case DeviceStateDeactivating:
		return "deactivating"
	case DeviceStateFailed:
		return "failed"
	default:
		return fmt.Sprintf("DeviceState(%d)", uint32(s))
	}
}

// ActiveConnectionState describes the lifecycle of an active connection
// (NMActiveConnectionState).
type ActiveConnectionState uint32

const (
	ActiveStateUnknown      ActiveConnectionState = 0
	ActiveStateActivating   ActiveConnectionState = 1
	ActiveStateActivated    ActiveConnectionState = 2
	ActiveStateDeactivating ActiveConnectionState = 3
	ActiveStateDeactivated  ActiveConnectionState = 4
)

func (s ActiveConnectionState) String() string {
	switch s {
	case ActiveStateUnknown:
		return "unknown"
	case ActiveStateActivating:
		return "activating"
	case ActiveStateActivated:
		return "activated"
	case ActiveStateDeactivating:
		return "deactivating"
	case ActiveStateDeactivated:
		return "deactivated"
	default:
		return fmt.Sprintf("ActiveConnectionState(%d)", uint32(s))
	}
}

// WiFiMode is the 802.11 operating mode (NM80211Mode).
type WiFiMode uint32

const (
	WiFiModeUnknown WiFiMode = 0
	WiFiModeAdHoc   WiFiMode = 1
	WiFiModeInfra   WiFiMode = 2
	WiFiModeAP      WiFiMode = 3
	WiFiModeMesh    WiFiMode = 4
)

func (m WiFiMode) String() string {
	switch m {
	case WiFiModeUnknown:
		return "unknown"
	case WiFiModeAdHoc:
		return "adhoc"
	case WiFiModeInfra:
		return "infra"
	case WiFiModeAP:
		return "ap"
	case WiFiModeMesh:
		return "mesh"
	default:
		return fmt.Sprintf("WiFiMode(%d)", uint32(m))
	}
}

// ReloadFlags are the flags accepted by Manager.Reload
// (NMManagerReloadFlags, NetworkManager 1.22+).  ReloadFlagNone reloads
// everything that is supported, matching nmcli general reload with no flags.
type ReloadFlags uint32

const (
	ReloadFlagNone    ReloadFlags = 0
	ReloadFlagConf    ReloadFlags = 0x1
	ReloadFlagDNSRC   ReloadFlags = 0x2
	ReloadFlagDNSFull ReloadFlags = 0x4
	ReloadFlagAll     ReloadFlags = ReloadFlagConf | ReloadFlagDNSRC | ReloadFlagDNSFull
)

// Has reports whether all bits in mask are set.
func (f ReloadFlags) Has(mask ReloadFlags) bool { return f&mask == mask }

// ApFlags describes access point capabilities (NM80211ApFlags).
type ApFlags uint32

const (
	ApFlagNone    ApFlags = 0
	ApFlagPrivacy ApFlags = 0x1
	ApFlagWPS     ApFlags = 0x2
	ApFlagWPSPBC  ApFlags = 0x4
	ApFlagWPSPIN  ApFlags = 0x8
)

// ApSecurityFlags describes access point security requirements
// (NM80211ApSecurityFlags).
type ApSecurityFlags uint32

const (
	ApSecNone             ApSecurityFlags = 0
	ApSecPairWEP40        ApSecurityFlags = 0x1
	ApSecPairWEP104       ApSecurityFlags = 0x2
	ApSecPairTKIP         ApSecurityFlags = 0x4
	ApSecPairCCMP         ApSecurityFlags = 0x8
	ApSecGroupWEP40       ApSecurityFlags = 0x10
	ApSecGroupWEP104      ApSecurityFlags = 0x20
	ApSecGroupTKIP        ApSecurityFlags = 0x40
	ApSecGroupCCMP        ApSecurityFlags = 0x80
	ApSecKeyMgmtPSK       ApSecurityFlags = 0x100
	ApSecKeyMgmt8021X     ApSecurityFlags = 0x200
	ApSecKeyMgmtSAE       ApSecurityFlags = 0x400
	ApSecKeyMgmtOWE       ApSecurityFlags = 0x800
	ApSecKeyMgmtOWETM     ApSecurityFlags = 0x1000
	ApSecKeyMgmtSuiteB192 ApSecurityFlags = 0x2000
)

// Has reports whether all bits in mask are set.
func (f ApSecurityFlags) Has(mask ApSecurityFlags) bool {
	return f&mask == mask
}

// SecurityName returns a short human-readable name for the strongest security
// protocol advertised by the access point.
func (f ApSecurityFlags) SecurityName() string {
	switch {
	case f.Has(ApSecKeyMgmtSAE):
		return "WPA3-SAE"
	case f.Has(ApSecKeyMgmtPSK):
		return "WPA/WPA2-PSK"
	case f.Has(ApSecKeyMgmt8021X):
		return "WPA-Enterprise"
	case f.Has(ApSecKeyMgmtOWE | ApSecKeyMgmtOWETM):
		return "OWE"
	case f.Has(ApSecPairWEP40 | ApSecPairWEP104):
		return "WEP"
	default:
		return "open"
	}
}

// IPTunnelMode is the ip-tunnel.mode value (NMIPTunnelMode).
type IPTunnelMode uint32

const (
	IPTunnelModeIPIP      IPTunnelMode = 1
	IPTunnelModeGRE       IPTunnelMode = 2
	IPTunnelModeSIT       IPTunnelMode = 3
	IPTunnelModeISATAP    IPTunnelMode = 4
	IPTunnelModeVTI       IPTunnelMode = 5
	IPTunnelModeIP6IP6    IPTunnelMode = 6
	IPTunnelModeIPIP6     IPTunnelMode = 7
	IPTunnelModeIP6GRE    IPTunnelMode = 8
	IPTunnelModeVTI6      IPTunnelMode = 9
	IPTunnelModeGRETAP    IPTunnelMode = 10
	IPTunnelModeIP6GRETAP IPTunnelMode = 11
)

func (m IPTunnelMode) String() string {
	switch m {
	case IPTunnelModeIPIP:
		return "ipip"
	case IPTunnelModeGRE:
		return "gre"
	case IPTunnelModeSIT:
		return "sit"
	case IPTunnelModeISATAP:
		return "isatap"
	case IPTunnelModeVTI:
		return "vti"
	case IPTunnelModeIP6IP6:
		return "ip6ip6"
	case IPTunnelModeIPIP6:
		return "ipip6"
	case IPTunnelModeIP6GRE:
		return "ip6gre"
	case IPTunnelModeVTI6:
		return "vti6"
	case IPTunnelModeGRETAP:
		return "gretap"
	case IPTunnelModeIP6GRETAP:
		return "ip6gretap"
	default:
		return fmt.Sprintf("IPTunnelMode(%d)", uint32(m))
	}
}
