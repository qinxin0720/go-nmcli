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

// Package device implements the "nmcli device" command group.
package device

import (
	"context"

	"github.com/qinxin0720/go-nmcli/core"
)

// Status corresponds to "nmcli device status".
func Status(ctx context.Context, c *core.Conn) ([]DeviceStatus, error) {
	return deviceStatuses(ctx, c)
}

// List returns realised network devices.
func List(ctx context.Context, c *core.Conn) ([]*Device, error) {
	return devicesFromConn(c, ctx)
}

// ListAll returns all devices, including placeholders.
func ListAll(ctx context.Context, c *core.Conn) ([]*Device, error) {
	return allDevicesFromConn(c, ctx)
}

// FindByInterface looks up a device by interface name.
func FindByInterface(ctx context.Context, c *core.Conn, ifname string) (*Device, error) {
	return deviceByIface(c, ctx, ifname)
}

// ListWireless returns Wi-Fi devices.
func ListWireless(ctx context.Context, c *core.Conn) ([]*WirelessDevice, error) {
	return wirelessDevicesFromConn(c, ctx)
}

// ReadIPConfigs reads the effective IP configuration of a device.
func ReadIPConfigs(ctx context.Context, c *core.Conn, d *Device) (*IPConfigs, error) {
	return readIPConfigsFromConn(c, ctx, d)
}

// ListBridges returns realised Linux bridge devices.
func ListBridges(ctx context.Context, c *core.Conn) ([]*Bridge, error) {
	return bridgeDevices(c, ctx)
}

// FindBridgeByInterface looks up a bridge device by interface name.
func FindBridgeByInterface(ctx context.Context, c *core.Conn, ifname string) (*Bridge, error) {
	return bridgeByIface(c, ctx, ifname)
}

// CreateBridge creates and activates a Linux bridge profile.
func CreateBridge(ctx context.Context, c *core.Conn, name string, opts ...SettingOption) (*Bridge, error) {
	return createBridgeProfile(c, ctx, name, opts...)
}

// Show corresponds to "nmcli device show [<ifname>]". An empty ifname lists
// all devices.
func Show(ctx context.Context, c *core.Conn, ifname string) ([]*Device, error) {
	if ifname == "" {
		return allDevicesFromConn(c, ctx)
	}
	d, err := deviceByIface(c, ctx, ifname)
	if err != nil {
		return nil, err
	}
	return []*Device{d}, nil
}

// Set corresponds to "nmcli device set". Nil fields leave the property
// unchanged.
func Set(ctx context.Context, d *Device, autoconnect, managed *bool) error {
	if autoconnect != nil {
		if err := d.SetAutoconnect(ctx, *autoconnect); err != nil {
			return err
		}
	}
	if managed != nil {
		return d.SetManaged(ctx, *managed)
	}
	return nil
}

// Connect corresponds to "nmcli device connect <ifname>".
func Connect(ctx context.Context, d *Device) (*ActiveConnection, error) {
	return d.Connect(ctx)
}

// Disconnect corresponds to "nmcli device disconnect <ifname>".
func Disconnect(ctx context.Context, d *Device) error {
	return d.Disconnect(ctx)
}

// Delete corresponds to "nmcli device delete <ifname>".
func Delete(ctx context.Context, d *Device) error {
	return d.Delete(ctx)
}

// Reapply corresponds to "nmcli device reapply <ifname>".
func Reapply(ctx context.Context, d *Device) error {
	applied, err := d.GetAppliedConnection(ctx, 0)
	if err != nil {
		return err
	}
	return d.Reapply(ctx, applied.Settings, applied.Version, 0)
}

// Modify corresponds to "nmcli device modify".
func Modify(ctx context.Context, d *Device, changes ...SettingChange) error {
	return d.Modify(ctx, changes...)
}

// LLDP corresponds to "nmcli device lldp list".
func LLDP(ctx context.Context, d *Device) ([]LLDPNeighbor, error) {
	return d.LLDPNeighbors(ctx)
}

// WiFiList corresponds to "nmcli device wifi list".
func WiFiList(ctx context.Context, w *WirelessDevice, rescan bool) ([]*AccessPoint, error) {
	if rescan {
		if err := w.Scan(ctx, nil); err != nil {
			return nil, err
		}
	}
	return w.AccessPoints(ctx)
}

// WiFiConnect corresponds to "nmcli device wifi connect".
func WiFiConnect(ctx context.Context, w *WirelessDevice, ssid, password string, opts ...core.SettingOption) (*ActiveConnection, error) {
	return w.Connect(ctx, ssid, password, opts...)
}

// Hotspot corresponds to "nmcli device wifi hotspot".
func Hotspot(ctx context.Context, w *WirelessDevice, ssid, password string, opts ...core.SettingOption) (*ActiveConnection, error) {
	return w.StartHotspot(ctx, ssid, password, opts...)
}
