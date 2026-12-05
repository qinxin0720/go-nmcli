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

package monitor

import (
	"context"
	"errors"
	"testing"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/core"
	"github.com/qinxin0720/go-nmcli/internal/nmfake"
)

func TestDeviceEventFilter(t *testing.T) {
	path := dbus.ObjectPath("/org/freedesktop/NetworkManager/Devices/1")
	other := dbus.ObjectPath("/org/freedesktop/NetworkManager/Devices/2")
	filter := deviceEventFilter(path)

	accepted := []Event{
		DeviceAddedEvent{Path: path},
		DeviceRemovedEvent{Path: path},
		DeviceStateChangedEvent{Path: path},
		AccessPointAddedEvent{DevicePath: path, Path: other},
		AccessPointRemovedEvent{DevicePath: path, Path: other},
		PropertiesChangedEvent{Path: path},
	}
	for _, ev := range accepted {
		if !filter(ev) {
			t.Fatalf("%T for the device was rejected", ev)
		}
	}

	rejected := []Event{
		DeviceAddedEvent{Path: other},
		DeviceRemovedEvent{Path: other},
		DeviceStateChangedEvent{Path: other},
		AccessPointAddedEvent{DevicePath: other},
		AccessPointRemovedEvent{DevicePath: other},
		PropertiesChangedEvent{Path: other},
		StateChangedEvent{},
		ConnectionAddedEvent{Path: path},
		ActiveStateChangedEvent{Path: path},
	}
	for _, ev := range rejected {
		if filter(ev) {
			t.Fatalf("%T was accepted for the device", ev)
		}
	}
}

func TestSubscribeDeviceValidation(t *testing.T) {
	ctx := context.Background()
	bus := nmfake.NewBus()
	c := bus.Conn()
	defer c.Close()

	if _, _, err := SubscribeDevice(ctx, c, ""); !errors.Is(err, core.ErrInvalidArgs) {
		t.Fatalf("empty interface: err = %v, want ErrInvalidArgs", err)
	}
	if _, _, err := SubscribeDevice(ctx, c, "missing0"); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("unknown interface: err = %v, want ErrNotFound", err)
	}
}
