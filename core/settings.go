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
	"crypto/rand"
	"fmt"
	"reflect"

	"github.com/godbus/dbus/v5"
)

const (
	settingConnection       = "connection"
	settingWireless         = "802-11-wireless"
	settingWirelessSecurity = "802-11-wireless-security"
	settingWired            = "802-3-ethernet"
	settingIPv4             = "ipv4"
	settingIPv6             = "ipv6"
	settingVPN              = "vpn"
	settingBridge           = "bridge"
	settingBridgePort       = "bridge-port"
	settingVLAN             = "vlan"
	settingBond             = "bond"
	settingBondPort         = "bond-port"
	settingVXLAN            = "vxlan"
	settingIPTunnel         = "ip-tunnel"
	settingOVSBridge        = "ovs-bridge"
	settingOVSPort          = "ovs-port"
	settingOVSInterface     = "ovs-interface"
	settingWiFiP2P          = "wifi-p2p"
)

// Settings is the canonical NetworkManager settings representation:
// setting name -> property name -> D-Bus variant.
//
// Keeping variants in the public type means settings for newly added NM
// features can always be expressed without waiting for this package.
type Settings map[string]map[string]dbus.Variant

// Setting is one named section of a connection profile.
type Setting struct {
	Name  string
	Props map[string]dbus.Variant
}

// SettingChangeOp is the kind of setting mutation to perform.
type SettingChangeOp uint8

const (
	// SettingSet replaces the property value.
	SettingSet SettingChangeOp = iota
	// SettingAppend adds a value to a list property (nmcli "+").
	SettingAppend
	// SettingRemove deletes the property (nmcli "-").
	SettingRemove
)

// SettingChange describes one setting.property mutation, matching nmcli's
// [--(+|-)]<setting>.<property> <value> syntax.  Remove is a shorthand for
// SettingRemove.  If Value is a dbus.Variant it is used directly, which lets
// callers preserve the exact D-Bus type.
type SettingChange struct {
	Section  string
	Property string
	Value    any
	Op       SettingChangeOp
	Remove   bool
}

// Apply applies the change to settings.
func (c SettingChange) Apply(settings Settings) error {
	if c.Section == "" || c.Property == "" {
		return fmt.Errorf("nmcli: invalid setting change %q.%q", c.Section, c.Property)
	}
	if settings == nil {
		return fmt.Errorf("nmcli: cannot apply setting change to nil settings")
	}
	if settings[c.Section] == nil {
		settings[c.Section] = map[string]dbus.Variant{}
	}
	if c.Remove || c.Op == SettingRemove {
		delete(settings[c.Section], c.Property)
		return nil
	}
	if c.Op == SettingAppend {
		return c.appendTo(settings)
	}
	if variant, ok := c.Value.(dbus.Variant); ok {
		settings[c.Section][c.Property] = variant
		return nil
	}
	settings[c.Section][c.Property] = dbus.MakeVariant(c.Value)
	return nil
}

func (c SettingChange) appendTo(settings Settings) error {
	value := c.Value
	if variant, ok := value.(dbus.Variant); ok {
		value = variant.Value()
	}
	section := settings[c.Section]
	existing, ok := section[c.Property]
	if !ok {
		add := reflect.ValueOf(value)
		if !add.IsValid() {
			return fmt.Errorf("nmcli: cannot append nil to %s.%s", c.Section, c.Property)
		}
		slice := reflect.MakeSlice(reflect.SliceOf(add.Type()), 1, 1)
		slice.Index(0).Set(add)
		section[c.Property] = dbus.MakeVariant(slice.Interface())
		return nil
	}
	current := reflect.ValueOf(existing.Value())
	if current.Kind() != reflect.Slice {
		return fmt.Errorf("nmcli: %s.%s is not a list", c.Section, c.Property)
	}
	add := reflect.ValueOf(value)
	if !add.IsValid() {
		return fmt.Errorf("nmcli: cannot append nil to %s.%s", c.Section, c.Property)
	}
	elemType := current.Type().Elem()
	if !add.Type().AssignableTo(elemType) {
		if !add.Type().ConvertibleTo(elemType) {
			return fmt.Errorf("nmcli: cannot append %s to %s.%s (%s)", add.Type(), c.Section, c.Property, elemType)
		}
		add = add.Convert(elemType)
	}
	updated := reflect.MakeSlice(current.Type(), current.Len(), current.Len()+1)
	reflect.Copy(updated, current)
	updated = reflect.Append(updated, add)
	section[c.Property] = dbus.MakeVariant(updated.Interface())
	return nil
}

// ApplyChanges applies a sequence of setting changes.
func ApplyChanges(settings Settings, changes ...SettingChange) error {
	for _, change := range changes {
		if err := change.Apply(settings); err != nil {
			return err
		}
	}
	return nil
}

// NewSettings builds a Settings map from one or more Setting sections.
func NewSettings(settings ...Setting) Settings {
	out := make(Settings, len(settings))
	for _, s := range settings {
		out.Add(s)
	}
	return out
}

// Add merges a Setting into the map.
func (s Settings) Add(setting Setting) {
	if s == nil || setting.Name == "" {
		return
	}
	if _, ok := s[setting.Name]; !ok {
		s[setting.Name] = make(map[string]dbus.Variant, len(setting.Props))
	}
	for k, v := range setting.Props {
		s[setting.Name][k] = v
	}
}

// NewSetting builds a Setting from a list of Property values.
func NewSetting(name string, props ...Property) Setting {
	m := make(map[string]dbus.Variant, len(props))
	for _, p := range props {
		m[p.Name] = p.Value
	}
	return Setting{Name: name, Props: m}
}

// ConnectionID returns the "connection.id" value, if present.
func ConnectionID(s Settings) (string, bool) {
	section, ok := s[settingConnection]
	if !ok {
		return "", false
	}
	v, ok := section["id"]
	if !ok {
		return "", false
	}
	id, err := variantAs[string](v)
	return id, err == nil
}

// ConnectionUUID returns the "connection.uuid" value, if present.
func ConnectionUUID(s Settings) (string, bool) {
	section, ok := s[settingConnection]
	if !ok {
		return "", false
	}
	v, ok := section["uuid"]
	if !ok {
		return "", false
	}
	uuid, err := variantAs[string](v)
	return uuid, err == nil
}

// GenerateUUID returns a random RFC 4122 version 4 UUID string.
func GenerateUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		// crypto/rand failing is extremely unlikely; fall back to a fixed
		// value rather than returning an invalid profile.
		return "00000000-0000-4000-8000-000000000000"
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
