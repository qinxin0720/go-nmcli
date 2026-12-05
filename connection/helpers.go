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

package connection

import (
	"context"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/core"
)

// Conn is the shared D-Bus connection type.
type Conn = core.Conn

// Shared types used by the connection command group.
type (
	Settings                = core.Settings
	SettingChange           = core.SettingChange
	ActiveConnectionState   = core.ActiveConnectionState
	Event                   = core.Event
	ConnectionAddedEvent    = core.ConnectionAddedEvent
	ConnectionRemovedEvent  = core.ConnectionRemovedEvent
	ConnectionUpdatedEvent  = core.ConnectionUpdatedEvent
	ActiveStateChangedEvent = core.ActiveStateChangedEvent
)

// Shared errors and helpers.
var (
	ApplyChanges   = core.ApplyChanges
	ConnectionID   = core.ConnectionID
	ConnectionUUID = core.ConnectionUUID
	GenerateUUID   = core.GenerateUUID
	ErrClosed      = core.ErrClosed
	ErrNotFound    = core.ErrNotFound
	ErrInvalidArgs = core.ErrInvalidArgs
	ErrNoSecrets   = core.ErrNoSecrets
)

func settingString(settings Settings, section, key string) string {
	v, ok := settings[section][key]
	if !ok {
		return ""
	}
	s, err := core.VariantAs[string](v)
	if err != nil {
		return ""
	}
	return s
}

const (
	settingConnection               = "connection"
	settingIPv4                     = "ipv4"
	settingWirelessSecurity         = "802-11-wireless-security"
	setting8021X                    = "802-1x"
	SettingAppend                   = core.SettingAppend
	dbusSettingsPath                = core.SettingsPath
	dbusSettingsInterface           = core.SettingsInterface
	dbusSettingsConnectionInterface = core.SettingsConnectionInterface
	dbusActiveInterface             = core.ActiveInterface
	noObject                        = core.NoObject
	signalBuffer                    = core.SignalBuffer

	ActiveStateUnknown      = core.ActiveStateUnknown
	ActiveStateActivating   = core.ActiveStateActivating
	ActiveStateActivated    = core.ActiveStateActivated
	ActiveStateDeactivating = core.ActiveStateDeactivating
	ActiveStateDeactivated  = core.ActiveStateDeactivated
)

func bodyUint32(sig *dbus.Signal, idx int) (uint32, bool) {
	if sig == nil || idx < 0 || idx >= len(sig.Body) {
		return 0, false
	}
	v, ok := sig.Body[idx].(uint32)
	return v, ok
}

// Thin wrappers over core; keep in sync with device/helpers.go.
func getProperty(ctx context.Context, c *core.Conn, path dbus.ObjectPath, iface, prop string) (dbus.Variant, error) {
	return core.GetProperty(ctx, c, path, iface, prop)
}

func getProperties(ctx context.Context, c *core.Conn, path dbus.ObjectPath, iface string) (map[string]any, error) {
	return core.GetProperties(ctx, c, path, iface)
}

func variantAs[T any](v dbus.Variant) (T, error) { return core.VariantAs[T](v) }

func wrapDBusError(op string, path dbus.ObjectPath, err error) error {
	return core.WrapDBusError(op, path, err)
}

func getDeviceByIPIface(ctx context.Context, c *core.Conn, iface string) (dbus.ObjectPath, error) {
	var path dbus.ObjectPath
	err := c.SysObj().CallWithContext(ctx, core.ManagerInterface+".GetDeviceByIpIface", 0, iface).Store(&path)
	return path, wrapDBusError("GetDeviceByIpIface "+iface, dbus.ObjectPath(core.ManagerPath), err)
}
