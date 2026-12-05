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

package general

import (
	"context"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/core"
)

// Status is a snapshot of the manager's most useful properties.
type StatusSnapshot struct {
	State                   State
	Connectivity            Connectivity
	Version                 string
	NetworkingEnabled       bool
	WirelessEnabled         bool
	WirelessHardwareEnabled bool
	PrimaryConnection       dbus.ObjectPath
	PrimaryConnectionType   string
	Metered                 uint32
	Startup                 bool
}

// Status returns a snapshot of NetworkManager's global state.
func Status(ctx context.Context, c *core.Conn) (*StatusSnapshot, error) {
	props, err := core.GetProperties(ctx, c, dbus.ObjectPath(dbusManagerPath), dbusManagerInterface)
	if err != nil {
		return nil, err
	}

	s := &StatusSnapshot{}
	if v, ok, err := core.PropertyAs[uint32](props, "State"); err != nil {
		return nil, err
	} else if ok {
		s.State = core.State(v)
	}
	if v, ok, err := core.PropertyAs[uint32](props, "Connectivity"); err != nil {
		return nil, err
	} else if ok {
		s.Connectivity = core.Connectivity(v)
	}
	if v, ok, err := core.PropertyAs[string](props, "Version"); err != nil {
		return nil, err
	} else if ok {
		s.Version = v
	}
	if v, ok, err := core.PropertyAs[bool](props, "NetworkingEnabled"); err != nil {
		return nil, err
	} else if ok {
		s.NetworkingEnabled = v
	}
	if v, ok, err := core.PropertyAs[bool](props, "WirelessEnabled"); err != nil {
		return nil, err
	} else if ok {
		s.WirelessEnabled = v
	}
	if v, ok, err := core.PropertyAs[bool](props, "WirelessHardwareEnabled"); err != nil {
		return nil, err
	} else if ok {
		s.WirelessHardwareEnabled = v
	}
	if v, ok, err := core.PropertyAs[dbus.ObjectPath](props, "PrimaryConnection"); err != nil {
		return nil, err
	} else if ok {
		s.PrimaryConnection = v
	}
	if v, ok, err := core.PropertyAs[string](props, "PrimaryConnectionType"); err != nil {
		return nil, err
	} else if ok {
		s.PrimaryConnectionType = v
	}
	if v, ok, err := core.PropertyAs[uint32](props, "Metered"); err != nil {
		return nil, err
	} else if ok {
		s.Metered = v
	}
	if v, ok, err := core.PropertyAs[bool](props, "Startup"); err != nil {
		return nil, err
	} else if ok {
		s.Startup = v
	}
	return s, nil
}

// Version returns the NetworkManager daemon version string.
func Version(ctx context.Context, c *core.Conn) (string, error) {
	return managerPropertyString(ctx, c, "Version")
}

// Reload corresponds to Manager.Reload, the D-Bus operation behind
// "nmcli general reload".  flags selects what to reload; ReloadFlagNone
// reloads everything that is supported.  Requires NetworkManager 1.22 or newer.
func Reload(ctx context.Context, c *core.Conn, flags ReloadFlags) error {
	err := c.SysObj().CallWithContext(ctx, dbusManagerInterface+".Reload", 0, uint32(flags)).Store()
	return core.WrapDBusError("Reload", dbus.ObjectPath(dbusManagerPath), err)
}

// GetPermissions returns the caller's permissions for privileged operations.
func GetPermissions(ctx context.Context, c *core.Conn) (map[string]string, error) {
	var perms map[string]string
	err := c.SysObj().CallWithContext(ctx, dbusManagerInterface+".GetPermissions", 0).Store(&perms)
	return perms, core.WrapDBusError("GetPermissions", dbus.ObjectPath(dbusManagerPath), err)
}

// GetLogging returns the current logging level and domains.
func GetLogging(ctx context.Context, c *core.Conn) (level, domains string, err error) {
	call := c.SysObj().CallWithContext(ctx, dbusManagerInterface+".GetLogging", 0)
	if err := call.Store(&level, &domains); err != nil {
		return "", "", core.WrapDBusError("GetLogging", dbus.ObjectPath(dbusManagerPath), err)
	}
	return level, domains, nil
}

// SetLogging changes the logging level and domains.
func SetLogging(ctx context.Context, c *core.Conn, level, domains string) error {
	err := c.SysObj().CallWithContext(ctx, dbusManagerInterface+".SetLogging", 0, level, domains).Store()
	return core.WrapDBusError("SetLogging", dbus.ObjectPath(dbusManagerPath), err)
}

// VersionInfo returns the daemon version number and capability bit numbers.
func VersionInfo(ctx context.Context, c *core.Conn) ([]uint32, error) {
	p, err := core.GetProperty(ctx, c, dbus.ObjectPath(core.ManagerPath), core.ManagerInterface, "VersionInfo")
	if err != nil {
		return nil, err
	}
	return core.VariantAs[[]uint32](p)
}

// VersionAtLeast compares the daemon version against major.minor.micro.
func VersionAtLeast(ctx context.Context, c *core.Conn, major, minor, micro uint32) (bool, error) {
	info, err := VersionInfo(ctx, c)
	if err != nil {
		return false, err
	}
	if len(info) == 0 {
		return false, ErrNotSupported
	}
	// NM encodes the version as (major << 16 | minor << 8 | micro).
	want := (major << 16) | (minor << 8) | micro
	return info[0] >= want, nil
}

// CheckpointCreate creates a checkpoint so that a test can roll back changes.
func CheckpointCreate(ctx context.Context, c *core.Conn, devices []dbus.ObjectPath, rollbackTimeout, flags uint32) (dbus.ObjectPath, error) {
	var path dbus.ObjectPath
	err := c.SysObj().CallWithContext(ctx, dbusManagerInterface+".CheckpointCreate", 0,
		devices, rollbackTimeout, flags).Store(&path)
	return path, core.WrapDBusError("CheckpointCreate", dbus.ObjectPath(dbusManagerPath), err)
}

// CheckpointRollback rolls a checkpoint back.
func CheckpointRollback(ctx context.Context, c *core.Conn, checkpoint dbus.ObjectPath) (map[string]uint32, error) {
	var result map[string]uint32
	err := c.SysObj().CallWithContext(ctx, dbusManagerInterface+".CheckpointRollback", 0, checkpoint).Store(&result)
	return result, core.WrapDBusError("CheckpointRollback", checkpoint, err)
}

// CheckpointDestroy destroys a checkpoint.  An empty path destroys all of
// them.
func CheckpointDestroy(ctx context.Context, c *core.Conn, checkpoint dbus.ObjectPath) error {
	err := c.SysObj().CallWithContext(ctx, dbusManagerInterface+".CheckpointDestroy", 0, checkpoint).Store()
	return core.WrapDBusError("CheckpointDestroy", checkpoint, err)
}

func managerPropertyString(ctx context.Context, c *core.Conn, name string) (string, error) {
	p, err := core.GetProperty(ctx, c, dbus.ObjectPath(core.ManagerPath), core.ManagerInterface, name)
	if err != nil {
		return "", err
	}
	return core.VariantAs[string](p)
}
