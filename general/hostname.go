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

// Hostname returns the persistent hostname known to NetworkManager.
func Hostname(ctx context.Context, c *core.Conn) (string, error) {
	p, err := core.GetProperty(ctx, c, dbus.ObjectPath(core.SettingsPath), core.SettingsInterface, "Hostname")
	if err != nil {
		return "", err
	}
	return core.VariantAs[string](p)
}

// SetHostname writes the hostname to NetworkManager's persistent settings.
func SetHostname(ctx context.Context, c *core.Conn, hostname string) error {
	err := c.SettingsObj().CallWithContext(ctx, core.SettingsInterface+".SaveHostname", 0, hostname).Store()
	return core.WrapDBusError("SaveHostname", dbus.ObjectPath(core.SettingsPath), err)
}

// CanModifySettings reports whether NetworkManager allows profile changes.
func CanModifySettings(ctx context.Context, c *core.Conn) (bool, error) {
	p, err := core.GetProperty(ctx, c, dbus.ObjectPath(core.SettingsPath), core.SettingsInterface, "CanModify")
	if err != nil {
		return false, err
	}
	return core.VariantAs[bool](p)
}

// SettingsVersionID returns the Settings object's version. It is incremented
// whenever profiles change and can detect concurrent modification. Requires
// NetworkManager 1.44 or newer.
func SettingsVersionID(ctx context.Context, c *core.Conn) (uint64, error) {
	p, err := core.GetProperty(ctx, c, dbus.ObjectPath(core.SettingsPath), core.SettingsInterface, "VersionId")
	if err != nil {
		return 0, err
	}
	return core.VariantAs[uint64](p)
}
