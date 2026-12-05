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

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/connection"
	"github.com/qinxin0720/go-nmcli/core"
)

// VLAN is a VLAN interface: the software device plus the settings profile
// that creates it.
type VLAN struct {
	c           *Conn
	Device      *Device
	Connection  *Connection
	profileOnce bool
}

// NewVLAN returns a handle for an existing VLAN device path. The path must
// identify a VLAN; use FindVLANByInterface or ListVLANs when the device type
// is not known. The handle is lazy: the backing settings profile is resolved
// on first use.
func NewVLAN(c *core.Conn, path dbus.ObjectPath) *VLAN {
	return &VLAN{c: c, Device: NewDevice(c, path)}
}

// ListVLANs returns realised VLAN devices.
func ListVLANs(ctx context.Context, c *core.Conn) ([]*VLAN, error) {
	devices, err := softwareDevices(ctx, c, kindVLAN)
	if err != nil {
		return nil, err
	}
	out := make([]*VLAN, 0, len(devices))
	for _, d := range devices {
		out = append(out, NewVLAN(c, d.Path))
	}
	return out, nil
}

// FindVLANByInterface looks up a VLAN device by its interface name.
func FindVLANByInterface(ctx context.Context, c *core.Conn, ifname string) (*VLAN, error) {
	d, err := softwareDeviceByInterface(ctx, c, kindVLAN, ifname)
	if err != nil {
		return nil, err
	}
	return &VLAN{c: c, Device: d}, nil
}

// CreateVLAN creates and activates a VLAN profile with the given ID and
// interface name. parent is the parent interface name or connection UUID. It
// fails with ErrAlreadyExists if the interface or a saved profile using the
// same name already exists.
func CreateVLAN(ctx context.Context, c *core.Conn, id, ifname, parent string, vlanID uint32, opts ...SettingOption) (*VLAN, error) {
	if id == "" || ifname == "" {
		return nil, fmt.Errorf("%w: VLAN ID and interface are required", ErrInvalidArgs)
	}
	if parent == "" {
		return nil, fmt.Errorf("%w: VLAN parent is required", ErrInvalidArgs)
	}
	return CreateVLANWithSettings(ctx, c, id, ifname, core.NewVLANConnection(id, ifname, parent, vlanID, opts...))
}

// CreateVLANWithSettings creates, stores and activates a VLAN from a complete
// settings map. id is the profile ID and ifname the VLAN interface; both must
// be unused. It fails with ErrAlreadyExists if the interface is already
// realised or a profile with the same ID is stored.
func CreateVLANWithSettings(ctx context.Context, c *core.Conn, id, ifname string, settings Settings) (*VLAN, error) {
	d, profile, err := createSoftwareWithSettings(ctx, c, kindVLAN, id, ifname, settings)
	if err != nil {
		return nil, err
	}
	return &VLAN{c: c, Device: d, Connection: profile, profileOnce: true}, nil
}

// ensureConnection finds the settings profile backing a VLAN discovered by
// device path.
func (v *VLAN) ensureConnection(ctx context.Context) error {
	if v.profileOnce && v.Connection != nil {
		return nil
	}
	profile, err := ensureSoftwareConnection(ctx, v.c, kindVLAN, v.Device)
	if err != nil {
		return err
	}
	v.Connection = profile
	v.profileOnce = true
	return nil
}

// UUID returns the UUID of the VLAN's settings profile.
func (v *VLAN) UUID(ctx context.Context) (string, error) {
	if err := v.ensureConnection(ctx); err != nil {
		return "", err
	}
	return profileUUID(ctx, v.Connection)
}

// ActiveConnection returns the VLAN's active connection, or nil if the VLAN
// device is not currently activated.
func (v *VLAN) ActiveConnection(ctx context.Context) (*ActiveConnection, error) {
	return v.active(ctx)
}

func (v *VLAN) active(ctx context.Context) (*ActiveConnection, error) {
	path, err := v.Device.ActiveConnection(ctx)
	if err != nil {
		return nil, err
	}
	if path == "" || path == noObject {
		return nil, nil
	}
	return connection.NewActiveConnection(v.c, path), nil
}

// Delete deactivates the VLAN, removes its profile, and deletes the software
// device.
func (v *VLAN) Delete(ctx context.Context) error {
	if err := v.ensureConnection(ctx); err != nil {
		return err
	}
	return deleteSoftware(ctx, v.c, kindVLAN, v.Device, v.Connection)
}
