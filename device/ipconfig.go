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
	"fmt"
	"net"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/connection"
	"github.com/qinxin0720/go-nmcli/core"
)

const (
	dbusIP4ConfigInterface = "org.freedesktop.NetworkManager.IP4Config"
	dbusIP6ConfigInterface = "org.freedesktop.NetworkManager.IP6Config"
)

// IPConfig is a snapshot of the effective IP configuration of an active
// connection.  It is read from NetworkManager's IP4Config/IP6Config objects,
// so it includes addresses obtained through DHCP or SLAAC as well as static
// configuration.
type IPConfig struct {
	Addresses     []IPv4Address
	Gateway       string
	DNSServers    []string
	SearchDomains []string
	Routes        []IPRoute
}

// IPConfigs holds the IPv4 and IPv6 configuration of a device together with
// the active connection and profile that produced it.
type IPConfigs struct {
	Active  *ActiveConnection
	Profile *Connection
	V4      *IPConfig
	V6      *IPConfig
}

// IP4ConfigHandle is a handle for an org.freedesktop.NetworkManager.IP4Config
// object.
type IP4ConfigHandle struct {
	c    *Conn
	Path dbus.ObjectPath
}

// IP6ConfigHandle is a handle for an org.freedesktop.NetworkManager.IP6Config
// object.
type IP6ConfigHandle struct {
	c    *Conn
	Path dbus.ObjectPath
}

// IP4Config returns a handle for an IPv4 configuration object.
func NewIP4Config(c *core.Conn, path dbus.ObjectPath) *IP4ConfigHandle {
	return &IP4ConfigHandle{c: c, Path: path}
}

// IP6Config returns a handle for an IPv6 configuration object.
func NewIP6Config(c *core.Conn, path dbus.ObjectPath) *IP6ConfigHandle {
	return &IP6ConfigHandle{c: c, Path: path}
}

// Read returns the effective IPv4 configuration of this object.
func (i *IP4ConfigHandle) Read(ctx context.Context) (*IPConfig, error) {
	props, err := getProperties(ctx, i.c, i.Path, dbusIP4ConfigInterface)
	if err != nil {
		return nil, err
	}
	cfg := &IPConfig{}
	if v, ok, err := propertyAs[[]map[string]dbus.Variant](props, "AddressData"); err != nil {
		return nil, err
	} else if ok {
		cfg.Addresses = addressData(v, "gateway")
	}
	if v, ok, err := propertyAs[string](props, "Gateway"); err != nil {
		return nil, err
	} else if ok {
		cfg.Gateway = v
	}
	if v, ok, err := propertyAs[[]map[string]dbus.Variant](props, "NameserverData"); err != nil {
		return nil, err
	} else if ok {
		for _, entry := range v {
			if s, ok := variantString(entry, "address"); ok {
				cfg.DNSServers = append(cfg.DNSServers, s)
			}
		}
	}
	// Fall back to the deprecated Nameservers property (au) for older NMs
	// and for configurations where NameserverData is empty.
	if len(cfg.DNSServers) == 0 {
		if v, ok, err := propertyAs[[]uint32](props, "Nameservers"); err != nil {
			return nil, err
		} else if ok {
			for _, n := range v {
				cfg.DNSServers = append(cfg.DNSServers, ipv4FromUint32(n).String())
			}
		}
	}
	if v, ok, err := propertyAs[[]string](props, "Domains"); err != nil {
		return nil, err
	} else if ok {
		cfg.SearchDomains = append(cfg.SearchDomains, v...)
	}
	if v, ok, err := propertyAs[[]string](props, "Searches"); err != nil {
		return nil, err
	} else if ok {
		cfg.SearchDomains = append(cfg.SearchDomains, v...)
	}
	if v, ok, err := propertyAs[[]map[string]dbus.Variant](props, "RouteData"); err != nil {
		return nil, err
	} else if ok {
		cfg.Routes = routeData(v, "gateway")
	}
	return cfg, nil
}

// Read returns the effective IPv6 configuration of this object.
func (i *IP6ConfigHandle) Read(ctx context.Context) (*IPConfig, error) {
	props, err := getProperties(ctx, i.c, i.Path, dbusIP6ConfigInterface)
	if err != nil {
		return nil, err
	}
	cfg := &IPConfig{}
	if v, ok, err := propertyAs[[]map[string]dbus.Variant](props, "AddressData"); err != nil {
		return nil, err
	} else if ok {
		cfg.Addresses = addressData(v, "")
	}
	if v, ok, err := propertyAs[string](props, "Gateway"); err != nil {
		return nil, err
	} else if ok {
		cfg.Gateway = v
	}
	if v, ok, err := propertyAs[[]map[string]dbus.Variant](props, "NameserverData"); err != nil {
		return nil, err
	} else if ok {
		for _, entry := range v {
			if s, ok := variantString(entry, "address"); ok {
				cfg.DNSServers = append(cfg.DNSServers, s)
			}
		}
	}
	if v, ok, err := propertyAs[[]string](props, "Domains"); err != nil {
		return nil, err
	} else if ok {
		cfg.SearchDomains = append(cfg.SearchDomains, v...)
	}
	if v, ok, err := propertyAs[[]string](props, "Searches"); err != nil {
		return nil, err
	} else if ok {
		cfg.SearchDomains = append(cfg.SearchDomains, v...)
	}
	if v, ok, err := propertyAs[[]map[string]dbus.Variant](props, "RouteData"); err != nil {
		return nil, err
	} else if ok {
		cfg.Routes = routeData(v, "gateway")
	}
	return cfg, nil
}

// IPConfigs returns the effective IP configuration currently used by device.
// It returns an error if the device is not active or has no IP configuration.
func readIPConfigsFromConn(c *core.Conn, ctx context.Context, device *Device) (*IPConfigs, error) {
	path, err := device.ActiveConnection(ctx)
	if err != nil {
		return nil, err
	}
	if path == "" || path == noObject {
		return nil, fmt.Errorf("nmcli: device %s has no active connection", device.Path)
	}

	active := connection.NewActiveConnection(c, path)
	out := &IPConfigs{Active: active}
	if profilePath, err := active.Profile(ctx); err == nil && profilePath != "" && profilePath != noObject {
		out.Profile = connection.NewConnection(c, profilePath)
	}
	if ip4Path, err := active.IP4Config(ctx); err == nil && ip4Path != "" && ip4Path != noObject {
		cfg, err := NewIP4Config(c, ip4Path).Read(ctx)
		if err != nil {
			return nil, err
		}
		if len(cfg.Addresses) > 0 {
			out.V4 = cfg
		}
	}
	if ip6Path, err := active.IP6Config(ctx); err == nil && ip6Path != "" && ip6Path != noObject {
		cfg, err := NewIP6Config(c, ip6Path).Read(ctx)
		if err != nil {
			return nil, err
		}
		if len(cfg.Addresses) > 0 {
			out.V6 = cfg
		}
	}
	if out.V4 == nil && out.V6 == nil {
		return nil, fmt.Errorf("nmcli: device %s has no IP addresses", device.Path)
	}
	return out, nil
}

// ApplyTo writes this configuration into the ipv4/ipv6 sections of settings.
// Called by bridge migration; exported for callers that build settings
// themselves.
func (cfg *IPConfig) ApplyTo(s Settings, section string) {
	if s == nil {
		return
	}
	sec, ok := s[section]
	if !ok {
		sec = map[string]dbus.Variant{}
		s[section] = sec
	}
	if cfg == nil || len(cfg.Addresses) == 0 {
		sec["method"] = dbus.MakeVariant("disabled")
		return
	}

	addresses := make([]IPv4Address, 0, len(cfg.Addresses))
	for _, a := range cfg.Addresses {
		addresses = append(addresses, IPv4Address{Address: a.Address, Prefix: a.Prefix, Gateway: a.Gateway})
	}
	if section == settingIPv4 {
		p := PropIPv4AddressData(addresses...)
		sec[p.Name] = p.Value
	} else {
		p := PropIPv6AddressData(addresses...)
		sec[p.Name] = p.Value
	}

	gw := cfg.Gateway
	for _, a := range cfg.Addresses {
		if gw == "" && a.Gateway != "" {
			gw = a.Gateway
			break
		}
	}
	if gw != "" {
		if section == settingIPv4 {
			sec["gateway"] = dbus.MakeVariant(gw)
		} else {
			sec["gateway"] = dbus.MakeVariant(gw)
		}
	}

	sec["method"] = dbus.MakeVariant("manual")
	var p Property
	if section == settingIPv4 {
		p = PropIPv4DNS(cfg.DNSServers...)
	} else {
		p = PropIPv6DNS(cfg.DNSServers...)
	}
	sec[p.Name] = p.Value
	if len(cfg.SearchDomains) > 0 {
		p = PropIPSearchDomains(dedupeStrings(cfg.SearchDomains)...)
		sec[p.Name] = p.Value
	}
	if len(cfg.Routes) > 0 {
		if section == settingIPv4 {
			p = PropIPv4RouteData(cfg.Routes...)
		} else {
			p = PropIPv6RouteData(cfg.Routes...)
		}
		sec[p.Name] = p.Value
	}
}

func addressData(entries []map[string]dbus.Variant, gatewayKey string) []IPv4Address {
	out := make([]IPv4Address, 0, len(entries))
	for _, entry := range entries {
		addr, ok := variantString(entry, "address")
		if !ok {
			continue
		}
		prefix, _ := variantUint32(entry, "prefix")
		gw := ""
		if gatewayKey != "" {
			gw, _ = variantString(entry, gatewayKey)
		}
		out = append(out, IPv4Address{Address: addr, Prefix: prefix, Gateway: gw})
	}
	return out
}

func routeData(entries []map[string]dbus.Variant, gatewayKey string) []IPRoute {
	out := make([]IPRoute, 0, len(entries))
	for _, entry := range entries {
		dest, ok := variantString(entry, "dest")
		if !ok {
			continue
		}
		prefix, _ := variantUint32(entry, "prefix")
		hop := ""
		if gatewayKey != "" {
			hop, _ = variantString(entry, gatewayKey)
		}
		if hop == "" {
			hop, _ = variantString(entry, "next-hop")
		}
		metric, _ := variantUint32(entry, "metric")
		out = append(out, IPRoute{Destination: dest, Prefix: prefix, NextHop: hop, Metric: metric})
	}
	return out
}

func variantString(entry map[string]dbus.Variant, key string) (string, bool) {
	v, ok := entry[key]
	if !ok {
		return "", false
	}
	s, err := variantAs[string](v)
	return s, err == nil
}

func variantUint32(entry map[string]dbus.Variant, key string) (uint32, bool) {
	v, ok := entry[key]
	if !ok {
		return 0, false
	}
	n, err := variantAs[uint32](v)
	return n, err == nil
}

func ipv4FromUint32(n uint32) net.IP {
	return net.IPv4(byte(n), byte(n>>8), byte(n>>16), byte(n>>24)).To4()
}

func dedupeStrings(in []string) []string {
	seen := make(map[string]bool, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
