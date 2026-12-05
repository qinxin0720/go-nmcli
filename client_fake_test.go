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
	"errors"
	"testing"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/core"
	"github.com/qinxin0720/go-nmcli/internal/nmfake"
)

// TestClientBridgeLifecycleFake drives the full Client bridge flow —
// CreateBridge, Bridges, BridgeByInterface, ConnectionByID and Bridge.Delete —
// against the in-memory fake in internal/nmfake, without a system bus.
func TestClientBridgeLifecycleFake(t *testing.T) {
	ctx := context.Background()
	client := NewClientWithConn(nmfake.NewBus().Conn())
	defer client.Close()

	stp := true
	b, err := client.CreateBridge(ctx, BridgeConfig{ID: "brt0", STP: &stp})
	if err != nil {
		t.Fatal(err)
	}
	iface, err := b.Device.Interface(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if iface != "brt0" {
		t.Fatalf("bridge interface = %q, want brt0 (defaults to ID)", iface)
	}

	bridges, err := client.Bridges(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(bridges) != 1 || bridges[0].Device.Path != b.Device.Path {
		t.Fatalf("Bridges = %v, want [%s]", bridges, b.Device.Path)
	}

	found, err := client.BridgeByInterface(ctx, "brt0")
	if err != nil {
		t.Fatal(err)
	}
	if found.Device.Path != b.Device.Path {
		t.Fatalf("BridgeByInterface = %s, want %s", found.Device.Path, b.Device.Path)
	}

	profile, err := client.ConnectionByID(ctx, "brt0")
	if err != nil {
		t.Fatal(err)
	}
	if profile.Path != b.Connection.Path {
		t.Fatalf("ConnectionByID = %s, want %s", profile.Path, b.Connection.Path)
	}

	if err := b.Delete(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := client.BridgeByInterface(ctx, "brt0"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("BridgeByInterface after Delete: err = %v, want ErrNotFound", err)
	}
	if _, err := client.ConnectionByID(ctx, "brt0"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("ConnectionByID after Delete: err = %v, want ErrNotFound", err)
	}
}

// TestClientBondLifecycleFake drives Client.CreateBond, Bonds,
// BondByInterface, ConnectionByID and Bond.Delete against the in-memory fake.
func TestClientBondLifecycleFake(t *testing.T) {
	ctx := context.Background()
	client := NewClientWithConn(nmfake.NewBus().Conn())
	defer client.Close()

	b, err := client.CreateBond(ctx, BondConfig{ID: "bnd0", Options: []string{"mode=active-backup", "miimon=100"}})
	if err != nil {
		t.Fatal(err)
	}
	iface, err := b.Device.Interface(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if iface != "bnd0" {
		t.Fatalf("bond interface = %q, want bnd0 (defaults to ID)", iface)
	}

	bonds, err := client.Bonds(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(bonds) != 1 || bonds[0].Device.Path != b.Device.Path {
		t.Fatalf("Bonds = %v, want [%s]", bonds, b.Device.Path)
	}
	found, err := client.BondByInterface(ctx, "bnd0")
	if err != nil {
		t.Fatal(err)
	}
	if found.Device.Path != b.Device.Path {
		t.Fatalf("BondByInterface = %s, want %s", found.Device.Path, b.Device.Path)
	}
	profile, err := client.ConnectionByID(ctx, "bnd0")
	if err != nil {
		t.Fatal(err)
	}
	if profile.Path != b.Connection.Path {
		t.Fatalf("ConnectionByID = %s, want %s", profile.Path, b.Connection.Path)
	}

	if err := b.Delete(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := client.BondByInterface(ctx, "bnd0"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("BondByInterface after Delete: err = %v, want ErrNotFound", err)
	}
	if _, err := client.ConnectionByID(ctx, "bnd0"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("ConnectionByID after Delete: err = %v, want ErrNotFound", err)
	}
}

// TestClientVLANLifecycleFake drives Client.CreateVLAN, VLANs,
// VLANByInterface and VLAN.Delete against the in-memory fake.
func TestClientVLANLifecycleFake(t *testing.T) {
	ctx := context.Background()
	client := NewClientWithConn(nmfake.NewBus().Conn())
	defer client.Close()

	v, err := client.CreateVLAN(ctx, VLANConfig{ID: "vl0", Parent: "eth0", VLANID: 10})
	if err != nil {
		t.Fatal(err)
	}
	iface, err := v.Device.Interface(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if iface != "vl0" {
		t.Fatalf("VLAN interface = %q, want vl0 (defaults to ID)", iface)
	}

	vlans, err := client.VLANs(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(vlans) != 1 || vlans[0].Device.Path != v.Device.Path {
		t.Fatalf("VLANs = %v, want [%s]", vlans, v.Device.Path)
	}
	found, err := client.VLANByInterface(ctx, "vl0")
	if err != nil {
		t.Fatal(err)
	}
	if found.Device.Path != v.Device.Path {
		t.Fatalf("VLANByInterface = %s, want %s", found.Device.Path, v.Device.Path)
	}

	if err := v.Delete(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := client.VLANByInterface(ctx, "vl0"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("VLANByInterface after Delete: err = %v, want ErrNotFound", err)
	}
}

// TestClientVXLANLifecycleFake drives Client.CreateVXLAN, VXLANs,
// VXLANByInterface and VXLAN.Delete against the in-memory fake.
func TestClientVXLANLifecycleFake(t *testing.T) {
	ctx := context.Background()
	client := NewClientWithConn(nmfake.NewBus().Conn())
	defer client.Close()

	v, err := client.CreateVXLAN(ctx, VXLANConfig{ID: "vx0", Parent: "eth0", Remote: "239.1.1.1", VNI: 10})
	if err != nil {
		t.Fatal(err)
	}
	iface, err := v.Device.Interface(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if iface != "vx0" {
		t.Fatalf("VXLAN interface = %q, want vx0 (defaults to ID)", iface)
	}

	vxlans, err := client.VXLANs(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(vxlans) != 1 || vxlans[0].Device.Path != v.Device.Path {
		t.Fatalf("VXLANs = %v, want [%s]", vxlans, v.Device.Path)
	}
	found, err := client.VXLANByInterface(ctx, "vx0")
	if err != nil {
		t.Fatal(err)
	}
	if found.Device.Path != v.Device.Path {
		t.Fatalf("VXLANByInterface = %s, want %s", found.Device.Path, v.Device.Path)
	}

	if err := v.Delete(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := client.VXLANByInterface(ctx, "vx0"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("VXLANByInterface after Delete: err = %v, want ErrNotFound", err)
	}
}

// TestClientConnectProfileFake activates a stored profile by ID on a named
// interface against the in-memory fake.
func TestClientConnectProfileFake(t *testing.T) {
	ctx := context.Background()
	bus := nmfake.NewBus()
	client := NewClientWithConn(bus.Conn())
	defer client.Close()

	profile, err := client.AddEthernet(ctx, EthernetConfig{ID: "eth0", Interface: "eth0"})
	if err != nil {
		t.Fatal(err)
	}
	bus.AddDevice("eth0", uint32(core.DeviceTypeEthernet))

	active, err := client.ConnectProfile(ctx, "eth0", "eth0")
	if err != nil {
		t.Fatal(err)
	}
	state, err := active.State(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if state != ActiveStateActivated {
		t.Fatalf("State = %v, want ActiveStateActivated", state)
	}
	backingProfile, err := active.Profile(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if backingProfile != profile.Path {
		t.Fatalf("active profile = %s, want %s", backingProfile, profile.Path)
	}
	devices, err := active.Devices(ctx)
	if err != nil {
		t.Fatal(err)
	}
	dev, err := client.DeviceByInterface(ctx, "eth0")
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 1 || devices[0] != dev.Path {
		t.Fatalf("active devices = %v, want [%s]", devices, dev.Path)
	}

	// An unknown ID must fail before anything is activated.
	if _, err := client.ConnectProfile(ctx, "missing", "eth0"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown ID: err = %v, want ErrNotFound", err)
	}
	// A known ID with an unknown interface must fail too.
	if _, err := client.ConnectProfile(ctx, "eth0", "missing0"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown interface: err = %v, want ErrNotFound", err)
	}
}

// TestClientWatchDeviceInterfaceUnknown checks that the by-interface watch
// resolves the device first and reports a missing interface.
func TestClientWatchDeviceInterfaceUnknown(t *testing.T) {
	client := NewClientWithConn(nmfake.NewBus().Conn())
	defer client.Close()

	if _, _, err := client.WatchDeviceInterface(context.Background(), "missing0"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown interface: err = %v, want ErrNotFound", err)
	}
}

// TestClientWiFiPasswordFake covers device wifi show-password end to end.
func TestClientWiFiPasswordFake(t *testing.T) {
	ctx := context.Background()
	bus := nmfake.NewBus()
	client := NewClientWithConn(bus.Conn())
	defer client.Close()

	profile, err := client.AddWiFi(ctx, WiFiConfig{ID: "wifi0", SSID: "Home", Password: "secret", Interface: "wlan0"})
	if err != nil {
		t.Fatal(err)
	}
	bus.AddDevice("wlan0", uint32(core.DeviceTypeWiFi))
	bus.SetSecrets(profile.Path, map[string]map[string]dbus.Variant{
		"802-11-wireless-security": {"psk": dbus.MakeVariant("secret")},
	})
	if _, err := client.ConnectProfile(ctx, "wifi0", "wlan0"); err != nil {
		t.Fatal(err)
	}

	password, err := client.WiFiPassword(ctx, "wlan0")
	if err != nil {
		t.Fatal(err)
	}
	if password != "secret" {
		t.Fatalf("WiFiPassword = %q, want secret", password)
	}

	// Without exposed secrets the call reports ErrNoSecrets.
	bus.SetSecrets(profile.Path, nil)
	if _, err := client.WiFiPassword(ctx, "wlan0"); !errors.Is(err, ErrNoSecrets) {
		t.Fatalf("no secrets: err = %v, want ErrNoSecrets", err)
	}
}

func TestClientModifyEditFake(t *testing.T) {
	ctx := context.Background()
	client := NewClientWithConn(nmfake.NewBus().Conn())
	defer client.Close()

	profile, err := client.AddEthernet(ctx, EthernetConfig{ID: "eth0", Interface: "eth0"})
	if err != nil {
		t.Fatal(err)
	}

	// Modify applies changes like "nmcli connection modify".
	if err := client.Modify(ctx, profile, SettingChange{
		Section: "connection", Property: "autoconnect", Value: false,
	}); err != nil {
		t.Fatal(err)
	}
	settings, err := profile.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if autoconnect, ok := settings["connection"]["autoconnect"].Value().(bool); !ok || autoconnect {
		t.Fatalf("autoconnect = %#v, want false", settings["connection"]["autoconnect"].Value())
	}

	// Edit applies an atomic Update2.
	if err := client.Edit(ctx, profile, Update2ToDisk, 0, SettingChange{
		Section: "connection", Property: "id", Value: "eth0-edited",
	}); err != nil {
		t.Fatal(err)
	}
	id, err := profile.ID(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if id != "eth0-edited" {
		t.Fatalf("id after Edit = %q, want eth0-edited", id)
	}
}

func TestClientDeleteDeviceFake(t *testing.T) {
	ctx := context.Background()
	bus := nmfake.NewBus()
	client := NewClientWithConn(bus.Conn())
	defer client.Close()

	bus.AddDevice("brdel0", uint32(core.DeviceTypeBridge))
	if err := client.DeleteDevice(ctx, "brdel0"); err != nil {
		t.Fatal(err)
	}
	if _, err := client.DeviceByInterface(ctx, "brdel0"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("DeviceByInterface after DeleteDevice: err = %v, want ErrNotFound", err)
	}
}

func TestClientWirelessDiagnosticsFake(t *testing.T) {
	ctx := context.Background()
	bus := nmfake.NewBus()
	client := NewClientWithConn(bus.Conn())
	defer client.Close()

	bus.AddDevice("wlan9", uint32(core.DeviceTypeWiFi))
	if _, err := client.ActiveAccessPoint(ctx, "wlan9"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("ActiveAccessPoint while disconnected: err = %v, want ErrNotFound", err)
	}
	last, err := client.LastScan(ctx, "wlan9")
	if err != nil {
		t.Fatal(err)
	}
	if last != -1 {
		t.Fatalf("LastScan = %d, want -1", last)
	}
}
