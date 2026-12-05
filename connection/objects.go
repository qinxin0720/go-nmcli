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
	"time"
)

// ActiveConnections returns the active connections backed by this profile.
func (c *Connection) ActiveConnections(ctx context.Context) ([]*ActiveConnection, error) {
	return ActiveConnectionsFor(ctx, c.c, c.Path)
}

// ActivateOn activates this profile on ifname. It is a convenient shorthand
// for ActivateBySelector with an interface name.
func (c *Connection) ActivateOn(ctx context.Context, ifname string, opts ActivationOptions) (*ActiveConnection, error) {
	if ifname == "" && opts.Device == "" {
		return nil, fmt.Errorf("%w: ActivateOn needs an interface or device", ErrInvalidArgs)
	}
	opts.Interface = ifname
	return ActivateBySelector(ctx, c.c, ByPath(c.Path), opts)
}

// Deactivate deactivates every active connection backed by this profile and
// waits for them to disappear.
func (c *Connection) Deactivate(ctx context.Context, timeout time.Duration) error {
	return DeactivateBySelectors(ctx, c.c, timeout, ByPath(c.Path))
}

// UUID returns connection.uuid from the profile.
func (c *Connection) UUID(ctx context.Context) (string, error) {
	settings, err := c.Settings(ctx)
	if err != nil {
		return "", err
	}
	uuid, ok := ConnectionUUID(settings)
	if !ok {
		return "", fmt.Errorf("%w: connection %s has no uuid", ErrNotFound, c.Path)
	}
	return uuid, nil
}

// WiFiPassword returns the stored Wi-Fi secret of the profile: the WPA-PSK,
// the WEP key, or the 802.1X password, in that order. It requires privileges
// sufficient to read persistent secrets and fails with ErrNoSecrets when
// NetworkManager does not expose one.
func (c *Connection) WiFiPassword(ctx context.Context) (string, error) {
	wireless, wirelessErr := c.Secrets(ctx, settingWirelessSecurity)
	for _, key := range []string{"psk", "wep-key0"} {
		if secret := secretString(wireless, settingWirelessSecurity, key); secret != "" {
			return secret, nil
		}
	}

	enterprise, enterpriseErr := c.Secrets(ctx, setting8021X)
	if secret := secretString(enterprise, setting8021X, "password"); secret != "" {
		return secret, nil
	}
	if wirelessErr != nil {
		return "", wirelessErr
	}
	if enterpriseErr != nil {
		return "", enterpriseErr
	}
	return "", ErrNoSecrets
}

func secretString(secrets Settings, section, key string) string {
	v, ok := secrets[section][key]
	if !ok {
		return ""
	}
	s, err := variantAs[string](v)
	if err != nil {
		return ""
	}
	return s
}

// SetAutoconnect changes connection.autoconnect.
func (c *Connection) SetAutoconnect(ctx context.Context, enabled bool) error {
	return c.Modify(ctx, SettingChange{
		Section:  settingConnection,
		Property: "autoconnect",
		Value:    enabled,
	})
}

// Rename changes connection.id.
func (c *Connection) Rename(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("%w: empty connection id", ErrInvalidArgs)
	}
	return c.Modify(ctx, SettingChange{
		Section:  settingConnection,
		Property: "id",
		Value:    id,
	})
}

// WaitActivated waits until the active connection reaches Activated.
func (a *ActiveConnection) WaitActivated(ctx context.Context, timeout time.Duration) error {
	return a.WaitForState(ctx, timeout, ActiveStateActivated)
}

// WaitDeactivated waits until the active connection reaches Deactivated.
func (a *ActiveConnection) WaitDeactivated(ctx context.Context, timeout time.Duration) error {
	return a.WaitForState(ctx, timeout, ActiveStateDeactivated)
}
