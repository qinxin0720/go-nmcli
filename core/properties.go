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
	"context"
	"fmt"

	"github.com/godbus/dbus/v5"
)

// Property mirrors go-systemd's dbus.Property: a D-Bus property name and its
// variant value.  It is also used by the settings builders below.
type Property struct {
	Name  string
	Value dbus.Variant
}

// GetProperty reads one D-Bus property of an object.
func GetProperty(ctx context.Context, c *Conn, path dbus.ObjectPath, iface, prop string) (dbus.Variant, error) {
	var v dbus.Variant
	err := c.ObjectAt(path).CallWithContext(ctx, dbusPropertiesInterface+".Get", 0, iface, prop).Store(&v)
	if err != nil {
		return dbus.Variant{}, wrapDBusError("GetProperty "+prop, path, err)
	}
	return v, nil
}

// SetProperty writes one D-Bus property of an object.
func SetProperty(ctx context.Context, c *Conn, path dbus.ObjectPath, iface, prop string, value any) error {
	err := c.ObjectAt(path).CallWithContext(ctx, dbusPropertiesInterface+".Set", 0, iface, prop, dbus.MakeVariant(value)).Store()
	return wrapDBusError("SetProperty "+prop, path, err)
}

// getProperties returns all properties of an object for the given interface.
// The values are the unwrapped D-Bus values (not dbus.Variant). iface must be
// non-empty, as required by org.freedesktop.DBus.Properties.
// GetProperties reads all properties of an object for one interface.
func GetProperties(ctx context.Context, c *Conn, path dbus.ObjectPath, iface string) (map[string]any, error) {
	var props map[string]dbus.Variant
	if err := c.ObjectAt(path).CallWithContext(ctx, dbusPropertiesInterface+".GetAll", 0, iface).Store(&props); err != nil {
		return nil, wrapDBusError("GetProperties", path, err)
	}

	out := make(map[string]any, len(props))
	for k, v := range props {
		out[k] = v.Value()
	}
	return out, nil
}

func variantAs[T any](v dbus.Variant) (T, error) {
	var out T
	if err := v.Store(&out); err != nil {
		return out, fmt.Errorf("nmcli: decode variant: %w", err)
	}
	return out, nil
}

func propertyAs[T any](props map[string]any, name string) (T, bool, error) {
	raw, ok := props[name]
	if !ok {
		var zero T
		return zero, false, nil
	}

	// getProperties unwraps variants, while callers may also pass a map that
	// still holds dbus.Variant values. Accept both representations.
	var v dbus.Variant
	if variant, isVariant := raw.(dbus.Variant); isVariant {
		v = variant
	} else {
		v = dbus.MakeVariant(raw)
	}
	out, err := variantAs[T](v)
	return out, true, err
}

func VariantAs[T any](v dbus.Variant) (T, error) { return variantAs[T](v) }

func PropertyAs[T any](props map[string]any, name string) (T, bool, error) {
	return propertyAs[T](props, name)
}
