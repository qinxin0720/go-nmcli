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

	"github.com/qinxin0720/go-nmcli/connection"
	"github.com/qinxin0720/go-nmcli/core"
	"github.com/qinxin0720/go-nmcli/internal/nmfake"
)

// These tests drive the bond create/list/port/delete flow against the
// in-memory fake in internal/nmfake, so they run without a system bus.

func TestFakeCreateBondWithSettings(t *testing.T) {
	ctx := context.Background()
	c := nmfake.NewBus().Conn()
	defer c.Close()

	b, err := CreateBondWithSettings(ctx, c, "bnd0", "bnd0", core.NewBondConnection("bnd0", "bnd0"))
	if err != nil {
		t.Fatal(err)
	}
	iface, err := b.Device.Interface(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if iface != "bnd0" {
		t.Fatalf("bond interface = %q, want bnd0", iface)
	}
	typ, err := b.Device.Type(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if typ != DeviceTypeBond {
		t.Fatalf("bond device type = %v, want DeviceTypeBond", typ)
	}
	uuid, err := b.UUID(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if uuid == "" {
		t.Fatal("bond profile has no UUID")
	}

	// The same profile ID must be rejected.
	if _, err := CreateBondWithSettings(ctx, c, "bnd0", "bndx", core.NewBondConnection("bnd0", "bndx")); !errors.Is(err, core.ErrAlreadyExists) {
		t.Fatalf("duplicate ID: err = %v, want ErrAlreadyExists", err)
	}
	// A realised interface must be rejected too.
	if _, err := CreateBondWithSettings(ctx, c, "bndy", "bnd0", core.NewBondConnection("bndy", "bnd0")); !errors.Is(err, core.ErrAlreadyExists) {
		t.Fatalf("taken interface: err = %v, want ErrAlreadyExists", err)
	}

	bonds, err := ListBonds(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(bonds) != 1 || bonds[0].Device.Path != b.Device.Path {
		t.Fatalf("ListBonds = %v, want [%s]", bonds, b.Device.Path)
	}
	found, err := FindBondByInterface(ctx, c, "bnd0")
	if err != nil {
		t.Fatal(err)
	}
	if found.Device.Path != b.Device.Path {
		t.Fatalf("FindBondByInterface = %s, want %s", found.Device.Path, b.Device.Path)
	}
}

func TestFakeCreateBondValidation(t *testing.T) {
	ctx := context.Background()
	c := nmfake.NewBus().Conn()
	defer c.Close()

	if _, err := CreateBond(ctx, c, ""); !errors.Is(err, core.ErrInvalidArgs) {
		t.Fatalf("empty name: err = %v, want ErrInvalidArgs", err)
	}
	if _, err := CreateBondWithSettings(ctx, c, "", "bnd0", nil); !errors.Is(err, core.ErrInvalidArgs) {
		t.Fatalf("empty ID: err = %v, want ErrInvalidArgs", err)
	}
	if _, err := CreateBondWithSettings(ctx, c, "bnd0", "", nil); !errors.Is(err, core.ErrInvalidArgs) {
		t.Fatalf("empty interface: err = %v, want ErrInvalidArgs", err)
	}
}

func TestFakeBondPorts(t *testing.T) {
	ctx := context.Background()
	bus := nmfake.NewBus()
	c := bus.Conn()
	defer c.Close()

	b, err := CreateBondWithSettings(ctx, c, "bnd1", "bnd1", core.NewBondConnection("bnd1", "bnd1"))
	if err != nil {
		t.Fatal(err)
	}
	ethPath := bus.AddDevice("eth1", uint32(core.DeviceTypeEthernet))
	eth := NewDevice(c, ethPath)
	if _, err := connection.Add(ctx, c, core.NewEthernetConnection("eth1", "eth1")); err != nil {
		t.Fatal(err)
	}
	uuid, err := b.UUID(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if err := b.AddPort(ctx, eth); err != nil {
		t.Fatal(err)
	}
	ports, err := b.Ports(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(ports) != 1 || ports[0].Path != ethPath {
		t.Fatalf("Ports = %v, want [%s]", ports, ethPath)
	}
	// Enslaving twice must be rejected.
	if err := b.AddPort(ctx, eth); !errors.Is(err, core.ErrAlreadyExists) {
		t.Fatalf("duplicate AddPort: err = %v, want ErrAlreadyExists", err)
	}
	// The port profile is rewritten as a bond port.
	settings := settingsForInterface(t, ctx, c, "eth1")
	testVariantString(t, settings, "connection", "master", uuid)
	testVariantString(t, settings, "connection", "slave-type", "bond")
	testVariantString(t, settings, "ipv4", "method", "disabled")
	if _, ok := settings[settingBondPort]; !ok {
		t.Fatal("bond-port section missing from port profile")
	}

	if err := b.RemovePort(ctx, eth); err != nil {
		t.Fatal(err)
	}
	settings = settingsForInterface(t, ctx, c, "eth1")
	if master := settingString(settings, "connection", "master"); master != "" {
		t.Fatalf("master after RemovePort = %q, want empty", master)
	}
	testVariantString(t, settings, "ipv4", "method", "auto")
	if _, ok := settings[settingBondPort]; ok {
		t.Fatal("bond-port section should be removed after RemovePort")
	}
	ports, err = b.Ports(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(ports) != 0 {
		t.Fatalf("Ports after RemovePort = %v, want none", ports)
	}
}

func TestFakeBondDelete(t *testing.T) {
	ctx := context.Background()
	bus := nmfake.NewBus()
	c := bus.Conn()
	defer c.Close()

	b, err := CreateBondWithSettings(ctx, c, "bnd2", "bnd2", core.NewBondConnection("bnd2", "bnd2"))
	if err != nil {
		t.Fatal(err)
	}
	ethPath := bus.AddDevice("eth2", uint32(core.DeviceTypeEthernet))
	eth := NewDevice(c, ethPath)
	if _, err := connection.Add(ctx, c, core.NewEthernetConnection("eth2", "eth2")); err != nil {
		t.Fatal(err)
	}
	if err := b.AddPort(ctx, eth); err != nil {
		t.Fatal(err)
	}

	if err := b.Delete(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := FindBondByInterface(ctx, c, "bnd2"); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("FindBondByInterface after Delete: err = %v, want ErrNotFound", err)
	}
	// Delete must remove the port profile along with the bond profile.
	profiles, err := connection.Connections(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(profiles) != 0 {
		t.Fatalf("profiles after Delete = %v, want none", profiles)
	}
	// The enslaved hardware device itself must survive.
	if _, err := GetDeviceByIpIface(ctx, c, "eth2"); err != nil {
		t.Fatalf("device eth2 after Delete: err = %v, want the device to survive", err)
	}
	_ = ethPath
}

// settingsForInterface returns the stored settings of the profile bound to
// ifname.
func settingsForInterface(t *testing.T, ctx context.Context, c *core.Conn, ifname string) Settings {
	t.Helper()
	profiles, err := connection.Connections(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	for _, profile := range profiles {
		settings, err := profile.Settings(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if settingString(settings, settingConnection, "interface-name") == ifname {
			return settings
		}
	}
	t.Fatalf("no profile for interface %q", ifname)
	return nil
}
