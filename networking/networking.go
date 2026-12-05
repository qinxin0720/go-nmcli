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

// Package networking implements the "nmcli networking" command group.
package networking

import (
	"context"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/core"
)

// Connectivity is the connectivity enum shared with the core package.
type Connectivity = core.Connectivity

const (
	ConnectivityUnknown = core.ConnectivityUnknown
	ConnectivityNone    = core.ConnectivityNone
	ConnectivityPortal  = core.ConnectivityPortal
	ConnectivityLimited = core.ConnectivityLimited
	ConnectivityFull    = core.ConnectivityFull
)

func managerProperty(ctx context.Context, c *core.Conn, name string) (dbus.Variant, error) {
	return core.GetProperty(ctx, c, dbus.ObjectPath(core.ManagerPath), core.ManagerInterface, name)
}

// Enabled corresponds to "nmcli networking" without an argument.
func Enabled(ctx context.Context, c *core.Conn) (bool, error) {
	p, err := managerProperty(ctx, c, "NetworkingEnabled")
	if err != nil {
		return false, err
	}
	return core.VariantAs[bool](p)
}

// On corresponds to "nmcli networking on".
func On(ctx context.Context, c *core.Conn) error {
	return setEnabled(ctx, c, true)
}

// Off corresponds to "nmcli networking off".
func Off(ctx context.Context, c *core.Conn) error {
	return setEnabled(ctx, c, false)
}

func setEnabled(ctx context.Context, c *core.Conn, enabled bool) error {
	err := c.SysObj().CallWithContext(ctx, core.ManagerInterface+".Enable", 0, enabled).Store()
	return core.WrapDBusError("EnableNetworking", dbus.ObjectPath(core.ManagerPath), err)
}

// Connectivity reports the last connectivity result without triggering a new
// check.
func ConnectivityState(ctx context.Context, c *core.Conn) (Connectivity, error) {
	p, err := managerProperty(ctx, c, "Connectivity")
	if err != nil {
		return ConnectivityUnknown, err
	}
	v, err := core.VariantAs[uint32](p)
	return Connectivity(v), err
}

// Check corresponds to "nmcli networking connectivity check" and forces a
// fresh connectivity check.
func Check(ctx context.Context, c *core.Conn) (Connectivity, error) {
	var v uint32
	err := c.SysObj().CallWithContext(ctx, core.ManagerInterface+".CheckConnectivity", 0).Store(&v)
	return Connectivity(v), core.WrapDBusError("CheckConnectivity", dbus.ObjectPath(core.ManagerPath), err)
}

// CheckEnabled reports whether periodic connectivity checks are enabled.
func CheckEnabled(ctx context.Context, c *core.Conn) (bool, error) {
	p, err := managerProperty(ctx, c, "ConnectivityCheckEnabled")
	if err != nil {
		return false, err
	}
	return core.VariantAs[bool](p)
}

// SetCheckEnabled enables or disables periodic connectivity checks.
func SetCheckEnabled(ctx context.Context, c *core.Conn, enabled bool) error {
	return core.SetProperty(ctx, c, dbus.ObjectPath(core.ManagerPath), core.ManagerInterface, "ConnectivityCheckEnabled", enabled)
}

// CheckURI returns the URI used for connectivity checks.
func CheckURI(ctx context.Context, c *core.Conn) (string, error) {
	p, err := managerProperty(ctx, c, "ConnectivityCheckUri")
	if err != nil {
		return "", err
	}
	return core.VariantAs[string](p)
}
