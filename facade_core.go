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

// This file re-exports functions from core: Conn constructors, settings
// helpers, connection-profile builders, setting options and property helpers.
// Type, constant and error aliases live in aliases.go; connection re-exports
// live in facade_connection.go.

import (
	"context"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/core"
)

// New connects to the system bus without waiting for NetworkManager.
func New() (*Conn, error) { return core.New() }

// NewWithContext is New with a context that bounds connection setup.
func NewWithContext(ctx context.Context) (*Conn, error) { return core.NewWithContext(ctx) }

// NewUserConnection connects to the session bus instead of the system bus.
func NewUserConnection(ctx context.Context) (*Conn, error) { return core.NewUserConnection(ctx) }

// NewConnection builds a Conn from a custom bus dialer. Its name mirrors
// core.NewConnection: the result is the D-Bus connection type (*Conn), not a
// Connection profile handle. Most callers should use NewClient instead.
func NewConnection(dialBus func() (*dbus.Conn, error)) (*Conn, error) {
	return core.NewConnection(dialBus)
}

// Shared settings helpers.
func ApplyChanges(settings Settings, changes ...SettingChange) error {
	return core.ApplyChanges(settings, changes...)
}

func ConnectionID(s Settings) (string, bool)   { return core.ConnectionID(s) }
func ConnectionUUID(s Settings) (string, bool) { return core.ConnectionUUID(s) }
func GenerateUUID() string                     { return core.GenerateUUID() }

func NewSetting(name string, props ...Property) Setting { return core.NewSetting(name, props...) }
func NewSettings(settings ...Setting) Settings          { return core.NewSettings(settings...) }

// Connection profile builders.
func NewBridgeConnection(id, ifname string, opts ...SettingOption) Settings {
	return core.NewBridgeConnection(id, ifname, opts...)
}

func NewBridgePortConnection(id, ifname, masterUUID string, opts ...SettingOption) Settings {
	return core.NewBridgePortConnection(id, ifname, masterUUID, opts...)
}

func NewVLANConnection(id, ifname, parent string, vlanID uint32, opts ...SettingOption) Settings {
	return core.NewVLANConnection(id, ifname, parent, vlanID, opts...)
}

func NewBondConnection(id, ifname string, opts ...SettingOption) Settings {
	return core.NewBondConnection(id, ifname, opts...)
}

func NewBondPortConnection(id, ifname, masterUUID string, opts ...SettingOption) Settings {
	return core.NewBondPortConnection(id, ifname, masterUUID, opts...)
}

func NewVXLANConnection(id, ifname, parent, remote string, vni uint32, opts ...SettingOption) Settings {
	return core.NewVXLANConnection(id, ifname, parent, remote, vni, opts...)
}

func NewIPTunnelConnection(id, ifname string, mode IPTunnelMode, remote string, opts ...SettingOption) Settings {
	return core.NewIPTunnelConnection(id, ifname, mode, remote, opts...)
}

func NewOVSBridgeConnection(id, ifname string, opts ...SettingOption) Settings {
	return core.NewOVSBridgeConnection(id, ifname, opts...)
}

func NewOVSPortConnection(id, ifname, masterUUID string, opts ...SettingOption) Settings {
	return core.NewOVSPortConnection(id, ifname, masterUUID, opts...)
}

func NewOVSInterfaceConnection(id, ifname, masterUUID, ifType string, opts ...SettingOption) Settings {
	return core.NewOVSInterfaceConnection(id, ifname, masterUUID, ifType, opts...)
}

func NewWiFiP2PConnection(id, ifname, peer string, opts ...SettingOption) Settings {
	return core.NewWiFiP2PConnection(id, ifname, peer, opts...)
}

func NewEthernetConnection(id, ifname string, opts ...SettingOption) Settings {
	return core.NewEthernetConnection(id, ifname, opts...)
}

func NewHotspot(id, ssid, password, ifname string, opts ...SettingOption) Settings {
	return core.NewHotspot(id, ssid, password, ifname, opts...)
}

func NewVPNConnection(id, serviceType string, opts ...SettingOption) Settings {
	return core.NewVPNConnection(id, serviceType, opts...)
}

func NewWiFiConnection(id, ssid, password string, opts ...SettingOption) Settings {
	return core.NewWiFiConnection(id, ssid, password, opts...)
}

func NewWEPConnection(id, ssid, key string, keyType uint32, opts ...SettingOption) Settings {
	return core.NewWEPConnection(id, ssid, key, keyType, opts...)
}

// Setting options.
func WithAutoconnect(enabled bool) SettingOption            { return core.WithAutoconnect(enabled) }
func WithIPv4DHCP() SettingOption                           { return core.WithIPv4DHCP() }
func WithIPv4DNS(servers ...string) SettingOption           { return core.WithIPv4DNS(servers...) }
func WithIPv4Manual(addresses ...IPv4Address) SettingOption { return core.WithIPv4Manual(addresses...) }
func WithInterface(ifname string) SettingOption             { return core.WithInterface(ifname) }
func WithUUID(uuid string) SettingOption                    { return core.WithUUID(uuid) }
func WithWirelessHidden(hidden bool) SettingOption          { return core.WithWirelessHidden(hidden) }
func WithWirelessBand(band string) SettingOption            { return core.WithWirelessBand(band) }
func WithWirelessChannel(channel uint32) SettingOption      { return core.WithWirelessChannel(channel) }
func WithPrivateUser() SettingOption                        { return core.WithPrivateUser() }

// Property helpers.
func PropBridgeMACAddress(mac string) Property        { return core.PropBridgeMACAddress(mac) }
func PropBridgePortPathCost(cost uint32) Property     { return core.PropBridgePortPathCost(cost) }
func PropBridgePortPriority(priority uint32) Property { return core.PropBridgePortPriority(priority) }
func PropBridgeSTP(enabled bool) Property             { return core.PropBridgeSTP(enabled) }
func PropBondOptions(options ...string) Property      { return core.PropBondOptions(options...) }
func PropVLANID(id uint32) Property                   { return core.PropVLANID(id) }
func PropVLANParent(parent string) Property           { return core.PropVLANParent(parent) }
func PropVXLANID(id uint32) Property                  { return core.PropVXLANID(id) }
func PropVXLANRemote(remote string) Property          { return core.PropVXLANRemote(remote) }
func PropVXLANLocal(local string) Property            { return core.PropVXLANLocal(local) }
func PropVXLANParent(parent string) Property          { return core.PropVXLANParent(parent) }
func PropVXLANDestinationPort(port uint32) Property   { return core.PropVXLANDestinationPort(port) }
func PropVXLANLearning(enabled bool) Property         { return core.PropVXLANLearning(enabled) }
func PropVXLANAgeing(ageing uint32) Property          { return core.PropVXLANAgeing(ageing) }
func PropIPTunnelMode(mode uint32) Property           { return core.PropIPTunnelMode(mode) }
func PropIPTunnelRemote(remote string) Property       { return core.PropIPTunnelRemote(remote) }
func PropIPTunnelLocal(local string) Property         { return core.PropIPTunnelLocal(local) }
func PropIPTunnelParent(parent string) Property       { return core.PropIPTunnelParent(parent) }
func PropIPTunnelTTL(ttl uint32) Property             { return core.PropIPTunnelTTL(ttl) }
func PropIPTunnelMTU(mtu uint32) Property             { return core.PropIPTunnelMTU(mtu) }
func PropIPTunnelInputKey(key string) Property        { return core.PropIPTunnelInputKey(key) }
func PropIPTunnelOutputKey(key string) Property       { return core.PropIPTunnelOutputKey(key) }
func PropIPTunnelPathMTUDiscovery(enabled bool) Property {
	return core.PropIPTunnelPathMTUDiscovery(enabled)
}
func PropOVSBridgeSTP(enabled bool) Property  { return core.PropOVSBridgeSTP(enabled) }
func PropOVSBridgeRSTP(enabled bool) Property { return core.PropOVSBridgeRSTP(enabled) }
func PropOVSBridgeMcastSnooping(enabled bool) Property {
	return core.PropOVSBridgeMcastSnooping(enabled)
}
func PropOVSBridgeFailMode(mode string) Property { return core.PropOVSBridgeFailMode(mode) }
func PropOVSBridgeDatapathType(datapath string) Property {
	return core.PropOVSBridgeDatapathType(datapath)
}
func PropOVSPortVLANMode(mode string) Property       { return core.PropOVSPortVLANMode(mode) }
func PropOVSPortTag(tag uint32) Property             { return core.PropOVSPortTag(tag) }
func PropOVSPortLACP(mode string) Property           { return core.PropOVSPortLACP(mode) }
func PropOVSPortBondMode(mode string) Property       { return core.PropOVSPortBondMode(mode) }
func PropOVSPortBondUpdelay(delay uint32) Property   { return core.PropOVSPortBondUpdelay(delay) }
func PropOVSPortBondDowndelay(delay uint32) Property { return core.PropOVSPortBondDowndelay(delay) }
func PropOVSInterfaceType(typ string) Property       { return core.PropOVSInterfaceType(typ) }
func PropOVSInterfaceOFPortRequest(port uint32) Property {
	return core.PropOVSInterfaceOFPortRequest(port)
}

func PropWiFiP2PPeer(peer string) Property            { return core.PropWiFiP2PPeer(peer) }
func PropWiFiP2PWPSMethod(method uint32) Property     { return core.PropWiFiP2PWPSMethod(method) }
func PropWiFiP2PWFDIEs(ies []byte) Property           { return core.PropWiFiP2PWFDIEs(ies) }
func PropConnectionAutoconnect(enabled bool) Property { return core.PropConnectionAutoconnect(enabled) }
func PropConnectionID(id string) Property             { return core.PropConnectionID(id) }
func PropConnectionInterface(ifname string) Property  { return core.PropConnectionInterface(ifname) }
func PropConnectionType(typ string) Property          { return core.PropConnectionType(typ) }
func PropConnectionUUID(uuid string) Property         { return core.PropConnectionUUID(uuid) }
func PropIPSearchDomains(domains ...string) Property  { return core.PropIPSearchDomains(domains...) }
func PropIPv4AddressData(addresses ...IPv4Address) Property {
	return core.PropIPv4AddressData(addresses...)
}
func PropIPv4DNS(servers ...string) Property       { return core.PropIPv4DNS(servers...) }
func PropIPv4Gateway(gateway string) Property      { return core.PropIPv4Gateway(gateway) }
func PropIPv4Method(method string) Property        { return core.PropIPv4Method(method) }
func PropIPv4RouteData(routes ...IPRoute) Property { return core.PropIPv4RouteData(routes...) }
func PropIPv6AddressData(addresses ...IPv4Address) Property {
	return core.PropIPv6AddressData(addresses...)
}
func PropIPv6DNS(servers ...string) Property         { return core.PropIPv6DNS(servers...) }
func PropIPv6Gateway(gateway string) Property        { return core.PropIPv6Gateway(gateway) }
func PropIPv6Method(method string) Property          { return core.PropIPv6Method(method) }
func PropIPv6RouteData(routes ...IPRoute) Property   { return core.PropIPv6RouteData(routes...) }
func PropKeyManagement(mgmt string) Property         { return core.PropKeyManagement(mgmt) }
func PropMasterUUID(uuid string) Property            { return core.PropMasterUUID(uuid) }
func PropPSK(psk string) Property                    { return core.PropPSK(psk) }
func PropSlaveType(slaveType string) Property        { return core.PropSlaveType(slaveType) }
func PropVPNServiceType(serviceType string) Property { return core.PropVPNServiceType(serviceType) }
func PropWirelessBand(band string) Property          { return core.PropWirelessBand(band) }
func PropWirelessChannel(channel uint32) Property    { return core.PropWirelessChannel(channel) }
func PropWirelessHidden(hidden bool) Property        { return core.PropWirelessHidden(hidden) }
func PropWirelessMode(mode string) Property          { return core.PropWirelessMode(mode) }
func PropWirelessSSID(ssid string) Property          { return core.PropWirelessSSID(ssid) }
func PropWirelessSecurity(name string) Property      { return core.PropWirelessSecurity(name) }
func PropWEPKey(key string) Property                 { return core.PropWEPKey(key) }
func PropWEPKeyType(keyType uint32) Property         { return core.PropWEPKeyType(keyType) }
func PropAuthAlg(alg string) Property                { return core.PropAuthAlg(alg) }
