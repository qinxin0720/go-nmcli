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

// Bond is a NetworkManager Linux bond: the software device plus the settings
// profile that creates it.
type Bond struct {
	c           *Conn
	Device      *Device
	Connection  *Connection
	profileOnce bool
}

// NewBond returns a handle for an existing bond device path. The path must
// identify a bond; use FindBondByInterface or ListBonds when the device type
// is not known. The handle is lazy: the backing settings profile is resolved
// on first use.
func NewBond(c *core.Conn, path dbus.ObjectPath) *Bond {
	return &Bond{c: c, Device: NewDevice(c, path)}
}

// ListBonds returns realised Linux bond devices.
func ListBonds(ctx context.Context, c *core.Conn) ([]*Bond, error) {
	devices, err := softwareDevices(ctx, c, kindBond)
	if err != nil {
		return nil, err
	}
	out := make([]*Bond, 0, len(devices))
	for _, d := range devices {
		out = append(out, NewBond(c, d.Path))
	}
	return out, nil
}

// FindBondByInterface looks up a bond device by its interface name.
func FindBondByInterface(ctx context.Context, c *core.Conn, ifname string) (*Bond, error) {
	d, err := softwareDeviceByInterface(ctx, c, kindBond, ifname)
	if err != nil {
		return nil, err
	}
	return &Bond{c: c, Device: d}, nil
}

// CreateBond creates and activates a bond profile with the given interface
// name. It fails with ErrAlreadyExists if the interface or a saved profile
// using the same name already exists.
func CreateBond(ctx context.Context, c *core.Conn, name string, opts ...SettingOption) (*Bond, error) {
	if name == "" {
		return nil, fmt.Errorf("%w: bond name is empty", ErrInvalidArgs)
	}
	return CreateBondWithSettings(ctx, c, name, name, core.NewBondConnection(name, name, opts...))
}

// CreateBondWithSettings creates, stores and activates a bond from a complete
// settings map. id is the profile ID and ifname the bond interface; both must
// be unused. It fails with ErrAlreadyExists if the interface is already
// realised or a profile with the same ID is stored.
func CreateBondWithSettings(ctx context.Context, c *core.Conn, id, ifname string, settings Settings) (*Bond, error) {
	d, profile, err := createSoftwareWithSettings(ctx, c, kindBond, id, ifname, settings)
	if err != nil {
		return nil, err
	}
	return &Bond{c: c, Device: d, Connection: profile, profileOnce: true}, nil
}

// ensureConnection finds the settings profile backing a bond discovered by
// device path.
func (b *Bond) ensureConnection(ctx context.Context) error {
	if b.profileOnce && b.Connection != nil {
		return nil
	}
	profile, err := ensureSoftwareConnection(ctx, b.c, kindBond, b.Device)
	if err != nil {
		return err
	}
	b.Connection = profile
	b.profileOnce = true
	return nil
}

// UUID returns the UUID of the bond's settings profile.
func (b *Bond) UUID(ctx context.Context) (string, error) {
	if err := b.ensureConnection(ctx); err != nil {
		return "", err
	}
	return profileUUID(ctx, b.Connection)
}

// ActiveConnection returns the bond's active connection, or nil if the bond
// device is not currently activated.
func (b *Bond) ActiveConnection(ctx context.Context) (*ActiveConnection, error) {
	return b.active(ctx)
}

func (b *Bond) active(ctx context.Context) (*ActiveConnection, error) {
	path, err := b.Device.ActiveConnection(ctx)
	if err != nil {
		return nil, err
	}
	if path == "" || path == noObject {
		return nil, nil
	}
	return connection.NewActiveConnection(b.c, path), nil
}

// Ports returns the devices currently enslaved to the bond.
func (b *Bond) Ports(ctx context.Context) ([]*Device, error) {
	return softwarePorts(ctx, b.c, b.Device)
}

// AddPort enslaves an existing device to the bond. The device's active
// connection is deactivated and its profile is rewritten as a bond port: IP
// configuration is removed from the port because it belongs on the bond.
func (b *Bond) AddPort(ctx context.Context, port *Device) error {
	if port == nil {
		return fmt.Errorf("%w: nil device", ErrInvalidArgs)
	}
	uuid, err := b.UUID(ctx)
	if err != nil {
		return err
	}
	return enslavePort(ctx, b.c, kindBond, b.Device, uuid, port)
}

// RemovePort detaches a device from the bond, restores a normal IP
// configuration on its profile (DHCP by default) and reactivates it.
func (b *Bond) RemovePort(ctx context.Context, port *Device) error {
	uuid, err := b.UUID(ctx)
	if err != nil {
		return err
	}
	return releasePort(ctx, b.c, kindBond, uuid, port)
}

// Delete deactivates the bond, removes its port profiles and profile, and
// deletes the software device. Port profiles are identified by their master
// UUID so unrelated connections are not touched.
func (b *Bond) Delete(ctx context.Context) error {
	if err := b.ensureConnection(ctx); err != nil {
		return err
	}
	return deleteSoftware(ctx, b.c, kindBond, b.Device, b.Connection)
}
