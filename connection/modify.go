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

package connection

import (
	"context"
	"fmt"
)

// --- connection modify ---------------------------------------

// Modify applies persistent setting changes to a profile.
func (c *Connection) Modify(ctx context.Context, changes ...SettingChange) error {
	settings, err := c.Settings(ctx)
	if err != nil {
		return err
	}
	if err := ApplyChanges(settings, changes...); err != nil {
		return err
	}
	return c.Update(ctx, settings)
}

// ModifyUnsaved applies setting changes in memory only.
func (c *Connection) ModifyUnsaved(ctx context.Context, changes ...SettingChange) error {
	settings, err := c.Settings(ctx)
	if err != nil {
		return err
	}
	if err := ApplyChanges(settings, changes...); err != nil {
		return err
	}
	return c.UpdateUnsaved(ctx, settings)
}

// RemoveSetting removes an entire setting section, corresponding to
// "nmcli connection modify ID remove setting".
func (c *Connection) RemoveSetting(ctx context.Context, setting string) error {
	return c.removeSetting(ctx, setting, false)
}

// RemoveSettingUnsaved removes an entire setting section in memory only.
func (c *Connection) RemoveSettingUnsaved(ctx context.Context, setting string) error {
	return c.removeSetting(ctx, setting, true)
}

func (c *Connection) removeSetting(ctx context.Context, setting string, temporary bool) error {
	if setting == "" {
		return fmt.Errorf("%w: empty setting name", ErrInvalidArgs)
	}
	settings, err := c.Settings(ctx)
	if err != nil {
		return err
	}
	delete(settings, setting)
	if temporary {
		return c.UpdateUnsaved(ctx, settings)
	}
	return c.Update(ctx, settings)
}

// DefaultSettingsPlugin is the plugin used by "nmcli connection migrate" when
// no plugin is specified.
const DefaultSettingsPlugin = "keyfile"

// Migrate moves the profile to another settings plugin such as "keyfile" or
// "ifcfg-rh".  It uses Update2 with empty settings, so the profile content is
// preserved.  The plugin argument requires NetworkManager 1.38 or newer.
func (c *Connection) Migrate(ctx context.Context, plugin string) error {
	if plugin == "" {
		plugin = DefaultSettingsPlugin
	}
	_, err := c.Update2(ctx, Settings{}, Update2ToDisk, Update2Args{Plugin: plugin}.VariantMap())
	return err
}
