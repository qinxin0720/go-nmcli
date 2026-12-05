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

// Package connection implements the "nmcli connection" command group.
package connection

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/core"
)

// List corresponds to "nmcli connection show". It returns fully populated
// rows (profile handle, settings and active connections); use Connections for
// lightweight handles whose methods make live calls.
func List(ctx context.Context, c *core.Conn, activeOnly bool, sortBy ConnectionSortField, selectors ...ConnectionSelector) ([]ConnectionView, error) {
	return connectionViews(ctx, c, activeOnly, []ConnectionOrder{{Field: sortBy}}, selectors...)
}

// ListOrder corresponds to "nmcli connection show --order ...".  An empty
// order uses nmcli's default active:name:path order.
func ListOrder(ctx context.Context, c *core.Conn, activeOnly bool, order []ConnectionOrder, selectors ...ConnectionSelector) ([]ConnectionView, error) {
	return connectionViews(ctx, c, activeOnly, order, selectors...)
}

// Show corresponds to "nmcli connection show <ID>".
func Show(ctx context.Context, c *core.Conn, selector ConnectionSelector) (*Connection, error) {
	return ResolveConnection(ctx, c, selector)
}

// Add corresponds to "nmcli connection add".
func Add(ctx context.Context, c *core.Conn, settings Settings) (*Connection, error) {
	var path dbus.ObjectPath
	err := c.SettingsObj().CallWithContext(ctx, dbusSettingsInterface+".AddConnection", 0,
		map[string]map[string]dbus.Variant(settings)).Store(&path)
	if err != nil {
		return nil, wrapDBusError("AddConnection", dbus.ObjectPath(dbusSettingsPath), err)
	}
	return NewConnection(c, path), nil
}

// AddTemporary corresponds to "nmcli connection add --temporary".
func AddTemporary(ctx context.Context, c *core.Conn, settings Settings) (*Connection, error) {
	var path dbus.ObjectPath
	err := c.SettingsObj().CallWithContext(ctx, dbusSettingsInterface+".AddConnectionUnsaved", 0,
		map[string]map[string]dbus.Variant(settings)).Store(&path)
	if err != nil {
		return nil, wrapDBusError("AddConnectionUnsaved", dbus.ObjectPath(dbusSettingsPath), err)
	}
	return NewConnection(c, path), nil
}

// Add2 is the extensible form of Add using Settings.AddConnection2 args.
func Add2(ctx context.Context, c *core.Conn, settings Settings, flags AddConnection2Flags, args map[string]dbus.Variant) (*Connection, error) {
	if args == nil {
		args = map[string]dbus.Variant{}
	}
	var path dbus.ObjectPath
	var result map[string]dbus.Variant
	err := c.SettingsObj().CallWithContext(ctx, dbusSettingsInterface+".AddConnection2", 0,
		map[string]map[string]dbus.Variant(settings), uint32(flags), args).Store(&path, &result)
	if err != nil {
		return nil, wrapDBusError("AddConnection2", dbus.ObjectPath(dbusSettingsPath), err)
	}
	return NewConnection(c, path), nil
}

// Modify corresponds to "nmcli connection modify".
func Modify(ctx context.Context, c *core.Conn, selector ConnectionSelector, changes ...SettingChange) error {
	profile, err := ResolveConnection(ctx, c, selector)
	if err != nil {
		return err
	}
	return profile.Modify(ctx, changes...)
}

// ModifyTemporary corresponds to "nmcli connection modify --temporary".
func ModifyTemporary(ctx context.Context, c *core.Conn, selector ConnectionSelector, changes ...SettingChange) error {
	profile, err := ResolveConnection(ctx, c, selector)
	if err != nil {
		return err
	}
	return profile.ModifyUnsaved(ctx, changes...)
}

// RemoveSetting corresponds to
// "nmcli connection modify ID remove <setting>".
func RemoveSetting(ctx context.Context, c *core.Conn, selector ConnectionSelector, setting string) error {
	profile, err := ResolveConnection(ctx, c, selector)
	if err != nil {
		return err
	}
	return profile.RemoveSetting(ctx, setting)
}

// RemoveSettingTemporary is RemoveSetting with --temporary semantics.
func RemoveSettingTemporary(ctx context.Context, c *core.Conn, selector ConnectionSelector, setting string) error {
	profile, err := ResolveConnection(ctx, c, selector)
	if err != nil {
		return err
	}
	return profile.RemoveSettingUnsaved(ctx, setting)
}

// Edit corresponds to "nmcli connection edit" for the non-interactive part of
// the command: it applies setting changes through Update2.  The menu-driven
// editor itself is a CLI presentation feature.
func Edit(ctx context.Context, c *core.Conn, selector ConnectionSelector, flags Update2Flags, expectedVersion uint64, changes ...SettingChange) error {
	profile, err := ResolveConnection(ctx, c, selector)
	if err != nil {
		return err
	}
	return profile.Edit(ctx, flags, expectedVersion, changes...)
}

// Clone corresponds to "nmcli connection clone".
func Clone(ctx context.Context, c *core.Conn, selector ConnectionSelector, newID string, temporary bool) (*Connection, error) {
	profile, err := ResolveConnection(ctx, c, selector)
	if err != nil {
		return nil, err
	}
	settings, err := profile.Settings(ctx)
	if err != nil {
		return nil, err
	}
	if settings[settingConnection] == nil {
		settings[settingConnection] = map[string]dbus.Variant{}
	}
	settings[settingConnection]["id"] = dbus.MakeVariant(newID)
	settings[settingConnection]["uuid"] = dbus.MakeVariant(GenerateUUID())
	if temporary {
		return AddTemporary(ctx, c, settings)
	}
	return Add(ctx, c, settings)
}

// Migrate corresponds to "nmcli connection migrate".  An empty plugin means
// the default "keyfile" plugin.  With no selectors all profiles are migrated.
func Migrate(ctx context.Context, c *core.Conn, plugin string, selectors ...ConnectionSelector) error {
	profiles, err := ConnectionsBy(ctx, c, selectors...)
	if err != nil {
		return err
	}
	for _, profile := range profiles {
		if err := profile.Migrate(ctx, plugin); err != nil {
			return err
		}
	}
	return nil
}

// Delete corresponds to "nmcli connection delete".
func Delete(ctx context.Context, c *core.Conn, selectors ...ConnectionSelector) error {
	profiles, err := ConnectionsBy(ctx, c, selectors...)
	if err != nil {
		return err
	}
	for _, profile := range profiles {
		if err := profile.Delete(ctx); err != nil && !errors.Is(err, core.ErrNotFound) {
			return err
		}
	}
	return nil
}

// Up corresponds to "nmcli connection up".  The selector may be zero when
// ActivationOptions.Interface or Device is set, which asks NetworkManager to
// choose the best profile for that device.
func Up(ctx context.Context, c *core.Conn, selector ConnectionSelector, opts ActivationOptions) (*ActiveConnection, error) {
	return ActivateBySelector(ctx, c, selector, opts)
}

// Down corresponds to "nmcli connection down ID...".  A zero timeout uses
// nmcli's default of 10 seconds.
func Down(ctx context.Context, c *core.Conn, timeout time.Duration, selectors ...ConnectionSelector) error {
	return DeactivateBySelectors(ctx, c, timeout, selectors...)
}

// Reload corresponds to "nmcli connection reload".
func Reload(ctx context.Context, c *core.Conn) (bool, error) {
	var changed bool
	err := c.SettingsObj().CallWithContext(ctx, core.SettingsInterface+".ReloadConnections", 0).Store(&changed)
	return changed, wrapDBusError("ReloadConnections", dbus.ObjectPath(core.SettingsPath), err)
}

// Load corresponds to "nmcli connection load".
func Load(ctx context.Context, c *core.Conn, filenames ...string) (bool, []string, error) {
	var status bool
	var failures []string
	err := c.SettingsObj().CallWithContext(ctx, core.SettingsInterface+".LoadConnections", 0, filenames).Store(&status, &failures)
	return status, failures, wrapDBusError("LoadConnections", dbus.ObjectPath(core.SettingsPath), err)
}

// Import corresponds to "nmcli connection import". The reader must contain
// the library's lossless JSON representation.
func Import(ctx context.Context, c *core.Conn, r io.Reader, temporary bool) (*Connection, error) {
	settings, err := ImportSettings(r)
	if err != nil {
		return nil, err
	}
	if temporary {
		return AddTemporary(ctx, c, settings)
	}
	return Add(ctx, c, settings)
}

// Export corresponds to "nmcli connection export". It writes the library's
// lossless JSON representation.
func Export(ctx context.Context, profile *Connection, w io.Writer) error {
	return profile.Export(ctx, w)
}
