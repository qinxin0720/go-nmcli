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

// Connection is a stored NetworkManager connection profile
// (org.freedesktop.NetworkManager.Settings.Connection).
type Connection struct {
	c    *Conn
	Path dbus.ObjectPath
}

// Connection returns a handle for an existing profile path.
func NewConnection(c *core.Conn, path dbus.ObjectPath) *Connection {
	return &Connection{c: c, Path: path}
}

// Connections lists all saved connection profiles.
func Connections(ctx context.Context, c *core.Conn) ([]*Connection, error) {
	var paths []dbus.ObjectPath
	if err := c.SettingsObj().CallWithContext(ctx, dbusSettingsInterface+".ListConnections", 0).Store(&paths); err != nil {
		return nil, wrapDBusError("ListConnections", dbus.ObjectPath(dbusSettingsPath), err)
	}
	out := make([]*Connection, 0, len(paths))
	for _, p := range paths {
		out = append(out, NewConnection(c, p))
	}
	return out, nil
}

// ConnectionByUUID finds a profile by UUID.
func ConnectionByUUID(ctx context.Context, c *core.Conn, uuid string) (*Connection, error) {
	var path dbus.ObjectPath
	err := c.SettingsObj().CallWithContext(ctx, dbusSettingsInterface+".GetConnectionByUuid", 0, uuid).Store(&path)
	if err != nil {
		return nil, wrapDBusError("GetConnectionByUuid "+uuid, dbus.ObjectPath(dbusSettingsPath), err)
	}
	return NewConnection(c, path), nil
}

// AddConnection2Flags are the flags accepted by Settings.AddConnection2.
type AddConnection2Flags uint32

const (
	AddConnectionToDisk        AddConnection2Flags = 0x1
	AddConnectionInMemory      AddConnection2Flags = 0x2
	AddConnectionBlockAutoConn AddConnection2Flags = 0x20
)

// Settings returns the profile settings.  Secrets are not included.
func (c *Connection) Settings(ctx context.Context) (Settings, error) {
	var settings map[string]map[string]dbus.Variant
	err := c.c.ObjectAt(c.Path).CallWithContext(ctx, dbusSettingsConnectionInterface+".GetSettings", 0).Store(&settings)
	if err != nil {
		return nil, wrapDBusError("Connection.GetSettings", c.Path, err)
	}
	return Settings(settings), nil
}

// Secrets returns the secrets of one setting section, e.g.
// "802-11-wireless-security".
func (c *Connection) Secrets(ctx context.Context, settingName string) (Settings, error) {
	var secrets map[string]map[string]dbus.Variant
	err := c.c.ObjectAt(c.Path).CallWithContext(ctx, dbusSettingsConnectionInterface+".GetSecrets", 0, settingName).Store(&secrets)
	if err != nil {
		return nil, wrapDBusError("Connection.GetSecrets", c.Path, err)
	}
	return Settings(secrets), nil
}

// Update replaces all settings and saves the profile to disk.
func (c *Connection) Update(ctx context.Context, settings Settings) error {
	err := c.c.ObjectAt(c.Path).CallWithContext(ctx, dbusSettingsConnectionInterface+".Update", 0,
		map[string]map[string]dbus.Variant(settings)).Store()
	return wrapDBusError("Connection.Update", c.Path, err)
}

// UpdateUnsaved replaces settings in memory only.
func (c *Connection) UpdateUnsaved(ctx context.Context, settings Settings) error {
	err := c.c.ObjectAt(c.Path).CallWithContext(ctx, dbusSettingsConnectionInterface+".UpdateUnsaved", 0,
		map[string]map[string]dbus.Variant(settings)).Store()
	return wrapDBusError("Connection.UpdateUnsaved", c.Path, err)
}

// Delete removes the profile.
func (c *Connection) Delete(ctx context.Context) error {
	err := c.c.ObjectAt(c.Path).CallWithContext(ctx, dbusSettingsConnectionInterface+".Delete", 0).Store()
	return wrapDBusError("Connection.Delete", c.Path, err)
}

// Save writes an unsaved profile to disk.
func (c *Connection) Save(ctx context.Context) error {
	err := c.c.ObjectAt(c.Path).CallWithContext(ctx, dbusSettingsConnectionInterface+".Save", 0).Store()
	return wrapDBusError("Connection.Save", c.Path, err)
}

// ID returns connection.id from the profile.
func (c *Connection) ID(ctx context.Context) (string, error) {
	settings, err := c.Settings(ctx)
	if err != nil {
		return "", err
	}
	id, ok := ConnectionID(settings)
	if !ok {
		return "", nil
	}
	return id, nil
}

// Activate activates this profile on device.
func (c *Connection) Activate(ctx context.Context, device, specificObject dbus.ObjectPath) (*ActiveConnection, error) {
	path, err := ActivateConnection(ctx, c.c, c.Path, device, specificObject)
	if err != nil {
		return nil, err
	}
	return NewActiveConnection(c.c, path), nil
}
