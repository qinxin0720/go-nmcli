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

package core

import "github.com/godbus/dbus/v5"

// Event is the common interface for all events emitted by monitor.Subscribe.
type Event interface {
	isEvent()
}

// StateChangedEvent is emitted when the overall NM state changes.
type StateChangedEvent struct {
	State State
}

func (StateChangedEvent) isEvent() {}

// DeviceAddedEvent is emitted when a device appears.
type DeviceAddedEvent struct {
	Path dbus.ObjectPath
}

func (DeviceAddedEvent) isEvent() {}

// DeviceRemovedEvent is emitted when a device disappears.
type DeviceRemovedEvent struct {
	Path dbus.ObjectPath
}

func (DeviceRemovedEvent) isEvent() {}

// DeviceStateChangedEvent is emitted when a device changes state.
type DeviceStateChangedEvent struct {
	Path     dbus.ObjectPath
	NewState DeviceState
	OldState DeviceState
	Reason   uint32 // NMDeviceStateReason
}

func (DeviceStateChangedEvent) isEvent() {}

// ConnectionAddedEvent is emitted when a new profile is added.
type ConnectionAddedEvent struct {
	Path dbus.ObjectPath
}

func (ConnectionAddedEvent) isEvent() {}

// ConnectionRemovedEvent is emitted when a profile is removed.
type ConnectionRemovedEvent struct {
	Path dbus.ObjectPath
}

func (ConnectionRemovedEvent) isEvent() {}

// ConnectionUpdatedEvent is emitted when a profile's settings change.
type ConnectionUpdatedEvent struct {
	Path dbus.ObjectPath
}

func (ConnectionUpdatedEvent) isEvent() {}

// ActiveStateChangedEvent is emitted when an active connection changes state.
type ActiveStateChangedEvent struct {
	Path   dbus.ObjectPath
	State  ActiveConnectionState
	Reason uint32 // NMActiveConnectionStateReason
}

func (ActiveStateChangedEvent) isEvent() {}

// AccessPointAddedEvent is emitted when a Wi-Fi device sees a new AP.
type AccessPointAddedEvent struct {
	DevicePath dbus.ObjectPath
	Path       dbus.ObjectPath
}

func (AccessPointAddedEvent) isEvent() {}

// AccessPointRemovedEvent is emitted when an AP disappears from a device.
type AccessPointRemovedEvent struct {
	DevicePath dbus.ObjectPath
	Path       dbus.ObjectPath
}

func (AccessPointRemovedEvent) isEvent() {}

// PropertiesChangedEvent wraps org.freedesktop.DBus.Properties.PropertiesChanged.
type PropertiesChangedEvent struct {
	Path        dbus.ObjectPath
	Interface   string
	Changed     map[string]dbus.Variant
	Invalidated []string
}

func (PropertiesChangedEvent) isEvent() {}
