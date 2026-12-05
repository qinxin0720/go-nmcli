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

package nmcli

import (
	"context"
	"fmt"

	"github.com/qinxin0720/go-nmcli/device"
)

// --- devices -------------------------------------------------------------------

// Devices returns all realised network devices.
func (c *Client) Devices(ctx context.Context) ([]*Device, error) {
	return device.List(ctx, c.conn)
}

// DeviceStatus returns the nmcli-style device status table.
func (c *Client) DeviceStatus(ctx context.Context) ([]DeviceStatus, error) {
	return device.Status(ctx, c.conn)
}

// ConnectDevice activates the best available profile on ifname.
func (c *Client) ConnectDevice(ctx context.Context, ifname string) (*ActiveConnection, error) {
	d, err := c.DeviceByInterface(ctx, ifname)
	if err != nil {
		return nil, err
	}
	return d.Connect(ctx)
}

// DisconnectDevice disconnects ifname and blocks its automatic reactivation.
func (c *Client) DisconnectDevice(ctx context.Context, ifname string) error {
	d, err := c.DeviceByInterface(ctx, ifname)
	if err != nil {
		return err
	}
	return d.Disconnect(ctx)
}

// ReapplyDevice reapplies the currently applied configuration of ifname.
func (c *Client) ReapplyDevice(ctx context.Context, ifname string) error {
	d, err := c.DeviceByInterface(ctx, ifname)
	if err != nil {
		return err
	}
	return device.Reapply(ctx, d)
}

// DeleteDevice removes a software device (bridge, bond, VLAN, VXLAN, ...) by
// interface name, like "nmcli device delete <ifname>".
func (c *Client) DeleteDevice(ctx context.Context, ifname string) error {
	d, err := c.DeviceByInterface(ctx, ifname)
	if err != nil {
		return err
	}
	return d.Delete(ctx)
}

// AllDevices returns all devices, including placeholders that do not exist
// yet but can be created automatically.
func (c *Client) AllDevices(ctx context.Context) ([]*Device, error) {
	return device.ListAll(ctx, c.conn)
}

// DeviceByInterface returns the device with the given IP interface name.
func (c *Client) DeviceByInterface(ctx context.Context, ifname string) (*Device, error) {
	return device.FindByInterface(ctx, c.conn, ifname)
}

// WirelessDevices returns all Wi-Fi devices.
func (c *Client) WirelessDevices(ctx context.Context) ([]*WirelessDevice, error) {
	return device.ListWireless(ctx, c.conn)
}

// WirelessDevice returns the Wi-Fi view of the device with the given
// interface name.
func (c *Client) WirelessDevice(ctx context.Context, ifname string) (*WirelessDevice, error) {
	d, err := c.DeviceByInterface(ctx, ifname)
	if err != nil {
		return nil, err
	}
	typ, err := d.Type(ctx)
	if err != nil {
		return nil, err
	}
	if typ != DeviceTypeWiFi {
		return nil, fmt.Errorf("%w: %s is not a Wi-Fi device", ErrInvalidArgs, ifname)
	}
	return d.Wireless(), nil
}

// AccessPoints returns the current scan list of a Wi-Fi device without
// requesting a new scan.
func (c *Client) AccessPoints(ctx context.Context, ifname string) ([]*AccessPoint, error) {
	w, err := c.WirelessDevice(ctx, ifname)
	if err != nil {
		return nil, err
	}
	return w.AccessPoints(ctx)
}

// AccessPointBySSID returns the strongest visible access point with ssid.
func (c *Client) AccessPointBySSID(ctx context.Context, ifname, ssid string) (*AccessPoint, error) {
	w, err := c.WirelessDevice(ctx, ifname)
	if err != nil {
		return nil, err
	}
	return w.AccessPointBySSID(ctx, ssid)
}

// WiFiPassword returns the password of the connection currently active on the
// Wi-Fi device ifname, like "nmcli device wifi show-password". WPA-PSK, WEP
// keys and 802.1X passwords are supported; ErrNoSecrets reports that
// NetworkManager did not expose one.
func (c *Client) WiFiPassword(ctx context.Context, ifname string) (string, error) {
	w, err := c.WirelessDevice(ctx, ifname)
	if err != nil {
		return "", err
	}
	return w.ShowPassword(ctx)
}

// ScanWiFi requests a scan and returns the resulting access points. Optional
// ScanOptions restrict the scan, for example to specific SSIDs.
func (c *Client) ScanWiFi(ctx context.Context, ifname string, opts ...ScanOptions) ([]*AccessPoint, error) {
	w, err := c.WirelessDevice(ctx, ifname)
	if err != nil {
		return nil, err
	}
	var scanOpts ScanOptions
	if len(opts) > 0 {
		scanOpts = opts[0]
	}
	if err := w.ScanWith(ctx, scanOpts); err != nil {
		return nil, err
	}
	return w.AccessPoints(ctx)
}

// ActiveAccessPoint returns the access point the Wi-Fi device is currently
// using. It fails with ErrNotFound when ifname is not connected.
func (c *Client) ActiveAccessPoint(ctx context.Context, ifname string) (*AccessPoint, error) {
	w, err := c.WirelessDevice(ctx, ifname)
	if err != nil {
		return nil, err
	}
	return w.ActiveAccessPoint(ctx)
}

// LastScan returns the CLOCK_BOOTTIME timestamp in milliseconds of the last
// completed scan on the Wi-Fi device, or -1 if it never scanned.
func (c *Client) LastScan(ctx context.Context, ifname string) (int64, error) {
	w, err := c.WirelessDevice(ctx, ifname)
	if err != nil {
		return -1, err
	}
	return w.LastScan(ctx)
}

// ConnectWiFi connects a Wi-Fi device to ssid, creating a profile if needed.
func (c *Client) ConnectWiFi(ctx context.Context, ifname, ssid, password string, opts ...SettingOption) (*ActiveConnection, error) {
	w, err := c.WirelessDevice(ctx, ifname)
	if err != nil {
		return nil, err
	}
	return w.Connect(ctx, ssid, password, opts...)
}

// ConnectWiFiAP connects a Wi-Fi device to a specific access point.
func (c *Client) ConnectWiFiAP(ctx context.Context, ifname string, ap *AccessPoint, password string, opts ...SettingOption) (*ActiveConnection, error) {
	if ap == nil {
		return nil, fmt.Errorf("%w: nil access point", ErrInvalidArgs)
	}
	w, err := c.WirelessDevice(ctx, ifname)
	if err != nil {
		return nil, err
	}
	return w.ConnectToAP(ctx, ap, password, opts...)
}

// --- bridges -------------------------------------------------------------------

// Bridges returns all realised Linux bridge devices.
func (c *Client) Bridges(ctx context.Context) ([]*Bridge, error) {
	return device.ListBridges(ctx, c.conn)
}

// BridgeByInterface returns the realised bridge whose interface name is ifname.
// It fails with ErrNotFound if no such interface exists and returns an error if
// the interface is not a bridge.
func (c *Client) BridgeByInterface(ctx context.Context, ifname string) (*Bridge, error) {
	return device.FindBridgeByInterface(ctx, c.conn, ifname)
}

// CreateBridge creates and activates a Linux bridge from cfg. Unlike
// Client.AddBridge, which only stores the profile, CreateBridge brings the
// bridge up and returns a live handle. An empty Interface defaults to ID.
func (c *Client) CreateBridge(ctx context.Context, cfg BridgeConfig) (*Bridge, error) {
	if cfg.ID == "" {
		return nil, fmt.Errorf("%w: bridge ID is required", ErrInvalidArgs)
	}
	if cfg.Interface == "" {
		cfg.Interface = cfg.ID
	}
	return device.CreateBridgeWithSettings(ctx, c.conn, cfg.ID, cfg.Interface, cfg.Settings())
}

// --- bonds ---------------------------------------------------------------------

// Bonds returns all realised Linux bond devices.
func (c *Client) Bonds(ctx context.Context) ([]*Bond, error) {
	return device.ListBonds(ctx, c.conn)
}

// BondByInterface returns the realised bond whose interface name is ifname.
// It fails with ErrNotFound if no such interface exists and returns an error
// if the interface is not a bond.
func (c *Client) BondByInterface(ctx context.Context, ifname string) (*Bond, error) {
	return device.FindBondByInterface(ctx, c.conn, ifname)
}

// CreateBond creates and activates a Linux bond from cfg. Unlike
// Client.AddBond, which only stores the profile, CreateBond brings the bond
// up and returns a live handle. An empty Interface defaults to ID.
func (c *Client) CreateBond(ctx context.Context, cfg BondConfig) (*Bond, error) {
	if cfg.ID == "" {
		return nil, fmt.Errorf("%w: bond ID is required", ErrInvalidArgs)
	}
	if cfg.Interface == "" {
		cfg.Interface = cfg.ID
	}
	return device.CreateBondWithSettings(ctx, c.conn, cfg.ID, cfg.Interface, cfg.Settings())
}

// --- vlans ---------------------------------------------------------------------

// VLANs returns all realised VLAN devices.
func (c *Client) VLANs(ctx context.Context) ([]*VLAN, error) {
	return device.ListVLANs(ctx, c.conn)
}

// VLANByInterface returns the realised VLAN whose interface name is ifname.
// It fails with ErrNotFound if no such interface exists and returns an error
// if the interface is not a VLAN.
func (c *Client) VLANByInterface(ctx context.Context, ifname string) (*VLAN, error) {
	return device.FindVLANByInterface(ctx, c.conn, ifname)
}

// CreateVLAN creates and activates a VLAN interface from cfg. Unlike
// Client.AddVLAN, which only stores the profile, CreateVLAN brings the
// interface up and returns a live handle. An empty Interface defaults to ID.
func (c *Client) CreateVLAN(ctx context.Context, cfg VLANConfig) (*VLAN, error) {
	if cfg.ID == "" {
		return nil, fmt.Errorf("%w: VLAN ID is required", ErrInvalidArgs)
	}
	if cfg.Interface == "" {
		cfg.Interface = cfg.ID
	}
	if cfg.Parent == "" {
		return nil, fmt.Errorf("%w: VLAN parent is required", ErrInvalidArgs)
	}
	return device.CreateVLANWithSettings(ctx, c.conn, cfg.ID, cfg.Interface, cfg.Settings())
}

// --- vxlan ---------------------------------------------------------------------

// VXLANs returns all realised VXLAN devices.
func (c *Client) VXLANs(ctx context.Context) ([]*VXLAN, error) {
	return device.ListVXLANs(ctx, c.conn)
}

// VXLANByInterface returns the realised VXLAN whose interface name is ifname.
// It fails with ErrNotFound if no such interface exists and returns an error
// if the interface is not a VXLAN.
func (c *Client) VXLANByInterface(ctx context.Context, ifname string) (*VXLAN, error) {
	return device.FindVXLANByInterface(ctx, c.conn, ifname)
}

// CreateVXLAN creates and activates a VXLAN interface from cfg. Unlike
// Client.AddVXLAN, which only stores the profile, CreateVXLAN brings the
// interface up and returns a live handle. An empty Interface defaults to ID.
func (c *Client) CreateVXLAN(ctx context.Context, cfg VXLANConfig) (*VXLAN, error) {
	if cfg.ID == "" {
		return nil, fmt.Errorf("%w: VXLAN ID is required", ErrInvalidArgs)
	}
	if cfg.Interface == "" {
		cfg.Interface = cfg.ID
	}
	if cfg.VNI == 0 {
		return nil, fmt.Errorf("%w: VXLAN VNI is required", ErrInvalidArgs)
	}
	return device.CreateVXLANWithSettings(ctx, c.conn, cfg.ID, cfg.Interface, cfg.Settings())
}

// IPConfigs returns the effective IP configuration currently in use by d.
func (c *Client) IPConfigs(ctx context.Context, d *Device) (*IPConfigs, error) {
	return device.ReadIPConfigs(ctx, c.conn, d)
}
