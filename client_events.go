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

	"github.com/qinxin0720/go-nmcli/connection"
	"github.com/qinxin0720/go-nmcli/monitor"
)

// --- events --------------------------------------------------------------------

// Subscribe delivers all NetworkManager events to the returned channels. The
// channels close when ctx is cancelled or the Client is closed.
func (c *Client) Subscribe(ctx context.Context) (<-chan Event, <-chan error, error) {
	return monitor.Subscribe(ctx, c.conn)
}

// WatchConnections monitors the selected connection profiles and their active
// connections. With no selectors it watches all connections.
func (c *Client) WatchConnections(ctx context.Context, selectors ...ConnectionSelector) (<-chan Event, <-chan error, error) {
	return connection.MonitorConnections(ctx, c.conn, selectors...)
}

// WatchDevice monitors one device, its access points and its current active
// connection.
func (c *Client) WatchDevice(ctx context.Context, dev *Device) (<-chan Event, <-chan error, error) {
	return c.WatchDevices(ctx, dev)
}

// WatchDeviceInterface monitors the device with the given IP interface name,
// its access points and its current active connection. It is the convenience
// form of DeviceByInterface followed by WatchDevice.
func (c *Client) WatchDeviceInterface(ctx context.Context, ifname string) (<-chan Event, <-chan error, error) {
	dev, err := c.DeviceByInterface(ctx, ifname)
	if err != nil {
		return nil, nil, err
	}
	return c.WatchDevice(ctx, dev)
}

// WatchDevices monitors a set of devices, their access points and their
// currently active connections.
func (c *Client) WatchDevices(ctx context.Context, devices ...*Device) (<-chan Event, <-chan error, error) {
	devicePaths := map[string]bool{}
	activePaths := map[string]bool{}
	for _, dev := range devices {
		if dev == nil {
			continue
		}
		devicePaths[string(dev.Path)] = true
		if path, err := dev.ActiveConnection(ctx); err == nil && path != "" && path != NoObject {
			activePaths[string(path)] = true
		}
	}
	if len(devicePaths) == 0 {
		return nil, nil, fmt.Errorf("%w: no devices to watch", ErrInvalidArgs)
	}
	return monitor.SubscribeWithFilter(ctx, c.conn, func(ev Event) bool {
		switch e := ev.(type) {
		case DeviceStateChangedEvent:
			return devicePaths[string(e.Path)]
		case DeviceRemovedEvent:
			return devicePaths[string(e.Path)]
		case AccessPointAddedEvent:
			return devicePaths[string(e.DevicePath)]
		case AccessPointRemovedEvent:
			return devicePaths[string(e.DevicePath)]
		case ActiveStateChangedEvent:
			return activePaths[string(e.Path)]
		case PropertiesChangedEvent:
			return devicePaths[string(e.Path)] || activePaths[string(e.Path)]
		default:
			return false
		}
	})
}

// WatchConnection monitors one profile and the active connections currently
// backed by it.
func (c *Client) WatchConnection(ctx context.Context, profile *Connection) (<-chan Event, <-chan error, error) {
	return c.WatchProfiles(ctx, profile)
}

// WatchProfiles monitors a set of profiles and the active connections
// currently backed by them.
func (c *Client) WatchProfiles(ctx context.Context, profiles ...*Connection) (<-chan Event, <-chan error, error) {
	profilePaths := map[string]bool{}
	activePaths := map[string]bool{}
	for _, profile := range profiles {
		if profile == nil {
			continue
		}
		profilePaths[string(profile.Path)] = true
		if actives, err := profile.ActiveConnections(ctx); err == nil {
			for _, active := range actives {
				activePaths[string(active.Path)] = true
			}
		}
	}
	if len(profilePaths) == 0 {
		return nil, nil, fmt.Errorf("%w: no connections to watch", ErrInvalidArgs)
	}
	return monitor.SubscribeWithFilter(ctx, c.conn, func(ev Event) bool {
		switch e := ev.(type) {
		case ConnectionUpdatedEvent:
			return profilePaths[string(e.Path)]
		case ConnectionRemovedEvent:
			return profilePaths[string(e.Path)]
		case ActiveStateChangedEvent:
			return activePaths[string(e.Path)]
		case PropertiesChangedEvent:
			return profilePaths[string(e.Path)] || activePaths[string(e.Path)]
		default:
			return false
		}
	})
}
