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

// Package nmcli provides direct D-Bus access to NetworkManager.
//
// # Object-oriented API
//
// The recommended entry point for applications is Client, which owns the D-Bus
// connection and exposes NetworkManager's object graph without requiring
// callers to pass a shared connection around:
//
//	client, err := nmcli.NewClient(ctx)
//	if err != nil {
//	    return err
//	}
//	defer client.Close()
//
//	devices, _ := client.Devices(ctx)
//	wifi, _ := client.WirelessDevices(ctx)
//	conns, _ := client.Connections(ctx)
//	status, _ := client.Status(ctx)
//
// Devices, connections and active connections are lightweight handles
// (a D-Bus object path plus the shared connection). Methods take a
// context.Context and perform a live D-Bus call on every invocation. Callers
// that need caching can opt in with Client.Cached and invalidate it manually.
//
// A Client is safe for concurrent use and should normally be shared. NewClient
// only establishes the bus connection; applications that start before
// NetworkManager can call Client.WaitReady to wait for the daemon. Close must
// be called at shutdown, after in-flight calls and subscriptions have
// stopped. Client.Done can be used to stop background users of the Client.
//
// Errors are classified with errors.Is against the exported sentinels, and
// context cancellation and deadlines are preserved. Event subscriptions
// report dropped events as ErrChannelFull on their error channel.
//
// Common profile types can be created with typed configs:
//
//	profile, err := client.AddEthernet(ctx, nmcli.EthernetConfig{...})
//	wifi, err := client.AddWiFi(ctx, nmcli.WiFiConfig{...})
//	snapshot, err := client.Snapshot(ctx)
//	bridge, err := client.AddBridge(ctx, nmcli.BridgeConfig{...})
//	hotspot, err := client.AddHotspot(ctx, nmcli.HotspotConfig{...})
//	vpn, err := client.AddVPN(ctx, nmcli.VPNConfig{...})
//	vlan, err := client.AddVLAN(ctx, nmcli.VLANConfig{...})
//	bond, err := client.AddBond(ctx, nmcli.BondConfig{...})
//	vxlan, err := client.AddVXLAN(ctx, nmcli.VXLANConfig{...})
//	tunnel, err := client.AddIPTunnel(ctx, nmcli.IPTunnelConfig{...})
//	ovsBridge, err := client.AddOVSBridge(ctx, nmcli.OVSBridgeConfig{...})
//	ovsPort, err := client.AddOVSPort(ctx, nmcli.OVSPortConfig{...})
//	ovsIface, err := client.AddOVSInterface(ctx, nmcli.OVSInterfaceConfig{...})
//	ovs, err := client.CreateOVSBridge(ctx, nmcli.OVSBridgeSpec{...})
//	ovs, err = client.CreateOVSBridge(ctx, nmcli.OVSBridgeSpec{Ports: ...})
//	p2p, err := client.AddWiFiP2P(ctx, nmcli.WiFiP2PConfig{...})
//
// Add* methods only store a profile. The Create* methods for software devices
// also activate the profile and return a handle to the realised device:
//
//	bridge, err := client.CreateBridge(ctx, nmcli.BridgeConfig{ID: "br0"})
//	bond, err := client.CreateBond(ctx, nmcli.BondConfig{ID: "bond0"})
//	vlan, err := client.CreateVLAN(ctx, nmcli.VLANConfig{ID: "vlan10", Parent: "eth0", VLANID: 10})
//	vxlan, err := client.CreateVXLAN(ctx, nmcli.VXLANConfig{ID: "vx10", Parent: "eth0", Remote: "239.1.1.1", VNI: 10})
//
// Software devices can then be listed and looked up as objects with
// client.Bridges, client.Bonds, client.VLANs, client.VXLANs and the matching
// *ByInterface methods. Bridges and bonds share one port model: AddPort
// rewrites the port's profile with connection.master/slave-type and no IP
// configuration, RemovePort restores DHCP, and Delete removes port profiles,
// the profile and the device.
//
// The raw Settings map remains available for settings without a typed
// wrapper through the escape hatches Client.AddConnection,
// Client.ConnectionViews, Client.ReloadConnections and
// Client.DeleteConnections. The Read*Config functions convert settings back
// into typed configs, while Diff*Config, Client.ApplyConfig and
// Client.EnsureConfig support idempotent and declarative updates.
// Client.Subscribe, Client.WatchDevice(s), Client.WatchDeviceInterface and
// Client.WatchConnection(s)/WatchProfiles expose typed events; the Watch*With
// variants combine object scope with EventKind filtering.
//
// Wi-Fi helpers cover the common application flow:
//
//	aps, err := client.ScanWiFi(ctx, "wlan0")
//	ap, err := client.AccessPointBySSID(ctx, "wlan0", "Example")
//	active, err := client.ConnectWiFi(ctx, "wlan0", "Example", "secret")
//	password, err := client.WiFiPassword(ctx, "wlan0")
//	cp, err := client.CreateCheckpoint(ctx, nil, nmcli.CheckpointOptions{})
//
// WiFiConfig covers hidden (Hidden), WEP (WEP, WEPKeyType) and per-user
// (Private) profiles; HotspotConfig covers Band and Channel; ScanOptions
// restricts a scan to specific SSIDs.
//
// Secret agents answer credential requests (WPA-Enterprise, VPN and other
// profiles) through Client.NewSecretAgent / agent.SecretAgent. Polkit agents
// are deliberately not implemented: the library returns ErrPermissionDenied
// instead of opening authorization dialogs.
//
// Activation helpers cover the common lifecycle:
//
//	active, err := client.Activate(ctx, profile, nmcli.ActivationOptions{})
//	active, err = client.ConnectDevice(ctx, "eth0")
//	active, err = client.ConnectProfile(ctx, "Home", "eth0") // by connection.id
//	err = client.DisconnectDevice(ctx, "eth0")
//
// # Command groups
//
// The low-level command groups remain available for callers that want direct,
// nmcli-aligned operations. Each group takes a shared *core.Conn explicitly:
//
//   - general: nmcli general
//   - networking: nmcli networking
//   - radio: nmcli radio
//   - connection: nmcli connection
//   - device: nmcli device
//   - monitor: nmcli monitor
//
// The groups are otherwise independent, except that device builds on
// connection: software devices are created by activating profiles, and
// device handles reuse the connection package's profile and active
// connection types. Use general.Status(ctx, c), device.Status(ctx, c), and
// connection.List(ctx, c, ...) instead of methods on *Conn when working at
// that level. The Client object model is built on top of these packages.
package nmcli
