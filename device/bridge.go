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

// Bridge is a NetworkManager Linux bridge: the software device plus the
// settings profile that creates it.
type Bridge struct {
	c           *Conn
	Device      *Device
	Connection  *Connection
	profileOnce bool
}

// NewBridge returns a handle for an existing bridge device path. The path must
// identify a bridge; use FindBridgeByInterface or ListBridges when the device
// type is not known. The handle is lazy: the backing settings profile is
// resolved on first use.
func NewBridge(c *core.Conn, path dbus.ObjectPath) *Bridge {
	return &Bridge{c: c, Device: NewDevice(c, path)}
}

// Bridges lists all realised bridge devices.
func bridgeDevices(c *core.Conn, ctx context.Context) ([]*Bridge, error) {
	devices, err := softwareDevices(ctx, c, kindBridge)
	if err != nil {
		return nil, err
	}
	out := make([]*Bridge, 0, len(devices))
	for _, d := range devices {
		out = append(out, NewBridge(c, d.Path))
	}
	return out, nil
}

// BridgeByInterface looks up a bridge device by its interface name.
func bridgeByIface(c *core.Conn, ctx context.Context, name string) (*Bridge, error) {
	d, err := softwareDeviceByInterface(ctx, c, kindBridge, name)
	if err != nil {
		return nil, err
	}
	return NewBridge(c, d.Path), nil
}

// CreateBridgeWithSettings creates, stores and activates a bridge from a
// complete settings map. id is the profile ID and ifname the bridge interface;
// both must be unused. It fails with ErrAlreadyExists if the interface is
// already realised or a profile with the same ID is stored.
func CreateBridgeWithSettings(ctx context.Context, c *core.Conn, id, ifname string, settings Settings) (*Bridge, error) {
	d, profile, err := createSoftwareWithSettings(ctx, c, kindBridge, id, ifname, settings)
	if err != nil {
		return nil, err
	}
	return &Bridge{c: c, Device: d, Connection: profile, profileOnce: true}, nil
}

// createBridgeProfile builds bridge settings from options and delegates to
// CreateBridgeWithSettings.
func createBridgeProfile(c *core.Conn, ctx context.Context, name string, opts ...SettingOption) (*Bridge, error) {
	if name == "" {
		return nil, fmt.Errorf("%w: bridge name is empty", ErrInvalidArgs)
	}
	return CreateBridgeWithSettings(ctx, c, name, name, core.NewBridgeConnection(name, name, opts...))
}

// ensureConnection finds the settings profile backing a bridge discovered by
// device path.
func (b *Bridge) ensureConnection(ctx context.Context) error {
	if b.profileOnce && b.Connection != nil {
		return nil
	}
	profile, err := ensureSoftwareConnection(ctx, b.c, kindBridge, b.Device)
	if err != nil {
		return err
	}
	b.Connection = profile
	b.profileOnce = true
	return nil
}

// UUID returns the UUID of the bridge's settings profile.
func (b *Bridge) UUID(ctx context.Context) (string, error) {
	if err := b.ensureConnection(ctx); err != nil {
		return "", err
	}
	return profileUUID(ctx, b.Connection)
}

// ActiveConnection returns the bridge's active connection, or nil if the
// bridge device is not currently activated.
func (b *Bridge) ActiveConnection(ctx context.Context) (*ActiveConnection, error) {
	return b.active(ctx)
}

func (b *Bridge) active(ctx context.Context) (*ActiveConnection, error) {
	path, err := b.Device.ActiveConnection(ctx)
	if err != nil {
		return nil, err
	}
	if path == "" || path == noObject {
		return nil, nil
	}
	return connection.NewActiveConnection(b.c, path), nil
}

// Ports returns the devices currently enslaved to the bridge.
func (b *Bridge) Ports(ctx context.Context) ([]*Device, error) {
	return softwarePorts(ctx, b.c, b.Device)
}

// AddPort enslaves an existing device to the bridge.  The device's active
// connection is deactivated and its profile is rewritten as a bridge port:
// IP configuration is removed from the port because it belongs on the bridge.
func (b *Bridge) AddPort(ctx context.Context, port *Device) error {
	if port == nil {
		return fmt.Errorf("%w: nil device", ErrInvalidArgs)
	}
	uuid, err := b.UUID(ctx)
	if err != nil {
		return err
	}
	return enslavePort(ctx, b.c, kindBridge, b.Device, uuid, port)
}

// RemovePort detaches a device from the bridge, restores a normal IP
// configuration on its profile (DHCP by default) and reactivates it.
func (b *Bridge) RemovePort(ctx context.Context, port *Device) error {
	uuid, err := b.UUID(ctx)
	if err != nil {
		return err
	}
	return releasePort(ctx, b.c, kindBridge, uuid, port)
}

// Delete deactivates the bridge, removes its port profiles and profile, and
// deletes the software device.  Port profiles are identified by their master
// UUID so unrelated connections are not touched.
func (b *Bridge) Delete(ctx context.Context) error {
	if err := b.ensureConnection(ctx); err != nil {
		return err
	}
	return deleteSoftware(ctx, b.c, kindBridge, b.Device, b.Connection)
}
