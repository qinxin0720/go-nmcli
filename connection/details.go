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
)

// Update2Flags are the flags accepted by Settings.Connection.Update2.
type Update2Flags uint32

const (
	// Update2ToDisk persists the updated profile to disk.
	Update2ToDisk Update2Flags = 0x1
	// Update2InMemory changes only the in-memory profile.
	Update2InMemory Update2Flags = 0x2
	// Update2InMemoryDetached is like Update2InMemory, but with different
	// behaviour when migrating a disk-backed profile into memory.
	Update2InMemoryDetached Update2Flags = 0x4
	// Update2InMemoryOnly is like Update2InMemory, but never touches a
	// disk-backed profile's backing file.
	Update2InMemoryOnly Update2Flags = 0x8
	// Update2Volatile deletes the profile when it disconnects.
	Update2Volatile Update2Flags = 0x10
	// Update2BlockAutoconnect blocks autoconnect on the updated profile.
	Update2BlockAutoconnect Update2Flags = 0x20
	// Update2NoReapply prevents connection.zone and connection.metered from
	// taking effect on an already active device.
	Update2NoReapply Update2Flags = 0x40
)

// Update2Args optionally carries Update2's extensible arguments.
type Update2Args struct {
	// Plugin selects a settings plugin such as "keyfile" or "ifcfg-rh".
	Plugin string
	// VersionID rejects the update if the profile's version differs.  Zero
	// disables the check.
	VersionID uint64
}

// VariantMap converts the arguments to the D-Bus a{sv} representation.
func (a Update2Args) VariantMap() map[string]dbus.Variant {
	args := make(map[string]dbus.Variant, 2)
	if a.Plugin != "" {
		args["plugin"] = dbus.MakeVariant(a.Plugin)
	}
	if a.VersionID != 0 {
		args["version-id"] = dbus.MakeVariant(a.VersionID)
	}
	return args
}

// Update2 is the extensible replacement for Update, UpdateUnsaved and Save.
// An empty settings map means "keep the current settings".  It returns the
// result dictionary, which is currently empty but reserved for future use.
func (c *Connection) Update2(ctx context.Context, settings Settings, flags Update2Flags, args map[string]dbus.Variant) (map[string]dbus.Variant, error) {
	if args == nil {
		args = map[string]dbus.Variant{}
	}
	var result map[string]dbus.Variant
	err := c.c.ObjectAt(c.Path).CallWithContext(ctx, dbusSettingsConnectionInterface+".Update2", 0,
		map[string]map[string]dbus.Variant(settings), uint32(flags), args).Store(&result)
	if err != nil {
		return nil, wrapDBusError("Connection.Update2", c.Path, err)
	}
	return result, nil
}

// Edit applies changes through Update2.  expectedVersion may be zero to skip
// the concurrent-modification check; otherwise it should come from VersionID.
// Unlike Modify, Edit can carry Update2 flags and args.
func (c *Connection) Edit(ctx context.Context, flags Update2Flags, expectedVersion uint64, changes ...SettingChange) error {
	settings, err := c.Settings(ctx)
	if err != nil {
		return err
	}
	if err := ApplyChanges(settings, changes...); err != nil {
		return err
	}
	_, err = c.Update2(ctx, settings, flags, Update2Args{VersionID: expectedVersion}.VariantMap())
	return err
}

// AllSecrets returns secrets from all setting sections, not just one.  It
// requires privileges sufficient to read persistent secrets.
func (c *Connection) AllSecrets(ctx context.Context) (Settings, error) {
	return c.Secrets(ctx, "*")
}

// ClearSecrets removes secrets stored for this profile.
func (c *Connection) ClearSecrets(ctx context.Context) error {
	err := c.c.ObjectAt(c.Path).CallWithContext(ctx, dbusSettingsConnectionInterface+".ClearSecrets", 0).Store()
	return wrapDBusError("Connection.ClearSecrets", c.Path, err)
}

// ConnectionFlags describes NMSettingsConnectionFlags from the Flags property.
type ConnectionFlags uint32

const (
	ConnectionFlagUnsaved     ConnectionFlags = 0x01
	ConnectionFlagNMGenerated ConnectionFlags = 0x02
	ConnectionFlagVolatile    ConnectionFlags = 0x04
	ConnectionFlagExternal    ConnectionFlags = 0x08
)

func (f ConnectionFlags) Has(flag ConnectionFlags) bool { return f&flag != 0 }

// Properties returns all properties of the profile object.
func (c *Connection) Properties(ctx context.Context) (map[string]any, error) {
	return getProperties(ctx, c.c, c.Path, dbusSettingsConnectionInterface)
}

// Filename returns the file backing the profile, if any.
func (c *Connection) Filename(ctx context.Context) (string, error) {
	p, err := getProperty(ctx, c.c, c.Path, dbusSettingsConnectionInterface, "Filename")
	if err != nil {
		return "", err
	}
	return variantAs[string](p)
}

// Flags returns the profile's NMSettingsConnectionFlags.
func (c *Connection) Flags(ctx context.Context) (ConnectionFlags, error) {
	p, err := getProperty(ctx, c.c, c.Path, dbusSettingsConnectionInterface, "Flags")
	if err != nil {
		return 0, err
	}
	v, err := variantAs[uint32](p)
	return ConnectionFlags(v), err
}

// Unsaved reports whether in-memory settings differ from the on-disk profile.
func (c *Connection) Unsaved(ctx context.Context) (bool, error) {
	p, err := getProperty(ctx, c.c, c.Path, dbusSettingsConnectionInterface, "Unsaved")
	if err != nil {
		return false, err
	}
	return variantAs[bool](p)
}

// VersionID returns the profile version for optimistic concurrency control.
// It requires NetworkManager 1.44 or newer.
func (c *Connection) VersionID(ctx context.Context) (uint64, error) {
	p, err := getProperty(ctx, c.c, c.Path, dbusSettingsConnectionInterface, "VersionId")
	if err != nil {
		return 0, err
	}
	return variantAs[uint64](p)
}

// AddConnection2Args carries the extensible arguments of Settings.AddConnection2.
type AddConnection2Args struct {
	// Plugin selects a settings plugin such as "keyfile" or "ifcfg-rh".
	Plugin string
}

// VariantMap converts the arguments to the D-Bus a{sv} representation.
func (a AddConnection2Args) VariantMap() map[string]dbus.Variant {
	args := map[string]dbus.Variant{}
	if a.Plugin != "" {
		args["plugin"] = dbus.MakeVariant(a.Plugin)
	}
	return args
}

// ConnectionProfile describes one profile from a D-Bus property snapshot.
type ConnectionProfile struct {
	Path      dbus.ObjectPath
	Filename  string
	Flags     ConnectionFlags
	Unsaved   bool
	VersionID uint64
	Settings  Settings
}

// ConnectionProfile reads the complete profile view in one call sequence.
// VersionID is best-effort because the property only exists on newer NM.
func (c *Connection) Profile(ctx context.Context) (*ConnectionProfile, error) {
	settings, err := c.Settings(ctx)
	if err != nil {
		return nil, err
	}
	filename, err := c.Filename(ctx)
	if err != nil {
		return nil, err
	}
	flags, err := c.Flags(ctx)
	if err != nil {
		return nil, err
	}
	unsaved, err := c.Unsaved(ctx)
	if err != nil {
		return nil, err
	}
	view := &ConnectionProfile{
		Path:     c.Path,
		Filename: filename,
		Flags:    flags,
		Unsaved:  unsaved,
		Settings: settings,
	}
	view.VersionID, _ = c.VersionID(ctx)
	return view, nil
}
