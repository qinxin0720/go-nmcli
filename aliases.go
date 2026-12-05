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

// This file holds non-function re-exports: type aliases, constants and
// sentinel errors from the subpackages. Function re-exports live in
// facade_core.go (core) and facade_connection.go (connection).

import (
	"github.com/qinxin0720/go-nmcli/agent"
	"github.com/qinxin0720/go-nmcli/connection"
	"github.com/qinxin0720/go-nmcli/core"
	"github.com/qinxin0720/go-nmcli/device"
	"github.com/qinxin0720/go-nmcli/general"
)

// Shared type aliases re-exported from core.
type (
	AccessPointAddedEvent   = core.AccessPointAddedEvent
	AccessPointRemovedEvent = core.AccessPointRemovedEvent
	ActiveConnectionState   = core.ActiveConnectionState
	ActiveStateChangedEvent = core.ActiveStateChangedEvent
	ApFlags                 = core.ApFlags
	ApSecurityFlags         = core.ApSecurityFlags
	Conn                    = core.Conn
	ConnectionAddedEvent    = core.ConnectionAddedEvent
	ConnectionRemovedEvent  = core.ConnectionRemovedEvent
	ConnectionUpdatedEvent  = core.ConnectionUpdatedEvent
	Connectivity            = core.Connectivity
	DeviceAddedEvent        = core.DeviceAddedEvent
	DeviceRemovedEvent      = core.DeviceRemovedEvent
	DeviceState             = core.DeviceState
	DeviceStateChangedEvent = core.DeviceStateChangedEvent
	DeviceType              = core.DeviceType
	Error                   = core.Error
	Event                   = core.Event
	IPRoute                 = core.IPRoute
	IPTunnelMode            = core.IPTunnelMode
	IPv4Address             = core.IPv4Address
	PropertiesChangedEvent  = core.PropertiesChangedEvent
	Property                = core.Property
	ReloadFlags             = core.ReloadFlags
	Setting                 = core.Setting
	SettingChange           = core.SettingChange
	SettingChangeOp         = core.SettingChangeOp
	SettingOption           = core.SettingOption
	Settings                = core.Settings
	State                   = core.State
	StateChangedEvent       = core.StateChangedEvent
	WiFiMode                = core.WiFiMode
)

// Object-model types are re-exported from the command subpackages so that
// callers can use a single import. These are lightweight handles: they hold a
// D-Bus object path and a reference to the shared connection. Every method
// takes a context.Context and may fail, because each one performs a live D-Bus
// call (there is no local cache).
//
// The lazy handle constructors (device.NewBridge, connection.NewConnection,
// connection.NewActiveConnection and their siblings) are intentionally not
// re-exported: callers obtain validated handles from Client query and Create*
// methods instead of building them from raw object paths.
type (
	// Device is a NetworkManager device (org.freedesktop.NetworkManager.Device).
	Device = device.Device

	// WirelessDevice adds Wi-Fi operations to a Device.
	WirelessDevice = device.WirelessDevice

	// AccessPoint is a Wi-Fi access point.
	AccessPoint = device.AccessPoint

	// ScanOptions customises a Wi-Fi scan request.
	ScanOptions = device.ScanOptions

	// SecretAgent answers NetworkManager secret requests.
	SecretAgent = agent.SecretAgent

	// SecretProvider supplies secrets for a SecretAgent.
	SecretProvider = agent.SecretProvider

	// SecretRequest describes one secret request from NetworkManager.
	SecretRequest = agent.SecretRequest

	// Bridge is a Linux bridge device.
	Bridge = device.Bridge

	// Bond is a Linux bond device.
	Bond = device.Bond

	// VLAN is a VLAN interface.
	VLAN = device.VLAN

	// VXLAN is a VXLAN interface.
	VXLAN = device.VXLAN

	// IPConfig is the effective IPv4 or IPv6 configuration.
	IPConfig = device.IPConfig

	// IPConfigs holds a device's IPv4 and IPv6 configuration.
	IPConfigs = device.IPConfigs

	// DeviceStatus is one row of the device status listing.
	DeviceStatus = device.DeviceStatus

	// AppliedConnection is the configuration currently applied to a device.
	AppliedConnection = device.AppliedConnection

	// LLDPNeighbor is one neighbour discovered through LLDP.
	LLDPNeighbor = device.LLDPNeighbor

	// Connection is a saved connection profile.
	Connection = connection.Connection

	// ActiveConnection is an activation attempt or live connection.
	ActiveConnection = connection.ActiveConnection

	// ConnectionView is one row of the "connection show" listing.
	ConnectionView = connection.ConnectionView

	// ConnectionProfile is the complete profile view of a connection.
	ConnectionProfile = connection.ConnectionProfile

	// ConnectionSelector selects a profile by ID, UUID, path or active path.
	ConnectionSelector = connection.ConnectionSelector

	// ConnectionSelectorKind identifies how a ConnectionSelector addresses a
	// profile.
	ConnectionSelectorKind = connection.ConnectionSelectorKind

	// ConnectionSortField is one sort key for connection listings.
	ConnectionSortField = connection.ConnectionSortField

	// ConnectionOrder is one category of the connection show ordering.
	ConnectionOrder = connection.ConnectionOrder

	// ActivationOptions customises connection activation.
	ActivationOptions = connection.ActivationOptions

	// Update2Flags are the flags accepted by Settings.Connection.Update2.
	Update2Flags = connection.Update2Flags

	// Update2Args carries the extensible arguments of Update2.
	Update2Args = connection.Update2Args

	// AddConnection2Flags are the flags accepted by Settings.AddConnection2.
	AddConnection2Flags = connection.AddConnection2Flags

	// AddConnection2Args carries the extensible arguments of AddConnection2.
	AddConnection2Args = connection.AddConnection2Args

	// ConnectionFlags describes NMSettingsConnectionFlags.
	ConnectionFlags = connection.ConnectionFlags

	// StatusSnapshot is a snapshot of NetworkManager's global state.
	StatusSnapshot = general.StatusSnapshot
)

// Constants are re-exported from core.
const (
	AccessPointInterface        = core.AccessPointInterface
	ActiveInterface             = core.ActiveInterface
	ActiveStateActivated        = core.ActiveStateActivated
	ActiveStateActivating       = core.ActiveStateActivating
	ActiveStateDeactivated      = core.ActiveStateDeactivated
	ActiveStateDeactivating     = core.ActiveStateDeactivating
	ActiveStateUnknown          = core.ActiveStateUnknown
	AgentManagerInterface       = core.AgentManagerInterface
	AgentManagerPath            = core.AgentManagerPath
	ApFlagNone                  = core.ApFlagNone
	ApFlagPrivacy               = core.ApFlagPrivacy
	ApFlagWPS                   = core.ApFlagWPS
	ApFlagWPSPBC                = core.ApFlagWPSPBC
	ApFlagWPSPIN                = core.ApFlagWPSPIN
	ApSecGroupCCMP              = core.ApSecGroupCCMP
	ApSecGroupTKIP              = core.ApSecGroupTKIP
	ApSecGroupWEP104            = core.ApSecGroupWEP104
	ApSecGroupWEP40             = core.ApSecGroupWEP40
	ApSecKeyMgmt8021X           = core.ApSecKeyMgmt8021X
	ApSecKeyMgmtOWE             = core.ApSecKeyMgmtOWE
	ApSecKeyMgmtOWETM           = core.ApSecKeyMgmtOWETM
	ApSecKeyMgmtPSK             = core.ApSecKeyMgmtPSK
	ApSecKeyMgmtSAE             = core.ApSecKeyMgmtSAE
	ApSecKeyMgmtSuiteB192       = core.ApSecKeyMgmtSuiteB192
	ApSecNone                   = core.ApSecNone
	ApSecPairCCMP               = core.ApSecPairCCMP
	ApSecPairTKIP               = core.ApSecPairTKIP
	ApSecPairWEP104             = core.ApSecPairWEP104
	ApSecPairWEP40              = core.ApSecPairWEP40
	ConnectivityFull            = core.ConnectivityFull
	ConnectivityLimited         = core.ConnectivityLimited
	ConnectivityNone            = core.ConnectivityNone
	ConnectivityPortal          = core.ConnectivityPortal
	ConnectivityUnknown         = core.ConnectivityUnknown
	Dest                        = core.Dest
	DeviceInterface             = core.DeviceInterface
	DeviceStateActivated        = core.DeviceStateActivated
	DeviceStateConfig           = core.DeviceStateConfig
	DeviceStateDeactivating     = core.DeviceStateDeactivating
	DeviceStateDisconnected     = core.DeviceStateDisconnected
	DeviceStateFailed           = core.DeviceStateFailed
	DeviceStateIPCheck          = core.DeviceStateIPCheck
	DeviceStateIPConfig         = core.DeviceStateIPConfig
	DeviceStateNeedAuth         = core.DeviceStateNeedAuth
	DeviceStatePrepare          = core.DeviceStatePrepare
	DeviceStateSecondaries      = core.DeviceStateSecondaries
	DeviceStateUnavailable      = core.DeviceStateUnavailable
	DeviceStateUnknown          = core.DeviceStateUnknown
	DeviceStateUnmanaged        = core.DeviceStateUnmanaged
	DeviceTypeBluetooth         = core.DeviceTypeBluetooth
	DeviceTypeBond              = core.DeviceTypeBond
	DeviceTypeBridge            = core.DeviceTypeBridge
	DeviceTypeEthernet          = core.DeviceTypeEthernet
	DeviceTypeGeneric           = core.DeviceTypeGeneric
	DeviceTypeLoopback          = core.DeviceTypeLoopback
	DeviceTypeModem             = core.DeviceTypeModem
	DeviceTypeTun               = core.DeviceTypeTun
	DeviceTypeUnknown           = core.DeviceTypeUnknown
	DeviceTypeVLAN              = core.DeviceTypeVLAN
	DeviceTypeVPN               = core.DeviceTypeVPN
	DeviceTypeVXLAN             = core.DeviceTypeVXLAN
	DeviceTypeWiFi              = core.DeviceTypeWiFi
	DeviceTypeWiFiP2P           = core.DeviceTypeWiFiP2P
	DeviceTypeWireGuard         = core.DeviceTypeWireGuard
	IPTunnelModeGRE             = core.IPTunnelModeGRE
	IPTunnelModeGRETAP          = core.IPTunnelModeGRETAP
	IPTunnelModeIP6GRE          = core.IPTunnelModeIP6GRE
	IPTunnelModeIP6GRETAP       = core.IPTunnelModeIP6GRETAP
	IPTunnelModeIP6IP6          = core.IPTunnelModeIP6IP6
	IPTunnelModeIPIP            = core.IPTunnelModeIPIP
	IPTunnelModeIPIP6           = core.IPTunnelModeIPIP6
	IPTunnelModeISATAP          = core.IPTunnelModeISATAP
	IPTunnelModeSIT             = core.IPTunnelModeSIT
	IPTunnelModeVTI             = core.IPTunnelModeVTI
	IPTunnelModeVTI6            = core.IPTunnelModeVTI6
	ManagerInterface            = core.ManagerInterface
	ManagerPath                 = core.ManagerPath
	NoObject                    = core.NoObject
	PropertiesInterface         = core.PropertiesInterface
	ReloadFlagAll               = core.ReloadFlagAll
	ReloadFlagConf              = core.ReloadFlagConf
	ReloadFlagDNSFull           = core.ReloadFlagDNSFull
	ReloadFlagDNSRC             = core.ReloadFlagDNSRC
	ReloadFlagNone              = core.ReloadFlagNone
	SettingAppend               = core.SettingAppend
	SettingRemove               = core.SettingRemove
	SettingSet                  = core.SettingSet
	SettingsConnectionInterface = core.SettingsConnectionInterface
	SettingsInterface           = core.SettingsInterface
	SettingsPath                = core.SettingsPath
	SignalBuffer                = core.SignalBuffer
	StateConnectedGlobal        = core.StateConnectedGlobal
	StateConnectedLocal         = core.StateConnectedLocal
	StateConnectedSite          = core.StateConnectedSite
	StateConnecting             = core.StateConnecting
	StateDisabled               = core.StateDisabled
	StateDisconnected           = core.StateDisconnected
	StateDisconnecting          = core.StateDisconnecting
	StateUnknown                = core.StateUnknown
	WiFiModeAP                  = core.WiFiModeAP
	WiFiModeAdHoc               = core.WiFiModeAdHoc
	WiFiModeInfra               = core.WiFiModeInfra
	WiFiModeMesh                = core.WiFiModeMesh
	WiFiModeUnknown             = core.WiFiModeUnknown
	WirelessInterface           = core.WirelessInterface
)

// Sentinel errors are re-exported from core.
var (
	ErrAlreadyExists    = core.ErrAlreadyExists
	ErrChannelFull      = core.ErrChannelFull
	ErrClosed           = core.ErrClosed
	ErrDeviceBusy       = core.ErrDeviceBusy
	ErrIPConflict       = core.ErrIPConflict
	ErrInvalidArgs      = core.ErrInvalidArgs
	ErrNoSecrets        = core.ErrNoSecrets
	ErrNotFound         = core.ErrNotFound
	ErrNotSupported     = core.ErrNotSupported
	ErrPermissionDenied = core.ErrPermissionDenied
)
