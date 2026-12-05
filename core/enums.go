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

import "github.com/qinxin0720/go-nmcli/core/enums"

// Enumerations are defined in core/enums and re-exported here so existing
// callers can keep using core.DeviceType and friends. New code may import
// core/enums directly to depend on the vocabulary alone.
type (
	// State is the overall NetworkManager state (NMState).
	State = enums.State

	// Connectivity is the result of the last connectivity check.
	Connectivity = enums.Connectivity

	// DeviceType is the general type of a network device.
	DeviceType = enums.DeviceType

	// DeviceState is the state of a single device.
	DeviceState = enums.DeviceState

	// ActiveConnectionState describes the lifecycle of an active connection.
	ActiveConnectionState = enums.ActiveConnectionState

	// WiFiMode is the 802.11 operating mode.
	WiFiMode = enums.WiFiMode

	// ReloadFlags are the flags accepted by Manager.Reload.
	ReloadFlags = enums.ReloadFlags

	// ApFlags describes access point capabilities.
	ApFlags = enums.ApFlags

	// ApSecurityFlags describes access point security requirements.
	ApSecurityFlags = enums.ApSecurityFlags

	// IPTunnelMode is the ip-tunnel.mode value.
	IPTunnelMode = enums.IPTunnelMode
)

// Enum values are likewise re-exported from core/enums.
const (
	StateUnknown         = enums.StateUnknown
	StateDisabled        = enums.StateDisabled
	StateDisconnected    = enums.StateDisconnected
	StateDisconnecting   = enums.StateDisconnecting
	StateConnecting      = enums.StateConnecting
	StateConnectedLocal  = enums.StateConnectedLocal
	StateConnectedSite   = enums.StateConnectedSite
	StateConnectedGlobal = enums.StateConnectedGlobal

	ConnectivityUnknown = enums.ConnectivityUnknown
	ConnectivityNone    = enums.ConnectivityNone
	ConnectivityPortal  = enums.ConnectivityPortal
	ConnectivityLimited = enums.ConnectivityLimited
	ConnectivityFull    = enums.ConnectivityFull

	DeviceTypeUnknown   = enums.DeviceTypeUnknown
	DeviceTypeEthernet  = enums.DeviceTypeEthernet
	DeviceTypeWiFi      = enums.DeviceTypeWiFi
	DeviceTypeBluetooth = enums.DeviceTypeBluetooth
	DeviceTypeModem     = enums.DeviceTypeModem
	DeviceTypeBond      = enums.DeviceTypeBond
	DeviceTypeVLAN      = enums.DeviceTypeVLAN
	DeviceTypeBridge    = enums.DeviceTypeBridge
	DeviceTypeGeneric   = enums.DeviceTypeGeneric
	DeviceTypeTun       = enums.DeviceTypeTun
	DeviceTypeVPN       = enums.DeviceTypeVPN
	DeviceTypeVXLAN     = enums.DeviceTypeVXLAN
	DeviceTypeWireGuard = enums.DeviceTypeWireGuard
	DeviceTypeWiFiP2P   = enums.DeviceTypeWiFiP2P
	DeviceTypeLoopback  = enums.DeviceTypeLoopback

	DeviceStateUnknown      = enums.DeviceStateUnknown
	DeviceStateUnmanaged    = enums.DeviceStateUnmanaged
	DeviceStateUnavailable  = enums.DeviceStateUnavailable
	DeviceStateDisconnected = enums.DeviceStateDisconnected
	DeviceStatePrepare      = enums.DeviceStatePrepare
	DeviceStateConfig       = enums.DeviceStateConfig
	DeviceStateNeedAuth     = enums.DeviceStateNeedAuth
	DeviceStateIPConfig     = enums.DeviceStateIPConfig
	DeviceStateIPCheck      = enums.DeviceStateIPCheck
	DeviceStateSecondaries  = enums.DeviceStateSecondaries
	DeviceStateActivated    = enums.DeviceStateActivated
	DeviceStateDeactivating = enums.DeviceStateDeactivating
	DeviceStateFailed       = enums.DeviceStateFailed

	ActiveStateUnknown      = enums.ActiveStateUnknown
	ActiveStateActivating   = enums.ActiveStateActivating
	ActiveStateActivated    = enums.ActiveStateActivated
	ActiveStateDeactivating = enums.ActiveStateDeactivating
	ActiveStateDeactivated  = enums.ActiveStateDeactivated

	WiFiModeUnknown = enums.WiFiModeUnknown
	WiFiModeAdHoc   = enums.WiFiModeAdHoc
	WiFiModeInfra   = enums.WiFiModeInfra
	WiFiModeAP      = enums.WiFiModeAP
	WiFiModeMesh    = enums.WiFiModeMesh

	ReloadFlagNone    = enums.ReloadFlagNone
	ReloadFlagConf    = enums.ReloadFlagConf
	ReloadFlagDNSRC   = enums.ReloadFlagDNSRC
	ReloadFlagDNSFull = enums.ReloadFlagDNSFull
	ReloadFlagAll     = enums.ReloadFlagAll

	ApFlagNone    = enums.ApFlagNone
	ApFlagPrivacy = enums.ApFlagPrivacy
	ApFlagWPS     = enums.ApFlagWPS
	ApFlagWPSPBC  = enums.ApFlagWPSPBC
	ApFlagWPSPIN  = enums.ApFlagWPSPIN

	ApSecNone             = enums.ApSecNone
	ApSecPairWEP40        = enums.ApSecPairWEP40
	ApSecPairWEP104       = enums.ApSecPairWEP104
	ApSecPairTKIP         = enums.ApSecPairTKIP
	ApSecPairCCMP         = enums.ApSecPairCCMP
	ApSecGroupWEP40       = enums.ApSecGroupWEP40
	ApSecGroupWEP104      = enums.ApSecGroupWEP104
	ApSecGroupTKIP        = enums.ApSecGroupTKIP
	ApSecGroupCCMP        = enums.ApSecGroupCCMP
	ApSecKeyMgmtPSK       = enums.ApSecKeyMgmtPSK
	ApSecKeyMgmt8021X     = enums.ApSecKeyMgmt8021X
	ApSecKeyMgmtSAE       = enums.ApSecKeyMgmtSAE
	ApSecKeyMgmtOWE       = enums.ApSecKeyMgmtOWE
	ApSecKeyMgmtOWETM     = enums.ApSecKeyMgmtOWETM
	ApSecKeyMgmtSuiteB192 = enums.ApSecKeyMgmtSuiteB192

	IPTunnelModeIPIP      = enums.IPTunnelModeIPIP
	IPTunnelModeGRE       = enums.IPTunnelModeGRE
	IPTunnelModeSIT       = enums.IPTunnelModeSIT
	IPTunnelModeISATAP    = enums.IPTunnelModeISATAP
	IPTunnelModeVTI       = enums.IPTunnelModeVTI
	IPTunnelModeIP6IP6    = enums.IPTunnelModeIP6IP6
	IPTunnelModeIPIP6     = enums.IPTunnelModeIPIP6
	IPTunnelModeIP6GRE    = enums.IPTunnelModeIP6GRE
	IPTunnelModeVTI6      = enums.IPTunnelModeVTI6
	IPTunnelModeGRETAP    = enums.IPTunnelModeGRETAP
	IPTunnelModeIP6GRETAP = enums.IPTunnelModeIP6GRETAP
)
