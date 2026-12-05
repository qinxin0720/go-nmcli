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
	"testing"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/internal/nmfake"
)

func TestDeviceTypePredicates(t *testing.T) {
	ctx := context.Background()
	bus := nmfake.NewBus()
	c := bus.Conn()
	defer c.Close()

	predicates := []struct {
		label string
		call  func(*Device) (bool, error)
	}{
		{"IsBridge", func(d *Device) (bool, error) { return d.IsBridge(ctx) }},
		{"IsBond", func(d *Device) (bool, error) { return d.IsBond(ctx) }},
		{"IsVLAN", func(d *Device) (bool, error) { return d.IsVLAN(ctx) }},
		{"IsVXLAN", func(d *Device) (bool, error) { return d.IsVXLAN(ctx) }},
		{"IsWiFi", func(d *Device) (bool, error) { return d.IsWiFi(ctx) }},
	}
	devices := []struct {
		ifname string
		dtype  DeviceType
		label  string
	}{
		{"br0", DeviceTypeBridge, "IsBridge"},
		{"bond0", DeviceTypeBond, "IsBond"},
		{"vlan10", DeviceTypeVLAN, "IsVLAN"},
		{"vxlan10", DeviceTypeVXLAN, "IsVXLAN"},
		{"wlan0", DeviceTypeWiFi, "IsWiFi"},
	}

	for _, tc := range devices {
		d := NewDevice(c, bus.AddDevice(tc.ifname, uint32(tc.dtype)))
		for _, p := range predicates {
			got, err := p.call(d)
			if err != nil {
				t.Fatalf("%s.%s: %v", tc.ifname, p.label, err)
			}
			if want := p.label == tc.label; got != want {
				t.Fatalf("%s.%s = %v, want %v", tc.ifname, p.label, got, want)
			}
		}
	}

	// A failed property read must be reported, not hidden as false.
	missing := NewDevice(c, dbus.ObjectPath("/org/freedesktop/NetworkManager/Devices/999"))
	if _, err := missing.IsBridge(ctx); err == nil {
		t.Fatal("IsBridge on a missing device returned nil error")
	}
}
