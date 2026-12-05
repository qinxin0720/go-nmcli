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
	"testing"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/connection"
	"github.com/qinxin0720/go-nmcli/core"
	"github.com/qinxin0720/go-nmcli/internal/nmfake"
)

// These tests pin the conflict behaviour of checkIPConflicts without a system
// bus; the live variants remain in bridge_live_test.go.

// newBridgeWithProfile stores a bridge profile and registers the matching
// device on the fake bus.
func newBridgeWithProfile(t *testing.T, ctx context.Context, bus *nmfake.Bus, c *core.Conn, id, ifname string) (*Bridge, *connection.Connection) {
	t.Helper()
	profile, err := connection.Add(ctx, c, core.NewBridgeConnection(id, ifname))
	if err != nil {
		t.Fatal(err)
	}
	return NewBridge(c, bus.AddDevice(ifname, uint32(core.DeviceTypeBridge))), profile
}

func TestCheckIPConflictsBridgeProfileConfigured(t *testing.T) {
	ctx := context.Background()
	bus := nmfake.NewBus()
	c := bus.Conn()
	defer c.Close()

	b, profile := newBridgeWithProfile(t, ctx, bus, c, "br0", "br0")
	settings, err := profile.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	settings[settingIPv4]["address-data"] = dbus.MakeVariant([]map[string]dbus.Variant{
		{"address": dbus.MakeVariant("10.0.0.1"), "prefix": dbus.MakeVariant(uint32(24))},
	})
	if err := profile.Update(ctx, settings); err != nil {
		t.Fatal(err)
	}

	source := NewDevice(c, bus.AddDevice("eth0", uint32(core.DeviceTypeEthernet)))
	config := &IPConfigs{V4: &IPConfig{Addresses: []IPv4Address{{Address: "192.168.1.10", Prefix: 24}}}}

	conflicts, err := b.checkIPConflicts(ctx, source, config)
	if err != nil {
		t.Fatal(err)
	}
	if len(conflicts) != 1 || conflicts[0].Kind != IPConflictBridgeConfigured {
		t.Fatalf("conflicts = %+v, want one %s conflict", conflicts, IPConflictBridgeConfigured)
	}
}

func TestCheckIPConflictsSourceEnslaved(t *testing.T) {
	ctx := context.Background()
	bus := nmfake.NewBus()
	c := bus.Conn()
	defer c.Close()

	b, _ := newBridgeWithProfile(t, ctx, bus, c, "br1", "br1")
	source := NewDevice(c, bus.AddDevice("eth1", uint32(core.DeviceTypeEthernet)))
	sourceProfile, err := connection.Add(ctx, c, core.NewEthernetConnection("eth1", "eth1"))
	if err != nil {
		t.Fatal(err)
	}
	settings, err := sourceProfile.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	settings[settingConnection]["master"] = dbus.MakeVariant("other-master-uuid")
	settings[settingConnection]["slave-type"] = dbus.MakeVariant("bridge")
	if err := sourceProfile.Update(ctx, settings); err != nil {
		t.Fatal(err)
	}

	config := &IPConfigs{
		Profile: sourceProfile,
		V4:      &IPConfig{Addresses: []IPv4Address{{Address: "192.168.1.20", Prefix: 24}}},
	}
	conflicts, err := b.checkIPConflicts(ctx, source, config)
	if err != nil {
		t.Fatal(err)
	}
	if len(conflicts) != 1 || conflicts[0].Kind != IPConflictDeviceEnslaved {
		t.Fatalf("conflicts = %+v, want one %s conflict", conflicts, IPConflictDeviceEnslaved)
	}
}

func TestCheckIPConflictsNone(t *testing.T) {
	ctx := context.Background()
	bus := nmfake.NewBus()
	c := bus.Conn()
	defer c.Close()

	b, _ := newBridgeWithProfile(t, ctx, bus, c, "br2", "br2")
	source := NewDevice(c, bus.AddDevice("eth2", uint32(core.DeviceTypeEthernet)))
	config := &IPConfigs{V4: &IPConfig{Addresses: []IPv4Address{{Address: "192.168.1.30", Prefix: 24}}}}

	conflicts, err := b.checkIPConflicts(ctx, source, config)
	if err != nil {
		t.Fatal(err)
	}
	if len(conflicts) != 0 {
		t.Fatalf("conflicts = %+v, want none", conflicts)
	}
}

func TestCheckIPConflictsValidation(t *testing.T) {
	ctx := context.Background()
	bus := nmfake.NewBus()
	c := bus.Conn()
	defer c.Close()

	b, _ := newBridgeWithProfile(t, ctx, bus, c, "br3", "br3")
	source := NewDevice(c, bus.AddDevice("eth3", uint32(core.DeviceTypeEthernet)))
	config := &IPConfigs{V4: &IPConfig{Addresses: []IPv4Address{{Address: "192.168.1.40", Prefix: 24}}}}

	if _, err := b.checkIPConflicts(ctx, nil, config); !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("nil source: err = %v, want ErrInvalidArgs", err)
	}
	if _, err := b.checkIPConflicts(ctx, b.Device, config); !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("same device: err = %v, want ErrInvalidArgs", err)
	}
	if _, err := b.checkIPConflicts(ctx, source, nil); !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("nil config: err = %v, want ErrInvalidArgs", err)
	}
	linkLocal := &IPConfigs{V6: &IPConfig{Addresses: []IPv4Address{{Address: "fe80::1", Prefix: 64}}}}
	if _, err := b.checkIPConflicts(ctx, source, linkLocal); err == nil {
		t.Fatal("link-local-only config: err = nil, want an error")
	}
}

func TestCheckIPConflictsAddressInUse(t *testing.T) {
	ctx := context.Background()
	bus := nmfake.NewBus()
	c := bus.Conn()
	defer c.Close()

	b, _ := newBridgeWithProfile(t, ctx, bus, c, "br4", "br4")
	source := NewDevice(c, bus.AddDevice("eth4", uint32(core.DeviceTypeEthernet)))

	// Another profile is active on another device and holds the same address.
	other, err := connection.Add(ctx, c, core.NewEthernetConnection("other4", "other4"))
	if err != nil {
		t.Fatal(err)
	}
	otherActive, err := other.Activate(ctx, noObject, noObject)
	if err != nil {
		t.Fatal(err)
	}
	bus.SetActiveIP4Config(otherActive.Path, nmfake.IPAddress{Address: "192.168.1.50", Prefix: 24})

	config := &IPConfigs{V4: &IPConfig{Addresses: []IPv4Address{{Address: "192.168.1.50", Prefix: 24}}}}
	conflicts, err := b.checkIPConflicts(ctx, source, config)
	if err != nil {
		t.Fatal(err)
	}
	if len(conflicts) != 1 || conflicts[0].Kind != IPConflictAddressInUse {
		t.Fatalf("conflicts = %+v, want one %s conflict", conflicts, IPConflictAddressInUse)
	}
}
