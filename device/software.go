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
	"errors"
	"fmt"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/connection"
	"github.com/qinxin0720/go-nmcli/core"
)

// softwareKind describes one kind of software device that NetworkManager
// creates from a connection profile: Linux bridges, bonds, VLANs and VXLANs.
//
// Kinds that enslave other devices (bridge, bond) set slaveType and
// portSetting; leaf kinds (VLAN, VXLAN) leave them empty.
type softwareKind struct {
	name        string     // connection.type of the profile
	deviceType  DeviceType // realised device type
	slaveType   string     // connection slave-type of port profiles
	portSetting string     // port settings section of port profiles
}

var (
	kindBridge = softwareKind{name: "bridge", deviceType: DeviceTypeBridge, slaveType: "bridge", portSetting: settingBridgePort}
	kindBond   = softwareKind{name: "bond", deviceType: DeviceTypeBond, slaveType: "bond", portSetting: settingBondPort}
	kindVLAN   = softwareKind{name: "vlan", deviceType: DeviceTypeVLAN}
	kindVXLAN  = softwareKind{name: "vxlan", deviceType: DeviceTypeVXLAN}
)

// softwareDevices returns the realised devices of one software kind.
func softwareDevices(ctx context.Context, c *core.Conn, k softwareKind) ([]*Device, error) {
	devices, err := devicesFromConn(c, ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*Device, 0)
	for _, d := range devices {
		typ, err := d.Type(ctx)
		if err != nil {
			return nil, err
		}
		if typ == k.deviceType {
			out = append(out, d)
		}
	}
	return out, nil
}

// softwareDeviceByInterface looks up a realised software device by interface
// name and verifies its type.
func softwareDeviceByInterface(ctx context.Context, c *core.Conn, k softwareKind, ifname string) (*Device, error) {
	path, err := GetDeviceByIpIface(ctx, c, ifname)
	if err != nil {
		return nil, err
	}
	d := NewDevice(c, path)
	typ, err := d.Type(ctx)
	if err != nil {
		return nil, err
	}
	if typ != k.deviceType {
		return nil, fmt.Errorf("nmcli: interface %q is a %s, not a %s", ifname, typ, k.name)
	}
	return d, nil
}

// createSoftwareWithSettings stores and activates a software-device profile,
// returning the realised device and the stored profile. id is the profile ID
// and ifname the device interface; both must be unused. It fails with
// ErrAlreadyExists if the interface is already realised or a profile with the
// same ID is stored.
func createSoftwareWithSettings(ctx context.Context, c *core.Conn, k softwareKind, id, ifname string, settings Settings) (*Device, *Connection, error) {
	if id == "" || ifname == "" {
		return nil, nil, fmt.Errorf("%w: %s ID and interface are required", ErrInvalidArgs, k.name)
	}
	if _, err := GetDeviceByIpIface(ctx, c, ifname); err == nil {
		return nil, nil, fmt.Errorf("%w: interface %q already exists", ErrAlreadyExists, ifname)
	} else if !errors.Is(err, core.ErrNotFound) {
		return nil, nil, err
	}
	profiles, err := connection.Connections(ctx, c)
	if err != nil {
		return nil, nil, err
	}
	for _, profile := range profiles {
		existing, err := profile.ID(ctx)
		if err != nil {
			return nil, nil, err
		}
		if existing == id {
			return nil, nil, fmt.Errorf("%w: profile %q already exists", ErrAlreadyExists, id)
		}
	}

	profilePath, _, err := connection.AddAndActivateConnection(ctx, c, settings, noObject, noObject)
	if err != nil {
		return nil, nil, err
	}
	active, err := connection.WaitForActivation(ctx, c, profilePath, 0)
	if err != nil {
		return nil, nil, err
	}
	devices, err := active.Devices(ctx)
	if err != nil {
		return nil, nil, err
	}
	if len(devices) == 0 {
		return nil, nil, fmt.Errorf("nmcli: %s %q was activated without a device", k.name, ifname)
	}
	return NewDevice(c, devices[0]), connection.NewConnection(c, profilePath), nil
}

// ensureSoftwareConnection resolves the settings profile backing a software
// device: the profile of its active connection if present, otherwise the
// first available profile of the matching connection type.
func ensureSoftwareConnection(ctx context.Context, c *core.Conn, k softwareKind, d *Device) (*Connection, error) {
	activePath, err := d.ActiveConnection(ctx)
	if err != nil {
		return nil, err
	}
	if activePath != "" && activePath != noObject {
		path, err := connection.NewActiveConnection(c, activePath).Profile(ctx)
		if err != nil {
			return nil, err
		}
		if path != "" && path != noObject {
			return connection.NewConnection(c, path), nil
		}
	}
	available, err := d.AvailableConnections(ctx)
	if err != nil {
		return nil, err
	}
	for _, path := range available {
		profile := connection.NewConnection(c, path)
		settings, err := profile.Settings(ctx)
		if err != nil {
			return nil, err
		}
		if settingString(settings, settingConnection, "type") == k.name {
			return profile, nil
		}
	}
	return nil, fmt.Errorf("%w: no settings profile for %s %s", ErrNotFound, k.name, d.Path)
}

// profileUUID returns connection.uuid of the stored profile.
func profileUUID(ctx context.Context, profile *Connection) (string, error) {
	settings, err := profile.Settings(ctx)
	if err != nil {
		return "", err
	}
	uuid, ok := core.ConnectionUUID(settings)
	if !ok || uuid == "" {
		return "", fmt.Errorf("nmcli: profile %s has no UUID", profile.Path)
	}
	return uuid, nil
}

// softwarePorts returns the devices currently enslaved to a software device.
func softwarePorts(ctx context.Context, c *core.Conn, d *Device) ([]*Device, error) {
	p, err := getProperty(ctx, c, d.Path, dbusDeviceInterface, "Ports")
	if err != nil {
		return nil, err
	}
	paths, err := variantAs[[]dbus.ObjectPath](p)
	if err != nil {
		return nil, err
	}
	out := make([]*Device, 0, len(paths))
	for _, path := range paths {
		out = append(out, NewDevice(c, path))
	}
	return out, nil
}

// enslavePort rewrites port's profile as a port of master (identified by
// masterUUID), deactivates the port and reactivates it enslaved. IP
// configuration is removed from the port because it belongs on the master.
func enslavePort(ctx context.Context, c *core.Conn, k softwareKind, master *Device, masterUUID string, port *Device) error {
	if port == nil {
		return fmt.Errorf("%w: nil device", ErrInvalidArgs)
	}
	if port.Path == master.Path {
		return fmt.Errorf("%w: a %s cannot enslave itself", ErrInvalidArgs, k.name)
	}
	ports, err := softwarePorts(ctx, c, master)
	if err != nil {
		return err
	}
	for _, existing := range ports {
		if existing.Path == port.Path {
			return fmt.Errorf("%w: device %s is already a port of %s", ErrAlreadyExists, port.Path, master.Path)
		}
	}

	profile, err := profileForDevice(c, ctx, port)
	if err != nil {
		return err
	}
	settings, err := profile.Settings(ctx)
	if err != nil {
		return err
	}
	ifname, err := port.Interface(ctx)
	if err != nil {
		return err
	}

	activePath, err := port.ActiveConnection(ctx)
	if err != nil {
		return err
	}
	if activePath != "" && activePath != noObject {
		if err := connection.DeactivateConnection(ctx, c, activePath); err != nil {
			return err
		}
	}

	connSection := settings[settingConnection]
	if connSection == nil {
		connSection = map[string]dbus.Variant{}
		settings[settingConnection] = connSection
	}
	connSection["master"] = dbus.MakeVariant(masterUUID)
	connSection["slave-type"] = dbus.MakeVariant(k.slaveType)
	connSection["interface-name"] = dbus.MakeVariant(ifname)
	clearIPSettings(settings)
	if settings[k.portSetting] == nil {
		settings[k.portSetting] = map[string]dbus.Variant{}
	}
	if err := profile.Update(ctx, settings); err != nil {
		return err
	}
	if _, err := profile.Activate(ctx, port.Path, noObject); err != nil {
		return err
	}
	_, err = connection.WaitForActivation(ctx, c, profile.Path, 0)
	return err
}

// releasePort detaches port from the master identified by masterUUID,
// restores a DHCP IP configuration on its profile and reactivates it.
func releasePort(ctx context.Context, c *core.Conn, k softwareKind, masterUUID string, port *Device) error {
	ifname, err := port.Interface(ctx)
	if err != nil {
		return err
	}
	profiles, err := connection.Connections(ctx, c)
	if err != nil {
		return err
	}
	var portProfile *Connection
	for _, profile := range profiles {
		settings, err := profile.Settings(ctx)
		if err != nil {
			return err
		}
		if settingString(settings, settingConnection, "master") != masterUUID ||
			settingString(settings, settingConnection, "slave-type") != k.slaveType {
			continue
		}
		if settingString(settings, settingConnection, "interface-name") == ifname {
			portProfile = profile
			break
		}
	}
	if portProfile == nil {
		return fmt.Errorf("%w: no %s port profile for device %s", ErrNotFound, k.name, port.Path)
	}

	activePath, err := port.ActiveConnection(ctx)
	if err != nil {
		return err
	}
	if activePath != "" && activePath != noObject {
		if err := connection.DeactivateConnection(ctx, c, activePath); err != nil {
			return err
		}
	}
	settings, err := portProfile.Settings(ctx)
	if err != nil {
		return err
	}
	if connSection := settings[settingConnection]; connSection != nil {
		delete(connSection, "master")
		delete(connSection, "slave-type")
	}
	delete(settings, k.portSetting)
	settings[settingIPv4] = map[string]dbus.Variant{"method": dbus.MakeVariant("auto")}
	settings[settingIPv6] = map[string]dbus.Variant{"method": dbus.MakeVariant("auto")}
	if err := portProfile.Update(ctx, settings); err != nil {
		return err
	}
	if _, err := portProfile.Activate(ctx, port.Path, noObject); err != nil {
		return err
	}
	_, err = connection.WaitForActivation(ctx, c, portProfile.Path, 0)
	return err
}

// deleteSoftware deactivates the device, removes the port profiles of kinds
// that enslave ports, the device's own profile, and finally the device.
// Port profiles are identified by master UUID and slave-type so unrelated
// connections are not touched.
func deleteSoftware(ctx context.Context, c *core.Conn, k softwareKind, d *Device, profile *Connection) error {
	uuid, err := profileUUID(ctx, profile)
	if err != nil {
		return err
	}
	if activePath, err := d.ActiveConnection(ctx); err != nil {
		return err
	} else if activePath != "" && activePath != noObject {
		if err := connection.DeactivateConnection(ctx, c, activePath); err != nil {
			return err
		}
	}

	if k.slaveType != "" {
		profiles, err := connection.Connections(ctx, c)
		if err != nil {
			return err
		}
		for _, p := range profiles {
			if p.Path == profile.Path {
				continue
			}
			settings, err := p.Settings(ctx)
			if err != nil {
				return err
			}
			if settingString(settings, settingConnection, "master") == uuid &&
				settingString(settings, settingConnection, "slave-type") == k.slaveType {
				if err := p.Delete(ctx); err != nil {
					return err
				}
			}
		}
	}
	if err := profile.Delete(ctx); err != nil && !errors.Is(err, core.ErrNotFound) {
		return err
	}
	if err := d.Delete(ctx); err != nil && !errors.Is(err, core.ErrNotFound) {
		return err
	}
	return nil
}
