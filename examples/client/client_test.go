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

package client

import (
	"context"
	"errors"
	"testing"
	"time"

	nmcli "github.com/qinxin0720/go-nmcli"
	"github.com/qinxin0720/go-nmcli/internal/testutil"
)

const (
	testEthernetID = "nmcli-client-test-ethernet"
	listenDuration = 2 * time.Second
	drainTimeout   = time.Second
)

// TestClientObjectGraph demonstrates the object-oriented entry point: a single
// nmcli.Client exposes devices, connections and active connections as objects
// whose methods take only a context.Context.
func TestClientObjectGraph(t *testing.T) {
	testutil.Live(t)

	client, err := nmcli.NewClient(context.Background())
	if err != nil {
		t.Skipf("NetworkManager D-Bus is unavailable: %v", err)
	}
	defer client.Close()
	ctx := context.Background()

	status, err := client.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("NM %s state=%s connectivity=%s networking=%t wifi=%t",
		status.Version, status.State, status.Connectivity,
		status.NetworkingEnabled, status.WirelessEnabled)

	hostname, err := client.Hostname(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("hostname=%s", hostname)

	devices, err := client.Devices(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range devices {
		iface, err := d.Interface(ctx)
		if err != nil {
			t.Fatal(err)
		}
		typ, err := d.Type(ctx)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("device %s type=%s", iface, typ)
	}
	if len(devices) == 0 {
		t.Skip("no devices")
	}

	rows, err := client.DeviceStatus(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("device status rows=%d", len(rows))

	// Object relationships: a Wi-Fi device exposes its access points.
	if wifi, err := client.WirelessDevices(ctx); err == nil {
		for _, w := range wifi {
			aps, err := w.AccessPoints(ctx)
			if err != nil {
				t.Logf("scan list for %s unavailable: %v", w.Path, err)
				continue
			}
			for _, ap := range aps {
				ssid, _ := ap.SSID(ctx)
				strength, _ := ap.Strength(ctx)
				t.Logf("ap ssid=%q strength=%d%%", ssid, strength)
			}
		}
	}

	// Object convenience methods work without the Client as a middleman.
	for _, d := range devices {
		cfg, err := d.IPConfigs(ctx)
		if err != nil {
			// Inactive devices have no IP configuration.
			continue
		}
		iface, _ := d.Interface(ctx)
		t.Logf("ip config for %s: v4=%v v6=%v", iface, cfg.V4 != nil, cfg.V6 != nil)
		if active, err := d.CurrentConnection(ctx); err == nil {
			id, _ := active.ID(ctx)
			t.Logf("device %s is using %s", iface, id)
		}
		break
	}

	conns, err := client.Connections(ctx)
	if err != nil {
		t.Fatal(err)
	}
	actives, err := client.ActiveConnections(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("profiles=%d active=%d", len(conns), len(actives))

	if primary, err := client.PrimaryConnection(ctx); err == nil {
		id, _ := primary.ID(ctx)
		t.Logf("primary active connection: %s", id)
	}
}

func TestClientCachedReads(t *testing.T) {
	testutil.Live(t)
	client, err := nmcli.NewClient(context.Background())
	if err != nil {
		t.Skipf("NetworkManager D-Bus is unavailable: %v", err)
	}
	defer client.Close()
	ctx := context.Background()

	cached := client.Cached(nmcli.CacheOptions{TTL: time.Minute})
	if cached.Client() != client {
		t.Fatal("cached client does not expose the source client")
	}
	status, err := cached.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cached.Status(ctx); err != nil {
		t.Fatal(err)
	}
	devices, err := cached.Devices(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cached.DeviceStatus(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := cached.Connections(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := cached.ActiveConnections(ctx); err != nil {
		t.Fatal(err)
	}
	snapshot, err := cached.Snapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("cached NM %s devices=%d snapshotDevices=%d",
		status.Version, len(devices), len(snapshot.Devices))

	cached.Invalidate()
	if _, err := cached.Status(ctx); err != nil {
		t.Fatal(err)
	}
	cached.InvalidateDevices()
	if _, err := cached.Devices(ctx); err != nil {
		t.Fatal(err)
	}
	cached.InvalidateConnections()
	if _, err := cached.Connections(ctx); err != nil {
		t.Fatal(err)
	}
	cached.InvalidateStatus()
	if _, err := cached.Status(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestClientWatchConnections(t *testing.T) {
	testutil.Live(t)
	client, err := nmcli.NewClient(context.Background())
	if err != nil {
		t.Skipf("NetworkManager D-Bus is unavailable: %v", err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), listenDuration)
	defer cancel()

	events, errs, err := client.WatchConnections(ctx)
	if err != nil {
		t.Fatal(err)
	}
	<-ctx.Done()
	drainUntilClosed(t, events)
	drainUntilClosed(t, errs)
}

func TestClientWatchDeviceAndConnection(t *testing.T) {
	testutil.Live(t)
	client, err := nmcli.NewClient(context.Background())
	if err != nil {
		t.Skipf("NetworkManager D-Bus is unavailable: %v", err)
	}
	defer client.Close()
	ctx := context.Background()

	devices, err := client.Devices(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) == 0 {
		t.Skip("no devices")
	}
	conns, err := client.Connections(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(conns) == 0 {
		t.Skip("no connection profiles")
	}

	watchCtx, cancel := context.WithTimeout(ctx, listenDuration)
	defer cancel()

	devEvents, devErrs, err := client.WatchDevice(watchCtx, devices[0])
	if err != nil {
		t.Fatal(err)
	}
	connEvents, connErrs, err := client.WatchConnection(watchCtx, conns[0])
	if err != nil {
		t.Fatal(err)
	}
	<-watchCtx.Done()
	drainUntilClosed(t, devEvents)
	drainUntilClosed(t, devErrs)
	drainUntilClosed(t, connEvents)
	drainUntilClosed(t, connErrs)
}

func TestClientSubscribeKinds(t *testing.T) {
	testutil.Live(t)
	client, err := nmcli.NewClient(context.Background())
	if err != nil {
		t.Skipf("NetworkManager D-Bus is unavailable: %v", err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), listenDuration)
	defer cancel()

	events, errs, err := client.SubscribeKinds(ctx, nmcli.EventKindState|nmcli.EventKindDevice)
	if err != nil {
		t.Fatal(err)
	}
	<-ctx.Done()
	drainUntilClosed(t, events)
	drainUntilClosed(t, errs)
}

func TestClientWatchWithKinds(t *testing.T) {
	testutil.Live(t)
	client, err := nmcli.NewClient(context.Background())
	if err != nil {
		t.Skipf("NetworkManager D-Bus is unavailable: %v", err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), listenDuration)
	defer cancel()

	events, errs, err := client.WatchConnectionsWith(ctx, nmcli.WatchOptions{
		Kinds: nmcli.EventKindConnection | nmcli.EventKindActiveConnection,
	})
	if err != nil {
		t.Fatal(err)
	}
	<-ctx.Done()
	drainUntilClosed(t, events)
	drainUntilClosed(t, errs)
}

func TestClientAccessPointBySSID(t *testing.T) {
	testutil.Live(t)
	client, err := nmcli.NewClient(context.Background())
	if err != nil {
		t.Skipf("NetworkManager D-Bus is unavailable: %v", err)
	}
	defer client.Close()
	ctx := context.Background()

	wifi, err := client.WirelessDevices(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(wifi) == 0 {
		t.Skip("no Wi-Fi device")
	}
	ifname, err := wifi[0].Interface(ctx)
	if err != nil {
		t.Fatal(err)
	}
	aps, err := client.AccessPoints(ctx, ifname)
	if err != nil {
		t.Fatal(err)
	}
	for _, ap := range aps {
		ssid, err := ap.SSID(ctx)
		if err != nil || ssid == "" {
			continue
		}
		found, err := client.AccessPointBySSID(ctx, ifname, ssid)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("strongest AP for %q has strength %d%%", ssid, mustStrength(t, found))
		return
	}
	t.Skip("no named access point")
}

func mustStrength(t *testing.T, ap *nmcli.AccessPoint) uint8 {
	t.Helper()
	strength, err := ap.Strength(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return strength
}

func TestClientCheckpoint(t *testing.T) {
	testutil.Destructive(t)
	client, err := nmcli.NewClient(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	ctx := context.Background()

	cp, err := client.CreateCheckpoint(ctx, nil, nmcli.CheckpointOptions{
		RollbackTimeout: time.Minute,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := cp.Destroy(context.Background()); err != nil {
			t.Logf("cleanup checkpoint failed: %v", err)
		}
	})
	if err := cp.Destroy(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestClientSnapshot(t *testing.T) {
	testutil.Live(t)
	client, err := nmcli.NewClient(context.Background())
	if err != nil {
		t.Skipf("NetworkManager D-Bus is unavailable: %v", err)
	}
	defer client.Close()

	snapshot, err := client.Snapshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Status == nil {
		t.Fatal("snapshot has no status")
	}
	t.Logf("NM %s devices=%d profiles=%d active=%d primary=%v",
		snapshot.Status.Version, len(snapshot.Devices), len(snapshot.Connections),
		len(snapshot.ActiveConnections), snapshot.Primary != nil)
}

func TestClientWiFiObjects(t *testing.T) {
	testutil.Live(t)
	client, err := nmcli.NewClient(context.Background())
	if err != nil {
		t.Skipf("NetworkManager D-Bus is unavailable: %v", err)
	}
	defer client.Close()
	ctx := context.Background()

	wifi, err := client.WirelessDevices(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(wifi) == 0 {
		t.Skip("no Wi-Fi device")
	}
	ifname, err := wifi[0].Interface(ctx)
	if err != nil {
		t.Fatal(err)
	}
	w, err := client.WirelessDevice(ctx, ifname)
	if err != nil {
		t.Fatal(err)
	}
	aps, err := client.AccessPoints(ctx, ifname)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%s sees %d access points via %s", ifname, len(aps), w.Path)
}

func TestClientWatchMultiple(t *testing.T) {
	testutil.Live(t)
	client, err := nmcli.NewClient(context.Background())
	if err != nil {
		t.Skipf("NetworkManager D-Bus is unavailable: %v", err)
	}
	defer client.Close()
	ctx := context.Background()

	devices, err := client.Devices(ctx)
	if err != nil {
		t.Fatal(err)
	}
	conns, err := client.Connections(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) == 0 || len(conns) == 0 {
		t.Skip("no devices or connection profiles")
	}

	watchCtx, cancel := context.WithTimeout(ctx, listenDuration)
	defer cancel()

	devEvents, devErrs, err := client.WatchDevices(watchCtx, devices...)
	if err != nil {
		t.Fatal(err)
	}
	profEvents, profErrs, err := client.WatchProfiles(watchCtx, conns...)
	if err != nil {
		t.Fatal(err)
	}
	<-watchCtx.Done()
	drainUntilClosed(t, devEvents)
	drainUntilClosed(t, devErrs)
	drainUntilClosed(t, profEvents)
	drainUntilClosed(t, profErrs)
}

func drainUntilClosed[T any](t *testing.T, ch <-chan T) {
	t.Helper()
	deadline := time.NewTimer(drainTimeout)
	defer deadline.Stop()
	for {
		select {
		case _, ok := <-ch:
			if !ok {
				return
			}
		case <-deadline.C:
			t.Fatal("subscription did not stop after context cancellation")
		}
	}
}

func TestClientAddEthernet(t *testing.T) {
	testutil.Destructive(t)
	client, err := nmcli.NewClient(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	ctx := context.Background()

	if err := deleteProfile(client, testEthernetID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := deleteProfile(client, testEthernetID); err != nil {
			t.Logf("cleanup failed: %v", err)
		}
	})

	profile, err := client.AddEthernet(ctx, nmcli.EthernetConfig{
		ID:        testEthernetID,
		Interface: "nmcli-test0",
		IPv4: &nmcli.IPv4Config{
			Addresses: []nmcli.IPv4Address{{
				Address: "192.0.2.10",
				Prefix:  24,
				Gateway: "192.0.2.1",
			}},
			DNS: []string{"1.1.1.1"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	settings, err := profile.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got := settings["ipv4"]["method"].Value(); got != "manual" {
		t.Fatalf("ipv4.method = %v, want manual", got)
	}
	if got := settings["ipv4"]["gateway"].Value(); got != "192.0.2.1" {
		t.Fatalf("ipv4.gateway = %v", got)
	}
	t.Logf("created typed Ethernet profile %s", profile.Path)
}

func TestClientWaitReady(t *testing.T) {
	testutil.Live(t)

	client, err := nmcli.NewClient(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := client.WaitReady(ctx); err != nil {
		t.Fatal(err)
	}

	version, err := client.Version(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if version == "" {
		t.Fatal("empty NetworkManager version")
	}
	atLeast, err := client.VersionAtLeast(ctx, 1, 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("NetworkManager %s, at least 1.20: %t", version, atLeast)
}

func TestClientEnsureConfig(t *testing.T) {
	testutil.Destructive(t)
	client, err := nmcli.NewClient(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	ctx := context.Background()

	if err := deleteProfile(client, testEthernetID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := deleteProfile(client, testEthernetID); err != nil {
			t.Logf("cleanup failed: %v", err)
		}
	})

	desired := nmcli.EthernetConfig{
		ID:        testEthernetID,
		Interface: "nmcli-test0",
		IPv4:      &nmcli.IPv4Config{Method: "auto"},
	}
	first, err := client.EnsureConfig(ctx, desired)
	if err != nil {
		t.Fatal(err)
	}
	if !first.Created || !first.Changed {
		t.Fatalf("first ensure = %+v, want created and changed", first)
	}

	second, err := client.EnsureConfig(ctx, desired)
	if err != nil {
		t.Fatal(err)
	}
	if second.Created || second.Changed {
		t.Fatalf("second ensure = %+v, want unchanged", second)
	}

	desired.IPv4 = &nmcli.IPv4Config{Method: "auto", DNS: []string{"1.1.1.1"}}
	third, err := client.EnsureConfig(ctx, desired)
	if err != nil {
		t.Fatal(err)
	}
	if third.Created || !third.Changed {
		t.Fatalf("third ensure = %+v, want changed", third)
	}

	_, err = client.EnsureConfig(ctx, nmcli.WiFiConfig{
		ID:   testEthernetID,
		SSID: "different-type",
	})
	if !errors.Is(err, nmcli.ErrAlreadyExists) {
		t.Fatalf("type mismatch error = %v, want ErrAlreadyExists", err)
	}
}

func TestClientBridges(t *testing.T) {
	testutil.Live(t)
	client, err := nmcli.NewClient(context.Background())
	if err != nil {
		t.Skipf("NetworkManager D-Bus is unavailable: %v", err)
	}
	defer client.Close()
	ctx := context.Background()

	bridges, err := client.Bridges(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range bridges {
		iface, err := b.Device.Interface(ctx)
		if err != nil {
			t.Fatal(err)
		}
		found, err := client.BridgeByInterface(ctx, iface)
		if err != nil {
			t.Fatalf("BridgeByInterface(%q): %v", iface, err)
		}
		if found.Device.Path != b.Device.Path {
			t.Fatalf("BridgeByInterface(%q) = %s, want %s", iface, found.Device.Path, b.Device.Path)
		}
	}

	// A non-bridge device must not be accepted by BridgeByInterface.
	devices, err := client.Devices(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range devices {
		iface, err := d.Interface(ctx)
		if err != nil {
			continue
		}
		typ, err := d.Type(ctx)
		if err != nil {
			continue
		}
		if typ == nmcli.DeviceTypeBridge {
			continue
		}
		if _, err := client.BridgeByInterface(ctx, iface); err == nil {
			t.Fatalf("BridgeByInterface(%q) accepted a %s device", iface, typ)
		}
		break
	}

	t.Logf("bridges=%d", len(bridges))
}

func deleteProfile(client *nmcli.Client, id string) error {
	err := client.DeleteConnections(context.Background(), nmcli.ByID(id))
	if err != nil && !errors.Is(err, nmcli.ErrNotFound) {
		return err
	}
	return nil
}

// TestClientSoftwareDevices lists bonds, VLANs and VXLANs as objects. Like
// TestClientBridges it needs a live NetworkManager and is skipped otherwise.
func TestClientSoftwareDevices(t *testing.T) {
	testutil.Live(t)
	client, err := nmcli.NewClient(context.Background())
	if err != nil {
		t.Skipf("NetworkManager D-Bus is unavailable: %v", err)
	}
	defer client.Close()
	ctx := context.Background()

	bonds, err := client.Bonds(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range bonds {
		iface, err := b.Device.Interface(ctx)
		if err != nil {
			t.Fatal(err)
		}
		found, err := client.BondByInterface(ctx, iface)
		if err != nil {
			t.Fatalf("BondByInterface(%q): %v", iface, err)
		}
		if found.Device.Path != b.Device.Path {
			t.Fatalf("BondByInterface(%q) = %s, want %s", iface, found.Device.Path, b.Device.Path)
		}
	}

	vlans, err := client.VLANs(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range vlans {
		iface, err := v.Device.Interface(ctx)
		if err != nil {
			t.Fatal(err)
		}
		found, err := client.VLANByInterface(ctx, iface)
		if err != nil {
			t.Fatalf("VLANByInterface(%q): %v", iface, err)
		}
		if found.Device.Path != v.Device.Path {
			t.Fatalf("VLANByInterface(%q) = %s, want %s", iface, found.Device.Path, v.Device.Path)
		}
	}

	vxlans, err := client.VXLANs(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range vxlans {
		iface, err := v.Device.Interface(ctx)
		if err != nil {
			t.Fatal(err)
		}
		found, err := client.VXLANByInterface(ctx, iface)
		if err != nil {
			t.Fatalf("VXLANByInterface(%q): %v", iface, err)
		}
		if found.Device.Path != v.Device.Path {
			t.Fatalf("VXLANByInterface(%q) = %s, want %s", iface, found.Device.Path, v.Device.Path)
		}
	}

	t.Logf("bonds=%d vlans=%d vxlans=%d", len(bonds), len(vlans), len(vxlans))
}
