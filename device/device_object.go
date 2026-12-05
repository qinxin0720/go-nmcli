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

package device

import (
	"context"
	"fmt"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/connection"
	"github.com/qinxin0720/go-nmcli/core"
)

// Device is a NetworkManager device object.
type Device struct {
	c    *Conn
	Path dbus.ObjectPath
}

// Device returns a handle for an existing device path.
func NewDevice(c *core.Conn, path dbus.ObjectPath) *Device {
	return &Device{c: c, Path: path}
}

// Devices returns all realised devices.
func devicesFromConn(c *core.Conn, ctx context.Context) ([]*Device, error) {
	paths, err := GetDevices(ctx, c)
	if err != nil {
		return nil, err
	}
	return devicesFromPaths(c, paths), nil
}

// AllDevices returns all devices, including un-realised placeholders.
func allDevicesFromConn(c *core.Conn, ctx context.Context) ([]*Device, error) {
	paths, err := GetAllDevices(ctx, c)
	if err != nil {
		return nil, err
	}
	return devicesFromPaths(c, paths), nil
}

// DeviceByInterface looks up a device by its IP interface name.
func deviceByIface(c *core.Conn, ctx context.Context, ifname string) (*Device, error) {
	path, err := GetDeviceByIpIface(ctx, c, ifname)
	if err != nil {
		return nil, err
	}
	return NewDevice(c, path), nil
}

func devicesFromPaths(c *Conn, paths []dbus.ObjectPath) []*Device {
	out := make([]*Device, 0, len(paths))
	for _, p := range paths {
		out = append(out, NewDevice(c, p))
	}
	return out
}

// DeviceStatus is one row of nmcli device status.
type DeviceStatus struct {
	Path       dbus.ObjectPath
	Interface  string
	Type       DeviceType
	State      DeviceState
	Connection dbus.ObjectPath
	ID         string
}

func deviceStatuses(ctx context.Context, c *core.Conn) ([]DeviceStatus, error) {
	devices, err := devicesFromConn(c, ctx)
	if err != nil {
		return nil, err
	}
	out := make([]DeviceStatus, 0, len(devices))
	for _, d := range devices {
		row := DeviceStatus{Path: d.Path}
		if row.Interface, err = d.Interface(ctx); err != nil {
			return nil, err
		}
		if row.Type, err = d.Type(ctx); err != nil {
			return nil, err
		}
		if row.State, err = d.State(ctx); err != nil {
			return nil, err
		}
		if row.Connection, err = d.ActiveConnection(ctx); err != nil {
			return nil, err
		}
		if row.Connection != "" && row.Connection != noObject {
			active := connection.NewActiveConnection(c, row.Connection)
			row.ID, _ = active.ID(ctx)
		}
		out = append(out, row)
	}
	return out, nil
}

// Properties returns all properties of the device.
func (d *Device) Properties(ctx context.Context) (map[string]any, error) {
	return getProperties(ctx, d.c, d.Path, dbusDeviceInterface)
}

// Interface returns the control interface name (e.g. "eth0").
func (d *Device) Interface(ctx context.Context) (string, error) {
	p, err := getProperty(ctx, d.c, d.Path, dbusDeviceInterface, "Interface")
	if err != nil {
		return "", err
	}
	return variantAs[string](p)
}

// Type returns the device type.
func (d *Device) Type(ctx context.Context) (DeviceType, error) {
	p, err := getProperty(ctx, d.c, d.Path, dbusDeviceInterface, "DeviceType")
	if err != nil {
		return DeviceTypeUnknown, err
	}
	v, err := variantAs[uint32](p)
	return DeviceType(v), err
}

// IsBridge reports whether the device is a Linux bridge. It returns the same
// errors as Type.
func (d *Device) IsBridge(ctx context.Context) (bool, error) {
	return d.isType(ctx, DeviceTypeBridge)
}

// IsBond reports whether the device is a Linux bond.
func (d *Device) IsBond(ctx context.Context) (bool, error) {
	return d.isType(ctx, DeviceTypeBond)
}

// IsVLAN reports whether the device is an 802.1Q VLAN interface.
func (d *Device) IsVLAN(ctx context.Context) (bool, error) {
	return d.isType(ctx, DeviceTypeVLAN)
}

// IsVXLAN reports whether the device is a VXLAN interface.
func (d *Device) IsVXLAN(ctx context.Context) (bool, error) {
	return d.isType(ctx, DeviceTypeVXLAN)
}

// IsWiFi reports whether the device is a Wi-Fi device.
func (d *Device) IsWiFi(ctx context.Context) (bool, error) {
	return d.isType(ctx, DeviceTypeWiFi)
}

func (d *Device) isType(ctx context.Context, typ DeviceType) (bool, error) {
	got, err := d.Type(ctx)
	if err != nil {
		return false, err
	}
	return got == typ, nil
}

// State returns the current device state.
func (d *Device) State(ctx context.Context) (DeviceState, error) {
	p, err := getProperty(ctx, d.c, d.Path, dbusDeviceInterface, "State")
	if err != nil {
		return DeviceStateUnknown, err
	}
	v, err := variantAs[uint32](p)
	return DeviceState(v), err
}

// HwAddress returns the hardware address (MAC) of the device.
func (d *Device) HwAddress(ctx context.Context) (string, error) {
	p, err := getProperty(ctx, d.c, d.Path, dbusDeviceInterface, "HwAddress")
	if err != nil {
		return "", err
	}
	return variantAs[string](p)
}

// ActiveConnection returns the path of the active connection using this
// device, or "/" if none.
func (d *Device) ActiveConnection(ctx context.Context) (dbus.ObjectPath, error) {
	p, err := getProperty(ctx, d.c, d.Path, dbusDeviceInterface, "ActiveConnection")
	if err != nil {
		return "", err
	}
	return variantAs[dbus.ObjectPath](p)
}

// AvailableConnections returns profiles available on this device.
func (d *Device) AvailableConnections(ctx context.Context) ([]dbus.ObjectPath, error) {
	p, err := getProperty(ctx, d.c, d.Path, dbusDeviceInterface, "AvailableConnections")
	if err != nil {
		return nil, err
	}
	return variantAs[[]dbus.ObjectPath](p)
}

// CurrentConnection returns the active connection currently using this
// device. It returns ErrNotFound when the device is not connected.
func (d *Device) CurrentConnection(ctx context.Context) (*connection.ActiveConnection, error) {
	path, err := d.ActiveConnection(ctx)
	if err != nil {
		return nil, err
	}
	if path == "" || path == noObject {
		return nil, ErrNotFound
	}
	return connection.NewActiveConnection(d.c, path), nil
}

// AvailableProfiles returns saved profiles that can be activated on this
// device.
func (d *Device) AvailableProfiles(ctx context.Context) ([]*connection.Connection, error) {
	paths, err := d.AvailableConnections(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*connection.Connection, 0, len(paths))
	for _, path := range paths {
		out = append(out, connection.NewConnection(d.c, path))
	}
	return out, nil
}

// IPConfigs returns the effective IP configuration currently in use by this
// device.
func (d *Device) IPConfigs(ctx context.Context) (*IPConfigs, error) {
	return readIPConfigsFromConn(d.c, ctx, d)
}

// Disconnect disconnects the device and prevents automatic re-activation.
func (d *Device) Disconnect(ctx context.Context) error {
	err := d.c.ObjectAt(d.Path).CallWithContext(ctx, dbusDeviceInterface+".Disconnect", 0).Store()
	return wrapDBusError("Device.Disconnect", d.Path, err)
}

// Delete removes a software device from NetworkManager.
func (d *Device) Delete(ctx context.Context) error {
	err := d.c.ObjectAt(d.Path).CallWithContext(ctx, dbusDeviceInterface+".Delete", 0).Store()
	return wrapDBusError("Device.Delete", d.Path, err)
}

// SetManaged changes whether NetworkManager manages the device.
func (d *Device) SetManaged(ctx context.Context, managed bool) error {
	return setProperty(ctx, d.c, d.Path, dbusDeviceInterface, "Managed", managed)
}

// Autoconnect reports whether NetworkManager may activate a profile on this
// device automatically.
func (d *Device) Autoconnect(ctx context.Context) (bool, error) {
	p, err := getProperty(ctx, d.c, d.Path, dbusDeviceInterface, "Autoconnect")
	if err != nil {
		return false, err
	}
	return variantAs[bool](p)
}

// SetAutoconnect controls whether NetworkManager may activate a profile on
// this device automatically.
func (d *Device) SetAutoconnect(ctx context.Context, enabled bool) error {
	return setProperty(ctx, d.c, d.Path, dbusDeviceInterface, "Autoconnect", enabled)
}

// Connect activates a suitable profile on this device, like
// "nmcli device connect <ifname>".  An empty master/specific object lets
// NetworkManager choose the profile.
func (d *Device) Connect(ctx context.Context) (*ActiveConnection, error) {
	path, err := connection.ActivateConnection(ctx, d.c, noObject, d.Path, noObject)
	if err != nil {
		return nil, err
	}
	active := connection.NewActiveConnection(d.c, path)
	if err := active.WaitForState(ctx, deadlineTimeout(ctx, 30*time.Second), ActiveStateActivated); err != nil {
		return nil, err
	}
	return active, nil
}

// WaitForState waits until the device reaches one of states.
func (d *Device) WaitForState(ctx context.Context, timeout time.Duration, states ...DeviceState) error {
	if len(states) == 0 {
		return fmt.Errorf("nmcli: Device.WaitForState: no states requested")
	}
	if cur, err := d.State(ctx); err == nil {
		for _, want := range states {
			if cur == want {
				return nil
			}
		}
		if cur == DeviceStateFailed || cur == DeviceStateUnmanaged || cur == DeviceStateUnavailable {
			return fmt.Errorf("nmcli: device %s is %s", d.Path, cur)
		}
	}

	ch := make(chan *dbus.Signal, signalBuffer)
	d.c.SignalConn().Signal(ch)
	defer d.c.SignalConn().RemoveSignal(ch)

	waitCtx, cancel := context.WithTimeout(ctx, deadlineTimeout(ctx, timeout))
	defer cancel()

	for {
		select {
		case sig := <-ch:
			if sig == nil || sig.Name != dbusDeviceInterface+".StateChanged" || sig.Path != d.Path {
				continue
			}
			state, ok := bodyUint32(sig, 0)
			if !ok {
				continue
			}
			got := DeviceState(state)
			for _, want := range states {
				if got == want {
					return nil
				}
			}
			if got == DeviceStateFailed {
				return fmt.Errorf("nmcli: device %s entered failed state", d.Path)
			}
		case <-waitCtx.Done():
			return fmt.Errorf("nmcli: waiting for device %s: %w", d.Path, waitCtx.Err())
		}
	}
}

// AppliedConnection is the configuration NetworkManager currently applies to
// a device, including settings that were not loaded from a profile.
type AppliedConnection struct {
	Settings Settings
	Version  uint64
}

// GetAppliedConnection reads the effective settings and their reapply version.
func (d *Device) GetAppliedConnection(ctx context.Context, flags uint32) (*AppliedConnection, error) {
	var settings map[string]map[string]dbus.Variant
	var version uint64
	err := d.c.ObjectAt(d.Path).CallWithContext(ctx, dbusDeviceInterface+".GetAppliedConnection", 0, flags).Store(&settings, &version)
	if err != nil {
		return nil, wrapDBusError("Device.GetAppliedConnection", d.Path, err)
	}
	return &AppliedConnection{Settings: Settings(settings), Version: version}, nil
}

// Reapply applies a full settings map to a device without restarting it,
// like "nmcli device reapply".  version must come from GetAppliedConnection.
func (d *Device) Reapply(ctx context.Context, settings Settings, version uint64, flags uint32) error {
	err := d.c.ObjectAt(d.Path).CallWithContext(ctx, dbusDeviceInterface+".Reapply", 0,
		map[string]map[string]dbus.Variant(settings), version, flags).Store()
	return wrapDBusError("Device.Reapply", d.Path, err)
}

// Modify applies setting changes to the currently applied configuration and
// reapplies it, like "nmcli device modify".
func (d *Device) Modify(ctx context.Context, changes ...SettingChange) error {
	applied, err := d.GetAppliedConnection(ctx, 0)
	if err != nil {
		return err
	}
	if err := ApplyChanges(applied.Settings, changes...); err != nil {
		return err
	}
	return d.Reapply(ctx, applied.Settings, applied.Version, 0)
}

// LLDPNeighbor is one neighbour discovered through LLDP.
type LLDPNeighbor struct {
	Interface         string
	ChassisID         string
	ChassisIDType     string
	PortID            string
	PortIDType        string
	PortDescription   string
	SystemName        string
	SystemDescription string
	ManagementAddress string
	Raw               map[string]dbus.Variant
}

// LLDPNeighbors returns the neighbours reported on the device's LLDP
// interface.  The result is empty when LLDP is disabled or unsupported.
func (d *Device) LLDPNeighbors(ctx context.Context) ([]LLDPNeighbor, error) {
	p, err := getProperty(ctx, d.c, d.Path, dbusDeviceInterface, "LldpNeighbors")
	if err != nil {
		return nil, err
	}
	entries, err := variantAs[[]map[string]dbus.Variant](p)
	if err != nil {
		return nil, err
	}
	out := make([]LLDPNeighbor, 0, len(entries))
	for _, entry := range entries {
		neighbor := LLDPNeighbor{Raw: entry}
		neighbor.Interface, _ = variantString(entry, "interface-name")
		neighbor.ChassisID, _ = variantString(entry, "chassis-id")
		neighbor.ChassisIDType, _ = variantString(entry, "chassis-id-type")
		neighbor.PortID, _ = variantString(entry, "port-id")
		neighbor.PortIDType, _ = variantString(entry, "port-id-type")
		neighbor.PortDescription, _ = variantString(entry, "port-description")
		neighbor.SystemName, _ = variantString(entry, "system-name")
		neighbor.SystemDescription, _ = variantString(entry, "system-description")
		neighbor.ManagementAddress, _ = variantString(entry, "management-address")
		out = append(out, neighbor)
	}
	return out, nil
}

// Wireless returns a Wi-Fi-specific view of the device.
func (d *Device) Wireless() *WirelessDevice {
	return &WirelessDevice{Device: d}
}

// WirelessDevices returns all devices whose type is DeviceTypeWiFi.
func wirelessDevicesFromConn(c *core.Conn, ctx context.Context) ([]*WirelessDevice, error) {
	devices, err := devicesFromConn(c, ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*WirelessDevice, 0)
	for _, d := range devices {
		typ, err := d.Type(ctx)
		if err != nil {
			return nil, err
		}
		if typ == DeviceTypeWiFi {
			out = append(out, d.Wireless())
		}
	}
	return out, nil
}

// GetDevices returns object paths of realised network devices.
func GetDevices(ctx context.Context, c *core.Conn) ([]dbus.ObjectPath, error) {
	var paths []dbus.ObjectPath
	err := c.SysObj().CallWithContext(ctx, core.ManagerInterface+".GetDevices", 0).Store(&paths)
	return paths, wrapDBusError("GetDevices", dbus.ObjectPath(core.ManagerPath), err)
}

// GetAllDevices returns object paths of all devices, including placeholders.
func GetAllDevices(ctx context.Context, c *core.Conn) ([]dbus.ObjectPath, error) {
	var paths []dbus.ObjectPath
	err := c.SysObj().CallWithContext(ctx, core.ManagerInterface+".GetAllDevices", 0).Store(&paths)
	return paths, wrapDBusError("GetAllDevices", dbus.ObjectPath(core.ManagerPath), err)
}

// GetDeviceByIpIface returns the device with the given IP interface name.
func GetDeviceByIpIface(ctx context.Context, c *core.Conn, iface string) (dbus.ObjectPath, error) {
	var path dbus.ObjectPath
	err := c.SysObj().CallWithContext(ctx, core.ManagerInterface+".GetDeviceByIpIface", 0, iface).Store(&path)
	return path, wrapDBusError("GetDeviceByIpIface "+iface, dbus.ObjectPath(core.ManagerPath), err)
}
