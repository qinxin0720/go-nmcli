# go-nmcli

Go bindings to the NetworkManager D-Bus API. The code is deliberately laid
out like [go-systemd](https://github.com/coreos/go-systemd)'s `dbus` package:
`core.Conn` wraps a private method-call connection plus a separate signal
connection, while each nmcli command group owns its D-Bus implementation in a
subpackage.

This library talks directly to `org.freedesktop.NetworkManager` on the system
bus. It does not run or parse the output of the `nmcli` command line tool.

## Install

```sh
go get github.com/qinxin0720/go-nmcli
```

## Client object API

The recommended entry point for applications is `nmcli.Client`. It owns the
D-Bus connection and exposes NetworkManager's object graph, so callers do not
carry a `*core.Conn` around:

```go
client, err := nmcli.NewClient(ctx)
if err != nil {
    log.Fatal(err)
}
defer client.Close()

status, _ := client.Status(ctx)
devices, _ := client.Devices(ctx)
conns, _ := client.Connections(ctx)

eth, _ := client.DeviceByInterface(ctx, "eth0")
active, _ := eth.Connect(ctx)                 // device method

wifi, _ := client.WirelessDevices(ctx)
aps, _ := wifi[0].AccessPoints(ctx)           // object relationship

home, _ := client.ConnectionByID(ctx, "Home")
active, _ = home.ActivateOn(ctx, "eth0", nmcli.ActivationOptions{})

cfg, _ := eth.IPConfigs(ctx)          // device convenience method
current, _ := eth.CurrentConnection(ctx)
_ = current.WaitActivated(ctx, 30*time.Second)

snapshot, _ := client.Snapshot(ctx)   // status + devices + profiles + active

// Software devices: Add* stores the profile, Create* stores + activates it
bridge, _ := client.CreateBridge(ctx, nmcli.BridgeConfig{ID: "br0"})
bonds, _ := client.Bonds(ctx)         // software devices as objects

// Activation helpers
active, _ = client.Activate(ctx, home, nmcli.ActivationOptions{})
_ = client.Deactivate(ctx, home, 10*time.Second)
active, _ = client.ConnectDevice(ctx, "eth0")
active, _ = client.ConnectProfile(ctx, "Home", "eth0") // resolve by ID + activate
_ = client.DisconnectDevice(ctx, "eth0")
_ = client.ReapplyDevice(ctx, "eth0")
rows, _ := client.DeviceStatus(ctx)
```

`Device`, `Connection`, `ActiveConnection`, `AccessPoint` and the other object
types are re-exported from the command subpackages, so a single `nmcli` import
covers the whole object model. Each method takes a `context.Context` and
performs a live D-Bus call; there is no cache unless you explicitly request one
with `Client.Cached`.

### Embedding and lifecycle

A `Client` is safe for concurrent use: the underlying D-Bus connection
supports parallel calls and the object handles are immutable. Create one
long-lived `Client` per process (or per independent component) and share it
instead of connecting per request.

The context passed to `NewClient` only bounds connection setup. Every method
uses its own context, and the library applies no default timeout, so wrap
calls that must not hang:

```go
ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
defer cancel()
status, err := client.Status(ctx)
```

`NewClient` succeeds as soon as the bus connection exists, even if
NetworkManager is still starting. At boot, wait for the daemon explicitly:

```go
client, err := nmcli.NewClient(ctx)
if err != nil {
    return err
}
defer client.Close()

if err := client.WaitReady(ctx); err != nil {
    return err
}
```

Transient failures such as `ServiceUnknown` are retried; permanent failures
(permission denied, invalid arguments, closed client) are returned
immediately. `Client.Version` and `Client.VersionAtLeast` help gate APIs that
only exist in newer NetworkManager releases.

Call `Client.Close` once at shutdown, after in-flight calls and subscriptions
have stopped. `Client.Done` closes when the connection is closed, and object
handles must not be used afterwards. If the NetworkManager daemon restarts,
D-Bus method calls work again once it returns, but device and connection paths
may have changed; re-list them instead of reusing old handles.

Errors can be classified with `errors.Is` against the exported sentinels
(`ErrPermissionDenied`, `ErrNotFound`, `ErrAlreadyExists`, ...). Context
cancellation and deadlines are preserved, so `errors.Is(err,
context.DeadlineExceeded)` still works. `Client.Subscribe` and the `Watch*`
helpers return an event channel and an error channel; read both, because a
slow consumer drops events and reports `ErrChannelFull` on the error channel.

Secrets that require user interaction (WPA-Enterprise, VPN, non-root polkit
prompts) are not implemented yet: the library can supply passwords it is
given, but it does not register a NetworkManager secret or polkit agent.

### Typed profiles

Common connection types can be created without building raw settings maps:

```go
profile, err := client.AddEthernet(ctx, nmcli.EthernetConfig{
    ID:        "office",
    Interface: "eth0",
    IPv4: &nmcli.IPv4Config{
        Addresses: []nmcli.IPv4Address{{
            Address: "192.0.2.10",
            Prefix:  24,
            Gateway: "192.0.2.1",
        }},
        DNS: []string{"1.1.1.1"},
    },
})

wifi, err := client.AddWiFi(ctx, nmcli.WiFiConfig{
    ID:       "home",
    SSID:     "Example",
    Password: "secret",
    Hidden:   false,
})
```

`IPv4Config`/`IPv6Config` default to DHCP; providing addresses switches to
`manual` unless `Method` is set explicitly. The raw `Settings` map remains
available as an escape hatch for settings that do not have a typed wrapper.

Bridge, hotspot and VPN profiles have typed configs too:

```go
stp := true
bridge, err := client.AddBridge(ctx, nmcli.BridgeConfig{
    ID:        "br0",
    Interface: "br0",
    STP:       &stp,
})

hotspot, err := client.AddHotspot(ctx, nmcli.HotspotConfig{
    ID:        "hotspot",
    SSID:      "Cafe",
    Password:  "secret",
    Interface: "wlan0",
    Band:      "a",
})

vpn, err := client.AddVPN(ctx, nmcli.VPNConfig{
    ID:          "work",
    ServiceType: "org.freedesktop.NetworkManager.openvpn",
    Data: map[string]any{
        "remote": "vpn.example.com",
        "port":   1194,
    },
})

vlan, err := client.AddVLAN(ctx, nmcli.VLANConfig{
    ID:        "vlan10",
    Interface: "vlan10",
    Parent:    "eth0",
    VLANID:    10,
})

bond, err := client.AddBond(ctx, nmcli.BondConfig{
    ID:        "bond0",
    Interface: "bond0",
    Options:   []string{"mode=802.3ad", "miimon=100"},
})
port, err := client.AddBondPort(ctx, nmcli.BondPortConfig{
    ID:             "bond0-eth1",
    Interface:      "eth1",
    ControllerUUID: "<bond-profile-uuid>",
})

vxlan, err := client.AddVXLAN(ctx, nmcli.VXLANConfig{
    ID:        "vxlan100",
    Interface: "vxlan100",
    Parent:    "eth0",
    Remote:    "192.0.2.2",
    VNI:       100,
})

tunnel, err := client.AddIPTunnel(ctx, nmcli.IPTunnelConfig{
    ID:        "gre1",
    Interface: "gre1",
    Mode:      nmcli.IPTunnelModeGRE,
    Remote:    "192.0.2.2",
    Local:     "192.0.2.1",
})

// OVS uses three profiles: bridge <- port <- interface.
ovsBridge, err := client.AddOVSBridge(ctx, nmcli.OVSBridgeConfig{
    ID:        "ovs-br0",
    Interface: "br0",
})
ovsPort, err := client.AddOVSPort(ctx, nmcli.OVSPortConfig{
    ID:             "ovs-port0",
    Interface:      "port0",
    ControllerUUID: "<bridge-uuid>",
    Tag:            120,
})
ovsIface, err := client.AddOVSInterface(ctx, nmcli.OVSInterfaceConfig{
    ID:             "ovs-iface0",
    Interface:      "iface0",
    ControllerUUID: "<port-uuid>",
    Type:           "internal",
    IPv4:           &nmcli.IPv4Config{Addresses: []nmcli.IPv4Address{{Address: "192.0.2.10", Prefix: 24}}},
})

p2p, err := client.AddWiFiP2P(ctx, nmcli.WiFiP2PConfig{
    ID:        "p2p-test",
    Interface: "p2p-dev-wlan0",
    Peer:      "aa:bb:cc:dd:ee:ff",
})
```

For OVS, `CreateOVSBridge` creates the bridge, ports and interfaces together and
wires their controller UUIDs automatically:

```go
ovs, err := client.CreateOVSBridge(ctx, nmcli.OVSBridgeSpec{
    Bridge: nmcli.OVSBridgeConfig{ID: "br0"},
    Port:   nmcli.OVSPortConfig{Tag: 120},
})
active, err := ovs.Activate(ctx, nmcli.ActivationOptions{})
err = ovs.Delete(ctx)
```

Multiple ports, VLANs and OVS bonds use `Ports`:

```go
ovs, err := client.CreateOVSBridge(ctx, nmcli.OVSBridgeSpec{
    Bridge: nmcli.OVSBridgeConfig{ID: "br0"},
    Ports: []nmcli.OVSPortSpec{
        {
            Port: nmcli.OVSPortConfig{VLANMode: "access", Tag: 100},
            Interfaces: []nmcli.OVSInterfaceConfig{
                {ID: "br0-access-eth1", Interface: "eth1"},
            },
        },
        {
            Port: nmcli.OVSPortConfig{BondMode: "balance-slb"},
            Interfaces: []nmcli.OVSInterfaceConfig{
                {ID: "br0-bond-eth2", Interface: "eth2"},
                {ID: "br0-bond-eth3", Interface: "eth3"},
            },
        },
    },
})
active, err = client.Activate(ctx, ovs.Ports[0].Interfaces[0], nmcli.ActivationOptions{})
err = ovs.Delete(ctx)
```

`ovs.Port` and `ovs.Interface` remain the first port/interface for the
single-port form. `CreateOVSBridge` removes every profile it created if a later
step fails.

Existing profiles can be converted back into typed configs:

```go
settings, _ := profile.Settings(ctx)
ethCfg := nmcli.ReadEthernetConfig(settings)
wifiCfg := nmcli.ReadWiFiConfig(settings)
bridgeCfg := nmcli.ReadBridgeConfig(settings)
vpnCfg := nmcli.ReadVPNConfig(settings)
vlanCfg := nmcli.ReadVLANConfig(settings)
bondCfg := nmcli.ReadBondConfig(settings)
vxlanCfg := nmcli.ReadVXLANConfig(settings)
tunnelCfg := nmcli.ReadIPTunnelConfig(settings)
ovsBridgeCfg := nmcli.ReadOVSBridgeConfig(settings)
ovsPortCfg := nmcli.ReadOVSPortConfig(settings)
ovsIfaceCfg := nmcli.ReadOVSInterfaceConfig(settings)
p2pCfg := nmcli.ReadWiFiP2PConfig(settings)

// or directly through the Client
ethCfg, err = client.ReadEthernetConfig(ctx, profile)
wifiCfg, err = client.ReadWiFiConfig(ctx, profile)
```

### Idempotent typed updates

Typed configs can be compared with live settings and applied only when
something actually changed:

```go
current, _ := profile.Settings(ctx)
desired := nmcli.EthernetConfig{
    ID:        "office",
    Interface: "eth0",
    IPv4:      &nmcli.IPv4Config{Method: "auto"},
}

changes := nmcli.DiffEthernetConfig(current, desired)
fmt.Println(len(changes)) // 0 when the profile already matches

changed, err := client.ApplyConfig(ctx, profile, desired)
// changed is false when no D-Bus write was needed.
```

`DiffSettings` is the raw-map equivalent. It reports only missing or changed
properties, never removals, because NetworkManager adds defaults that are not
present in a typed config. Generated `connection.uuid` values are ignored by
the typed diff so a profile's identity is not rewritten. Secrets such as Wi-Fi
passwords are part of the desired settings but are not returned by
`GetSettings`, so they are normally reported as changed when present.

### Declarative ensure

`EnsureConfig` combines lookup, creation and idempotent update by
`connection.id`:

```go
result, err := client.EnsureConfig(ctx, nmcli.EthernetConfig{
    ID:        "office",
    Interface: "eth0",
    IPv4:      &nmcli.IPv4Config{Method: "auto"},
})

fmt.Println(result.Created) // true when a new profile was stored
fmt.Println(result.Changed) // false when the existing profile already matched
```

An existing profile with the same ID but a different `connection.type` is
rejected with `ErrAlreadyExists` instead of being converted. Use
`EnsureConfigTemporary` for in-memory create/update semantics.

### Optional read cache

`Client` remains live by default. For read-heavy applications, opt in to a
small read-through cache:

```go
cached := client.Cached(nmcli.CacheOptions{TTL: 5 * time.Second})

status, _ := cached.Status(ctx)
devices, _ := cached.Devices(ctx)
rows, _ := cached.DeviceStatus(ctx)
profiles, _ := cached.Connections(ctx)
actives, _ := cached.ActiveConnections(ctx)
snapshot, _ := cached.Snapshot(ctx)

cached.Invalidate()            // clear everything
cached.InvalidateDevices()     // devices, status rows, Wi-Fi devices
cached.InvalidateConnections() // profiles, active connections, snapshot
cached.InvalidateStatus()      // global status and snapshot
```

A zero `TTL` keeps entries until explicitly invalidated. Writes still go through
the live `Client` and are not observed automatically: wrap them in `cached.Do`
so the cache is cleared afterwards, or call one of the `Invalidate*` methods
when only part of the cache is affected. Cached status values and slices are
copied before being returned.

```go
// Do runs the write against the live Client and clears every cached read,
// even when the write fails.
err := cached.Do(func(live *nmcli.Client) error {
	_, err := live.AddEthernet(ctx, nmcli.EthernetConfig{ID: "eth0", Interface: "eth0"})
	return err
})
```


```go
w, err := client.WirelessDevice(ctx, "wlan0")
aps, err := client.AccessPoints(ctx, "wlan0") // current scan list
aps, err = client.ScanWiFi(ctx, "wlan0")      // request a scan first
ap, err := client.AccessPointBySSID(ctx, "wlan0", "Example")

active, err := client.ConnectWiFi(ctx, "wlan0", "Example", "secret")
active, err = client.ConnectWiFiAP(ctx, "wlan0", ap, "secret")

// Read a stored WPA-PSK when secrets are available.
password, err := profile.WiFiPassword(ctx)
```

Wi-Fi passwords are not part of `GetSettings`; use `profile.Secrets(ctx, "802-11-wireless-security")` when secrets are available.

### Events

```go
events, errs, err := client.Subscribe(ctx)              // all NetworkManager events
events, errs, err = client.SubscribeKinds(ctx, nmcli.EventKindDevice|nmcli.EventKindConnection)
events, errs, err = client.WatchConnections(ctx)        // all connection events
events, errs, err = client.WatchDevice(ctx, dev)        // one device + its APs/active connection
events, errs, err = client.WatchDevices(ctx, devs...)   // multiple devices
events, errs, err = client.WatchConnection(ctx, home)   // one profile + its active connections
events, errs, err = client.WatchProfiles(ctx, conns...) // multiple profiles

// Combine an object scope with event kind filtering.
events, errs, err = client.WatchDevicesWith(ctx, nmcli.WatchOptions{
    Kinds: nmcli.EventKindDevice | nmcli.EventKindProperties,
}, devs...)
events, errs, err = client.WatchConnectionsWith(ctx, nmcli.WatchOptions{
    Kinds: nmcli.EventKindConnection,
})

for ev := range events {
    switch e := ev.(type) {
    case nmcli.DeviceStateChangedEvent:
        fmt.Println("device", e.Path, "->", e.NewState)
    case nmcli.ActiveStateChangedEvent:
        fmt.Println("active", e.Path, "->", e.State)
    }
}
```

### Checkpoints

```go
cp, err := client.CreateCheckpoint(ctx, []*nmcli.Device{dev}, nmcli.CheckpointOptions{
    RollbackTimeout: 2 * time.Minute,
})
results, err := cp.Rollback(ctx)
err = cp.Destroy(ctx)
```

An empty device slice checkpoints all devices. `CanModifySettings` and
`SettingsVersionID` are also available on `Client` for permission and
concurrency checks.

## Command-group API

The low-level, nmcli-aligned command groups remain available. Their calls take
`context.Context` first and the shared `*core.Conn` second:

```go
import (
    nmcli "github.com/qinxin0720/go-nmcli"
    "github.com/qinxin0720/go-nmcli/connection"
    "github.com/qinxin0720/go-nmcli/device"
    "github.com/qinxin0720/go-nmcli/general"
)

c, err := nmcli.NewWithContext(ctx)
defer c.Close()

st, err := general.Status(ctx, c)      // not c.Status(ctx)
devs, err := device.Status(ctx, c)     // nmcli device status
profiles, err := connection.List(ctx, c, false, connection.SortByID)
```

| Path | Purpose |
| --- | --- |
| `client.go`, `client_*.go` | Root package: `Client` object model split by concern (lifecycle, manager, devices, connections, events) |
| `config_types.go`, `config_build.go`, `config_read.go`, `config_client.go`, `config_diff.go`, `config_ensure.go` | Root package: typed configs, their `Settings()` builders/readers/diffs and declarative apply |
| `cache.go`, `checkpoint.go`, `ovs.go`, `snapshot.go`, `ready.go`, `eventkind.go`, `watch_options.go` | Root package: optional cache, checkpoints, OVS helpers, snapshots, readiness and watch options |
| `aliases.go`, `facade_core.go`, `facade_connection.go` | Root package: type/constant/error aliases, core function re-exports, connection selectors and flags |
| `doc.go` | Root package documentation and command-group index |
| `core/` | Shared low-level connection, D-Bus constants, errors, settings, event types; re-exports enums |
| `core/enums/` | Dependency-free NetworkManager enumerations: states, device types, connectivity, Wi-Fi modes and flags |
| `general/` | `nmcli general`: status, hostname, permissions, logging, reload, checkpoints |
| `networking/` | `nmcli networking`: on/off, connectivity |
| `radio/` | `nmcli radio`: all/wifi/wwan |
| `connection/` | `nmcli connection`: show/add/modify/clone/delete/up/down/reload/load/import/export |
| `device/` | `nmcli device`: status/show/set/connect/reapply/modify/disconnect/delete/wifi/lldp/bridge/bond/vlan/vxlan |
| `monitor/` | `nmcli monitor`: signal parsing, subscriptions, path filters |
| `agent/` | Reserved for `nmcli agent` (not implemented) |
| `internal/testutil/` | Shared live/destructive test gating and connection helper |
| `internal/nmfake/` | In-memory NetworkManager D-Bus fake backing unit tests of write paths (profiles, activation, bridges) without a system bus |
| `examples/client/` | Client object-model example tests; all other tests live in their API package directories |

## Testing

Unit tests run against `internal/nmfake`, an in-memory D-Bus stand-in that
implements the slice of the NetworkManager method/property surface the library
uses, so profile CRUD, activation, and bridge create/delete flows are covered
without a system bus. Tests that need real NetworkManager are gated by
`internal/testutil` (`EnableLiveTests`, `EnableDestructiveTests`, both `false`
by default).

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"log"

	nmcli "github.com/qinxin0720/go-nmcli"
	"github.com/qinxin0720/go-nmcli/device"
	"github.com/qinxin0720/go-nmcli/general"
)

func main() {
	ctx := context.Background()

	c, err := nmcli.NewWithContext(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()

	st, err := general.Status(ctx, c)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("state=%s connectivity=%s version=%s\n",
		st.State, st.Connectivity, st.Version)

	rows, err := device.Status(ctx, c)
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range rows {
		fmt.Printf("%-8s %-10s %-14s %s\n", row.Interface, row.Type, row.State, row.ID)
	}
}
```

## Migrating from the nmcli CLI

Common `nmcli` invocations and their `Client` equivalents. `Client` is the
recommended layer; the command groups (`device`, `connection`, ...) expose the
same operations when you already manage a `*core.Conn`.

| nmcli | go-nmcli |
| --- | --- |
| `nmcli general status` | `client.Status(ctx)` |
| `nmcli general hostname` | `client.Hostname(ctx)` |
| `nmcli general hostname new-name` | `client.SetHostname(ctx, "new-name")` |
| `nmcli networking off` / `on` | `client.SetNetworkingEnabled(ctx, false)` / `true` |
| `nmcli networking connectivity` | `client.Connectivity(ctx)` (last result) or `client.CheckConnectivity(ctx)` |
| `nmcli radio wifi off` / `on` | `client.SetWiFiEnabled(ctx, false)` / `true` |
| `nmcli radio wwan off` / `on` | `client.SetWWANEnabled(ctx, false)` / `true` |
| `nmcli device status` | `client.DeviceStatus(ctx)` |
| `nmcli device show eth0` | `d, _ := client.DeviceByInterface(ctx, "eth0")` then `d.State(ctx)`, `d.IPConfigs(ctx)`, ... |
| `nmcli device connect eth0` | `client.ConnectDevice(ctx, "eth0")` |
| `nmcli device disconnect eth0` | `client.DisconnectDevice(ctx, "eth0")` |
| `nmcli device delete br0` | `client.DeleteDevice(ctx, "br0")` |
| `nmcli connection show` | `client.ConnectionViews(ctx, false, nil)` (table) or `client.Connections(ctx)` (handles) |
| `nmcli connection show --active` | `client.ConnectionViews(ctx, true, nil)` |
| `nmcli connection show Home` | `client.ConnectionByID(ctx, "Home")` |
| `nmcli connection up Home` | `client.ConnectProfile(ctx, "Home", "")` |
| `nmcli connection up Home ifname eth0` | `client.ConnectProfile(ctx, "Home", "eth0")` |
| `nmcli connection down Home` | `profile, _ := client.ConnectionByID(ctx, "Home")`; `client.Deactivate(ctx, profile, 10*time.Second)` |
| `nmcli connection add type bridge ifname br0` | `client.CreateBridge(ctx, nmcli.BridgeConfig{ID: "br0"})` creates and activates; `client.AddBridge` stores the profile only |
| `nmcli connection modify Home ipv4.dns 1.1.1.1` | `client.Modify(ctx, profile, nmcli.SettingChange{...})`, or `client.EnsureConfig` for typed declarative updates |
| `nmcli connection edit Home` | `client.Edit(ctx, profile, nmcli.Update2ToDisk, version, changes...)` — atomic, version-checked |
| `nmcli connection delete Home` | `client.DeleteConnections(ctx, nmcli.ByID("Home"))` |
| `nmcli device wifi list` | `client.AccessPoints(ctx, "wlan0")` (current scan) |
| `nmcli device wifi rescan` | `client.ScanWiFi(ctx, "wlan0")`, optionally `nmcli.ScanOptions{SSIDs: ...}` |
| `nmcli device wifi connect SSID password ...` | `client.ConnectWiFi(ctx, "wlan0", "SSID", "password")` |
| `nmcli device wifi hotspot ssid SSID password ...` | `client.AddHotspot(ctx, nmcli.HotspotConfig{...})` then activate; live form: `WirelessDevice.StartHotspot` |
| `nmcli monitor` | `client.Subscribe(ctx)`; per device: `client.WatchDeviceInterface(ctx, "wlan0")` |
| `nmcli agent secret` | `client.NewSecretAgent(provider)`, then `Register` / `Unregister` |
| `nmcli device wifi show-password` | `client.WiFiPassword(ctx, "wlan0")` |
| `nmcli general reload` | `client.ReloadConnections(ctx)` for profiles, or `general.Reload(ctx, c, flags)` for the full flag set |
| `nmcli connection export Home` / `import` | `connection.Export` / `connection.Import` (lossless JSON); keyfile import: `client.LoadKeyfiles(ctx, paths...)` |

Behaviour that differs from `nmcli`:

- `Add*` methods only store a profile; `Create*` methods (bridges, bonds,
  VLANs, VXLANs and OVS bridges) also activate it and return a handle to the
  realised device.
- `Export`/`Import` use the library's lossless JSON representation rather than
  keyfile text.
- There is no implicit cache: every object method performs a live D-Bus call
  unless you opt in with `Client.Cached`.
- Wi-Fi secrets are not returned by `GetSettings`; read them with
  `Connection.WiFiPassword` or `Connection.Secrets`.

## Secret agent

WPA-Enterprise, VPN and other profiles can ask NetworkManager for credentials
while activating. Register a secret agent backed by your own provider (keyring,
environment, prompt) before activating such a profile:

```go
secrets := client.NewSecretAgent(func(ctx context.Context, req nmcli.SecretRequest) (nmcli.Settings, error) {
	// req.SettingName is e.g. "802-1x" or "vpn"; req.Connection holds the profile.
	if password, ok := lookupPassword(req); ok {
		return nmcli.Settings{
			req.SettingName: {"password": dbus.MakeVariant(password)},
		}, nil
	}
	return nil, nmcli.ErrNoSecrets
})
if err := secrets.Register(ctx, "my-app"); err != nil {
	log.Fatal(err)
}
defer secrets.Unregister(context.Background())

_, err = client.ConnectProfile(ctx, "corp-wifi", "wlan0")
```

`agent.SecretAgent` answers `GetSecrets` calls, forwards `CancelGetSecrets` to
the provider's context, and treats `SaveSecrets` / `DeleteSecrets` as no-ops.
Providers may block (prompt the user); NetworkManager waits for the reply.

Polkit agents are intentionally not implemented: the library never pops up
system authorization dialogs and reports `ErrPermissionDenied` instead.

## Wi-Fi

```go
wifi, err := device.ListWireless(ctx, c)
if err != nil {
	log.Fatal(err)
}
if len(wifi) == 0 {
	log.Fatal("no Wi-Fi device")
}

aps, err := device.WiFiList(ctx, wifi[0], true) // rescan first
if err != nil {
	log.Fatal(err)
}
for _, ap := range aps {
	ssid, _ := ap.SSID(ctx)
	strength, _ := ap.Strength(ctx)
	fmt.Printf("%-32s %d%%\n", ssid, strength)
}

active, err := device.WiFiConnect(ctx, wifi[0], "MySSID", "password")
if err != nil {
	log.Fatal(err)
}
fmt.Println("activated:", active.Path)
```

Typed builders cover hidden networks, WEP and per-user profiles:

```go
hidden := nmcli.NewWiFiConnection("office", "Office", "secret",
	nmcli.WithWirelessHidden(true))
legacy := nmcli.NewWEPConnection("legacy", "OldNet", "wep-key", 1) // 1 = raw key, 2 = passphrase
private := nmcli.NewWiFiConnection("home", "Home", "secret",
	nmcli.WithPrivateUser()) // connection.permissions = user:<name>:

// Access-point mode with a fixed band and channel.
hotspot := nmcli.NewHotspot("hotspot", "Hotspot", "secret", "wlan0",
	nmcli.WithWirelessBand("a"), nmcli.WithWirelessChannel(36))

// Restrict a scan to specific networks (nmcli device wifi rescan ssid ...).
err = wifi[0].ScanWith(ctx, nmcli.ScanOptions{SSIDs: []string{"Office"}})

_, _, _ = hidden, legacy, private, hotspot
```

The same fields are available in the typed configs used by `Client`:
`WiFiConfig.Hidden/WEP/WEPKeyType/Private`, `HotspotConfig.Band/Channel`.

Read the password of the currently active connection (nmcli device wifi
show-password):

```go
password, err := client.WiFiPassword(ctx, "wlan0")
```

## General, networking and devices

```go
host, _ := general.Hostname(ctx, c)
wifi, _ := radio.WiFiEnabled(ctx, c) // nmcli radio wifi
wwan, _ := radio.WWANEnabled(ctx, c) // nmcli radio wwan
fmt.Printf("host=%s wifi=%t wwan=%t\n", host, wifi, wwan)

// nmcli radio wifi|wwan|all on|off:
// _ = radio.WiFiOn(ctx, c)
// _ = radio.WiFiOff(ctx, c)
// _ = radio.AllOn(ctx, c)
// _ = radio.AllOff(ctx, c)

enabled, _ := networking.Enabled(ctx, c)          // nmcli networking
conn, _ := networking.ConnectivityState(ctx, c)   // nmcli networking connectivity
fmt.Printf("networking=%t connectivity=%s\n", enabled, conn)

// nmcli networking on|off and "connectivity check" are available as:
// _ = networking.On(ctx, c)
// _ = networking.Off(ctx, c)
// conn, _ = networking.Check(ctx, c)

eth, _ := device.FindByInterface(ctx, c, "eth0")
active, _ := device.Connect(ctx, eth)
cfg, _ := device.ReadIPConfigs(ctx, c, eth)
applied, _ := eth.GetAppliedConnection(ctx, 0)
_ = eth.Reapply(ctx, applied.Settings, applied.Version, 0)
_ = device.Modify(ctx, eth, nmcli.SettingChange{
	Section:  "ipv4",
	Property: "dns-data",
	Value:    []string{"1.1.1.1"},
})
_, _, _ = active, cfg, applied
```

## Linux bridges

`Client` exposes bridges as objects discovered from NetworkManager:

```go
// List realised bridges or look one up by interface.
bridges, err := client.Bridges(ctx)
b, err := client.BridgeByInterface(ctx, "br0")

// Create and activate a bridge from a typed config (empty Interface defaults
// to ID). Unlike client.AddBridge, which only stores the profile, CreateBridge
// brings the bridge up and returns a live handle.
stp := true
b, err := client.CreateBridge(ctx, nmcli.BridgeConfig{
	ID:        "br0",
	Interface: "br0",
	STP:       &stp,
})
```

The low-level `device.CreateBridge(ctx, c, name, opts...)` and
`device.CreateBridgeWithSettings(ctx, c, id, ifname, settings)` remain available
for callers using a `*core.Conn` directly.

Migration moves L3 settings off a port onto the bridge:

```go
eth, err := device.FindByInterface(ctx, c, "eth0")
if err != nil {
	log.Fatal(err)
}

// Check before moving L3 settings off eth0 onto br0.
conflicts, err := b.CheckIPConflicts(ctx, eth)
if err != nil {
	log.Fatal(err)
}
if len(conflicts) > 0 {
	log.Fatalf("IP conflicts: %+v", conflicts)
}

// Copies eth0's effective IP config to br0, deactivates eth0, activates br0,
// then enslaves eth0 as a bridge port.
if err := b.MigrateDevice(ctx, eth, 30*time.Second); err != nil {
	log.Fatal(err)
}

// Cleanup: removes port profiles, the bridge profile, and the device.
if err := b.Delete(ctx); err != nil {
	log.Fatal(err)
}
```

`CheckIPConflicts` rejects three cases: the bridge already has IP
configuration, another active connection uses the same address, or the source
device is already enslaved to a different master. `MigrateDevice` deactivates
networks and is not rolled back if a later step fails, so use it only when a
brief connectivity interruption is acceptable.

## Bonds, VLANs and VXLANs

Bonds, VLANs and VXLANs follow the same `Add*`/`Create*` split as bridges:
`Add*` stores the profile only, `Create*` stores it, activates it and returns
a handle to the realised device. An empty `Interface` defaults to `ID`.

```go
bond, err := client.CreateBond(ctx, nmcli.BondConfig{
	ID:      "bond0",
	Options: []string{"mode=active-backup", "miimon=100"},
})

// Enslave an interface: AddPort deactivates it, rewrites its profile with
// connection.master/slave-type and no IP configuration, and reactivates it.
eth, err := client.DeviceByInterface(ctx, "eth0")
if err != nil {
	log.Fatal(err)
}
if err := bond.AddPort(ctx, eth); err != nil {
	log.Fatal(err)
}

vlan, err := client.CreateVLAN(ctx, nmcli.VLANConfig{
	ID:     "vlan10",
	Parent: "bond0",
	VLANID: 10,
})

vxlan, err := client.CreateVXLAN(ctx, nmcli.VXLANConfig{
	ID:     "vx10",
	Parent: "eth0",
	Remote: "239.1.1.1",
	VNI:    10,
})

// Query them back as objects.
bonds, _ := client.Bonds(ctx)
found, _ := client.BondByInterface(ctx, "bond0")
vlans, _ := client.VLANs(ctx)
vxlans, _ := client.VXLANs(ctx)
```

Bonds and bridges share the port model: `RemovePort` restores a DHCP
configuration on the port profile and reactivates it; `Delete` removes the
port profiles (identified by master UUID), the device's own profile and the
software device itself. The low-level `device.CreateBond`,
`device.CreateVLAN` and `device.CreateVXLAN` (plus their `WithSettings`
variants) remain available for callers using a `*core.Conn` directly.

## Events

```go
events, errs, err := monitor.Subscribe(ctx, c)
if err != nil {
	log.Fatal(err)
}
for {
	select {
	case ev, ok := <-events:
		if !ok {
			return
		}
		fmt.Printf("event: %T %+v\n", ev, ev)
	case err, ok := <-errs:
		if !ok {
			return
		}
		log.Println("event error:", err)
	case <-ctx.Done():
		return
	}
}
```

To watch a single device by interface name, use `monitor.SubscribeDevice` or
the `Client` convenience form (which also follows the device's active
connection):

```go
events, errs, err := client.WatchDeviceInterface(ctx, "wlan0")
```

The interface is resolved to a device path when subscribing; if the device is
removed and re-created with a new path, resubscribe or use
`monitor.SubscribeWithFilter` with your own predicate.

For path-filtered subscriptions use `monitor.NewSubscriptionSet(c)`.

## Connection settings

Settings are kept as the raw nested D-Bus map so that no NetworkManager
feature is out of reach:

```go
type Settings map[string]map[string]dbus.Variant
```

The `Prop*` helpers build individual properties and the `New*Connection`
helpers build complete profiles (both remain re-exported from the root
package):

```go
s := nmcli.NewWiFiConnection("Office", "MySSID", "password",
	nmcli.WithInterface("wlan0"),
	nmcli.WithIPv4DHCP(),
)
conn, err := connection.Add(ctx, c, s)
```

## Connection operations

Profiles can be addressed the same way as in `nmcli`:

```go
selector, err := connection.ParseConnectionSelector("uuid:2f6f...") // id:, uuid:, path:, apath:
profile, err := connection.Show(ctx, c, selector)
views, err := connection.List(ctx, c, true, connection.SortByID) // show --active
ordered, err := connection.ListOrder(ctx, c, false, []connection.ConnectionOrder{
	{Field: connection.SortByActive},
	{Field: connection.SortByID, Reverse: true},
}) // show --order -name
```

`List`/`ListOrder` return fully populated `ConnectionView` rows — profile
handle plus settings plus active connections — mirroring the `nmcli connection
show` table. `connection.Connections(ctx, c)` returns lightweight profile
handles instead, whose methods make live D-Bus calls; `connection.Show`
resolves one profile by selector. The `Client` layer exposes the same split as
`Client.ConnectionViews` versus `Client.Connections`/`Client.ConnectionByID`.

The full connection lifecycle is available:

```go
// create (including AddConnection2 flags) and clone
created, err := connection.Add2(ctx, c, s, connection.AddConnectionToDisk, nil)
clone, err := connection.Clone(ctx, c, connection.ByID("Home"), "Home-copy", false)

// show details
view, err := profile.Profile(ctx) // settings + Filename/Flags/Unsaved/VersionId
uuid, err := profile.UUID(ctx)

// modify, including "+"/"-" style list operations
err = connection.Modify(ctx, c, connection.ByID("Home"),
	nmcli.SettingChange{Section: "ipv4", Property: "dns-data", Op: nmcli.SettingAppend, Value: "1.1.1.1"},
	nmcli.SettingChange{Section: "ipv4", Property: "gateway", Op: nmcli.SettingRemove},
)

// atomic edit with Update2 and an optional version check
version, _ := profile.VersionID(ctx)
err = connection.Edit(ctx, c, connection.ByID("Home"), connection.Update2ToDisk, version,
	nmcli.SettingChange{Section: "connection", Property: "autoconnect", Value: false})

// remove a whole setting section: connection modify ID remove <setting>
err = connection.RemoveSetting(ctx, c, connection.ByID("Home"), "ipv6")

// activate/deactivate; down accepts multiple IDs, apath: selects one active connection
active, err := connection.Up(ctx, c, connection.ByID("Home"), connection.ActivationOptions{Timeout: 30 * time.Second})
// Without an ID, NetworkManager picks the best profile for the interface:
// active, err = connection.Up(ctx, c, connection.ConnectionSelector{}, connection.ActivationOptions{Interface: "eth0"})
err = connection.Down(ctx, c, 10*time.Second,
	connection.ByActivePath(active.Path),
	connection.ByID("Guest"),
)

// migrate to another settings plugin; empty plugin means keyfile
err = connection.Migrate(ctx, c, "", connection.ByID("Home"))

// secrets, import/export, reload and monitor
secrets, err := profile.AllSecrets(ctx)
err = profile.ClearSecrets(ctx)
err = connection.Export(ctx, profile, file)
imported, err := connection.Import(ctx, c, file, false)
status, failures, err := connection.Load(ctx, c, "/etc/NetworkManager/system-connections/Home.nmconnection")
events, errs, err := connection.MonitorConnections(ctx, c, connection.ByID("Home"))
```

`Export`/`Import` use a lossless JSON representation that preserves each
D-Bus signature. That is the D-Bus equivalent of nmcli's keyfile
import/export; the CLI's text format is intentionally not parsed.
