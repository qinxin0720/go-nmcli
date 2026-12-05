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

// Package nmfake is an in-memory NetworkManager D-Bus stand-in for unit tests.
//
// It implements just enough of the org.freedesktop.NetworkManager method and
// property surface to exercise the connection and device command packages
// without a system bus. The fake backs a *core.Conn via core.NewWithResolver:
// every ObjectAt call resolves to a fake object that dispatches by method name
// and object path. Signal subscriptions are no-ops, so code that also polls
// (connection.WaitForActivation, ActiveConnection.WaitForState) works; code
// that relies solely on signals does not.
//
// The fake is intentionally minimal and grows as tests require new behaviour.
package nmfake

import (
	"context"
	"sort"
	"sync"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/core"
)

const (
	managerPath  = dbus.ObjectPath(core.ManagerPath)
	settingsPath = dbus.ObjectPath(core.SettingsPath)

	stateActivated = uint32(2)
)

// Bus is the in-memory NetworkManager state. Construct one with NewBus and
// obtain a *core.Conn with Bus.Conn.
type Bus struct {
	mu sync.Mutex

	conns     map[dbus.ObjectPath]map[string]map[string]dbus.Variant
	connOrder []dbus.ObjectPath

	actives map[dbus.ObjectPath]*activeRec

	devices map[string]dbus.ObjectPath // interface name -> device path
	devInfo map[dbus.ObjectPath]deviceInfo

	ip4 map[dbus.ObjectPath]*ip4Config

	secrets map[dbus.ObjectPath]map[string]map[string]dbus.Variant

	nextConn   int
	nextActive int
	nextDevice int
	nextIP4    int
}

type activeRec struct {
	profile dbus.ObjectPath
	state   uint32
	devices []dbus.ObjectPath
	ip4     dbus.ObjectPath
}

type deviceInfo struct {
	iface string
	typ   uint32
}

// IPAddress is one address of a fake IP configuration.
type IPAddress struct {
	Address string
	Prefix  uint32
}

type ip4Config struct {
	addresses []map[string]dbus.Variant
}

const ip4ConfigInterface = "org.freedesktop.NetworkManager.IP4Config"

// NewBus returns an empty fake bus.
func NewBus() *Bus {
	return &Bus{
		conns:   map[dbus.ObjectPath]map[string]map[string]dbus.Variant{},
		actives: map[dbus.ObjectPath]*activeRec{},
		devices: map[string]dbus.ObjectPath{},
		devInfo: map[dbus.ObjectPath]deviceInfo{},
		ip4:     map[dbus.ObjectPath]*ip4Config{},
		secrets: map[dbus.ObjectPath]map[string]map[string]dbus.Variant{},
	}
}

// Conn returns a *core.Conn whose method calls dispatch against the fake. The
// Conn has no signal transport; use the polling-based wait helpers.
func (b *Bus) Conn() *core.Conn {
	obj := func(path dbus.ObjectPath) dbus.BusObject { return &object{bus: b, path: path} }
	return core.NewWithResolver(obj(managerPath), obj(settingsPath), obj)
}

// AddDevice registers a realised device with interface name iface and type
// dtype, returning its path. It lets tests seed GetDeviceByIpIface lookups.
func (b *Bus) AddDevice(iface string, dtype uint32) dbus.ObjectPath {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.addDeviceLocked(iface, dtype)
}

// SetSecrets stores the secrets returned by GetSecrets for a profile. Keys and
// sections mirror NetworkManager's secret maps (for example
// "802-11-wireless-security" -> {"psk": ...}).
func (b *Bus) SetSecrets(profile dbus.ObjectPath, secrets map[string]map[string]dbus.Variant) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.secrets[profile] = copySettings(secrets)
}

// SetActiveIP4Config attaches a minimal IPv4 configuration to an active
// connection. The fake exposes it through the Ip4Config property and a
// synthetic IP4Config object whose GetAll returns AddressData. It panics when
// active does not name a known active connection, so misuse fails loudly in
// tests.
func (b *Bus) SetActiveIP4Config(active dbus.ObjectPath, addresses ...IPAddress) {
	b.mu.Lock()
	defer b.mu.Unlock()
	rec, ok := b.actives[active]
	if !ok {
		panic("nmfake: SetActiveIP4Config on unknown active connection " + string(active))
	}
	b.nextIP4++
	path := dbus.ObjectPath("/org/freedesktop/NetworkManager/IP4Config/" + itoa(b.nextIP4))
	entries := make([]map[string]dbus.Variant, 0, len(addresses))
	for _, a := range addresses {
		entries = append(entries, map[string]dbus.Variant{
			"address": dbus.MakeVariant(a.Address),
			"prefix":  dbus.MakeVariant(a.Prefix),
		})
	}
	b.ip4[path] = &ip4Config{addresses: entries}
	rec.ip4 = path
}

// --- BusObject implementation -----------------------------------------------

type object struct {
	bus  *Bus
	path dbus.ObjectPath
}

func (o *object) Path() dbus.ObjectPath { return o.path }
func (o *object) Destination() string   { return core.Dest }

func (o *object) Call(method string, flags dbus.Flags, args ...any) *dbus.Call {
	return o.CallWithContext(context.Background(), method, flags, args...)
}

func (o *object) CallWithContext(_ context.Context, method string, _ dbus.Flags, args ...any) *dbus.Call {
	return o.bus.dispatch(o.path, method, args)
}

func (o *object) Go(method string, flags dbus.Flags, ch chan *dbus.Call, args ...any) *dbus.Call {
	return o.CallWithContext(context.Background(), method, flags, args...)
}

func (o *object) GoWithContext(ctx context.Context, method string, flags dbus.Flags, ch chan *dbus.Call, args ...any) *dbus.Call {
	return o.CallWithContext(ctx, method, flags, args...)
}

func (o *object) AddMatchSignal(_, _ string, _ ...dbus.MatchOption) *dbus.Call {
	return &dbus.Call{}
}
func (o *object) RemoveMatchSignal(_, _ string, _ ...dbus.MatchOption) *dbus.Call {
	return &dbus.Call{}
}
func (o *object) GetProperty(_ string) (dbus.Variant, error) { return dbus.Variant{}, nil }
func (o *object) StoreProperty(_ string, _ any) error        { return nil }
func (o *object) SetProperty(_ string, _ any) error          { return nil }

// --- dispatch -----------------------------------------------------------------

func (b *Bus) dispatch(path dbus.ObjectPath, method string, args []any) *dbus.Call {
	switch method {
	case core.SettingsInterface + ".AddConnection":
		return &dbus.Call{Body: []any{b.addConnection(asSettings(args[0]))}}
	case core.SettingsInterface + ".AddConnection2":
		// AddConnection2(settings, flags, args) -> path
		return &dbus.Call{Body: []any{b.addConnection(asSettings(args[0]))}}
	case core.SettingsInterface + ".ListConnections":
		return &dbus.Call{Body: []any{b.listConnections()}}
	case core.SettingsInterface + ".GetConnectionByUuid":
		uuid, _ := args[0].(string)
		if p, ok := b.findByUUID(uuid); ok {
			return &dbus.Call{Body: []any{p}}
		}
		return errCall("org.freedesktop.NetworkManager.UnknownConnection", "no connection with uuid "+uuid)

	case core.SettingsConnectionInterface + ".GetSettings":
		if s, ok := b.getSettings(path); ok {
			return &dbus.Call{Body: []any{s}}
		}
		return errCall("org.freedesktop.DBus.Error.UnknownObject", "no such connection "+string(path))
	case core.SettingsConnectionInterface + ".GetSecrets":
		b.mu.Lock()
		secrets := copySettings(b.secrets[path])
		b.mu.Unlock()
		if secrets == nil {
			secrets = map[string]map[string]dbus.Variant{}
		}
		return &dbus.Call{Body: []any{secrets}}
	case core.SettingsConnectionInterface + ".Update":
		b.updateConnection(path, asSettings(args[0]))
		return &dbus.Call{}
	case core.SettingsConnectionInterface + ".Update2":
		// Update2(settings, flags, args) -> a{sv}
		b.updateConnection(path, asSettings(args[0]))
		return &dbus.Call{Body: []any{map[string]dbus.Variant{}}}
	case core.SettingsConnectionInterface + ".UpdateUnsaved":
		b.updateConnection(path, asSettings(args[0]))
		return &dbus.Call{}
	case core.SettingsConnectionInterface + ".Delete":
		b.deleteConnection(path)
		return &dbus.Call{}
	case core.SettingsConnectionInterface + ".Save":
		return &dbus.Call{}

	case core.ManagerInterface + ".ActivateConnection":
		connPath, _ := args[0].(dbus.ObjectPath)
		return &dbus.Call{Body: []any{b.activate(connPath)}}
	case core.ManagerInterface + ".AddAndActivateConnection":
		connPath := b.addConnection(asSettings(args[0]))
		return &dbus.Call{Body: []any{connPath, b.activate(connPath)}}
	case core.ManagerInterface + ".DeactivateConnection":
		activePath, _ := args[0].(dbus.ObjectPath)
		b.deactivate(activePath)
		return &dbus.Call{}
	case core.ManagerInterface + ".GetDeviceByIpIface":
		iface, _ := args[0].(string)
		b.mu.Lock()
		defer b.mu.Unlock()
		if p, ok := b.devices[iface]; ok {
			return &dbus.Call{Body: []any{p}}
		}
		return errCall("org.freedesktop.NetworkManager.UnknownDevice", "no device "+iface)
	case core.ManagerInterface + ".GetDevices":
		return &dbus.Call{Body: []any{b.allDevices()}}
	case core.ManagerInterface + ".GetAllDevices":
		return &dbus.Call{Body: []any{b.allDevices()}}

	case core.DeviceInterface + ".Delete":
		b.deleteDevice(path)
		return &dbus.Call{}

	case core.PropertiesInterface + ".Get":
		iface, _ := args[0].(string)
		prop, _ := args[1].(string)
		v, err := b.getProperty(path, iface, prop)
		if err != nil {
			return errCall("org.freedesktop.DBus.Error.UnknownProperty", err.Error())
		}
		return &dbus.Call{Body: []any{dbus.MakeVariant(v)}}
	case core.PropertiesInterface + ".GetAll":
		iface, _ := args[0].(string)
		return &dbus.Call{Body: []any{b.getAll(path, iface)}}

	default:
		return errCall("org.freedesktop.DBus.Error.UnknownMethod", "nmfake: unsupported method "+method)
	}
}

func errCall(name, msg string) *dbus.Call {
	return &dbus.Call{Err: dbus.Error{Name: name, Body: []any{msg}}}
}

func asSettings(v any) map[string]map[string]dbus.Variant {
	s, _ := v.(map[string]map[string]dbus.Variant)
	return s
}

// --- state mutations ----------------------------------------------------------

func (b *Bus) addConnection(settings map[string]map[string]dbus.Variant) dbus.ObjectPath {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.nextConn++
	path := dbus.ObjectPath("/org/freedesktop/NetworkManager/Settings/" + itoa(b.nextConn))
	// Deep-copy so caller mutations after Add do not affect stored state.
	b.conns[path] = copySettings(settings)
	b.connOrder = append(b.connOrder, path)
	return path
}

func (b *Bus) listConnections() []dbus.ObjectPath {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]dbus.ObjectPath, len(b.connOrder))
	copy(out, b.connOrder)
	return out
}

func (b *Bus) findByUUID(uuid string) (dbus.ObjectPath, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for path, s := range b.conns {
		if current := strProp(s, "connection", "uuid"); current == uuid {
			return path, true
		}
	}
	return "", false
}

func (b *Bus) getSettings(path dbus.ObjectPath) (map[string]map[string]dbus.Variant, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	s, ok := b.conns[path]
	if !ok {
		return nil, false
	}
	return copySettings(s), true
}

func (b *Bus) updateConnection(path dbus.ObjectPath, settings map[string]map[string]dbus.Variant) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, ok := b.conns[path]; ok {
		b.conns[path] = copySettings(settings)
	}
}

func (b *Bus) deleteConnection(path dbus.ObjectPath) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.conns, path)
	for i, p := range b.connOrder {
		if p == path {
			b.connOrder = append(b.connOrder[:i], b.connOrder[i+1:]...)
			break
		}
	}
}

func (b *Bus) activate(connPath dbus.ObjectPath) dbus.ObjectPath {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.nextActive++
	activePath := dbus.ObjectPath("/org/freedesktop/NetworkManager/ActiveConnection/" + itoa(b.nextActive))
	settings := b.conns[connPath]
	ifname := strProp(settings, "connection", "interface-name")
	var devices []dbus.ObjectPath
	if ifname != "" {
		if dev, ok := b.devices[ifname]; ok {
			devices = []dbus.ObjectPath{dev}
		} else {
			dev := b.addDeviceLocked(ifname, deviceTypeFor(strProp(settings, "connection", "type")))
			devices = []dbus.ObjectPath{dev}
		}
	}
	b.actives[activePath] = &activeRec{profile: connPath, state: stateActivated, devices: devices}
	return activePath
}

func (b *Bus) deactivate(activePath dbus.ObjectPath) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.actives, activePath)
}

func (b *Bus) addDeviceLocked(ifname string, dtype uint32) dbus.ObjectPath {
	if existing, ok := b.devices[ifname]; ok {
		return existing
	}
	b.nextDevice++
	path := dbus.ObjectPath("/org/freedesktop/NetworkManager/Devices/" + itoa(b.nextDevice))
	b.devices[ifname] = path
	b.devInfo[path] = deviceInfo{iface: ifname, typ: dtype}
	return path
}

func (b *Bus) allDevices() []dbus.ObjectPath {
	b.mu.Lock()
	defer b.mu.Unlock()
	paths := make([]dbus.ObjectPath, 0, len(b.devInfo))
	for p := range b.devInfo {
		paths = append(paths, p)
	}
	sortPaths(paths)
	return paths
}

func (b *Bus) deleteDevice(path dbus.ObjectPath) {
	b.mu.Lock()
	defer b.mu.Unlock()
	info, ok := b.devInfo[path]
	if !ok {
		return
	}
	delete(b.devInfo, path)
	delete(b.devices, info.iface)
}

// --- property reads -----------------------------------------------------------

func (b *Bus) getProperty(path dbus.ObjectPath, iface, prop string) (any, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	switch iface {
	case core.ManagerInterface:
		switch prop {
		case "ActiveConnections":
			paths := make([]dbus.ObjectPath, 0, len(b.actives))
			// Stable order by active path string.
			for p := range b.actives {
				paths = append(paths, p)
			}
			sortPaths(paths)
			return paths, nil
		}
	case core.ActiveInterface:
		rec, ok := b.actives[path]
		if !ok {
			return nil, errString("no active connection " + string(path))
		}
		switch prop {
		case "State":
			return rec.state, nil
		case "Connection":
			return rec.profile, nil
		case "Devices":
			out := make([]dbus.ObjectPath, len(rec.devices))
			copy(out, rec.devices)
			return out, nil
		case "Ip4Config":
			if rec.ip4 == "" {
				return core.NoObject, nil
			}
			return rec.ip4, nil
		case "Ip6Config":
			return core.NoObject, nil
		case "Id":
			return strProp(b.conns[rec.profile], "connection", "id"), nil
		case "Uuid":
			return strProp(b.conns[rec.profile], "connection", "uuid"), nil
		}
	case core.WirelessInterface:
		if _, ok := b.devInfo[path]; !ok {
			return nil, errString("no device " + string(path))
		}
		switch prop {
		case "ActiveAccessPoint":
			return core.NoObject, nil
		case "LastScan":
			return int64(-1), nil
		}
	case core.DeviceInterface:
		info, ok := b.devInfo[path]
		if !ok {
			return nil, errString("no device " + string(path))
		}
		switch prop {
		case "Interface":
			return info.iface, nil
		case "DeviceType":
			return info.typ, nil
		case "ActiveConnection":
			for activePath, rec := range b.actives {
				for _, dev := range rec.devices {
					if dev == path {
						return activePath, nil
					}
				}
			}
			return core.NoObject, nil
		case "Ports":
			// Approximate NM's Ports property: the devices of active
			// connections whose profile is enslaved to the profile active on
			// this device.
			masterUUID := ""
			for _, rec := range b.actives {
				for _, dev := range rec.devices {
					if dev == path {
						masterUUID = strProp(b.conns[rec.profile], "connection", "uuid")
					}
				}
			}
			ports := []dbus.ObjectPath{}
			if masterUUID != "" {
				for _, rec := range b.actives {
					if strProp(b.conns[rec.profile], "connection", "master") == masterUUID {
						ports = append(ports, rec.devices...)
					}
				}
			}
			sortPaths(ports)
			return ports, nil
		case "AvailableConnections":
			// Profiles whose interface-name matches the device.
			out := []dbus.ObjectPath{}
			for p, s := range b.conns {
				if strProp(s, "connection", "interface-name") == info.iface {
					out = append(out, p)
				}
			}
			sortPaths(out)
			return out, nil
		}
	}
	return nil, errString("nmfake: unknown property " + iface + "." + prop)
}

func (b *Bus) getAll(path dbus.ObjectPath, iface string) map[string]dbus.Variant {
	b.mu.Lock()
	defer b.mu.Unlock()
	if iface == ip4ConfigInterface {
		cfg, ok := b.ip4[path]
		if !ok {
			return map[string]dbus.Variant{}
		}
		return map[string]dbus.Variant{"AddressData": dbus.MakeVariant(cfg.addresses)}
	}
	// Minimal GetAll for everything else: object property reads used by the
	// tests go through GetProperty, so an empty map is a safe default.
	return map[string]dbus.Variant{}
}

// --- helpers ------------------------------------------------------------------

func sortPaths(paths []dbus.ObjectPath) {
	sort.Slice(paths, func(i, j int) bool { return paths[i] < paths[j] })
}

func strProp(s map[string]map[string]dbus.Variant, section, key string) string {
	if s == nil {
		return ""
	}
	if sec, ok := s[section]; ok {
		if v, ok := sec[key]; ok {
			if str, ok := v.Value().(string); ok {
				return str
			}
		}
	}
	return ""
}

func copySettings(s map[string]map[string]dbus.Variant) map[string]map[string]dbus.Variant {
	if s == nil {
		return nil
	}
	out := make(map[string]map[string]dbus.Variant, len(s))
	for section, props := range s {
		p := make(map[string]dbus.Variant, len(props))
		for k, v := range props {
			p[k] = v
		}
		out[section] = p
	}
	return out
}

func deviceTypeFor(connType string) uint32 {
	switch connType {
	case "bridge":
		return 13 // DeviceTypeBridge
	case "bond":
		return 10 // DeviceTypeBond
	case "vlan":
		return 11 // DeviceTypeVLAN
	case "vxlan":
		return 19 // DeviceTypeVXLAN
	default:
		return 1 // DeviceTypeEthernet
	}
}

type errString string

func (e errString) Error() string { return string(e) }

// itoa avoids importing strconv to keep the fake dependency surface tiny.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [16]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
