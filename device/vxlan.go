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

// VXLAN is a VXLAN interface: the software device plus the settings profile
// that creates it.
type VXLAN struct {
	c           *Conn
	Device      *Device
	Connection  *Connection
	profileOnce bool
}

// NewVXLAN returns a handle for an existing VXLAN device path. The path must
// identify a VXLAN; use FindVXLANByInterface or ListVXLANs when the device
// type is not known. The handle is lazy: the backing settings profile is
// resolved on first use.
func NewVXLAN(c *core.Conn, path dbus.ObjectPath) *VXLAN {
	return &VXLAN{c: c, Device: NewDevice(c, path)}
}

// ListVXLANs returns realised VXLAN devices.
func ListVXLANs(ctx context.Context, c *core.Conn) ([]*VXLAN, error) {
	devices, err := softwareDevices(ctx, c, kindVXLAN)
	if err != nil {
		return nil, err
	}
	out := make([]*VXLAN, 0, len(devices))
	for _, d := range devices {
		out = append(out, NewVXLAN(c, d.Path))
	}
	return out, nil
}

// FindVXLANByInterface looks up a VXLAN device by its interface name.
func FindVXLANByInterface(ctx context.Context, c *core.Conn, ifname string) (*VXLAN, error) {
	d, err := softwareDeviceByInterface(ctx, c, kindVXLAN, ifname)
	if err != nil {
		return nil, err
	}
	return &VXLAN{c: c, Device: d}, nil
}

// CreateVXLAN creates and activates a VXLAN profile with the given ID and
// interface name. parent is the underlying interface name or connection UUID
// and remote the remote VTEP address. It fails with ErrAlreadyExists if the
// interface or a saved profile using the same name already exists.
func CreateVXLAN(ctx context.Context, c *core.Conn, id, ifname, parent, remote string, vni uint32, opts ...SettingOption) (*VXLAN, error) {
	if id == "" || ifname == "" {
		return nil, fmt.Errorf("%w: VXLAN ID and interface are required", ErrInvalidArgs)
	}
	if vni == 0 {
		return nil, fmt.Errorf("%w: VXLAN VNI is required", ErrInvalidArgs)
	}
	return CreateVXLANWithSettings(ctx, c, id, ifname, core.NewVXLANConnection(id, ifname, parent, remote, vni, opts...))
}

// CreateVXLANWithSettings creates, stores and activates a VXLAN from a
// complete settings map. id is the profile ID and ifname the VXLAN interface;
// both must be unused. It fails with ErrAlreadyExists if the interface is
// already realised or a profile with the same ID is stored.
func CreateVXLANWithSettings(ctx context.Context, c *core.Conn, id, ifname string, settings Settings) (*VXLAN, error) {
	d, profile, err := createSoftwareWithSettings(ctx, c, kindVXLAN, id, ifname, settings)
	if err != nil {
		return nil, err
	}
	return &VXLAN{c: c, Device: d, Connection: profile, profileOnce: true}, nil
}

// ensureConnection finds the settings profile backing a VXLAN discovered by
// device path.
func (v *VXLAN) ensureConnection(ctx context.Context) error {
	if v.profileOnce && v.Connection != nil {
		return nil
	}
	profile, err := ensureSoftwareConnection(ctx, v.c, kindVXLAN, v.Device)
	if err != nil {
		return err
	}
	v.Connection = profile
	v.profileOnce = true
	return nil
}

// UUID returns the UUID of the VXLAN's settings profile.
func (v *VXLAN) UUID(ctx context.Context) (string, error) {
	if err := v.ensureConnection(ctx); err != nil {
		return "", err
	}
	return profileUUID(ctx, v.Connection)
}

// ActiveConnection returns the VXLAN's active connection, or nil if the VXLAN
// device is not currently activated.
func (v *VXLAN) ActiveConnection(ctx context.Context) (*ActiveConnection, error) {
	return v.active(ctx)
}

func (v *VXLAN) active(ctx context.Context) (*ActiveConnection, error) {
	path, err := v.Device.ActiveConnection(ctx)
	if err != nil {
		return nil, err
	}
	if path == "" || path == noObject {
		return nil, nil
	}
	return connection.NewActiveConnection(v.c, path), nil
}

// Delete deactivates the VXLAN, removes its profile, and deletes the software
// device.
func (v *VXLAN) Delete(ctx context.Context) error {
	if err := v.ensureConnection(ctx); err != nil {
		return err
	}
	return deleteSoftware(ctx, v.c, kindVXLAN, v.Device, v.Connection)
}
