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

// Package radio implements the "nmcli radio" command group.
package radio

import (
	"context"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/core"
)

func managerProperty(ctx context.Context, c *core.Conn, name string) (dbus.Variant, error) {
	return core.GetProperty(ctx, c, dbus.ObjectPath(core.ManagerPath), core.ManagerInterface, name)
}

func managerBool(ctx context.Context, c *core.Conn, name string) (bool, error) {
	p, err := managerProperty(ctx, c, name)
	if err != nil {
		return false, err
	}
	return core.VariantAs[bool](p)
}

func setManagerBool(ctx context.Context, c *core.Conn, name string, enabled bool) error {
	return core.SetProperty(ctx, c, dbus.ObjectPath(core.ManagerPath), core.ManagerInterface, name, enabled)
}

// All corresponds to "nmcli radio" without an argument.
func All(ctx context.Context, c *core.Conn) (wifi, wwan bool, err error) {
	wifi, err = WiFiEnabled(ctx, c)
	if err != nil {
		return false, false, err
	}
	wwan, err = WWANEnabled(ctx, c)
	return wifi, wwan, err
}

// AllOn corresponds to "nmcli radio all on".
func AllOn(ctx context.Context, c *core.Conn) error {
	if err := WiFiOn(ctx, c); err != nil {
		return err
	}
	return WWANOn(ctx, c)
}

// AllOff corresponds to "nmcli radio all off".
func AllOff(ctx context.Context, c *core.Conn) error {
	if err := WiFiOff(ctx, c); err != nil {
		return err
	}
	return WWANOff(ctx, c)
}

// WiFiEnabled corresponds to "nmcli radio wifi" without an argument.
func WiFiEnabled(ctx context.Context, c *core.Conn) (bool, error) {
	return managerBool(ctx, c, "WirelessEnabled")
}

// WiFiOn corresponds to "nmcli radio wifi on".
func WiFiOn(ctx context.Context, c *core.Conn) error {
	return setManagerBool(ctx, c, "WirelessEnabled", true)
}

// WiFiOff corresponds to "nmcli radio wifi off".
func WiFiOff(ctx context.Context, c *core.Conn) error {
	return setManagerBool(ctx, c, "WirelessEnabled", false)
}

// WWANEnabled corresponds to "nmcli radio wwan" without an argument.
func WWANEnabled(ctx context.Context, c *core.Conn) (bool, error) {
	return managerBool(ctx, c, "WwanEnabled")
}

// WWANOn corresponds to "nmcli radio wwan on".
func WWANOn(ctx context.Context, c *core.Conn) error {
	return setManagerBool(ctx, c, "WwanEnabled", true)
}

// WWANOff corresponds to "nmcli radio wwan off".
func WWANOff(ctx context.Context, c *core.Conn) error {
	return setManagerBool(ctx, c, "WwanEnabled", false)
}

// WirelessHardwareEnabled reports the hardware state of the Wi-Fi switch.
// This is a direct D-Bus property and has no separate nmcli radio command.
func WirelessHardwareEnabled(ctx context.Context, c *core.Conn) (bool, error) {
	return managerBool(ctx, c, "WirelessHardwareEnabled")
}

// WwanHardwareEnabled reports the hardware state of the WWAN switch.
// This is a direct D-Bus property and has no separate nmcli radio command.
func WwanHardwareEnabled(ctx context.Context, c *core.Conn) (bool, error) {
	return managerBool(ctx, c, "WwanHardwareEnabled")
}
