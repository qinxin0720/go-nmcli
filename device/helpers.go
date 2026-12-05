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
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/connection"
	"github.com/qinxin0720/go-nmcli/core"
)

// Conn is the shared D-Bus connection type.
type Conn = core.Conn

// Shared types used by the device command group.
type (
	Settings         = core.Settings
	SettingChange    = core.SettingChange
	Property         = core.Property
	DeviceType       = core.DeviceType
	DeviceState      = core.DeviceState
	WiFiMode         = core.WiFiMode
	ApFlags          = core.ApFlags
	ApSecurityFlags  = core.ApSecurityFlags
	IPv4Address      = core.IPv4Address
	IPRoute          = core.IPRoute
	ActiveConnection = connection.ActiveConnection
	Connection       = connection.Connection
	SettingOption    = core.SettingOption
)

// Shared errors and helpers.
var (
	ErrIPConflict           = core.ErrIPConflict
	ErrInvalidArgs          = core.ErrInvalidArgs
	ErrAlreadyExists        = core.ErrAlreadyExists
	ErrNotFound             = core.ErrNotFound
	ErrClosed               = core.ErrClosed
	GenerateUUID            = core.GenerateUUID
	ApplyChanges            = core.ApplyChanges
	PropIPv4AddressData     = core.PropIPv4AddressData
	WithInterface           = core.WithInterface
	WithWirelessHidden      = core.WithWirelessHidden
	WithWirelessBand        = core.WithWirelessBand
	WithWirelessChannel     = core.WithWirelessChannel
	WithPrivateUser         = core.WithPrivateUser
	NewWiFiConnection       = core.NewWiFiConnection
	NewWEPConnection        = core.NewWEPConnection
	NewHotspot              = core.NewHotspot
	NewBridgeConnection     = core.NewBridgeConnection
	NewBridgePortConnection = core.NewBridgePortConnection
	PropIPv6AddressData     = core.PropIPv6AddressData
	PropIPv4DNS             = core.PropIPv4DNS
	PropIPv6DNS             = core.PropIPv6DNS
	PropIPSearchDomains     = core.PropIPSearchDomains
	PropIPv4RouteData       = core.PropIPv4RouteData
	PropIPv6RouteData       = core.PropIPv6RouteData
)

const (
	settingIPv4         = "ipv4"
	settingIPv6         = "ipv6"
	settingConnection   = "connection"
	settingBridge       = "bridge"
	settingBridgePort   = "bridge-port"
	settingBond         = "bond"
	settingBondPort     = "bond-port"
	DeviceTypeUnknown   = core.DeviceTypeUnknown
	DeviceTypeEthernet  = core.DeviceTypeEthernet
	DeviceTypeWiFi      = core.DeviceTypeWiFi
	DeviceTypeBridge    = core.DeviceTypeBridge
	DeviceTypeBond      = core.DeviceTypeBond
	DeviceTypeVPN       = core.DeviceTypeVPN
	DeviceTypeLoopback  = core.DeviceTypeLoopback
	DeviceTypeGeneric   = core.DeviceTypeGeneric
	DeviceTypeTun       = core.DeviceTypeTun
	DeviceTypeVLAN      = core.DeviceTypeVLAN
	DeviceTypeVXLAN     = core.DeviceTypeVXLAN
	DeviceTypeModem     = core.DeviceTypeModem
	DeviceTypeBluetooth = core.DeviceTypeBluetooth
	DeviceTypeWireGuard = core.DeviceTypeWireGuard
	DeviceTypeWiFiP2P   = core.DeviceTypeWiFiP2P

	DeviceStateUnknown      = core.DeviceStateUnknown
	DeviceStateUnmanaged    = core.DeviceStateUnmanaged
	DeviceStateUnavailable  = core.DeviceStateUnavailable
	DeviceStateDisconnected = core.DeviceStateDisconnected
	DeviceStatePrepare      = core.DeviceStatePrepare
	DeviceStateConfig       = core.DeviceStateConfig
	DeviceStateNeedAuth     = core.DeviceStateNeedAuth
	DeviceStateIPConfig     = core.DeviceStateIPConfig
	DeviceStateIPCheck      = core.DeviceStateIPCheck
	DeviceStateSecondaries  = core.DeviceStateSecondaries
	DeviceStateActivated    = core.DeviceStateActivated
	DeviceStateDeactivating = core.DeviceStateDeactivating
	DeviceStateFailed       = core.DeviceStateFailed

	ActiveStateActivated = core.ActiveStateActivated
	signalBuffer         = core.SignalBuffer

	dbusDeviceInterface      = core.DeviceInterface
	dbusWirelessInterface    = core.WirelessInterface
	dbusAccessPointInterface = core.AccessPointInterface
	dbusActiveInterface      = core.ActiveInterface
	noObject                 = core.NoObject
)

// Thin wrappers over core; keep in sync with connection/helpers.go.
func getProperty(ctx context.Context, c *core.Conn, path dbus.ObjectPath, iface, prop string) (dbus.Variant, error) {
	return core.GetProperty(ctx, c, path, iface, prop)
}

func getProperties(ctx context.Context, c *core.Conn, path dbus.ObjectPath, iface string) (map[string]any, error) {
	return core.GetProperties(ctx, c, path, iface)
}

func setProperty(ctx context.Context, c *core.Conn, path dbus.ObjectPath, iface, prop string, value any) error {
	return core.SetProperty(ctx, c, path, iface, prop, value)
}

func variantAs[T any](v dbus.Variant) (T, error) { return core.VariantAs[T](v) }

func propertyAs[T any](props map[string]any, name string) (T, bool, error) {
	return core.PropertyAs[T](props, name)
}

func wrapDBusError(op string, path dbus.ObjectPath, err error) error {
	return core.WrapDBusError(op, path, err)
}

func bodyUint32(sig *dbus.Signal, idx int) (uint32, bool) {
	if sig == nil || idx < 0 || idx >= len(sig.Body) {
		return 0, false
	}
	v, ok := sig.Body[idx].(uint32)
	return v, ok
}

func deadlineTimeout(ctx context.Context, fallback time.Duration) time.Duration {
	if deadline, ok := ctx.Deadline(); ok {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return 0
		}
		if remaining < fallback {
			return remaining
		}
	}
	return fallback
}

const (
	WiFiModeUnknown = core.WiFiModeUnknown
	WiFiModeAdHoc   = core.WiFiModeAdHoc
	WiFiModeInfra   = core.WiFiModeInfra
	WiFiModeAP      = core.WiFiModeAP

	ApFlagNone    = core.ApFlagNone
	ApFlagPrivacy = core.ApFlagPrivacy
	ApFlagWPS     = core.ApFlagWPS
	ApFlagWPSPBC  = core.ApFlagWPSPBC
	ApFlagWPSPIN  = core.ApFlagWPSPIN

	ApSecNone             = core.ApSecNone
	ApSecPairWEP40        = core.ApSecPairWEP40
	ApSecPairWEP104       = core.ApSecPairWEP104
	ApSecPairTKIP         = core.ApSecPairTKIP
	ApSecPairCCMP         = core.ApSecPairCCMP
	ApSecGroupWEP40       = core.ApSecGroupWEP40
	ApSecGroupWEP104      = core.ApSecGroupWEP104
	ApSecGroupTKIP        = core.ApSecGroupTKIP
	ApSecGroupCCMP        = core.ApSecGroupCCMP
	ApSecKeyMgmtPSK       = core.ApSecKeyMgmtPSK
	ApSecKeyMgmtSAE       = core.ApSecKeyMgmtSAE
	ApSecKeyMgmt8021X     = core.ApSecKeyMgmt8021X
	ApSecKeyMgmtOWE       = core.ApSecKeyMgmtOWE
	ApSecKeyMgmtOWETM     = core.ApSecKeyMgmtOWETM
	ApSecKeyMgmtSuiteB192 = core.ApSecKeyMgmtSuiteB192
)
