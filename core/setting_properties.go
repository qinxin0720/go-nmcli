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

package core

import (
	"github.com/godbus/dbus/v5"
)

// --- Low-level property helpers, in the spirit of go-systemd's Prop* ---

// PropConnectionID sets connection.id.
func PropConnectionID(id string) Property {
	return Property{Name: "id", Value: dbus.MakeVariant(id)}
}

// PropConnectionUUID sets connection.uuid.
func PropConnectionUUID(uuid string) Property {
	return Property{Name: "uuid", Value: dbus.MakeVariant(uuid)}
}

// PropConnectionType sets connection.type.
func PropConnectionType(typ string) Property {
	return Property{Name: "type", Value: dbus.MakeVariant(typ)}
}

// PropConnectionInterface sets connection.interface-name.
func PropConnectionInterface(ifname string) Property {
	return Property{Name: "interface-name", Value: dbus.MakeVariant(ifname)}
}

// PropConnectionAutoconnect sets connection.autoconnect.
func PropConnectionAutoconnect(enabled bool) Property {
	return Property{Name: "autoconnect", Value: dbus.MakeVariant(enabled)}
}

// PropWirelessSSID sets 802-11-wireless.ssid.  D-Bus type is "ay".
func PropWirelessSSID(ssid string) Property {
	return Property{Name: "ssid", Value: dbus.MakeVariant([]byte(ssid))}
}

// PropWirelessHidden sets 802-11-wireless.hidden.
func PropWirelessHidden(hidden bool) Property {
	return Property{Name: "hidden", Value: dbus.MakeVariant(hidden)}
}

// PropWirelessMode sets 802-11-wireless.mode ("infra", "ap", ...).
func PropWirelessMode(mode string) Property {
	return Property{Name: "mode", Value: dbus.MakeVariant(mode)}
}

// PropWirelessBand sets 802-11-wireless.band ("a", "bg", ...).
func PropWirelessBand(band string) Property {
	return Property{Name: "band", Value: dbus.MakeVariant(band)}
}

// PropWirelessChannel sets 802-11-wireless.channel.
func PropWirelessChannel(channel uint32) Property {
	return Property{Name: "channel", Value: dbus.MakeVariant(channel)}
}

// PropWirelessSecurity sets 802-11-wireless.security.
func PropWirelessSecurity(name string) Property {
	return Property{Name: "security", Value: dbus.MakeVariant(name)}
}

// PropKeyManagement sets 802-11-wireless-security.key-mgmt.
func PropKeyManagement(mgmt string) Property {
	return Property{Name: "key-mgmt", Value: dbus.MakeVariant(mgmt)}
}

// PropPSK sets 802-11-wireless-security.psk.
func PropPSK(psk string) Property {
	return Property{Name: "psk", Value: dbus.MakeVariant(psk)}
}

// PropWEPKey sets 802-11-wireless-security.wep-key0.
func PropWEPKey(key string) Property {
	return Property{Name: "wep-key0", Value: dbus.MakeVariant(key)}
}

// PropWEPKeyType sets how wep-key0 is interpreted: 1 for a raw key, 2 for a
// passphrase.
func PropWEPKeyType(keyType uint32) Property {
	return Property{Name: "wep-key-type", Value: dbus.MakeVariant(keyType)}
}

// PropAuthAlg sets 802-11-wireless-security.auth-alg ("open" or "shared").
func PropAuthAlg(alg string) Property {
	return Property{Name: "auth-alg", Value: dbus.MakeVariant(alg)}
}

// PropIPv4Method sets ipv4.method.
func PropIPv4Method(method string) Property {
	return Property{Name: "method", Value: dbus.MakeVariant(method)}
}

// PropIPv6Method sets ipv6.method.
func PropIPv6Method(method string) Property {
	return Property{Name: "method", Value: dbus.MakeVariant(method)}
}

// IPv4Address is a convenience form of NM's address-data dictionary.
type IPv4Address struct {
	Address string
	Prefix  uint32
	Gateway string
}

// PropIPv4AddressData sets ipv4.address-data (D-Bus type "aa{sv}"). Each
// entry contains "address" and "prefix"; the gateway is a separate ipv4
// setting and should be written with PropIPv4Gateway.
func PropIPv4AddressData(addresses ...IPv4Address) Property {
	entries := make([]map[string]dbus.Variant, 0, len(addresses))
	for _, a := range addresses {
		entries = append(entries, map[string]dbus.Variant{
			"address": dbus.MakeVariant(a.Address),
			"prefix":  dbus.MakeVariant(a.Prefix),
		})
	}
	return Property{Name: "address-data", Value: dbus.MakeVariant(entries)}
}

// PropIPv4Gateway sets ipv4.gateway.
func PropIPv4Gateway(gateway string) Property {
	return Property{Name: "gateway", Value: dbus.MakeVariant(gateway)}
}

// PropIPv4DNS sets ipv4.dns-data (D-Bus type "as"), the modern replacement
// for the deprecated ipv4.dns.
func PropIPv4DNS(servers ...string) Property {
	return Property{Name: "dns-data", Value: dbus.MakeVariant(servers)}
}

// PropVPNServiceType sets vpn.service-type.
func PropVPNServiceType(serviceType string) Property {
	return Property{Name: "service-type", Value: dbus.MakeVariant(serviceType)}
}

// PropBridgeSTP sets bridge.stp.
func PropBridgeSTP(enabled bool) Property {
	return Property{Name: "stp", Value: dbus.MakeVariant(enabled)}
}

// PropBridgeMACAddress sets bridge.mac-address.
func PropBridgeMACAddress(mac string) Property {
	return Property{Name: "mac-address", Value: dbus.MakeVariant(mac)}
}

// PropMasterUUID sets connection.master to the UUID of the master profile.
func PropMasterUUID(uuid string) Property {
	return Property{Name: "master", Value: dbus.MakeVariant(uuid)}
}

// PropSlaveType sets connection.slave-type, e.g. "bridge".
func PropSlaveType(slaveType string) Property {
	return Property{Name: "slave-type", Value: dbus.MakeVariant(slaveType)}
}

// PropBridgePortPathCost sets bridge-port.path-cost.
func PropBridgePortPathCost(cost uint32) Property {
	return Property{Name: "path-cost", Value: dbus.MakeVariant(cost)}
}

// PropBridgePortPriority sets bridge-port.priority.
func PropBridgePortPriority(priority uint32) Property {
	return Property{Name: "priority", Value: dbus.MakeVariant(priority)}
}

// PropVLANID sets vlan.id.
func PropVLANID(id uint32) Property {
	return Property{Name: "id", Value: dbus.MakeVariant(id)}
}

// PropVLANParent sets vlan.parent. It may be an interface name or a connection
// UUID.
func PropVLANParent(parent string) Property {
	return Property{Name: "parent", Value: dbus.MakeVariant(parent)}
}

// PropBondOptions sets bond.options (for example "mode=active-backup").
func PropBondOptions(options ...string) Property {
	return Property{Name: "options", Value: dbus.MakeVariant(options)}
}

// PropVXLANID sets vxlan.id (the VXLAN network identifier).
func PropVXLANID(id uint32) Property {
	return Property{Name: "id", Value: dbus.MakeVariant(id)}
}

// PropVXLANRemote sets vxlan.remote.
func PropVXLANRemote(remote string) Property {
	return Property{Name: "remote", Value: dbus.MakeVariant(remote)}
}

// PropVXLANLocal sets vxlan.local.
func PropVXLANLocal(local string) Property {
	return Property{Name: "local", Value: dbus.MakeVariant(local)}
}

// PropVXLANParent sets vxlan.parent.
func PropVXLANParent(parent string) Property {
	return Property{Name: "parent", Value: dbus.MakeVariant(parent)}
}

// PropVXLANDestinationPort sets vxlan.destination-port.
func PropVXLANDestinationPort(port uint32) Property {
	return Property{Name: "destination-port", Value: dbus.MakeVariant(port)}
}

// PropVXLANLearning sets vxlan.learning.
func PropVXLANLearning(enabled bool) Property {
	return Property{Name: "learning", Value: dbus.MakeVariant(enabled)}
}

// PropVXLANAgeing sets vxlan.ageing.
func PropVXLANAgeing(ageing uint32) Property {
	return Property{Name: "ageing", Value: dbus.MakeVariant(ageing)}
}

// PropIPTunnelMode sets ip-tunnel.mode.
func PropIPTunnelMode(mode uint32) Property {
	return Property{Name: "mode", Value: dbus.MakeVariant(mode)}
}

// PropIPTunnelRemote sets ip-tunnel.remote.
func PropIPTunnelRemote(remote string) Property {
	return Property{Name: "remote", Value: dbus.MakeVariant(remote)}
}

// PropIPTunnelLocal sets ip-tunnel.local.
func PropIPTunnelLocal(local string) Property {
	return Property{Name: "local", Value: dbus.MakeVariant(local)}
}

// PropIPTunnelParent sets ip-tunnel.parent.
func PropIPTunnelParent(parent string) Property {
	return Property{Name: "parent", Value: dbus.MakeVariant(parent)}
}

// PropIPTunnelTTL sets ip-tunnel.ttl.
func PropIPTunnelTTL(ttl uint32) Property {
	return Property{Name: "ttl", Value: dbus.MakeVariant(ttl)}
}

// PropIPTunnelMTU sets ip-tunnel.mtu.
func PropIPTunnelMTU(mtu uint32) Property {
	return Property{Name: "mtu", Value: dbus.MakeVariant(mtu)}
}

// PropIPTunnelInputKey sets ip-tunnel.input-key.
func PropIPTunnelInputKey(key string) Property {
	return Property{Name: "input-key", Value: dbus.MakeVariant(key)}
}

// PropIPTunnelOutputKey sets ip-tunnel.output-key.
func PropIPTunnelOutputKey(key string) Property {
	return Property{Name: "output-key", Value: dbus.MakeVariant(key)}
}

// PropIPTunnelPathMTUDiscovery sets ip-tunnel.path-mtu-discovery.
func PropIPTunnelPathMTUDiscovery(enabled bool) Property {
	return Property{Name: "path-mtu-discovery", Value: dbus.MakeVariant(enabled)}
}

// PropOVSBridgeSTP sets ovs-bridge.stp-enable.
func PropOVSBridgeSTP(enabled bool) Property {
	return Property{Name: "stp-enable", Value: dbus.MakeVariant(enabled)}
}

// PropOVSBridgeRSTP sets ovs-bridge.rstp-enable.
func PropOVSBridgeRSTP(enabled bool) Property {
	return Property{Name: "rstp-enable", Value: dbus.MakeVariant(enabled)}
}

// PropOVSBridgeMcastSnooping sets ovs-bridge.mcast-snooping-enable.
func PropOVSBridgeMcastSnooping(enabled bool) Property {
	return Property{Name: "mcast-snooping-enable", Value: dbus.MakeVariant(enabled)}
}

// PropOVSBridgeFailMode sets ovs-bridge.fail-mode.
func PropOVSBridgeFailMode(mode string) Property {
	return Property{Name: "fail-mode", Value: dbus.MakeVariant(mode)}
}

// PropOVSBridgeDatapathType sets ovs-bridge.datapath-type.
func PropOVSBridgeDatapathType(datapath string) Property {
	return Property{Name: "datapath-type", Value: dbus.MakeVariant(datapath)}
}

// PropOVSPortVLANMode sets ovs-port.vlan-mode.
func PropOVSPortVLANMode(mode string) Property {
	return Property{Name: "vlan-mode", Value: dbus.MakeVariant(mode)}
}

// PropOVSPortTag sets ovs-port.tag.
func PropOVSPortTag(tag uint32) Property {
	return Property{Name: "tag", Value: dbus.MakeVariant(tag)}
}

// PropOVSPortLACP sets ovs-port.lacp.
func PropOVSPortLACP(mode string) Property {
	return Property{Name: "lacp", Value: dbus.MakeVariant(mode)}
}

// PropOVSPortBondMode sets ovs-port.bond-mode.
func PropOVSPortBondMode(mode string) Property {
	return Property{Name: "bond-mode", Value: dbus.MakeVariant(mode)}
}

// PropOVSPortBondUpdelay sets ovs-port.bond-updelay.
func PropOVSPortBondUpdelay(delay uint32) Property {
	return Property{Name: "bond-updelay", Value: dbus.MakeVariant(delay)}
}

// PropOVSPortBondDowndelay sets ovs-port.bond-downdelay.
func PropOVSPortBondDowndelay(delay uint32) Property {
	return Property{Name: "bond-downdelay", Value: dbus.MakeVariant(delay)}
}

// PropOVSInterfaceType sets ovs-interface.type.
func PropOVSInterfaceType(typ string) Property {
	return Property{Name: "type", Value: dbus.MakeVariant(typ)}
}

// PropOVSInterfaceOFPortRequest sets ovs-interface.ofport-request.
func PropOVSInterfaceOFPortRequest(port uint32) Property {
	return Property{Name: "ofport-request", Value: dbus.MakeVariant(port)}
}

// PropWiFiP2PPeer sets wifi-p2p.peer.
func PropWiFiP2PPeer(peer string) Property {
	return Property{Name: "peer", Value: dbus.MakeVariant(peer)}
}

// PropWiFiP2PWPSMethod sets wifi-p2p.wps-method.
func PropWiFiP2PWPSMethod(method uint32) Property {
	return Property{Name: "wps-method", Value: dbus.MakeVariant(method)}
}

// PropWiFiP2PWFDIEs sets wifi-p2p.wfd-ies.
func PropWiFiP2PWFDIEs(ies []byte) Property {
	return Property{Name: "wfd-ies", Value: dbus.MakeVariant(ies)}
}

// IPRoute is one entry of ipv4.route-data or ipv6.route-data.
type IPRoute struct {
	Destination string
	Prefix      uint32
	NextHop     string
	Metric      uint32
}

// PropIPv4RouteData sets ipv4.route-data (D-Bus type "aa{sv}").
func PropIPv4RouteData(routes ...IPRoute) Property {
	return Property{Name: "route-data", Value: dbus.MakeVariant(routeEntries(routes))}
}

// PropIPv6AddressData sets ipv6.address-data.
func PropIPv6AddressData(addresses ...IPv4Address) Property {
	entries := make([]map[string]dbus.Variant, 0, len(addresses))
	for _, a := range addresses {
		entries = append(entries, map[string]dbus.Variant{
			"address": dbus.MakeVariant(a.Address),
			"prefix":  dbus.MakeVariant(a.Prefix),
		})
	}
	return Property{Name: "address-data", Value: dbus.MakeVariant(entries)}
}

// PropIPv6Gateway sets ipv6.gateway.
func PropIPv6Gateway(gateway string) Property {
	return Property{Name: "gateway", Value: dbus.MakeVariant(gateway)}
}

// PropIPv6DNS sets ipv6.dns-data.
func PropIPv6DNS(servers ...string) Property {
	return Property{Name: "dns-data", Value: dbus.MakeVariant(servers)}
}

// PropIPv6RouteData sets ipv6.route-data.
func PropIPv6RouteData(routes ...IPRoute) Property {
	return Property{Name: "route-data", Value: dbus.MakeVariant(routeEntries(routes))}
}

// PropIPSearchDomains sets the dns-search list of an IP setting section.
func PropIPSearchDomains(domains ...string) Property {
	return Property{Name: "dns-search", Value: dbus.MakeVariant(domains)}
}

func routeEntries(routes []IPRoute) []map[string]dbus.Variant {
	entries := make([]map[string]dbus.Variant, 0, len(routes))
	for _, r := range routes {
		entry := map[string]dbus.Variant{
			"dest":   dbus.MakeVariant(r.Destination),
			"prefix": dbus.MakeVariant(r.Prefix),
		}
		if r.NextHop != "" {
			entry["next-hop"] = dbus.MakeVariant(r.NextHop)
		}
		if r.Metric != 0 {
			entry["metric"] = dbus.MakeVariant(r.Metric)
		}
		entries = append(entries, entry)
	}
	return entries
}
