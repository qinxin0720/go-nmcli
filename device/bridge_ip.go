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
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/connection"
	"github.com/qinxin0720/go-nmcli/core"
)

// IPConflict describes one reason why the source device's IP configuration
// cannot safely be moved to the bridge.
type IPConflict struct {
	Kind       string
	Message    string
	Address    string
	Device     dbus.ObjectPath
	Connection dbus.ObjectPath
}

const (
	IPConflictBridgeConfigured = "bridge-already-configured"
	IPConflictAddressInUse     = "address-in-use"
	IPConflictDeviceEnslaved   = "device-already-enslaved"
)

// IPConflictError is returned when CheckIPConflicts finds one or more
// conflicts.  errors.Is(err, ErrIPConflict) reports this error type.
type IPConflictError struct {
	Conflicts []IPConflict
}

func (e *IPConflictError) Error() string {
	parts := make([]string, 0, len(e.Conflicts))
	for _, c := range e.Conflicts {
		parts = append(parts, fmt.Sprintf("%s: %s", c.Kind, c.Message))
	}
	return "nmcli: IP configuration conflicts: " + strings.Join(parts, "; ")
}

// Unwrap maps this error to ErrIPConflict.
func (e *IPConflictError) Unwrap() error { return ErrIPConflict }

// IsIPConflict reports whether err describes an IP configuration conflict.
func IsIPConflict(err error) bool { return errors.Is(err, ErrIPConflict) }

// CheckIPConflicts verifies that source's IP addresses are not already in use
// by another active connection, that the bridge has no IP configuration of
// its own, and that source is not already enslaved to a different master.
func (b *Bridge) CheckIPConflicts(ctx context.Context, source *Device) ([]IPConflict, error) {
	config, err := readIPConfigsFromConn(b.c, ctx, source)
	if err != nil {
		return nil, err
	}
	return b.checkIPConflicts(ctx, source, config)
}

// conflictCheck carries the state shared by the individual conflict checks.
type conflictCheck struct {
	bridge       *Bridge
	source       *Device
	config       *IPConfigs
	bridgeActive *ActiveConnection
}

func (b *Bridge) checkIPConflicts(ctx context.Context, source *Device, config *IPConfigs) ([]IPConflict, error) {
	if source == nil {
		return nil, fmt.Errorf("%w: nil source device", ErrInvalidArgs)
	}
	if source.Path == b.Device.Path {
		return nil, fmt.Errorf("%w: source and bridge are the same device", ErrInvalidArgs)
	}
	if config == nil {
		return nil, fmt.Errorf("%w: nil IP configuration", ErrInvalidArgs)
	}
	config = configWithoutLinkLocal(config)
	if config == nil {
		return nil, fmt.Errorf("nmcli: device %s has no routable IP addresses to migrate", source.Path)
	}

	bridgeActive, err := b.active(ctx)
	if err != nil {
		return nil, err
	}
	check := conflictCheck{bridge: b, source: source, config: config, bridgeActive: bridgeActive}

	configured, err := checkBridgeConfigured(ctx, &check)
	if err != nil {
		return nil, err
	}
	enslaved, err := checkSourceEnslaved(ctx, &check)
	if err != nil {
		return nil, err
	}
	inUse, err := checkAddressConflicts(ctx, &check)
	if err != nil {
		return nil, err
	}
	return append(append(configured, enslaved...), inUse...), nil
}

// checkBridgeConfigured reports addresses the bridge already uses, either on
// its active connection or in its own profile.
func checkBridgeConfigured(ctx context.Context, check *conflictCheck) ([]IPConflict, error) {
	var conflicts []IPConflict
	if check.bridgeActive != nil {
		addresses, err := activeAddresses(check.bridge.c, ctx, check.bridgeActive)
		if err != nil {
			return nil, err
		}
		for _, addr := range addresses {
			if isLinkLocalAddress(addr) {
				continue
			}
			conflicts = append(conflicts, IPConflict{
				Kind:       IPConflictBridgeConfigured,
				Message:    fmt.Sprintf("bridge already has address %s", addr),
				Address:    addr,
				Device:     check.bridge.Device.Path,
				Connection: check.bridgeActive.Path,
			})
		}
	}
	if err := check.bridge.ensureConnection(ctx); err == nil {
		settings, err := check.bridge.Connection.Settings(ctx)
		if err != nil {
			return nil, err
		}
		for _, section := range []string{settingIPv4, settingIPv6} {
			for _, addr := range settingsAddresses(settings, section) {
				if isLinkLocalAddress(addr) {
					continue
				}
				conflicts = append(conflicts, IPConflict{
					Kind:       IPConflictBridgeConfigured,
					Message:    fmt.Sprintf("bridge profile already configures address %s", addr),
					Address:    addr,
					Connection: check.bridge.Connection.Path,
				})
			}
		}
	}
	return conflicts, nil
}

// checkSourceEnslaved reports a conflict when the source device is already
// enslaved to a different master.
func checkSourceEnslaved(ctx context.Context, check *conflictCheck) ([]IPConflict, error) {
	bridgeUUID, err := check.bridge.UUID(ctx)
	if err != nil {
		return nil, err
	}
	if check.config.Profile == nil {
		return nil, nil
	}
	settings, err := check.config.Profile.Settings(ctx)
	if err != nil {
		return nil, err
	}
	master := settingString(settings, settingConnection, "master")
	slaveType := settingString(settings, settingConnection, "slave-type")
	if (master == "" && slaveType == "") || master == bridgeUUID {
		return nil, nil
	}
	return []IPConflict{{
		Kind:       IPConflictDeviceEnslaved,
		Message:    fmt.Sprintf("device is already enslaved to master %q (%s)", master, slaveType),
		Device:     check.source.Path,
		Connection: check.config.Profile.Path,
	}}, nil
}

// checkAddressConflicts reports source addresses that another active
// connection already uses.
func checkAddressConflicts(ctx context.Context, check *conflictCheck) ([]IPConflict, error) {
	sourceAddrs := configAddresses(check.config)
	actives, err := connection.ActiveConnections(ctx, check.bridge.c)
	if err != nil {
		return nil, err
	}
	var conflicts []IPConflict
	for _, active := range actives {
		if check.config.Active != nil && active.Path == check.config.Active.Path {
			continue
		}
		if check.bridgeActive != nil && active.Path == check.bridgeActive.Path {
			continue
		}
		addresses, err := activeAddresses(check.bridge.c, ctx, active)
		if err != nil {
			return nil, err
		}
		for _, addr := range addresses {
			if containsString(sourceAddrs, addr) {
				conflicts = append(conflicts, IPConflict{
					Kind:       IPConflictAddressInUse,
					Message:    fmt.Sprintf("address %s is already used by another active connection", addr),
					Address:    addr,
					Device:     check.source.Path,
					Connection: active.Path,
				})
			}
		}
	}
	return conflicts, nil
}

// ApplyIPFrom copies the effective IP configuration of source onto the bridge
// profile, deactivates source to release its addresses, and (re)activates the
// bridge.  It refuses to make changes when CheckIPConflicts reports a
// conflict.  Call AddPort afterwards to enslave the source device.
func (b *Bridge) ApplyIPFrom(ctx context.Context, source *Device, timeout time.Duration) (*ActiveConnection, error) {
	config, err := readIPConfigsFromConn(b.c, ctx, source)
	if err != nil {
		return nil, err
	}
	conflicts, err := b.checkIPConflicts(ctx, source, config)
	if err != nil {
		return nil, err
	}
	if len(conflicts) > 0 {
		return nil, &IPConflictError{Conflicts: conflicts}
	}
	config = configWithoutLinkLocal(config)
	if config == nil {
		return nil, fmt.Errorf("nmcli: device %s has no routable IP addresses to migrate", source.Path)
	}
	if err := b.ensureConnection(ctx); err != nil {
		return nil, err
	}

	settings, err := b.Connection.Settings(ctx)
	if err != nil {
		return nil, err
	}
	config.V4.ApplyTo(settings, settingIPv4)
	config.V6.ApplyTo(settings, settingIPv6)
	if err := b.Connection.Update(ctx, settings); err != nil {
		return nil, err
	}

	if active, err := b.active(ctx); err != nil {
		return nil, err
	} else if active != nil {
		if err := active.Deactivate(ctx); err != nil {
			return nil, err
		}
	}
	if config.Active != nil && config.Active.Path != "" && config.Active.Path != noObject {
		if err := config.Active.Deactivate(ctx); err != nil {
			return nil, err
		}
	}
	if _, err := b.Connection.Activate(ctx, b.Device.Path, noObject); err != nil {
		return nil, err
	}
	return connection.WaitForActivation(ctx, b.c, b.Connection.Path, timeout)
}

// MigrateDevice moves source's IP configuration onto the bridge and then
// enslaves source as a bridge port.  It is a convenience wrapper around
// ApplyIPFrom and AddPort; neither step is rolled back if the second fails.
func (b *Bridge) MigrateDevice(ctx context.Context, source *Device, timeout time.Duration) error {
	if _, err := b.ApplyIPFrom(ctx, source, timeout); err != nil {
		return err
	}
	return b.AddPort(ctx, source)
}

func profileForDevice(c *core.Conn, ctx context.Context, device *Device) (*Connection, error) {
	activePath, err := device.ActiveConnection(ctx)
	if err != nil {
		return nil, err
	}
	if activePath != "" && activePath != noObject {
		path, err := connection.NewActiveConnection(c, activePath).Profile(ctx)
		if err != nil {
			return nil, err
		}
		if path != "" && path != noObject {
			return connection.NewConnection(c, path), nil
		}
	}
	available, err := device.AvailableConnections(ctx)
	if err != nil {
		return nil, err
	}
	if len(available) > 0 {
		return connection.NewConnection(c, available[0]), nil
	}
	ifname, err := device.Interface(ctx)
	if err != nil {
		return nil, err
	}
	profiles, err := connection.Connections(ctx, c)
	if err != nil {
		return nil, err
	}
	for _, profile := range profiles {
		settings, err := profile.Settings(ctx)
		if err != nil {
			return nil, err
		}
		if settingString(settings, settingConnection, "interface-name") == ifname {
			return profile, nil
		}
	}
	return nil, fmt.Errorf("%w: no settings profile for device %s", ErrNotFound, device.Path)
}

func activeAddresses(c *core.Conn, ctx context.Context, active *ActiveConnection) ([]string, error) {
	var out []string
	for _, prop := range []string{"Ip4Config", "Ip6Config"} {
		p, err := getProperty(ctx, c, active.Path, dbusActiveInterface, prop)
		if err != nil {
			return nil, err
		}
		path, err := variantAs[dbus.ObjectPath](p)
		if err != nil || path == "" || path == noObject {
			continue
		}
		var cfg *IPConfig
		if prop == "Ip4Config" {
			cfg, err = NewIP4Config(c, path).Read(ctx)
		} else {
			cfg, err = NewIP6Config(c, path).Read(ctx)
		}
		if err != nil {
			return nil, err
		}
		for _, addr := range cfg.Addresses {
			out = append(out, addr.Address)
		}
	}
	return out, nil
}

func clearIPSettings(settings Settings) {
	for _, section := range []string{settingIPv4, settingIPv6} {
		if settings[section] == nil {
			settings[section] = map[string]dbus.Variant{}
		}
		s := settings[section]
		for _, key := range []string{
			"address-data", "addresses", "gateway", "dns", "dns-data",
			"dns-search", "dns-options", "route-data", "routes",
			"ignore-auto-dns", "ignore-auto-routes", "never-default",
		} {
			delete(s, key)
		}
		s["method"] = dbus.MakeVariant("disabled")
	}
}

func settingString(settings Settings, section, key string) string {
	v, ok := settings[section][key]
	if !ok {
		return ""
	}
	s, err := variantAs[string](v)
	if err != nil {
		return ""
	}
	return s
}

func settingsAddresses(settings Settings, section string) []string {
	v, ok := settings[section]["address-data"]
	if !ok {
		return nil
	}
	entries, err := variantAs[[]map[string]dbus.Variant](v)
	if err != nil {
		return nil
	}
	addresses := addressData(entries, "")
	out := make([]string, 0, len(addresses))
	for _, addr := range addresses {
		out = append(out, addr.Address)
	}
	return out
}

func configAddresses(config *IPConfigs) []string {
	var out []string
	for _, cfg := range []*IPConfig{config.V4, config.V6} {
		if cfg == nil {
			continue
		}
		for _, addr := range cfg.Addresses {
			out = append(out, addr.Address)
		}
	}
	return out
}

func containsString(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

// configWithoutLinkLocal drops automatically assigned link-local addresses,
// which every L2 interface has and which must not be copied into a profile or
// treated as an address conflict.
func configWithoutLinkLocal(in *IPConfigs) *IPConfigs {
	if in == nil {
		return nil
	}
	out := *in
	out.V4 = ipConfigWithoutLinkLocal(in.V4)
	out.V6 = ipConfigWithoutLinkLocal(in.V6)
	if out.V4 == nil && out.V6 == nil {
		return nil
	}
	return &out
}

func ipConfigWithoutLinkLocal(in *IPConfig) *IPConfig {
	if in == nil {
		return nil
	}
	out := *in
	out.Addresses = nil
	for _, addr := range in.Addresses {
		if !isLinkLocalAddress(addr.Address) {
			out.Addresses = append(out.Addresses, addr)
		}
	}
	if len(out.Addresses) == 0 {
		return nil
	}
	out.Routes = nil
	for _, route := range in.Routes {
		if !isLinkLocalAddress(route.Destination) {
			out.Routes = append(out.Routes, route)
		}
	}
	return &out
}

func isLinkLocalAddress(s string) bool {
	ip := net.ParseIP(s)
	return ip != nil && ip.IsLinkLocalUnicast()
}
