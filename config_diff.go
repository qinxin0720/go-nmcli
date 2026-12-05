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
	"fmt"
	"reflect"
	"sort"

	"github.com/godbus/dbus/v5"
)

// TypedConfig is implemented by the typed profile configs in this package.
// It lets Client.ApplyConfig accept any of them without another wrapper per
// connection type.
type TypedConfig interface {
	Settings() Settings
}

// ApplyConfigOptions controls how Client.ApplyConfigWith writes changes.
type ApplyConfigOptions struct {
	// Temporary applies the changes in memory only, like nmcli --temporary.
	Temporary bool
}

// DiffSettings returns changes that make current contain every property in
// desired. Differences are reported as SettingSet changes in deterministic
// section/property order, and dbus.Variant values keep their exact D-Bus
// signature.
//
// DiffSettings does not report properties that are present in current but
// absent from desired. NetworkManager includes many defaults in GetSettings
// output, so absence in desired cannot safely be interpreted as a removal.
// Callers that want to clear a property should use SettingRemove explicitly.
func DiffSettings(current, desired Settings) []SettingChange {
	sections := make([]string, 0, len(desired))
	for section, props := range desired {
		if len(props) > 0 {
			sections = append(sections, section)
		}
	}
	sort.Strings(sections)

	var changes []SettingChange
	for _, section := range sections {
		props := make([]string, 0, len(desired[section]))
		for property := range desired[section] {
			props = append(props, property)
		}
		sort.Strings(props)

		for _, property := range props {
			want := desired[section][property]
			if got, ok := current[section][property]; ok && variantEqual(got, want) {
				continue
			}
			changes = append(changes, SettingChange{
				Section:  section,
				Property: property,
				Value:    want,
				Op:       SettingSet,
			})
		}
	}
	return changes
}

// DiffTypedConfig compares current settings with a typed config using the
// same rules as DiffSettings. The generated connection.uuid is ignored: typed
// configs do not carry an explicit UUID, so a fresh Settings call would
// otherwise always look like a change and rewrite profile identity.
func DiffTypedConfig(current Settings, desired TypedConfig) []SettingChange {
	if nilTypedConfig(desired) {
		return nil
	}
	settings := desired.Settings()
	if connection, ok := settings["connection"]; ok {
		delete(connection, "uuid")
	}
	return DiffSettings(current, settings)
}

// DiffEthernetConfig compares current settings with an EthernetConfig.
func DiffEthernetConfig(current Settings, desired EthernetConfig) []SettingChange {
	return DiffTypedConfig(current, desired)
}

// DiffWiFiConfig compares current settings with a WiFiConfig. Passwords in
// desired are included in the diff; GetSettings does not return secrets, so a
// stored password is normally reported as changed.
func DiffWiFiConfig(current Settings, desired WiFiConfig) []SettingChange {
	return DiffTypedConfig(current, desired)
}

// DiffBridgeConfig compares current settings with a BridgeConfig.
func DiffBridgeConfig(current Settings, desired BridgeConfig) []SettingChange {
	return DiffTypedConfig(current, desired)
}

// DiffVLANConfig compares current settings with a VLANConfig.
func DiffVLANConfig(current Settings, desired VLANConfig) []SettingChange {
	return DiffTypedConfig(current, desired)
}

// DiffBondConfig compares current settings with a BondConfig.
func DiffBondConfig(current Settings, desired BondConfig) []SettingChange {
	return DiffTypedConfig(current, desired)
}

// DiffBondPortConfig compares current settings with a BondPortConfig.
func DiffBondPortConfig(current Settings, desired BondPortConfig) []SettingChange {
	return DiffTypedConfig(current, desired)
}

// DiffIPTunnelConfig compares current settings with an IPTunnelConfig.
func DiffIPTunnelConfig(current Settings, desired IPTunnelConfig) []SettingChange {
	return DiffTypedConfig(current, desired)
}

// DiffWiFiP2PConfig compares current settings with a WiFiP2PConfig.
func DiffWiFiP2PConfig(current Settings, desired WiFiP2PConfig) []SettingChange {
	return DiffTypedConfig(current, desired)
}

// DiffOVSBridgeConfig compares current settings with an OVSBridgeConfig.
func DiffOVSBridgeConfig(current Settings, desired OVSBridgeConfig) []SettingChange {
	return DiffTypedConfig(current, desired)
}

// DiffOVSPortConfig compares current settings with an OVSPortConfig.
func DiffOVSPortConfig(current Settings, desired OVSPortConfig) []SettingChange {
	return DiffTypedConfig(current, desired)
}

// DiffOVSInterfaceConfig compares current settings with an OVSInterfaceConfig.
func DiffOVSInterfaceConfig(current Settings, desired OVSInterfaceConfig) []SettingChange {
	return DiffTypedConfig(current, desired)
}

// DiffVXLANConfig compares current settings with a VXLANConfig.
func DiffVXLANConfig(current Settings, desired VXLANConfig) []SettingChange {
	return DiffTypedConfig(current, desired)
}

// DiffHotspotConfig compares current settings with a HotspotConfig. Passwords
// follow the same rule as DiffWiFiConfig.
func DiffHotspotConfig(current Settings, desired HotspotConfig) []SettingChange {
	return DiffTypedConfig(current, desired)
}

// DiffVPNConfig compares current settings with a VPNConfig. Provider data is
// compared like any other setting; provider-specific secrets may therefore be
// reported as changed when reading settings without GetSecrets.
func DiffVPNConfig(current Settings, desired VPNConfig) []SettingChange {
	return DiffTypedConfig(current, desired)
}

// ApplyConfig reads profile, computes the typed config diff and writes only
// the missing or changed properties. It reports whether a write was needed.
// No write is performed when the profile already matches desired.
func (c *Client) ApplyConfig(ctx context.Context, profile *Connection, desired TypedConfig) (bool, error) {
	return c.ApplyConfigWith(ctx, profile, desired, ApplyConfigOptions{})
}

// ApplyConfigWith is ApplyConfig with temporary (in-memory) update support.
func (c *Client) ApplyConfigWith(ctx context.Context, profile *Connection, desired TypedConfig, opts ApplyConfigOptions) (bool, error) {
	if c == nil {
		return false, fmt.Errorf("%w: nil Client", ErrInvalidArgs)
	}
	if profile == nil {
		return false, fmt.Errorf("%w: nil connection", ErrInvalidArgs)
	}
	if nilTypedConfig(desired) {
		return false, fmt.Errorf("%w: nil config", ErrInvalidArgs)
	}

	current, err := profile.Settings(ctx)
	if err != nil {
		return false, err
	}
	return c.applyConfig(ctx, profile, current, desired, opts.Temporary)
}

func (c *Client) applyConfig(ctx context.Context, profile *Connection, current Settings, desired TypedConfig, temporary bool) (bool, error) {
	changes := DiffTypedConfig(current, desired)
	if len(changes) == 0 {
		return false, nil
	}
	if temporary {
		return true, profile.ModifyUnsaved(ctx, changes...)
	}
	return true, profile.Modify(ctx, changes...)
}

// ApplyConfigTemporary applies a typed config in memory only.
func (c *Client) ApplyConfigTemporary(ctx context.Context, profile *Connection, desired TypedConfig) (bool, error) {
	return c.ApplyConfigWith(ctx, profile, desired, ApplyConfigOptions{Temporary: true})
}

func nilTypedConfig(cfg TypedConfig) bool {
	if cfg == nil {
		return true
	}
	v := reflect.ValueOf(cfg)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice:
		return v.IsNil()
	default:
		return false
	}
}

func variantEqual(a, b dbus.Variant) bool {
	return a.Signature() == b.Signature() && reflect.DeepEqual(a.Value(), b.Value())
}
